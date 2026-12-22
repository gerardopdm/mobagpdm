package sshclient

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"mobagpdm/internal/config"
)

const dialTimeout = 15 * time.Second
const sessionCloseTimeout = 4 * time.Second
const sshKeepAliveInterval = 45 * time.Second

type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

type RemoteFile struct {
	Path        string `json:"path"`
	Content     string `json:"content"`
	Size        int64  `json:"size"`
	ModTime     int64  `json:"modTime"`
	Permissions string `json:"permissions"`
}

type EventEmitter func(event string, data interface{})

type Session struct {
	ID       string
	ServerID string
	Profile  config.ServerProfile
	client   *ssh.Client
	shell    *ssh.Session
	stdin    io.WriteCloser
	sftp     *sftp.Client
	tunnels  *LocalTunnelManager
	cwd      string
	mu       sync.Mutex
	closed   bool
	emit     EventEmitter
	readDone chan struct{}
}

func Connect(profile config.ServerProfile, sessionID string, kh *KnownHosts, emit EventEmitter) (*Session, error) {
	if profile.Port == 0 {
		profile.Port = 22
	}
	auth, err := authMethods(profile)
	if err != nil {
		return nil, err
	}

	addr := dialAddr(profile.Host, profile.Port)
	hostKeyCB, err := kh.VerifyCallback(profile.Host, profile.Port)
	if err != nil {
		return nil, err
	}

	client, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{
		User:            profile.Username,
		Auth:            auth,
		HostKeyCallback: hostKeyCB,
		Timeout:         dialTimeout,
	})
	if err != nil {
		if u := UnwrapUnknownHost(err); u != nil {
			return nil, u
		}
		return nil, err
	}
	go startSSHKeepAlive(client)

	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("SFTP: %w", err)
	}

	shell, err := client.NewSession()
	if err != nil {
		sftpClient.Close()
		client.Close()
		return nil, err
	}

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := shell.RequestPty("xterm-256color", 40, 120, modes); err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}

	stdout, err := shell.StdoutPipe()
	if err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}
	stderr, err := shell.StderrPipe()
	if err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}
	stdin, err := shell.StdinPipe()
	if err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}

	if err := shell.Shell(); err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}

	tunnelMgr, err := StartLocalTunnels(client, profile.Tunnels, sessionID, emit)
	if err != nil {
		shell.Close()
		sftpClient.Close()
		client.Close()
		return nil, err
	}

	s := &Session{
		ID:       sessionID,
		ServerID: profile.ID,
		Profile:  profile,
		client:   client,
		shell:    shell,
		stdin:    stdin,
		sftp:     sftpClient,
		tunnels:  tunnelMgr,
		cwd:      "/",
		emit:     emit,
		readDone: make(chan struct{}),
	}
	go s.pump(io.MultiReader(stdout, stderr))
	return s, nil
}

func (s *Session) pump(r io.Reader) {
	defer close(s.readDone)
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			payload := base64.StdEncoding.EncodeToString(buf[:n])
			s.emit("terminal-output", map[string]string{
				"sessionId": s.ID,
				"data":      payload,
			})
		}
		if err != nil {
			if err != io.EOF {
				s.emit("terminal-closed", map[string]string{
					"sessionId": s.ID,
					"reason":    err.Error(),
				})
			} else {
				s.emit("terminal-closed", map[string]string{
					"sessionId": s.ID,
					"reason":    "",
				})
			}
			return
		}
	}
}

func (s *Session) WriteInput(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.shell == nil {
		return fmt.Errorf("sesión cerrada")
	}
	if s.stdin == nil {
		return fmt.Errorf("entrada no disponible")
	}
	_, err := s.stdin.Write(data)
	return err
}

func (s *Session) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.shell == nil {
		return nil
	}
	return s.shell.WindowChange(rows, cols)
}

func (s *Session) ListDir(path string) ([]FileEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, fmt.Errorf("sesión cerrada")
	}
	if path == "" {
		path = s.cwd
	}
	entries, err := s.sftp.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]FileEntry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if name == "." || name == ".." {
			continue
		}
		full := joinRemote(path, name)
		out = append(out, FileEntry{
			Name:    name,
			Path:    full,
			IsDir:   e.IsDir(),
			Size:    e.Size(),
			ModTime: e.ModTime().Unix(),
		})
	}
	s.cwd = path
	return out, nil
}

func joinRemote(dir, name string) string {
	if dir == "/" || dir == "" {
		return "/" + name
	}
	return path.Join(dir, name)
}

func (s *Session) Download(remotePath, localPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("sesión cerrada")
	}
	return s.downloadLocked(remotePath, localPath)
}

func (s *Session) Upload(localPath, remotePath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("sesión cerrada")
	}
	return s.uploadLocked(localPath, remotePath)
}

func (s *Session) downloadLocked(remotePath, localPath string) error {
	st, err := s.sftp.Stat(remotePath)
	if err != nil {
		return err
	}
	if st.IsDir() {
		if err := os.MkdirAll(localPath, 0o755); err != nil {
			return err
		}
		entries, err := s.sftp.ReadDir(remotePath)
		if err != nil {
			return err
		}
		for _, e := range entries {
			name := e.Name()
			if name == "." || name == ".." {
				continue
			}
			if err := s.downloadLocked(joinRemote(remotePath, name), filepath.Join(localPath, name)); err != nil {
				return err
			}
		}
		return nil
	}
	return s.downloadFileLocked(remotePath, localPath)
}

func (s *Session) downloadFileLocked(remotePath, localPath string) error {
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	src, err := s.sftp.Open(remotePath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

func (s *Session) uploadLocked(localPath, remotePath string) error {
	info, err := os.Stat(localPath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := s.sftp.MkdirAll(remotePath); err != nil {
			return err
		}
		entries, err := os.ReadDir(localPath)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := s.uploadLocked(filepath.Join(localPath, e.Name()), joinRemote(remotePath, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	return s.uploadFileLocked(localPath, remotePath)
}

func (s *Session) uploadFileLocked(localPath, remotePath string) error {
	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()
	if dir := path.Dir(remotePath); dir != "" && dir != "." && dir != "/" {
		if err := s.sftp.MkdirAll(dir); err != nil {
			return err
		}
	}
	dst, err := s.sftp.Create(remotePath)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

const maxEditorBytes = 10 * 1024 * 1024

func (s *Session) ReadFile(path string) (RemoteFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return RemoteFile{}, fmt.Errorf("sesión cerrada")
	}
	st, err := s.sftp.Stat(path)
	if err != nil {
		return RemoteFile{}, err
	}
	if st.IsDir() {
		return RemoteFile{}, fmt.Errorf("es un directorio")
	}
	if st.Size() > maxEditorBytes {
		return RemoteFile{}, fmt.Errorf("archivo demasiado grande (máx %d MB)", maxEditorBytes/(1024*1024))
	}
	f, err := s.sftp.Open(path)
	if err != nil {
		return RemoteFile{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return RemoteFile{}, err
	}
	return RemoteFile{
		Path:        filepath.ToSlash(path),
		Content:     string(raw),
		Size:        st.Size(),
		ModTime:     st.ModTime().Unix(),
		Permissions: st.Mode().String(),
	}, nil
}

func (s *Session) WriteFile(path string, content string, expectMtime int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("sesión cerrada")
	}
	var prevMode os.FileMode
	st, err := s.sftp.Stat(path)
	if err == nil {
		if expectMtime > 0 && st.ModTime().Unix() != expectMtime {
			return fmt.Errorf("CONFLICT: el archivo cambió en el servidor")
		}
		prevMode = st.Mode().Perm()
	}
	return s.writeRemoteAtomic(path, []byte(content), prevMode)
}

// writeRemoteAtomic escribe un archivo remoto. Usa temporal + rename; si el servidor
// falla al renombrar (SSH_FX_FAILURE típico al reemplazar), reintenta o trunca in-place.
func (s *Session) writeRemoteAtomic(path string, data []byte, prevMode os.FileMode) error {
	tmp := path + ".mobagpdm.tmp"
	_ = s.sftp.Remove(tmp)

	if err := s.writeRemoteBytes(tmp, data, 0); err != nil {
		return fmt.Errorf("no se pudo crear el archivo temporal en el servidor: %w", err)
	}

	if err := s.sftp.Rename(tmp, path); err == nil {
		if prevMode != 0 {
			_ = s.sftp.Chmod(path, prevMode)
		}
		return nil
	}

	// Varios servidores SFTP no permiten rename sobre un archivo existente.
	_ = s.sftp.Remove(path)
	if err := s.sftp.Rename(tmp, path); err == nil {
		if prevMode != 0 {
			_ = s.sftp.Chmod(path, prevMode)
		}
		return nil
	}
	_ = s.sftp.Remove(tmp)

	if err := s.writeRemoteBytes(path, data, prevMode); err != nil {
		return fmt.Errorf("no se pudo guardar en el servidor (¿permisos de escritura?): %w", err)
	}
	return nil
}

func (s *Session) writeRemoteBytes(path string, data []byte, mode os.FileMode) error {
	f, err := s.sftp.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if mode != 0 {
		_ = s.sftp.Chmod(path, mode)
	}
	return nil
}

func (s *Session) Close() {
	var readDone chan struct{}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	stdin := s.stdin
	shell := s.shell
	sftpClient := s.sftp
	client := s.client
	tunnelMgr := s.tunnels
	readDone = s.readDone
	s.stdin = nil
	s.shell = nil
	s.sftp = nil
	s.client = nil
	s.tunnels = nil
	s.mu.Unlock()

	if tunnelMgr != nil {
		tunnelMgr.Close()
	}
	if stdin != nil {
		_, _ = stdin.Write([]byte("exit\n"))
		_ = stdin.Close()
	}
	if shell != nil {
		_ = shell.Close()
	}
	if sftpClient != nil {
		_ = sftpClient.Close()
	}
	if client != nil {
		_ = client.Close()
	}
	if readDone != nil {
		select {
		case <-readDone:
		case <-time.After(sessionCloseTimeout):
		}
	}
}

func (s *Session) WaitClosed() {
	<-s.readDone
}

func startSSHKeepAlive(client *ssh.Client) {
	if client == nil {
		return
	}
	ticker := time.NewTicker(sshKeepAliveInterval)
	defer ticker.Stop()
	for range ticker.C {
		_, _, err := client.SendRequest("keepalive@mobagpdm.dev", true, nil)
		if err != nil {
			return
		}
	}
}
package mqttclient

import (
	"encoding/base64"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"

	"mobagpdm/internal/config"
	"mobagpdm/internal/mqttproto"
	"mobagpdm/internal/sshclient"
)

const (
	chunkSize      = 48 * 1024
	maxEditorBytes = 10 * 1024 * 1024
	rpcTimeout     = 60 * time.Second
)

type Session struct {
	ID         string
	ServerID   string
	Profile    config.ServerProfile
	Broker     config.MqttBroker
	DeviceID   string
	secret     string
	ptyID      string
	conn       *brokerConn
	hub        *Hub
	cwd        string
	mu         sync.Mutex
	closed     bool
	emit       EventEmitter
	readDone   chan struct{}
}

func ConnectSession(
	hub *Hub,
	profile config.ServerProfile,
	broker config.MqttBroker,
	sessionID string,
	emit EventEmitter,
) (*Session, error) {
	deviceID := profile.DeviceID
	secret := profile.DeviceSecret
	if deviceID == "" || secret == "" {
		return nil, fmt.Errorf("servidor MQTT: indica deviceId y secreto")
	}
	conn, err := hub.ensureConn(broker)
	if err != nil {
		return nil, err
	}
	if _, err := conn.callRPC(deviceID, secret, mqttproto.RPCRequest{Op: "ping"}, 15*time.Second); err != nil {
		return nil, fmt.Errorf("dispositivo no responde: %w", err)
	}
	ptyID := randomSuffix(12)
	hub.RegisterDevice(broker.ID, deviceID, secret, sessionID, ptyID)
	user := profile.Username
	cols, rows := 120, 32
	res, err := conn.callRPC(deviceID, secret, mqttproto.RPCRequest{
		Op:    "pty.open",
		PtyID: ptyID,
		Cols:  cols,
		Rows:  rows,
		User:  user,
	}, rpcTimeout)
	if err != nil {
		hub.UnregisterDevice(broker.ID, deviceID, ptyID)
		return nil, err
	}
	_ = res
	s := &Session{
		ID:       sessionID,
		ServerID: profile.ID,
		Profile:  profile,
		Broker:   broker,
		DeviceID: deviceID,
		secret:   secret,
		ptyID:    ptyID,
		conn:     conn,
		hub:      hub,
		cwd:      "/",
		emit:     emit,
		readDone: make(chan struct{}),
	}
	return s, nil
}

func (s *Session) WriteInput(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("sesión cerrada")
	}
	return s.conn.publishPtyIn(s.DeviceID, s.secret, s.ptyID, data)
}

func (s *Session) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	_, err := s.conn.callRPC(s.DeviceID, s.secret, mqttproto.RPCRequest{
		Op:    "pty.resize",
		PtyID: s.ptyID,
		Cols:  cols,
		Rows:  rows,
	}, 10*time.Second)
	return err
}

func (s *Session) call(req mqttproto.RPCRequest) (mqttproto.RPCResponse, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return mqttproto.RPCResponse{}, fmt.Errorf("sesión cerrada")
	}
	conn := s.conn
	deviceID := s.DeviceID
	secret := s.secret
	s.mu.Unlock()
	return conn.callRPC(deviceID, secret, req, rpcTimeout)
}

func (s *Session) ListDir(dirPath string) ([]sshclient.FileEntry, error) {
	if dirPath == "" {
		dirPath = s.cwd
	}
	res, err := s.call(mqttproto.RPCRequest{Op: "fs.list", Path: dirPath})
	if err != nil {
		return nil, err
	}
	out := make([]sshclient.FileEntry, 0, len(res.Entries))
	for _, e := range res.Entries {
		out = append(out, sshclient.FileEntry{
			Name:    e.Name,
			Path:    e.Path,
			IsDir:   e.IsDir,
			Size:    e.Size,
			ModTime: e.ModTime,
		})
	}
	s.mu.Lock()
	s.cwd = dirPath
	s.mu.Unlock()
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
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("sesión cerrada")
	}
	s.mu.Unlock()
	res, err := s.call(mqttproto.RPCRequest{Op: "fs.stat", Path: remotePath})
	if err != nil {
		return err
	}
	if res.IsDir {
		return s.downloadDir(remotePath, localPath)
	}
	return s.downloadFile(remotePath, localPath, res.Size)
}

func (s *Session) downloadDir(remotePath, localPath string) error {
	if err := os.MkdirAll(localPath, 0o755); err != nil {
		return err
	}
	entries, err := s.ListDir(remotePath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := s.Download(e.Path, filepath.Join(localPath, e.Name)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) downloadFile(remotePath, localPath string, size int64) error {
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	var off int64
	for off < size || size == 0 {
		res, err := s.call(mqttproto.RPCRequest{Op: "fs.read", Path: remotePath, Off: off})
		if err != nil {
			return err
		}
		raw, err := base64.StdEncoding.DecodeString(res.Data)
		if err != nil {
			return err
		}
		if len(raw) == 0 {
			break
		}
		if _, err := f.Write(raw); err != nil {
			return err
		}
		off += int64(len(raw))
		if !res.More {
			break
		}
	}
	return nil
}

func (s *Session) Upload(localPath, remotePath string) error {
	info, err := os.Stat(localPath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if _, err := s.call(mqttproto.RPCRequest{Op: "fs.mkdir", Path: remotePath}); err != nil {
			// puede existir
		}
		entries, err := os.ReadDir(localPath)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := s.Upload(filepath.Join(localPath, e.Name()), joinRemote(remotePath, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	return s.uploadFile(localPath, remotePath)
}

func (s *Session) uploadFile(localPath, remotePath string) error {
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	var off int64
	for off < int64(len(data)) {
		end := off + chunkSize
		if end > int64(len(data)) {
			end = int64(len(data))
		}
		chunk := data[off:end]
		more := end < int64(len(data))
		_, err := s.call(mqttproto.RPCRequest{
			Op:   "fs.write",
			Path: remotePath,
			Off:  off,
			Data: base64.StdEncoding.EncodeToString(chunk),
		})
		if err != nil {
			return err
		}
		off = end
		if !more {
			break
		}
	}
	_, _ = s.call(mqttproto.RPCRequest{Op: "fs.write", Path: remotePath, Off: off, Data: ""})
	return nil
}

func (s *Session) ReadFile(path string) (sshclient.RemoteFile, error) {
	res, err := s.call(mqttproto.RPCRequest{Op: "fs.stat", Path: path})
	if err != nil {
		return sshclient.RemoteFile{}, err
	}
	if res.Size > maxEditorBytes {
		return sshclient.RemoteFile{}, fmt.Errorf("archivo demasiado grande (máx %d MB)", maxEditorBytes/(1024*1024))
	}
	raw := make([]byte, 0, res.Size)
	var off int64
	for {
		part, err := s.call(mqttproto.RPCRequest{Op: "fs.read", Path: path, Off: off})
		if err != nil {
			return sshclient.RemoteFile{}, err
		}
		dec, err := base64.StdEncoding.DecodeString(part.Data)
		if err != nil {
			return sshclient.RemoteFile{}, err
		}
		raw = append(raw, dec...)
		off += int64(len(dec))
		if !part.More || len(dec) == 0 {
			break
		}
	}
	return sshclient.RemoteFile{
		Path:        filepath.ToSlash(path),
		Content:     string(raw),
		Size:        res.Size,
		ModTime:     res.ModTime,
		Permissions: res.Mode,
	}, nil
}

func (s *Session) WriteFile(path string, content string, expectMtime int64) error {
	if expectMtime > 0 {
		st, err := s.call(mqttproto.RPCRequest{Op: "fs.stat", Path: path})
		if err == nil && st.ModTime != expectMtime {
			return fmt.Errorf("CONFLICT: el archivo cambió en el servidor")
		}
	}
	data := []byte(content)
	var off int64
	for off < int64(len(data)) {
		end := off + chunkSize
		if end > int64(len(data)) {
			end = int64(len(data))
		}
		chunk := data[off:end]
		_, err := s.call(mqttproto.RPCRequest{
			Op:   "fs.write",
			Path: path,
			Off:  off,
			Data: base64.StdEncoding.EncodeToString(chunk),
		})
		if err != nil {
			return err
		}
		off = end
	}
	_, err := s.call(mqttproto.RPCRequest{Op: "fs.write", Path: path, Off: off, Data: ""})
	return err
}

func (s *Session) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	conn := s.conn
	deviceID := s.DeviceID
	secret := s.secret
	ptyID := s.ptyID
	brokerID := s.Broker.ID
	hub := s.hub
	s.mu.Unlock()

	hub.UnregisterDevice(brokerID, deviceID, ptyID)
	_, _ = conn.callRPC(deviceID, secret, mqttproto.RPCRequest{Op: "pty.close", PtyID: ptyID}, 8*time.Second)

	s.emit("terminal-closed", map[string]string{
		"sessionId": s.ID,
		"reason":    "",
	})
}

// WaitClosed bloquea hasta fin de lectura PTY (no aplica igual que SSH; no-op rápido).
func (s *Session) WaitClosed() {
	<-s.readDone
}

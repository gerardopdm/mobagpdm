package agent

import (
	"errors"
	"fmt"
	"time"

	"mobagpdm/internal/config"
	"mobagpdm/internal/sshclient"
)

const SourceAPI = "api"
const SourceMCP = "mcp"
const SourceCLI = "cli"

type sessionAPI interface {
	Connect(profile config.ServerProfile) (string, error)
	Disconnect(sessionID string)
	Get(sessionID string) (*sshclient.Session, error)
	ListDir(sessionID, path string) ([]sshclient.FileEntry, error)
	ReadFile(sessionID, path string) (sshclient.RemoteFile, error)
	WriteFile(sessionID, path, content string, modTime int64) error
	ServerID(sessionID string) (string, error)
}

type Bridge struct {
	store    *config.Store
	sessions sessionAPI
	known    *sshclient.KnownHosts
	log      *ActivityLog
	term     *AgentTerminal
	bitacora *Bitacora
}

func NewBridge(store *config.Store, sessions sessionAPI, known *sshclient.KnownHosts, log *ActivityLog, term *AgentTerminal, bitacora *Bitacora) *Bridge {
	return &Bridge{store: store, sessions: sessions, known: known, log: log, term: term, bitacora: bitacora}
}

func (b *Bridge) Bitacora() *Bitacora {
	return b.bitacora
}

func (b *Bridge) Activity() *ActivityLog {
	return b.log
}

func (b *Bridge) Terminal() *AgentTerminal {
	return b.term
}

func (b *Bridge) ListServers() []config.ServerProfile {
	if b.store == nil {
		return nil
	}
	data := b.store.Get()
	out := make([]config.ServerProfile, len(data.Servers))
	for i, s := range data.Servers {
		out[i] = sanitizeServer(s)
	}
	return out
}

func sanitizeServer(s config.ServerProfile) config.ServerProfile {
	s.Password = ""
	s.Passphrase = ""
	s.DeviceSecret = ""
	return s
}

func (b *Bridge) profileByID(id string) (config.ServerProfile, bool) {
	for _, p := range b.store.Get().Servers {
		if p.ID == id {
			return p, true
		}
	}
	return config.ServerProfile{}, false
}

func (b *Bridge) serverLabel(p config.ServerProfile) string {
	if p.Name != "" {
		return p.Name
	}
	return fmt.Sprintf("%s@%s", p.Username, p.Host)
}

func (b *Bridge) Connect(source, serverID string) (sessionID string, needsTrust bool, unknown *sshclient.UnknownHostError, err error) {
	profile, ok := b.profileByID(serverID)
	if !ok {
		return "", false, nil, errors.New("servidor no encontrado")
	}
	actID := b.log.Start(source, "connect", serverID, b.serverLabel(profile), "abrir sesión SSH", "")
	b.termNote(source, fmt.Sprintf("conectando a %s…", b.serverLabel(profile)))
	sessionID, err = b.sessions.Connect(profile)
	if profile.IsMQTT() {
		if err != nil {
			b.log.Finish(actID, "error", err.Error())
			b.termNote(source, "error MQTT: "+err.Error())
			b.auditErr(source, "connect", serverID, b.serverLabel(profile), profile.DeviceID, profile.Username, "", actID, "abrir sesión MQTT", err.Error())
			return "", false, nil, err
		}
		b.log.Finish(actID, "ok", "sessionId="+sessionID)
		b.termNote(source, fmt.Sprintf("conectado (MQTT) a %s (sesión %s)", b.serverLabel(profile), sessionID))
		b.auditOK(source, "connect", serverID, b.serverLabel(profile), profile.DeviceID, profile.Username, sessionID, actID, "abrir sesión MQTT", "sessionId="+sessionID)
		return sessionID, false, nil, nil
	}
	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.termNote(source, "error al conectar: "+err.Error())
		b.auditErr(source, "connect", serverID, b.serverLabel(profile), profile.Host, profile.Username, "", actID, "abrir sesión SSH", err.Error())
		if u := sshclient.UnwrapUnknownHost(err); u != nil {
			return "", true, u, nil
		}
		return "", false, nil, err
	}
	b.log.Finish(actID, "ok", "sessionId="+sessionID)
	b.termNote(source, fmt.Sprintf("conectado a %s (sesión %s)", b.serverLabel(profile), sessionID))
	b.auditOK(source, "connect", serverID, b.serverLabel(profile), profile.Host, profile.Username, sessionID, actID, "abrir sesión SSH", "sessionId="+sessionID)
	return sessionID, false, nil, nil
}

func (b *Bridge) Disconnect(source, sessionID string) error {
	actID := b.log.Start(source, "disconnect", "", "", sessionID, sessionID)
	b.sessions.Disconnect(sessionID)
	b.log.Finish(actID, "ok", "")
	b.termNote(source, "sesión cerrada "+sessionID)
	b.auditOK(source, "disconnect", "", "", "", "", sessionID, actID, sessionID, "")
	return nil
}

type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
}

func (b *Bridge) Exec(source, serverID, sessionID, command string, timeoutSec int) (ExecResult, error) {
	if command == "" {
		return ExecResult{}, errors.New("comando vacío")
	}
	timeout := time.Duration(timeoutSec) * time.Second
	if timeoutSec <= 0 {
		timeout = 120 * time.Second
	}

	var profile config.ServerProfile
	var ok bool
	label := ""
	if sessionID != "" {
		sess, err := b.sessions.Get(sessionID)
		if err != nil {
			return ExecResult{}, err
		}
		profile = sess.Profile
		serverID = profile.ID
		label = b.serverLabel(profile)
	} else if serverID != "" {
		profile, ok = b.profileByID(serverID)
		if !ok {
			return ExecResult{}, errors.New("servidor no encontrado")
		}
		label = b.serverLabel(profile)
	} else {
		return ExecResult{}, errors.New("indica serverId o sessionId")
	}

	actID := b.log.Start(source, "exec", serverID, label, command, sessionID)
	b.term.Emit(AgentTerminalEvent{
		Kind:       "exec_start",
		Source:     source,
		ServerName: label,
		User:       profile.Username,
		Host:       profile.Host,
		Command:    command,
		ActivityID: actID,
	})

	var stdout, stderr string
	var exitCode int
	var err error

	if sessionID != "" {
		sess, gerr := b.sessions.Get(sessionID)
		if gerr != nil {
			b.log.Finish(actID, "error", gerr.Error())
			b.term.Emit(AgentTerminalEvent{Kind: "exec_error", ActivityID: actID, Text: gerr.Error()})
			b.auditExec(source, profileAudit(profile), serverID, label, sessionID, actID, command, ExecResult{}, gerr)
			return ExecResult{}, gerr
		}
		stdout, stderr, exitCode, err = sess.RunCommand(command, timeout)
	} else {
		stdout, stderr, exitCode, err = sshclient.RunCommandOneShot(profile, b.known, command, timeout)
	}

	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.term.Emit(AgentTerminalEvent{Kind: "exec_error", ActivityID: actID, Text: err.Error()})
		b.auditExec(source, profileAudit(profile), serverID, label, sessionID, actID, command, ExecResult{}, err)
		return ExecResult{}, err
	}
	msg := fmt.Sprintf("exit=%d", exitCode)
	if stderr != "" {
		msg += "; stderr: " + truncate(stderr, 400)
	}
	b.log.Finish(actID, "ok", msg)
	res := ExecResult{Stdout: stdout, Stderr: stderr, ExitCode: exitCode}
	b.term.Emit(AgentTerminalEvent{
		Kind:       "exec_output",
		ActivityID: actID,
		Stdout:     stdout,
		Stderr:     stderr,
		ExitCode:   exitCode,
	})
	b.auditExec(source, profileAudit(profile), serverID, label, sessionID, actID, command, res, nil)

	return res, nil
}

func (b *Bridge) SftpList(source, sessionID, path string) ([]sshclient.FileEntry, error) {
	serverID, profile, err := b.profileForSession(sessionID)
	if err != nil {
		return nil, err
	}
	actID := b.log.Start(source, "sftp_list", serverID, b.serverLabel(profile), path, sessionID)
	list, err := b.sessions.ListDir(sessionID, path)
	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.auditErr(source, "sftp_list", serverID, b.serverLabel(profile), profile.Host, profile.Username, sessionID, actID, path, err.Error())
		return nil, err
	}
	b.log.Finish(actID, "ok", fmt.Sprintf("%d entradas", len(list)))
	b.termNote(source, fmt.Sprintf("sftp list %s → %d entradas", path, len(list)))
	b.auditOK(source, "sftp_list", serverID, b.serverLabel(profile), profile.Host, profile.Username, sessionID, actID, path, fmt.Sprintf("%d entradas", len(list)))
	return list, nil
}

func (b *Bridge) profileForSession(sessionID string) (serverID string, profile config.ServerProfile, err error) {
	serverID, err = b.sessions.ServerID(sessionID)
	if err != nil {
		return "", config.ServerProfile{}, err
	}
	profile, ok := b.profileByID(serverID)
	if !ok {
		return "", config.ServerProfile{}, errors.New("perfil de servidor no encontrado")
	}
	return serverID, profile, nil
}

func (b *Bridge) ReadRemote(source, sessionID, path string) (sshclient.RemoteFile, error) {
	serverID, profile, err := b.profileForSession(sessionID)
	if err != nil {
		return sshclient.RemoteFile{}, err
	}
	actID := b.log.Start(source, "read_file", serverID, b.serverLabel(profile), path, sessionID)
	f, err := b.sessions.ReadFile(sessionID, path)
	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.auditErr(source, "read_file", serverID, b.serverLabel(profile), profile.Host, profile.Username, sessionID, actID, path, err.Error())
		return sshclient.RemoteFile{}, err
	}
	b.log.Finish(actID, "ok", fmt.Sprintf("%d bytes", f.Size))
	b.termNote(source, fmt.Sprintf("leído %s (%d bytes)", path, f.Size))
	b.audit(BitacoraEntry{
		Source: source, Action: "read_file", Status: "ok",
		ServerID: serverID, ServerName: b.serverLabel(profile),
		Host: profile.Host, User: profile.Username,
		SessionID: sessionID, ActivityID: actID, Detail: path, Bytes: f.Size,
	})
	return f, nil
}

func (b *Bridge) WriteRemote(source, sessionID, path, content string, modTime int64) error {
	serverID, profile, err := b.profileForSession(sessionID)
	if err != nil {
		return err
	}
	actID := b.log.Start(source, "write_file", serverID, b.serverLabel(profile), path, sessionID)
	err = b.sessions.WriteFile(sessionID, path, content, modTime)
	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.auditErr(source, "write_file", serverID, b.serverLabel(profile), profile.Host, profile.Username, sessionID, actID, path, err.Error())
		return err
	}
	b.log.Finish(actID, "ok", "")
	b.termNote(source, "escrito "+path)
	b.audit(BitacoraEntry{
		Source: source, Action: "write_file", Status: "ok",
		ServerID: serverID, ServerName: b.serverLabel(profile),
		Host: profile.Host, User: profile.Username,
		SessionID: sessionID, ActivityID: actID, Detail: path, Bytes: int64(len(content)),
	})
	return nil
}

func (b *Bridge) termNote(source, text string) {
	if b.term == nil {
		return
	}
	b.term.Emit(AgentTerminalEvent{Kind: "note", Source: source, Text: text})
}

func (b *Bridge) TrustHostKey(source, keyLine string) error {
	actID := b.log.Start(source, "trust_host", "", "", "aceptar huella SSH", "")
	err := b.known.AddLine(keyLine)
	if err != nil {
		b.log.Finish(actID, "error", err.Error())
		b.auditErr(source, "trust_host", "", "", "", "", "", actID, "aceptar huella SSH", err.Error())
		return err
	}
	b.log.Finish(actID, "ok", "")
	b.auditOK(source, "trust_host", "", "", "", "", "", actID, "aceptar huella SSH", "ok")
	return nil
}
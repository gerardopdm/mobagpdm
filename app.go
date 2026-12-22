package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"mobagpdm/internal/agent"
	"mobagpdm/internal/apppaths"
	"mobagpdm/internal/config"
	"mobagpdm/internal/osdrop"
	"mobagpdm/internal/mqttclient"
	"mobagpdm/internal/sessmgr"
	"mobagpdm/internal/sshclient"
)

type App struct {
	ctx     context.Context
	store   *config.Store
	cmdHist *config.CommandHistory
	known   *sshclient.KnownHosts
	sessions *sessmgr.Manager
	agentBridge *agent.Bridge
	agentHTTP   *agent.HTTPServer

	lineMu  sync.Mutex
	lineBuf map[string]*sshclient.LineBuffer

	closeSessionsOnce sync.Once
	agentStopOnce     sync.Once
	agentInitOnce     sync.Once
}

type UnknownHostPayload struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Fingerprint string `json:"fingerprint"`
	KeyLine     string `json:"keyLine"`
}

type ConnectResult struct {
	SessionID        string              `json:"sessionId,omitempty"`
	UnknownHost      *UnknownHostPayload `json:"unknownHost,omitempty"`
	NeedsTrust       bool                `json:"needsTrust"`
	NeedsPassphrase  bool                `json:"needsPassphrase"`
	ErrorMessage     string              `json:"errorMessage,omitempty"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := config.NewStore()
	if err != nil {
		runtime.LogError(ctx, err.Error())
		return
	}
	a.store = store
	cmdHist, err := config.NewCommandHistory()
	if err != nil {
		runtime.LogError(ctx, "historial de comandos: "+err.Error())
	} else {
		a.cmdHist = cmdHist
	}
	a.lineBuf = map[string]*sshclient.LineBuffer{}
	dataDir, err := apppaths.DataDir()
	if err != nil {
		runtime.LogError(ctx, err.Error())
		return
	}
	kh, err := sshclient.NewKnownHosts(filepath.Join(dataDir, "known_hosts"))
	if err != nil {
		runtime.LogError(ctx, err.Error())
		return
	}
	a.known = kh
	a.sessions = sessmgr.New(store, kh, func(event string, data interface{}) {
		runtime.EventsEmit(ctx, event, data)
	})
	if !store.IsLocked() {
		a.initAgentStack()
	}
}

func (a *App) initAgentStack() {
	if a.ctx == nil || a.store == nil || a.sessions == nil || a.known == nil {
		return
	}
	a.agentInitOnce.Do(func() {
		ctx := a.ctx
		actLog := agent.NewActivityLog(500, func(e agent.ActivityEvent) {
			runtime.EventsEmit(ctx, "agent-activity", e)
		})
		agentTerm := agent.NewAgentTerminal(func(e agent.AgentTerminalEvent) {
			runtime.EventsEmit(ctx, "agent-terminal", e)
		})
		agentTerm.Emit(agent.AgentTerminalEvent{
			Kind: "banner",
			Text: "Terminal de supervisión del agente IA (solo lectura). Los comandos MCP/CLI se muestran aquí como en una sesión SSH. Bitácora persistente en data/bitacora/.",
		})
		bitacora, err := agent.NewBitacora()
		if err != nil {
			runtime.LogError(ctx, "bitácora agente: "+err.Error())
		}
		a.agentBridge = agent.NewBridge(a.store, a.sessions, a.known, actLog, agentTerm, bitacora)
		token := uuid.NewString()
		a.agentHTTP = agent.NewHTTPServer(a.agentBridge, agent.DefaultPort(), token)
		if err := a.agentHTTP.Start(); err != nil {
			runtime.LogError(ctx, "API agente: "+err.Error())
		} else {
			_ = agent.WriteManifest(a.agentHTTP.Port(), token, os.Getpid())
		}
	})
}

func (a *App) onVaultUnlocked() {
	a.initAgentStack()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "vault-unlocked", nil)
		a.emitConfigUpdated()
		a.emitSessionsUpdated()
	}
}

func (a *App) GetVaultStatus() config.VaultStatus {
	if a.store == nil {
		return config.VaultStatus{NeedsSetup: true, Locked: true}
	}
	return a.store.VaultStatus()
}

func (a *App) SetupVault(passphrase string) error {
	if a.store == nil {
		return fmt.Errorf("almacén no inicializado")
	}
	if err := a.store.Setup(passphrase); err != nil {
		return err
	}
	a.onVaultUnlocked()
	return nil
}

func (a *App) UnlockVault(passphrase string) error {
	if a.store == nil {
		return fmt.Errorf("almacén no inicializado")
	}
	if err := a.store.Unlock(passphrase); err != nil {
		return err
	}
	a.onVaultUnlocked()
	return nil
}

func (a *App) ChangeVaultPassphrase(currentPassphrase, newPassphrase string) error {
	if a.store == nil {
		return fmt.Errorf("almacén no inicializado")
	}
	return a.store.ChangePassphrase(currentPassphrase, newPassphrase)
}

func (a *App) GetConnectedServerIDs() []string {
	if a.sessions == nil {
		return nil
	}
	return a.sessions.ConnectedServerIDs()
}

func (a *App) emitSessionsUpdated() {
	if a.ctx == nil || a.sessions == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "sessions-updated", a.sessions.ConnectedServerIDs())
}

func (a *App) closeAllSessions() {
	a.closeSessionsOnce.Do(func() {
		if a.sessions != nil {
			a.sessions.DisconnectAll()
			a.emitSessionsUpdated()
		}
	})
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	a.stopAgentAPI()
	a.closeAllSessions()
	return false
}

func (a *App) shutdown(ctx context.Context) {
	a.stopAgentAPI()
	a.closeAllSessions()
}

func (a *App) stopAgentAPI() {
	a.agentStopOnce.Do(func() {
		agent.RemoveManifest()
		if a.agentHTTP != nil {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = a.agentHTTP.Stop(shutdownCtx)
		}
	})
}

// DisconnectAll cierra todas las sesiones SSH abiertas (p. ej. al salir de la app).
func (a *App) DisconnectAll() {
	a.closeAllSessions()
}

func (a *App) GetDataDir() (string, error) {
	return apppaths.DataDir()
}

type AgentInfo struct {
	Enabled     bool   `json:"enabled"`
	Addr        string `json:"addr"`
	Port        int    `json:"port"`
	Token       string `json:"token"`
	MCPCommand  string `json:"mcpCommand"`
	CLIHint     string `json:"cliHint"`
	BitacoraDir string `json:"bitacoraDir"`
}

func (a *App) GetAgentInfo() AgentInfo {
	if a.agentHTTP == nil {
		return AgentInfo{Enabled: false}
	}
	port := a.agentHTTP.Port()
	token := a.agentHTTP.Token()
	base, _ := apppaths.BaseDir()
	mcpBin := filepath.Join(base, "mobagpdm-mcp.exe")
	bitacoraDir := ""
	if a.agentBridge != nil && a.agentBridge.Bitacora() != nil {
		bitacoraDir = a.agentBridge.Bitacora().Dir()
	}
	return AgentInfo{
		Enabled:     true,
		Addr:        a.agentHTTP.Addr(),
		Port:        port,
		Token:       token,
		MCPCommand:  mcpBin,
		CLIHint:     "mobagpdm-cli exec <serverId> \"comando\"",
		BitacoraDir: bitacoraDir,
	}
}

func (a *App) GetAgentBitacoraDir() string {
	if b := a.agentBitacora(); b != nil {
		return b.Dir()
	}
	return ""
}

func (a *App) agentBitacora() *agent.Bitacora {
	if a.agentBridge != nil && a.agentBridge.Bitacora() != nil {
		return a.agentBridge.Bitacora()
	}
	b, err := agent.NewBitacora()
	if err != nil {
		return nil
	}
	return b
}

func (a *App) ListAgentBitacoraDays() ([]string, error) {
	b := a.agentBitacora()
	if b == nil {
		return nil, nil
	}
	return b.ListDays()
}

type BitacoraRow struct {
	Time       string `json:"time"`
	Source     string `json:"source"`
	Action     string `json:"action"`
	Status     string `json:"status"`
	ServerID   string `json:"serverId,omitempty"`
	ServerName string `json:"serverName,omitempty"`
	Host       string `json:"host,omitempty"`
	User       string `json:"user,omitempty"`
	SessionID  string `json:"sessionId,omitempty"`
	ActivityID string `json:"activityId,omitempty"`
	Detail     string `json:"detail,omitempty"`
	Message    string `json:"message,omitempty"`
	Command    string `json:"command,omitempty"`
	ExitCode   int    `json:"exitCode,omitempty"`
	Stdout     string `json:"stdout,omitempty"`
	Stderr     string `json:"stderr,omitempty"`
	Bytes      int64  `json:"bytes,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
}

func (a *App) GetAgentBitacoraEntries(day string, maxEntries int) ([]BitacoraRow, error) {
	b := a.agentBitacora()
	if b == nil {
		return nil, nil
	}
	if maxEntries <= 0 {
		maxEntries = 500
	}
	entries, err := b.ReadDay(day, maxEntries)
	if err != nil {
		return nil, err
	}
	out := make([]BitacoraRow, len(entries))
	for i, e := range entries {
		out[i] = BitacoraRow{
			Time:       e.Time.Format(time.RFC3339),
			Source:     e.Source,
			Action:     e.Action,
			Status:     e.Status,
			ServerID:   e.ServerID,
			ServerName: e.ServerName,
			Host:       e.Host,
			User:       e.User,
			SessionID:  e.SessionID,
			ActivityID: e.ActivityID,
			Detail:     e.Detail,
			Message:    e.Message,
			Command:    e.Command,
			ExitCode:   e.ExitCode,
			Stdout:     e.Stdout,
			Stderr:     e.Stderr,
			Bytes:      e.Bytes,
			Truncated:  e.Truncated,
		}
	}
	return out, nil
}

func (a *App) ExportAgentBitacoraCSV(day string) (string, error) {
	b := a.agentBitacora()
	if b == nil {
		return "", fmt.Errorf("bitácora no disponible")
	}
	if day == "" {
		day = time.Now().Format("2006-01-02")
	}
	dest, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Exportar bitácora a CSV",
		DefaultFilename: fmt.Sprintf("mobagpdm-bitacora-%s.csv", day),
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if dest == "" {
		return "", nil
	}
	if err := b.ExportDayCSV(day, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (a *App) GetAgentActivity() []agent.ActivityEvent {
	if a.agentBridge == nil {
		return nil
	}
	return a.agentBridge.Activity().Snapshot()
}

func (a *App) GetAgentTerminalReplay() []agent.AgentTerminalEvent {
	if a.agentBridge == nil {
		return nil
	}
	return a.agentBridge.Terminal().Replay()
}

func (a *App) GetConfig() config.StoreData {
	if a.store == nil {
		return config.StoreData{}
	}
	return a.store.Get()
}

func (a *App) emitConfigUpdated() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "config-updated")
	}
}

func (a *App) SaveServer(p config.ServerProfile) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.Kind == "" {
		p.Kind = "ssh"
	}
	if p.IsMQTT() {
		if strings.TrimSpace(p.MqttBrokerID) == "" {
			return fmt.Errorf("elige un broker MQTT")
		}
		if strings.TrimSpace(p.DeviceID) == "" {
			return fmt.Errorf("indica el deviceId del agente")
		}
		if strings.TrimSpace(p.DeviceSecret) == "" {
			return fmt.Errorf("indica el secreto compartido del dispositivo")
		}
		if _, ok := a.store.MqttBrokerByID(p.MqttBrokerID); !ok {
			return fmt.Errorf("broker MQTT no encontrado")
		}
		if strings.TrimSpace(p.Username) == "" {
			p.Username = "pi"
		}
	} else {
		if p.Port == 0 {
			p.Port = 22
		}
		p = config.NormalizeServerSecrets(p)
	}
	if err := a.store.UpsertServer(p); err != nil {
		return err
	}
	a.emitConfigUpdated()
	return nil
}

func (a *App) SaveMqttBroker(b config.MqttBroker) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	if strings.TrimSpace(b.Host) == "" {
		return fmt.Errorf("host del broker obligatorio")
	}
	if strings.TrimSpace(b.Name) == "" {
		b.Name = b.Host
	}
	if b.Port == 0 {
		if b.TLS {
			b.Port = 8883
		} else {
			b.Port = 1883
		}
	}
	if strings.TrimSpace(b.TopicPrefix) == "" {
		b.TopicPrefix = "mobagpdm/v1"
	}
	if err := a.store.UpsertMqttBroker(b); err != nil {
		return err
	}
	a.emitConfigUpdated()
	return nil
}

func (a *App) DeleteMqttBroker(id string) error {
	if err := a.store.DeleteMqttBroker(id); err != nil {
		return err
	}
	a.emitConfigUpdated()
	return nil
}

// TestMqttBroker prueba conectividad al broker; si deviceId y secret no están vacíos, hace ping al agente.
func (a *App) TestMqttBroker(brokerID, deviceID, deviceSecret string) error {
	broker, ok := a.store.MqttBrokerByID(brokerID)
	if !ok {
		return fmt.Errorf("broker no encontrado")
	}
	emit := func(string, interface{}) {}
	if a.ctx != nil {
		emit = func(event string, data interface{}) {
			runtime.EventsEmit(a.ctx, event, data)
		}
	}
	return mqttclient.TestBroker(broker, deviceID, deviceSecret, emit)
}

func (a *App) DeleteServer(id string) error {
	if err := a.store.DeleteServer(id); err != nil {
		return err
	}
	if a.cmdHist != nil {
		_ = a.cmdHist.DeleteServer(id)
	}
	a.emitConfigUpdated()
	return nil
}

func (a *App) SaveFolder(f config.Folder) error {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	if err := a.store.UpsertFolder(f); err != nil {
		return err
	}
	a.emitConfigUpdated()
	return nil
}

func (a *App) DeleteFolder(id string) error {
	if err := a.store.DeleteFolder(id); err != nil {
		return err
	}
	a.emitConfigUpdated()
	return nil
}

func (a *App) TrustHostKey(keyLine string) error {
	return a.known.AddLine(keyLine)
}

func (a *App) profileByID(id string) (config.ServerProfile, bool) {
	if a.store == nil || a.store.IsLocked() {
		return config.ServerProfile{}, false
	}
	return a.store.ServerByID(id)
}

func (a *App) Connect(serverID string, passphrase string) ConnectResult {
	if a.store != nil && a.store.IsLocked() {
		return ConnectResult{ErrorMessage: "desbloquea el almacén con la frase maestra"}
	}
	profile, ok := a.profileByID(serverID)
	if !ok {
		return ConnectResult{ErrorMessage: "servidor no encontrado"}
	}
	if profile.Port == 0 {
		profile.Port = 22
	}
	if passphrase != "" {
		profile.Passphrase = passphrase
	}
	if profile.IsMQTT() {
		sid, err := a.sessions.Connect(profile)
		if err != nil {
			return ConnectResult{ErrorMessage: err.Error()}
		}
		a.emitSessionsUpdated()
		return ConnectResult{SessionID: sid}
	}
	sid, err := a.sessions.Connect(profile)
	if err != nil {
		if u := unwrapUnknown(err); u != nil {
			return ConnectResult{
				NeedsTrust: true,
				UnknownHost: &UnknownHostPayload{
					Host:        u.Host,
					Port:        u.Port,
					Fingerprint: u.Fingerprint,
					KeyLine:     u.KeyLine,
				},
			}
		}
		if sshclient.NeedsPassphrase(err) {
			return ConnectResult{NeedsPassphrase: true}
		}
		return ConnectResult{ErrorMessage: err.Error()}
	}
	a.emitSessionsUpdated()
	return ConnectResult{SessionID: sid}
}

func unwrapUnknown(err error) *sshclient.UnknownHostError {
	return sshclient.UnwrapUnknownHost(err)
}

func (a *App) Disconnect(sessionID string) {
	a.dropLineBuffer(sessionID)
	a.sessions.Disconnect(sessionID)
	a.emitSessionsUpdated()
}

func (a *App) dropLineBuffer(sessionID string) {
	a.lineMu.Lock()
	delete(a.lineBuf, sessionID)
	a.lineMu.Unlock()
}

func (a *App) feedLineBuffer(sessionID string, raw []byte) []string {
	a.lineMu.Lock()
	buf := a.lineBuf[sessionID]
	if buf == nil {
		buf = &sshclient.LineBuffer{}
		a.lineBuf[sessionID] = buf
	}
	a.lineMu.Unlock()
	return buf.Feed(raw)
}

func (a *App) recordServerCommand(serverID, command string) {
	if a.cmdHist == nil || serverID == "" {
		return
	}
	_ = a.cmdHist.Record(serverID, command)
}

func (a *App) GetServerCommandHistory(serverID string) []config.CommandHistoryEntry {
	if a.cmdHist == nil || serverID == "" {
		return nil
	}
	return a.cmdHist.List(serverID)
}

func (a *App) ExecuteServerCommand(sessionID, command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return fmt.Errorf("comando vacío")
	}
	serverID, err := a.sessions.ServerID(sessionID)
	if err != nil {
		return err
	}
	a.recordServerCommand(serverID, command)
	return a.sessions.WriteInput(sessionID, []byte(command+"\r"))
}

func (a *App) TerminalInput(sessionID, dataB64 string) error {
	raw, err := base64.StdEncoding.DecodeString(dataB64)
	if err != nil {
		return err
	}
	submitted := a.feedLineBuffer(sessionID, raw)
	werr := a.sessions.WriteInput(sessionID, raw)
	if werr != nil {
		return werr
	}
	if serverID, err := a.sessions.ServerID(sessionID); err == nil {
		for _, cmd := range submitted {
			a.recordServerCommand(serverID, cmd)
		}
	}
	return nil
}

func (a *App) TerminalResize(sessionID string, cols, rows int) error {
	return a.sessions.Resize(sessionID, cols, rows)
}

func (a *App) SftpList(sessionID, path string) ([]sshclient.FileEntry, error) {
	return a.sessions.ListDir(sessionID, path)
}

func (a *App) SftpDownload(sessionID, remotePath, localPath string) error {
	return a.sessions.Download(sessionID, remotePath, localPath)
}

func (a *App) SftpDownloadToDir(sessionID, remotePath, localDir string) (string, error) {
	name := path.Base(remotePath)
	if name == "" || name == "." || name == "/" {
		name = "download"
	}
	local := filepath.Join(localDir, name)
	if err := a.SftpDownload(sessionID, remotePath, local); err != nil {
		return "", err
	}
	return local, nil
}

func (a *App) SftpUpload(sessionID, localPath, remotePath string) error {
	return a.sessions.Upload(sessionID, localPath, remotePath)
}

func (a *App) GetExternalDropDirectory() (string, error) {
	dir, ok := osdrop.FolderAtCursor()
	if !ok {
		return "", nil
	}
	return dir, nil
}

func (a *App) StartRemoteFileDrag(sessionID string, remotePaths []string) error {
	if len(remotePaths) == 0 {
		return fmt.Errorf("nada que arrastrar")
	}
	tmp, err := os.MkdirTemp("", "mobagpdm-drag-*")
	if err != nil {
		return err
	}
	locals := make([]string, 0, len(remotePaths))
	for i, remote := range remotePaths {
		runtime.EventsEmit(a.ctx, "file-drag-status", fmt.Sprintf("Preparando %d/%d…", i+1, len(remotePaths)))
		local, err := a.SftpDownloadToDir(sessionID, remote, tmp)
		if err != nil {
			os.RemoveAll(tmp)
			return err
		}
		locals = append(locals, local)
	}
	runtime.EventsEmit(a.ctx, "file-drag-status", "Suelta en una carpeta del Explorador")
	osdrop.StartFileDrag(locals, func(dropped bool) {
		os.RemoveAll(tmp)
		if dropped {
			runtime.EventsEmit(a.ctx, "file-drag-status", "Descargado")
		} else {
			runtime.EventsEmit(a.ctx, "file-drag-status", "")
		}
	})
	return nil
}

func (a *App) ReadRemoteFile(sessionID, path string) (sshclient.RemoteFile, error) {
	return a.sessions.ReadFile(sessionID, path)
}

func (a *App) WriteRemoteFile(sessionID, path, content string, modTime int64) error {
	return a.sessions.WriteFile(sessionID, path, content, modTime)
}

func (a *App) PickOpenFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Seleccionar archivo",
	})
}

func (a *App) PickOpenFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Seleccionar archivos",
	})
}

func (a *App) PickOpenDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Seleccionar carpeta",
	})
}

func (a *App) PickSaveFile(defaultName string) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Guardar archivo",
		DefaultFilename: defaultName,
	})
}

func (a *App) SaveTerminalOutput(defaultName, content string) (string, error) {
	dest, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Guardar salida de terminal",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "Texto", Pattern: "*.txt"},
			{DisplayName: "Todos", Pattern: "*"},
		},
	})
	if err != nil {
		return "", err
	}
	if dest == "" {
		return "", nil
	}
	if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func (a *App) PickPrivateKeyFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Llave privada SSH (PEM / PPK)",
		Filters: []runtime.FileFilter{
			{DisplayName: "PEM y PPK", Pattern: "*.pem;*.ppk;*.key;*"},
			{DisplayName: "Todos", Pattern: "*"},
		},
	})
}

func (a *App) PickCertFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Certificado OpenSSH",
		Filters: []runtime.FileFilter{
			{DisplayName: "Certificados", Pattern: "*-cert.pub;*.pub;*"},
		},
	})
}

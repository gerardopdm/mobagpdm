package sessmgr

import (
	"errors"
	"fmt"
	"sync"

	"mobagpdm/internal/config"
	"mobagpdm/internal/mqttclient"
	"mobagpdm/internal/sshclient"
)

type Manager struct {
	ssh  *sshclient.Manager
	mqtt *mqttclient.Manager
	hub  *mqttclient.Hub
	store *config.Store
	kind   map[string]string // sessionID -> "ssh"|"mqtt"
	kindMu sync.Mutex
}

func New(store *config.Store, kh *sshclient.KnownHosts, emit mqttclient.EventEmitter) *Manager {
	hub := mqttclient.NewHub(emit)
	sshEmit := sshclient.EventEmitter(func(event string, data interface{}) { emit(event, data) })
	return &Manager{
		ssh:   sshclient.NewManager(kh, sshEmit),
		mqtt:  mqttclient.NewManager(hub, emit),
		hub:   hub,
		store: store,
		kind:  map[string]string{},
	}
}

func (m *Manager) Connect(profile config.ServerProfile) (string, error) {
	if profile.IsMQTT() {
		if m.store == nil {
			return "", fmt.Errorf("almacén no disponible")
		}
		broker, ok := m.store.MqttBrokerByID(profile.MqttBrokerID)
		if !ok {
			return "", fmt.Errorf("broker MQTT no encontrado")
		}
		sid, err := m.mqtt.Connect(profile, broker)
		if err != nil {
			return "", err
		}
		m.setKind(sid, "mqtt")
		return sid, nil
	}
	sid, err := m.ssh.Connect(profile)
	if err != nil {
		return "", err
	}
	m.setKind(sid, "ssh")
	return sid, nil
}

func (m *Manager) setKind(sessionID, k string) {
	m.kindMu.Lock()
	m.kind[sessionID] = k
	m.kindMu.Unlock()
}

func (m *Manager) sessionKind(sessionID string) string {
	m.kindMu.Lock()
	k := m.kind[sessionID]
	m.kindMu.Unlock()
	if k != "" {
		return k
	}
	if _, err := m.ssh.Get(sessionID); err == nil {
		return "ssh"
	}
	if _, err := m.mqtt.Get(sessionID); err == nil {
		return "mqtt"
	}
	return ""
}

func (m *Manager) sshSession(sessionID string) (*sshclient.Session, error) {
	return m.ssh.Get(sessionID)
}

func (m *Manager) mqttSession(sessionID string) (*mqttclient.Session, error) {
	return m.mqtt.Get(sessionID)
}

func (m *Manager) GetSSH(sessionID string) (*sshclient.Session, error) {
	return m.ssh.Get(sessionID)
}

func (m *Manager) WriteInput(sessionID string, data []byte) error {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return err
		}
		return s.WriteInput(data)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return err
		}
		return s.WriteInput(data)
	}
}

func (m *Manager) Resize(sessionID string, cols, rows int) error {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Resize(cols, rows)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Resize(cols, rows)
	}
}

func (m *Manager) ListDir(sessionID, path string) ([]sshclient.FileEntry, error) {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return nil, err
		}
		return s.ListDir(path)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return nil, err
		}
		return s.ListDir(path)
	}
}

func (m *Manager) Download(sessionID, remote, local string) error {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Download(remote, local)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Download(remote, local)
	}
}

func (m *Manager) Upload(sessionID, local, remote string) error {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Upload(local, remote)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return err
		}
		return s.Upload(local, remote)
	}
}

func (m *Manager) ReadFile(sessionID, path string) (sshclient.RemoteFile, error) {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return sshclient.RemoteFile{}, err
		}
		return s.ReadFile(path)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return sshclient.RemoteFile{}, err
		}
		return s.ReadFile(path)
	}
}

func (m *Manager) WriteFile(sessionID, path, content string, modTime int64) error {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return err
		}
		return s.WriteFile(path, content, modTime)
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return err
		}
		return s.WriteFile(path, content, modTime)
	}
}

func (m *Manager) ServerID(sessionID string) (string, error) {
	switch m.sessionKind(sessionID) {
	case "mqtt":
		s, err := m.mqtt.Get(sessionID)
		if err != nil {
			return "", err
		}
		return s.ServerID, nil
	default:
		s, err := m.ssh.Get(sessionID)
		if err != nil {
			return "", err
		}
		return s.ServerID, nil
	}
}

func (m *Manager) Disconnect(sessionID string) {
	m.kindMu.Lock()
	delete(m.kind, sessionID)
	m.kindMu.Unlock()
	m.ssh.Disconnect(sessionID)
	m.mqtt.Disconnect(sessionID)
}

func (m *Manager) ConnectedServerIDs() []string {
	seen := map[string]struct{}{}
	for _, id := range m.ssh.ConnectedServerIDs() {
		seen[id] = struct{}{}
	}
	for _, id := range m.mqtt.ConnectedServerIDs() {
		seen[id] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out
}

func (m *Manager) DisconnectAll() {
	m.kindMu.Lock()
	m.kind = map[string]string{}
	m.kindMu.Unlock()
	m.ssh.DisconnectAll()
	m.mqtt.DisconnectAll()
	m.hub.CloseAll()
}

// Get returns SSH session only — kept for agent bridge compatibility where needed.
func (m *Manager) Get(sessionID string) (*sshclient.Session, error) {
	return m.ssh.Get(sessionID)
}

func (m *Manager) ExecuteOnSession(sessionID, command string) error {
	s, err := m.ssh.Get(sessionID)
	if err == nil {
		return s.WriteInput([]byte(command + "\r"))
	}
	return errors.New("solo sesiones SSH interactivas locales soportan exec directo; use terminal")
}
package mqttclient

import (
	"errors"
	"sync"

	"github.com/google/uuid"

	"mobagpdm/internal/config"
)

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	hub      *Hub
	emit     EventEmitter
}

func NewManager(hub *Hub, emit EventEmitter) *Manager {
	return &Manager{
		sessions: map[string]*Session{},
		hub:      hub,
		emit:     emit,
	}
}

func (m *Manager) Connect(profile config.ServerProfile, broker config.MqttBroker) (string, error) {
	sessionID := uuid.NewString()
	sess, err := ConnectSession(m.hub, profile, broker, sessionID, m.emit)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	m.sessions[sessionID] = sess
	m.mu.Unlock()
	return sessionID, nil
}

func (m *Manager) Get(sessionID string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s.closed {
		return nil, errors.New("sesión no encontrada")
	}
	return s, nil
}

func (m *Manager) Disconnect(sessionID string) {
	m.mu.Lock()
	s, ok := m.sessions[sessionID]
	if ok {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if ok {
		s.Close()
	}
}

func (m *Manager) ConnectedServerIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := map[string]struct{}{}
	for _, sess := range m.sessions {
		if sess == nil || sess.closed {
			continue
		}
		if sess.ServerID != "" {
			seen[sess.ServerID] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out
}

func (m *Manager) DisconnectAll() {
	m.mu.Lock()
	list := make([]*Session, 0, len(m.sessions))
	for id, s := range m.sessions {
		list = append(list, s)
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	for _, s := range list {
		s.Close()
	}
}
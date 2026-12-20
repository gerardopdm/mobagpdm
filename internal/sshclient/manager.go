package sshclient

import (
	"errors"
	"sync"

	"github.com/google/uuid"

	"mobagpdm/internal/config"
)

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	profiles map[string]config.ServerProfile
	kh       *KnownHosts
	emit     EventEmitter
}

func NewManager(kh *KnownHosts, emit EventEmitter) *Manager {
	return &Manager{
		sessions: map[string]*Session{},
		profiles: map[string]config.ServerProfile{},
		kh:       kh,
		emit:     emit,
	}
}

func (m *Manager) Connect(profile config.ServerProfile) (string, error) {
	sessionID := uuid.NewString()
	sess, err := Connect(profile, sessionID, m.kh, m.emit)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	m.sessions[sessionID] = sess
	m.profiles[sessionID] = profile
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
		delete(m.profiles, sessionID)
	}
	m.mu.Unlock()
	if ok {
		s.Close()
	}
}

func (m *Manager) DisconnectAll() {
	m.mu.Lock()
	list := make([]*Session, 0, len(m.sessions))
	for id, s := range m.sessions {
		list = append(list, s)
		delete(m.sessions, id)
		delete(m.profiles, id)
	}
	m.mu.Unlock()
	for _, s := range list {
		s.Close()
	}
}
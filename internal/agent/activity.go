package agent

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// ActivityEvent describe una acción iniciada por un agente (MCP, CLI o API).
type ActivityEvent struct {
	ID         string `json:"id"`
	Time       int64  `json:"time"`
	Source     string `json:"source"`
	Action     string `json:"action"`
	ServerID   string `json:"serverId,omitempty"`
	ServerName string `json:"serverName,omitempty"`
	Detail     string `json:"detail"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
	SessionID  string `json:"sessionId,omitempty"`
}

type ActivityLog struct {
	mu        sync.RWMutex
	max       int
	entries   []ActivityEvent
	onPublish func(ActivityEvent)
}

func NewActivityLog(max int, onPublish func(ActivityEvent)) *ActivityLog {
	if max <= 0 {
		max = 500
	}
	return &ActivityLog{max: max, onPublish: onPublish}
}

func (l *ActivityLog) publish(e ActivityEvent) {
	l.mu.Lock()
	l.entries = append(l.entries, e)
	if len(l.entries) > l.max {
		l.entries = l.entries[len(l.entries)-l.max:]
	}
	l.mu.Unlock()
	if l.onPublish != nil {
		l.onPublish(e)
	}
}

func (l *ActivityLog) Start(source, action, serverID, serverName, detail, sessionID string) string {
	id := uuid.NewString()
	l.publish(ActivityEvent{
		ID:         id,
		Time:       time.Now().Unix(),
		Source:     source,
		Action:     action,
		ServerID:   serverID,
		ServerName: serverName,
		Detail:     detail,
		Status:     "running",
		SessionID:  sessionID,
	})
	return id
}

func (l *ActivityLog) Finish(id, status, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.entries {
		if l.entries[i].ID == id {
			l.entries[i].Status = status
			if message != "" {
				l.entries[i].Message = truncate(message, 2000)
			}
			e := l.entries[i]
			if l.onPublish != nil {
				l.onPublish(e)
			}
			return
		}
	}
}

func (l *ActivityLog) Snapshot() []ActivityEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]ActivityEvent, len(l.entries))
	copy(out, l.entries)
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
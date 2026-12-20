package agent

import "sync"

// AgentTerminalEvent alimenta la pestaña «Agente IA» en la UI (solo lectura).
type AgentTerminalEvent struct {
	Kind       string `json:"kind"`
	Source     string `json:"source,omitempty"`
	ServerName string `json:"serverName,omitempty"`
	User       string `json:"user,omitempty"`
	Host       string `json:"host,omitempty"`
	Command    string `json:"command,omitempty"`
	Stdout     string `json:"stdout,omitempty"`
	Stderr     string `json:"stderr,omitempty"`
	ExitCode   int    `json:"exitCode,omitempty"`
	Text       string `json:"text,omitempty"`
	ActivityID string `json:"activityId,omitempty"`
}

type AgentTerminal struct {
	mu        sync.RWMutex
	max       int
	replay    []AgentTerminalEvent
	onPublish func(AgentTerminalEvent)
}

func NewAgentTerminal(onPublish func(AgentTerminalEvent)) *AgentTerminal {
	return &AgentTerminal{max: 250, onPublish: onPublish}
}

func (t *AgentTerminal) Emit(e AgentTerminalEvent) {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.replay = append(t.replay, e)
	if len(t.replay) > t.max {
		t.replay = t.replay[len(t.replay)-t.max:]
	}
	t.mu.Unlock()
	if t.onPublish != nil {
		t.onPublish(e)
	}
}

func (t *AgentTerminal) Replay() []AgentTerminalEvent {
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]AgentTerminalEvent, len(t.replay))
	copy(out, t.replay)
	return out
}
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type CommandHistoryEntry struct {
	Command  string `json:"command"`
	Count    int    `json:"count"`
	LastUsed int64  `json:"lastUsed"`
}

type commandHistoryFile struct {
	ByServer map[string][]CommandHistoryEntry `json:"byServer"`
}

type CommandHistory struct {
	mu   sync.Mutex
	path string
	data commandHistoryFile
}

func NewCommandHistory() (*CommandHistory, error) {
	dir, err := appDataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "command_history.json")
	h := &CommandHistory{
		path: path,
		data: commandHistoryFile{ByServer: map[string][]CommandHistoryEntry{}},
	}
	if err := h.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if h.data.ByServer == nil {
		h.data.ByServer = map[string][]CommandHistoryEntry{}
	}
	return h, nil
}

func (h *CommandHistory) load() error {
	raw, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &h.data)
}

func (h *CommandHistory) save() error {
	raw, err := json.MarshalIndent(h.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(h.path, raw, 0o600)
}

func (h *CommandHistory) Record(serverID, command string) error {
	command = trimCommand(command)
	if serverID == "" || command == "" {
		return nil
	}
	now := time.Now().Unix()
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.data.ByServer[serverID]
	found := false
	for i := range list {
		if list[i].Command == command {
			list[i].Count++
			list[i].LastUsed = now
			found = true
			break
		}
	}
	if !found {
		list = append(list, CommandHistoryEntry{Command: command, Count: 1, LastUsed: now})
	}
	h.data.ByServer[serverID] = list
	return h.save()
}

func (h *CommandHistory) List(serverID string) []CommandHistoryEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.data.ByServer[serverID]
	if len(list) == 0 {
		return nil
	}
	out := make([]CommandHistoryEntry, len(list))
	copy(out, list)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		if out[i].LastUsed != out[j].LastUsed {
			return out[i].LastUsed > out[j].LastUsed
		}
		return out[i].Command < out[j].Command
	})
	return out
}

func (h *CommandHistory) DeleteServer(serverID string) error {
	if serverID == "" {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.data.ByServer, serverID)
	return h.save()
}

func trimCommand(s string) string {
	const maxLen = 4096
	s = trimSpaceASCII(s)
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	return s
}

func trimSpaceASCII(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
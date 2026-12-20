package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"mobagpdm/internal/apppaths"
)

type Manifest struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	PID   int    `json:"pid"`
}

const defaultPort = 18765

// DefaultPort es el puerto HTTP local del puente para agentes.
func DefaultPort() int { return defaultPort }

func manifestPath() (string, error) {
	dir, err := apppaths.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "agent.json"), nil
}

func LoadManifest() (Manifest, bool, error) {
	path, err := manifestPath()
	if err != nil {
		return Manifest{}, false, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Manifest{}, false, nil
		}
		return Manifest{}, false, err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, false, err
	}
	return m, true, nil
}

func WriteManifest(port int, token string, pid int) error {
	path, err := manifestPath()
	if err != nil {
		return err
	}
	if token == "" {
		token = uuid.NewString()
	}
	if port <= 0 {
		port = defaultPort
	}
	m := Manifest{Port: port, Token: token, PID: pid}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func RemoveManifest() {
	path, err := manifestPath()
	if err != nil {
		return
	}
	_ = os.Remove(path)
}
package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"mobagpdm/internal/apppaths"
)

const bitacoraMaxField = 512 * 1024

// BitacoraEntry es una línea JSON (JSONL) con auditoría de acciones del agente.
type BitacoraEntry struct {
	Time       time.Time `json:"time"`
	Source     string    `json:"source"`
	Action     string    `json:"action"`
	Status     string    `json:"status"`
	ServerID   string    `json:"serverId,omitempty"`
	ServerName string    `json:"serverName,omitempty"`
	Host       string    `json:"host,omitempty"`
	User       string    `json:"user,omitempty"`
	SessionID  string    `json:"sessionId,omitempty"`
	ActivityID string    `json:"activityId,omitempty"`
	Detail     string    `json:"detail,omitempty"`
	Message    string    `json:"message,omitempty"`
	Command    string    `json:"command,omitempty"`
	ExitCode   int       `json:"exitCode,omitempty"`
	Stdout     string    `json:"stdout,omitempty"`
	Stderr     string    `json:"stderr,omitempty"`
	Bytes      int64     `json:"bytes,omitempty"`
	Truncated  bool      `json:"truncated,omitempty"`
}

type Bitacora struct {
	dir string
	mu  sync.Mutex
}

func NewBitacora() (*Bitacora, error) {
	dataDir, err := apppaths.DataDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(dataDir, "bitacora")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Bitacora{dir: dir}, nil
}

func (b *Bitacora) Dir() string {
	if b == nil {
		return ""
	}
	return b.dir
}

func (b *Bitacora) TodayFile() string {
	if b == nil {
		return ""
	}
	return filepath.Join(b.dir, time.Now().Format("2006-01-02")+".jsonl")
}

func (b *Bitacora) Write(e BitacoraEntry) error {
	if b == nil {
		return nil
	}
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	var trunc bool
	if e.Command, trunc = clampField(e.Command); trunc {
		e.Truncated = true
	}
	if e.Detail, trunc = clampField(e.Detail); trunc {
		e.Truncated = true
	}
	if e.Message, trunc = clampField(e.Message); trunc {
		e.Truncated = true
	}
	stdout, stderr, execTrunc := prepareExecFields(e.Stdout, e.Stderr)
	e.Stdout, e.Stderr = stdout, stderr
	if execTrunc {
		e.Truncated = true
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	fpath := filepath.Join(b.dir, e.Time.Format("2006-01-02")+".jsonl")
	f, err := os.OpenFile(fpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s\n", raw)
	return err
}

func clampField(s string) (string, bool) {
	if len(s) <= bitacoraMaxField {
		return s, false
	}
	return s[:bitacoraMaxField] + "…[truncado]", true
}

func mergeTrunc(a, b bool) bool { return a || b }

func prepareExecFields(stdout, stderr string) (string, string, bool) {
	var trunc bool
	stdout, t := clampField(stdout)
	trunc = mergeTrunc(trunc, t)
	stderr, t = clampField(stderr)
	trunc = mergeTrunc(trunc, t)
	return stdout, stderr, trunc
}
package agent

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (b *Bitacora) ListDays() ([]string, error) {
	if b == nil {
		return nil, nil
	}
	matches, err := filepath.Glob(filepath.Join(b.dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(matches))
	for _, p := range matches {
		base := strings.TrimSuffix(filepath.Base(p), ".jsonl")
		if base != "" {
			out = append(out, base)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out, nil
}

// ReadDay devuelve entradas del día (más recientes al final del slice; maxEntries>0 limita a las últimas N).
func (b *Bitacora) ReadDay(day string, maxEntries int) ([]BitacoraEntry, error) {
	if b == nil {
		return nil, fmt.Errorf("bitácora no disponible")
	}
	if day == "" {
		day = time.Now().Format("2006-01-02")
	}
	fpath := filepath.Join(b.dir, day+".jsonl")
	raw, err := os.ReadFile(fpath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	entries := make([]BitacoraEntry, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e BitacoraEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		entries = append(entries, e)
	}
	if maxEntries > 0 && len(entries) > maxEntries {
		entries = entries[len(entries)-maxEntries:]
	}
	return entries, nil
}

func (b *Bitacora) ExportDayCSV(day, destPath string) error {
	entries, err := b.ReadDay(day, 0)
	if err != nil {
		return err
	}
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	header := []string{
		"time", "source", "action", "status", "serverName", "host", "user",
		"detail", "command", "exitCode", "bytes", "truncated", "message", "stdout", "stderr",
	}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, e := range entries {
		row := []string{
			e.Time.Format(time.RFC3339),
			e.Source,
			e.Action,
			e.Status,
			e.ServerName,
			e.Host,
			e.User,
			e.Detail,
			e.Command,
			fmt.Sprintf("%d", e.ExitCode),
			fmt.Sprintf("%d", e.Bytes),
			fmt.Sprintf("%t", e.Truncated),
			e.Message,
			e.Stdout,
			e.Stderr,
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
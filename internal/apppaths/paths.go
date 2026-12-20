package apppaths

import (
	"os"
	"path/filepath"
)

// BaseDir es la carpeta del .exe (portable) o la raíz del proyecto en desarrollo.
func BaseDir() (string, error) {
	if wd, err := os.Getwd(); err == nil {
		if _, err := os.Stat(filepath.Join(wd, "wails.json")); err == nil {
			return wd, nil
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	return filepath.Dir(exe), nil
}

// DataDir guarda configuración, known_hosts y logs junto al ejecutable (modo portable).
func DataDir() (string, error) {
	base, err := BaseDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
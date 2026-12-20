//go:build !windows

package osdrop

// FolderAtCursor no está disponible fuera de Windows.
func FolderAtCursor() (string, bool) {
	return "", false
}

// StartFileDrag no está disponible fuera de Windows.
func StartFileDrag(paths []string, done func(dropped bool)) {
	if done != nil {
		done(false)
	}
}

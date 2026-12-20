package sshclient

import "strings"

// LineBuffer reconstruye la línea actual del shell a partir de la entrada del terminal.
type LineBuffer struct {
	buf []byte
}

func (b *LineBuffer) Feed(data []byte) []string {
	var submitted []string
	i := 0
	for i < len(data) {
		c := data[i]
		if c == 0x1b {
			i++
			if i < len(data) && data[i] == '[' {
				i++
				for i < len(data) && (data[i] < 0x40 || data[i] > 0x7e) {
					i++
				}
				if i < len(data) {
					i++
				}
			} else if i < len(data) {
				i++
			}
			continue
		}
		if c == '\r' || c == '\n' {
			if cmd := strings.TrimSpace(string(b.buf)); cmd != "" {
				submitted = append(submitted, cmd)
			}
			b.buf = b.buf[:0]
			i++
			continue
		}
		if c == 0x7f || c == '\b' {
			if len(b.buf) > 0 {
				b.buf = b.buf[:len(b.buf)-1]
			}
			i++
			continue
		}
		if c == 3 || c == 21 {
			b.buf = b.buf[:0]
			i++
			continue
		}
		if c < 32 {
			i++
			continue
		}
		b.buf = append(b.buf, c)
		i++
	}
	return submitted
}
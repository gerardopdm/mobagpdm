package mqttcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

func deriveKey(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

// Seal cifra con AES-GCM (nonce aleatorio al inicio del blob).
func Seal(secret string, plaintext []byte) ([]byte, error) {
	if secret == "" {
		return nil, errors.New("secreto de dispositivo vacío")
	}
	block, err := aes.NewCipher(deriveKey(secret))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	// GCM acepta nonce fijo solo si es único por mensaje; el caller puede pasar nonce en plaintext
	// usamos Open con nonce al inicio.
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)
	out := make([]byte, 0, len(nonce)+len(ciphertext))
	out = append(out, nonce...)
	out = append(out, ciphertext...)
	return out, nil
}

// Open descifra un blob producido por Seal.
func Open(secret string, blob []byte) ([]byte, error) {
	if secret == "" {
		return nil, errors.New("secreto de dispositivo vacío")
	}
	block, err := aes.NewCipher(deriveKey(secret))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(blob) < ns {
		return nil, fmt.Errorf("blob demasiado corto")
	}
	nonce, ciphertext := blob[:ns], blob[ns:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// cipher.ReadFromrand doesn't exist - I need crypto/rand
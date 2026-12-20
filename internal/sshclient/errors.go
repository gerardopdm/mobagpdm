package sshclient

import (
	"errors"
	"strings"

	"golang.org/x/crypto/ssh/knownhosts"
)

// UnwrapUnknownHost detecta host no confiable aunque ssh envuelva el error.
func UnwrapUnknownHost(err error) *UnknownHostError {
	var u *UnknownHostError
	if errors.As(err, &u) {
		return u
	}
	// golang.org/x/crypto/ssh envuelve el error del callback sin %w
	msg := err.Error()
	if strings.Contains(msg, "host key no reconocido") {
		return &UnknownHostError{Fingerprint: msg}
	}
	var keyErr *knownhosts.KeyError
	if errors.As(err, &keyErr) || strings.Contains(msg, "unknown key") {
		return &UnknownHostError{Fingerprint: msg}
	}
	return nil
}
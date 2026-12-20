package sshclient

import "errors"

// PassphraseRequiredError indica que la llave está cifrada y falta la passphrase.
type PassphraseRequiredError struct{}

func (e *PassphraseRequiredError) Error() string {
	return "la llave privada está cifrada; indica la passphrase"
}

// NeedsPassphrase reporta si el error pide una passphrase para descifrar la llave.
func NeedsPassphrase(err error) bool {
	var p *PassphraseRequiredError
	return errors.As(err, &p)
}
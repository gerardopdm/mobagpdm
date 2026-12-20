package sshclient

import (
	"errors"
	"fmt"

	"mobagpdm/internal/config"
)

// Diagnose comprueba llave y handshake SSH (para depuración).
func Diagnose(profile config.ServerProfile, knownHostsPath string) error {
	if profile.Port == 0 {
		profile.Port = 22
	}
	if profile.AuthType == "password" || profile.AuthType == "" {
		if profile.Password == "" {
			return fmt.Errorf("falta contraseña")
		}
	} else {
		if _, err := loadSigner(profile.PrivateKeyPath, profile.Passphrase, profile.CertPath); err != nil {
			return fmt.Errorf("llave: %w", err)
		}
	}
	kh, err := NewKnownHosts(knownHostsPath)
	if err != nil {
		return err
	}
	s, err := Connect(profile, "diagnose", kh, func(string, interface{}) {})
	if err != nil {
		var u *UnknownHostError
		if errors.As(err, &u) {
			return fmt.Errorf("host key desconocido (confiar en UI): %s", u.Fingerprint)
		}
		return err
	}
	s.Close()
	return nil
}
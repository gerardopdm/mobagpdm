package sshclient

import (
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"

	"mobagpdm/internal/config"
)

func authMethods(p config.ServerProfile) ([]ssh.AuthMethod, error) {
	switch p.AuthType {
	case "", "password":
		if p.Password == "" {
			return nil, fmt.Errorf("falta la contraseña")
		}
		return []ssh.AuthMethod{
			ssh.Password(p.Password),
			ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				// Bastiones con MFA / algunos entornos AWS IAM opcional
				if len(questions) == 0 {
					return []string{}, nil
				}
				answers := make([]string, len(questions))
				for i, q := range questions {
					if i == 0 && p.Password != "" {
						answers[i] = p.Password
						continue
					}
					return nil, fmt.Errorf("autenticación interactiva requerida: %s", q)
				}
				_ = user
				_ = instruction
				_ = echos
				return answers, nil
			}),
		}, nil
	case "privateKey", "privateKeyWithPass":
		if p.PrivateKeyPath == "" {
			return nil, fmt.Errorf("falta la ruta de la llave privada")
		}
		if _, err := os.Stat(p.PrivateKeyPath); err != nil {
			return nil, fmt.Errorf("no se encuentra la llave: %w", err)
		}
		signer, err := loadSigner(p.PrivateKeyPath, p.Passphrase, p.CertPath)
		if err != nil {
			return nil, err
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	default:
		return nil, fmt.Errorf("tipo de autenticación no soportado: %s", p.AuthType)
	}
}
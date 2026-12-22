package config

import "strings"

// NormalizeServerSecrets aplica la política de guardado opcional de passphrase en disco.
func NormalizeServerSecrets(p ServerProfile) ServerProfile {
	if p.AuthType == "privateKeyWithPass" {
		p.StoreKeyPassphrase = true
	}
	if p.StoreKeyPassphrase && strings.TrimSpace(p.Passphrase) != "" {
		if p.AuthType == "privateKey" {
			p.AuthType = "privateKeyWithPass"
		}
	} else {
		p.Passphrase = ""
		if p.AuthType == "privateKeyWithPass" {
			p.AuthType = "privateKey"
		}
		p.StoreKeyPassphrase = false
	}
	return p
}
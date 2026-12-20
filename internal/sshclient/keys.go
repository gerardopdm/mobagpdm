package sshclient

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kayrus/putty"
	"golang.org/x/crypto/ssh"
)

func loadSigner(keyPath, passphrase, certPath string) (ssh.Signer, error) {
	raw, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la llave: %w", err)
	}
	signer, err := parsePrivateKeyBytes(raw, []byte(passphrase), filepath.Ext(keyPath))
	if err != nil {
		return nil, err
	}
	if certPath == "" {
		return signer, nil
	}
	certRaw, err := os.ReadFile(certPath)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el certificado: %w", err)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey(certRaw)
	if err != nil {
		return nil, fmt.Errorf("certificado inválido: %w", err)
	}
	cert, ok := pub.(*ssh.Certificate)
	if !ok {
		return nil, fmt.Errorf("el archivo de certificado no es un certificado OpenSSH")
	}
	return ssh.NewCertSigner(cert, signer)
}

func parsePrivateKeyBytes(raw []byte, passphrase []byte, ext string) (ssh.Signer, error) {
	if isPPK(raw) || strings.EqualFold(ext, ".ppk") {
		return signerFromPPK(raw, passphrase)
	}
	if len(passphrase) > 0 {
		if s, err := ssh.ParsePrivateKeyWithPassphrase(raw, passphrase); err == nil {
			return s, nil
		}
	}
	if s, err := ssh.ParsePrivateKey(raw); err == nil {
		return s, nil
	} else if len(passphrase) == 0 && strings.Contains(err.Error(), "passphrase protected") {
		return nil, &PassphraseRequiredError{}
	}
	if s, err := signerFromPKCS8PEM(raw, passphrase); err == nil {
		return s, nil
	}
	if s, err := signerFromLegacyPEM(raw, passphrase); err == nil {
		return s, nil
	}
	return nil, fmt.Errorf("formato de llave no reconocido (usa PEM/OpenSSH o .ppk de PuTTY)")
}

func isPPK(raw []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(raw), []byte("PuTTY-User-Key-File-"))
}

func signerFromPPK(raw []byte, passphrase []byte) (ssh.Signer, error) {
	puttyKey, err := putty.New(raw)
	if err != nil {
		return nil, fmt.Errorf("PPK inválido: %w", err)
	}
	var pass []byte
	if puttyKey.Encryption != "none" {
		if len(passphrase) == 0 {
			return nil, &PassphraseRequiredError{}
		}
		pass = passphrase
	}
	priv, err := puttyKey.ParseRawPrivateKey(pass)
	if err != nil {
		return nil, fmt.Errorf("no se pudo descifrar el PPK (revisa la passphrase): %w", err)
	}
	switch k := priv.(type) {
	case *rsa.PrivateKey, *ecdsa.PrivateKey, ed25519.PrivateKey:
		return ssh.NewSignerFromKey(k)
	default:
		return nil, fmt.Errorf("tipo de llave PPK no soportado: %T", priv)
	}
}

func signerFromPKCS8PEM(raw []byte, passphrase []byte) (ssh.Signer, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("sin bloque PEM")
	}
	var der = block.Bytes
	if x509.IsEncryptedPEMBlock(block) { //nolint:staticcheck // EC2 antiguos
		if len(passphrase) == 0 {
			return nil, &PassphraseRequiredError{}
		}
		var err error
		der, err = x509.DecryptPEMBlock(block, passphrase)
		if err != nil {
			return nil, err
		}
	}
	if block.Type == "ENCRYPTED PRIVATE KEY" && len(passphrase) == 0 {
		return nil, &PassphraseRequiredError{}
	}
	if block.Type != "PRIVATE KEY" && block.Type != "ENCRYPTED PRIVATE KEY" {
		return nil, fmt.Errorf("PEM no PKCS#8")
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	return ssh.NewSignerFromKey(key)
}

func signerFromLegacyPEM(raw []byte, passphrase []byte) (ssh.Signer, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("sin bloque PEM")
	}
	der := block.Bytes
	if x509.IsEncryptedPEMBlock(block) { //nolint:staticcheck
		if len(passphrase) == 0 {
			return nil, &PassphraseRequiredError{}
		}
		var err error
		der, err = x509.DecryptPEMBlock(block, passphrase)
		if err != nil {
			return nil, err
		}
	}
	switch block.Type {
	case "RSA PRIVATE KEY":
		k, err := x509.ParsePKCS1PrivateKey(der)
		if err != nil {
			return nil, err
		}
		return ssh.NewSignerFromKey(k)
	case "EC PRIVATE KEY":
		k, err := x509.ParseECPrivateKey(der)
		if err != nil {
			return nil, err
		}
		return ssh.NewSignerFromKey(k)
	default:
		return nil, fmt.Errorf("tipo PEM: %s", block.Type)
	}
}
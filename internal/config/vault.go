package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"golang.org/x/crypto/pbkdf2"
)

const vaultFormat = "mobagpdm-vault-v1"

const vaultKDF = "pbkdf2-sha256"
const vaultPBKDF2Iter = 200_000

type vaultFile struct {
	Format string `json:"format"`
	KDF    string `json:"kdf"`
	Iter   int    `json:"iter"`
	Salt   string `json:"salt"`
	Nonce  string `json:"nonce"`
	Data   string `json:"data"`
}

func deriveVaultKey(passphrase string, salt []byte) []byte {
	return pbkdf2.Key([]byte(passphrase), salt, vaultPBKDF2Iter, 32, sha256.New)
}

func encryptStoreData(passphrase string, data StoreData) (*vaultFile, error) {
	if passphrase == "" {
		return nil, errors.New("frase maestra vacía")
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	key := deriveVaultKey(passphrase, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nil, nonce, raw, nil)
	return &vaultFile{
		Format: vaultFormat,
		KDF:    vaultKDF,
		Iter:   vaultPBKDF2Iter,
		Salt:   base64.StdEncoding.EncodeToString(salt),
		Nonce:  base64.StdEncoding.EncodeToString(nonce),
		Data:   base64.StdEncoding.EncodeToString(ciphertext),
	}, nil
}

func decryptStoreData(passphrase string, vf *vaultFile) (StoreData, error) {
	if vf == nil || vf.Format != vaultFormat {
		return StoreData{}, errors.New("formato de almacén no reconocido")
	}
	salt, err := base64.StdEncoding.DecodeString(vf.Salt)
	if err != nil {
		return StoreData{}, fmt.Errorf("salt: %w", err)
	}
	nonce, err := base64.StdEncoding.DecodeString(vf.Nonce)
	if err != nil {
		return StoreData{}, fmt.Errorf("nonce: %w", err)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(vf.Data)
	if err != nil {
		return StoreData{}, fmt.Errorf("datos: %w", err)
	}
	iter := vf.Iter
	if iter <= 0 {
		iter = vaultPBKDF2Iter
	}
	key := pbkdf2.Key([]byte(passphrase), salt, iter, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return StoreData{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return StoreData{}, err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return StoreData{}, errors.New("frase maestra incorrecta o archivo dañado")
	}
	var data StoreData
	if err := json.Unmarshal(plain, &data); err != nil {
		return StoreData{}, err
	}
	return data, nil
}

func isVaultFile(raw []byte) bool {
	var probe struct {
		Format string `json:"format"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return probe.Format == vaultFormat
}

func isPlainStoreFile(raw []byte) bool {
	var probe struct {
		Folders *[]json.RawMessage `json:"folders"`
		Servers *[]json.RawMessage `json:"servers"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return probe.Folders != nil || probe.Servers != nil
}

func parsePlainStoreData(raw []byte) (StoreData, error) {
	var data StoreData
	if err := json.Unmarshal(raw, &data); err != nil {
		return StoreData{}, err
	}
	if data.Folders == nil {
		data.Folders = []Folder{}
	}
	if data.Servers == nil {
		data.Servers = []ServerProfile{}
	}
	if data.MqttBrokers == nil {
		data.MqttBrokers = []MqttBroker{}
	}
	return data, nil
}

// UnlockWithPassphrase intenta desbloquear con la frase en la variable de entorno MOBAGPDM_MASTER_PASS (CLI/MCP sin GUI).
func UnlockWithPassphrase(s *Store, passphrase string) error {
	if s == nil {
		return errors.New("almacén no disponible")
	}
	return s.Unlock(passphrase)
}

// TryUnlockFromEnv desbloquea si MOBAGPDM_MASTER_PASS está definida.
func TryUnlockFromEnv(s *Store) error {
	pass := envMasterPass()
	if pass == "" {
		return errors.New("almacén bloqueado")
	}
	return s.Unlock(pass)
}

func envMasterPass() string {
	// Evitar importar os en tests si no hace falta; uso directo en store unlock path.
	return getenv("MOBAGPDM_MASTER_PASS")
}
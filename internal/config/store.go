package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"mobagpdm/internal/apppaths"
)

var ErrStoreLocked = errors.New("almacén bloqueado: desbloquea con la frase maestra")

type Store struct {
	mu          sync.Mutex
	path        string
	data        StoreData
	locked      bool
	needsSetup  bool
	encrypted   bool
	passphrase  string // solo en memoria mientras la app está abierta (para guardar cifrado)
}

type VaultStatus struct {
	NeedsSetup bool `json:"needsSetup"`
	Locked     bool `json:"locked"`
}

func NewStore() (*Store, error) {
	dir, err := appDataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "servers.json")
	s := &Store{
		path: path,
		data: StoreData{Folders: []Folder{}, Servers: []ServerProfile{}, MqttBrokers: []MqttBroker{}},
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.needsSetup = true
			s.locked = true
			return s, nil
		}
		return nil, err
	}
	if isVaultFile(raw) {
		s.encrypted = true
		s.locked = true
		s.needsSetup = false
		return s, nil
	}
	if isPlainStoreFile(raw) {
		s.encrypted = false
		s.needsSetup = true
		s.locked = true
		return s, nil
	}
	return nil, fmt.Errorf("servers.json: contenido no reconocido")
}

func appDataDir() (string, error) {
	return apppaths.DataDir()
}

func AppDataDir() (string, error) {
	return apppaths.DataDir()
}

func (s *Store) VaultStatus() VaultStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return VaultStatus{NeedsSetup: s.needsSetup, Locked: s.locked}
}

func (s *Store) IsLocked() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.locked
}

func (s *Store) Unlock(passphrase string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.locked {
		return nil
	}
	if s.needsSetup {
		return errors.New("primero configura la frase maestra")
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var vf vaultFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		return err
	}
	data, err := decryptStoreData(passphrase, &vf)
	if err != nil {
		return err
	}
	s.data = data
	s.locked = false
	s.encrypted = true
	s.passphrase = passphrase
	return nil
}

func (s *Store) Setup(passphrase string) error {
	if len(passphrase) < 8 {
		return errors.New("usa al menos 8 caracteres en la frase maestra")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.needsSetup {
		return errors.New("el almacén ya está configurado; usa desbloquear")
	}
	var data StoreData
	raw, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(raw) > 0 && isPlainStoreFile(raw) {
		data, err = parsePlainStoreData(raw)
		if err != nil {
			return err
		}
	} else {
		data = StoreData{Folders: []Folder{}, Servers: []ServerProfile{}, MqttBrokers: []MqttBroker{}}
	}
	vf, err := encryptStoreData(passphrase, data)
	if err != nil {
		return err
	}
	if err := writeJSONAtomic(s.path, vf); err != nil {
		return err
	}
	s.data = data
	s.locked = false
	s.needsSetup = false
	s.encrypted = true
	s.passphrase = passphrase
	return nil
}

func (s *Store) verifyPassphrase(passphrase string) error {
	if s.passphrase != "" && s.passphrase == passphrase {
		return nil
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var vf vaultFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		return err
	}
	_, err = decryptStoreData(passphrase, &vf)
	if err != nil {
		return errors.New("frase maestra actual incorrecta")
	}
	return nil
}

// ChangePassphrase re-cifra servers.json con una nueva frase maestra (la app debe estar desbloqueada).
func (s *Store) ChangePassphrase(current, newPassphrase string) error {
	if len(newPassphrase) < 8 {
		return errors.New("usa al menos 8 caracteres en la frase maestra")
	}
	if current == newPassphrase {
		return errors.New("la frase nueva debe ser distinta a la actual")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	if !s.encrypted {
		return errors.New("el almacén no usa frase maestra")
	}
	if err := s.verifyPassphrase(current); err != nil {
		return err
	}
	vf, err := encryptStoreData(newPassphrase, s.data)
	if err != nil {
		return err
	}
	if err := writeJSONAtomic(s.path, vf); err != nil {
		return err
	}
	s.passphrase = newPassphrase
	return nil
}

func (s *Store) save() error {
	if s.locked {
		return ErrStoreLocked
	}
	if !s.encrypted || s.passphrase == "" {
		raw, err := json.MarshalIndent(s.data, "", "  ")
		if err != nil {
			return err
		}
		return writeFileAtomic(s.path, raw, 0o600)
	}
	vf, err := encryptStoreData(s.passphrase, s.data)
	if err != nil {
		return err
	}
	return writeJSONAtomic(s.path, vf)
}

func writeJSONAtomic(path string, v interface{}) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, raw, 0o600)
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".servers-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func cloneStoreData(d StoreData) StoreData {
	folders := make([]Folder, len(d.Folders))
	copy(folders, d.Folders)
	servers := make([]ServerProfile, len(d.Servers))
	copy(servers, d.Servers)
	brokers := make([]MqttBroker, len(d.MqttBrokers))
	copy(brokers, d.MqttBrokers)
	return StoreData{Folders: folders, Servers: servers, MqttBrokers: brokers}
}

func (s *Store) Get() StoreData {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return StoreData{Folders: []Folder{}, Servers: []ServerProfile{}, MqttBrokers: []MqttBroker{}}
	}
	return cloneStoreData(s.data)
}

func (s *Store) Set(data StoreData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	s.data = data
	return s.save()
}

func (s *Store) UpsertServer(p ServerProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	found := false
	for i, existing := range s.data.Servers {
		if existing.ID == p.ID {
			s.data.Servers[i] = p
			found = true
			break
		}
	}
	if !found {
		s.data.Servers = append(s.data.Servers, p)
	}
	return s.save()
}

func (s *Store) DeleteServer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	out := s.data.Servers[:0]
	for _, srv := range s.data.Servers {
		if srv.ID != id {
			out = append(out, srv)
		}
	}
	s.data.Servers = out
	return s.save()
}

func (s *Store) UpsertFolder(f Folder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	found := false
	for i, existing := range s.data.Folders {
		if existing.ID == f.ID {
			s.data.Folders[i] = f
			found = true
			break
		}
	}
	if !found {
		s.data.Folders = append(s.data.Folders, f)
	}
	return s.save()
}

func (s *Store) DeleteFolder(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	remove := map[string]bool{id: true}
	changed := true
	for changed {
		changed = false
		for _, f := range s.data.Folders {
			if remove[f.ParentID] && !remove[f.ID] {
				remove[f.ID] = true
				changed = true
			}
		}
	}
	folders := s.data.Folders[:0]
	for _, f := range s.data.Folders {
		if !remove[f.ID] {
			folders = append(folders, f)
		}
	}
	s.data.Folders = folders
	servers := s.data.Servers[:0]
	for _, srv := range s.data.Servers {
		if srv.FolderID != id && !remove[srv.FolderID] {
			servers = append(servers, srv)
		}
	}
	s.data.Servers = servers
	return s.save()
}

// ServerByID devuelve un perfil solo si el almacén está desbloqueado.
func (s *Store) ServerByID(id string) (ServerProfile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ServerProfile{}, false
	}
	for _, p := range s.data.Servers {
		if p.ID == id {
			return p, true
		}
	}
	return ServerProfile{}, false
}

func (s *Store) MqttBrokerByID(id string) (MqttBroker, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return MqttBroker{}, false
	}
	for _, b := range s.data.MqttBrokers {
		if b.ID == id {
			return b, true
		}
	}
	return MqttBroker{}, false
}

func (s *Store) UpsertMqttBroker(b MqttBroker) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	found := false
	for i, existing := range s.data.MqttBrokers {
		if existing.ID == b.ID {
			s.data.MqttBrokers[i] = b
			found = true
			break
		}
	}
	if !found {
		s.data.MqttBrokers = append(s.data.MqttBrokers, b)
	}
	return s.save()
}

func (s *Store) DeleteMqttBroker(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locked {
		return ErrStoreLocked
	}
	for _, srv := range s.data.Servers {
		if srv.IsMQTT() && srv.MqttBrokerID == id {
			return fmt.Errorf("no se puede eliminar: hay servidores MQTT que usan este broker")
		}
	}
	out := s.data.MqttBrokers[:0]
	for _, b := range s.data.MqttBrokers {
		if b.ID != id {
			out = append(out, b)
		}
	}
	s.data.MqttBrokers = out
	return s.save()
}
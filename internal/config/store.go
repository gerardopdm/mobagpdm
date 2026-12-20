package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"mobagpdm/internal/apppaths"
)

type Store struct {
	mu   sync.Mutex
	path string
	data StoreData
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
	s := &Store{path: path, data: StoreData{Folders: []Folder{}, Servers: []ServerProfile{}}}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func appDataDir() (string, error) {
	return apppaths.DataDir()
}

func AppDataDir() (string, error) {
	return apppaths.DataDir()
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &s.data)
}

func (s *Store) save() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0o600)
}

func cloneStoreData(d StoreData) StoreData {
	folders := make([]Folder, len(d.Folders))
	copy(folders, d.Folders)
	servers := make([]ServerProfile, len(d.Servers))
	copy(servers, d.Servers)
	return StoreData{Folders: folders, Servers: servers}
}

func (s *Store) Get() StoreData {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneStoreData(s.data)
}

func (s *Store) Set(data StoreData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = data
	return s.save()
}

func (s *Store) UpsertServer(p ServerProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	// remove folder and child folders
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
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVaultRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "servers.json")
	s := &Store{
		path: path,
		data: StoreData{
			Folders: []Folder{{ID: "f1", Name: "X"}},
			Servers: []ServerProfile{{
				ID: "s1", Name: "t", Host: "h", Username: "u",
				AuthType: "password", Password: "secret",
			}},
		},
		encrypted: true,
		passphrase: "test-pass-phrase",
		locked:    false,
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	s2 := &Store{path: path, locked: true, encrypted: true}
	if err := s2.Unlock("test-pass-phrase"); err != nil {
		t.Fatal(err)
	}
	got := s2.Get()
	if len(got.Servers) != 1 || got.Servers[0].Password != "secret" {
		t.Fatalf("got %+v", got.Servers)
	}
	s3 := &Store{path: path, locked: true, encrypted: true}
	if err := s3.Unlock("wrong-passphrase"); err == nil {
		t.Fatal("expected wrong passphrase error")
	}
}

func TestChangePassphrase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "servers.json")
	s := &Store{
		path:       path,
		encrypted:  true,
		locked:     false,
		passphrase: "old-pass-phrase",
		data:       StoreData{Servers: []ServerProfile{{ID: "1", Name: "a", Host: "h", Username: "u"}}},
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassphrase("old-pass-phrase", "new-pass-phrase"); err != nil {
		t.Fatal(err)
	}
	s2 := &Store{path: path, encrypted: true, locked: true}
	if err := s2.Unlock("new-pass-phrase"); err != nil {
		t.Fatal(err)
	}
	s3 := &Store{path: path, encrypted: true, locked: true}
	if err := s3.Unlock("old-pass-phrase"); err == nil {
		t.Fatal("old passphrase should not work")
	}
}

func TestSetupMigratesPlain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "servers.json")
	plain := `{"folders":[],"servers":[{"id":"a","name":"n","host":"h","port":22,"username":"u","authType":"password","password":"p"}]}`
	if err := os.WriteFile(path, []byte(plain), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Store{path: path, needsSetup: true, locked: true, encrypted: false}
	st := s.VaultStatus()
	if !st.NeedsSetup || !st.Locked {
		t.Fatalf("status %+v", st)
	}
	if err := s.Setup("long-enough-pass"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !isVaultFile(raw) {
		t.Fatal("expected vault file")
	}
	if plain == string(raw) {
		t.Fatal("still plain")
	}
}
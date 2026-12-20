package sshclient

import (
	"testing"

	"mobagpdm/internal/config"
)

func TestNormalizeLocalTunnels(t *testing.T) {
	got, err := normalizeLocalTunnels([]config.LocalTunnel{
		{LocalPort: 3307, RemoteHost: "db.example.com", RemotePort: 3306},
		{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].LocalPort != 3307 {
		t.Fatalf("got %#v", got)
	}

	_, err = normalizeLocalTunnels([]config.LocalTunnel{
		{LocalPort: 3307, RemoteHost: "a", RemotePort: 1},
		{LocalPort: 3307, RemoteHost: "b", RemotePort: 2},
	})
	if err == nil {
		t.Fatal("expected duplicate port error")
	}
}
package config

import "testing"

func TestNormalizeServerSecrets(t *testing.T) {
	p := ServerProfile{AuthType: "privateKey", Passphrase: "secret", StoreKeyPassphrase: true}
	got := NormalizeServerSecrets(p)
	if got.AuthType != "privateKeyWithPass" || got.Passphrase != "secret" || !got.StoreKeyPassphrase {
		t.Fatalf("got %+v", got)
	}
	p2 := ServerProfile{AuthType: "privateKeyWithPass", Passphrase: "x"}
	got2 := NormalizeServerSecrets(p2)
	if !got2.StoreKeyPassphrase || got2.Passphrase != "x" {
		t.Fatalf("got2 %+v", got2)
	}
	p3 := ServerProfile{AuthType: "privateKey", StoreKeyPassphrase: false, Passphrase: "leftover"}
	got3 := NormalizeServerSecrets(p3)
	if got3.Passphrase != "" {
		t.Fatalf("expected cleared passphrase, got %+v", got3)
	}
}
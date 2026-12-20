package sshclient

import "testing"

func TestLineBufferSubmit(t *testing.T) {
	var b LineBuffer
	got := b.Feed([]byte("ls -la\r"))
	if len(got) != 1 || got[0] != "ls -la" {
		t.Fatalf("got %v", got)
	}
	got = b.Feed([]byte("pwd\n"))
	if len(got) != 1 || got[0] != "pwd" {
		t.Fatalf("got %v", got)
	}
}

func TestLineBufferBackspace(t *testing.T) {
	var b LineBuffer
	got := b.Feed([]byte("abc\x7f\r"))
	if len(got) != 1 || got[0] != "ab" {
		t.Fatalf("got %v", got)
	}
}
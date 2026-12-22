package mqttclient

import "testing"

func TestPtyFromTopic(t *testing.T) {
	device, pty := ptyFromTopic("mobagpdm/v1/rpi-7108ea60fe2d4d7b/pty/00e5221435f7/out")
	if device != "rpi-7108ea60fe2d4d7b" || pty != "00e5221435f7" {
		t.Fatalf("got %q %q", device, pty)
	}
}
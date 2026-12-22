package mqttclient

import (
	"fmt"
	"strings"
	"time"

	"mobagpdm/internal/config"
)

// TestBroker conecta al broker y opcionalmente hace ping a un dispositivo.
func TestBroker(broker config.MqttBroker, deviceID, deviceSecret string, emit EventEmitter) error {
	if strings.TrimSpace(broker.Host) == "" {
		return fmt.Errorf("host del broker obligatorio")
	}
	hub := NewHub(emit)
	defer hub.CloseAll()
	if deviceID != "" && deviceSecret != "" {
		return hub.Ping(broker, deviceID, deviceSecret)
	}
	conn, err := hub.ensureConn(broker)
	if err != nil {
		return err
	}
	_ = conn
	time.Sleep(300 * time.Millisecond)
	return nil
}
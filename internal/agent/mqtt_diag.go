package agent

import (
	"errors"
	"fmt"
	"time"

	"mobagpdm/internal/mqttclient"
)

// MqttDiag hace ping al agente y cuenta eventos pty/out vía un hub temporal.
func (b *Bridge) MqttDiag(serverID string, watchSec int) (map[string]interface{}, error) {
	if b.store == nil || b.store.IsLocked() {
		return nil, errors.New("almacén bloqueado")
	}
	profile, ok := b.profileByID(serverID)
	if !ok {
		return nil, errors.New("servidor no encontrado")
	}
	if !profile.IsMQTT() {
		return nil, errors.New("el servidor no es MQTT")
	}
	broker, ok := b.store.MqttBrokerByID(profile.MqttBrokerID)
	if !ok {
		return nil, errors.New("broker MQTT no encontrado")
	}
	if watchSec <= 0 {
		watchSec = 15
	}
	if watchSec > 120 {
		watchSec = 120
	}
	counts := map[string]int{"pty_out": 0}
	hub := mqttclient.NewHub(func(event string, _ interface{}) {
		if event == "terminal-output" {
			counts["pty_out"]++
		}
	})
	defer hub.CloseAll()
	if err := hub.Ping(broker, profile.DeviceID, profile.DeviceSecret); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	deadline := time.Now().Add(time.Duration(watchSec) * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	return map[string]interface{}{
		"ping":     "ok",
		"deviceId": profile.DeviceID,
		"broker":   fmt.Sprintf("%s:%d", broker.Host, broker.Port),
		"watchSec": watchSec,
		"counts":   counts,
	}, nil
}
package mqttclient

import (
	"encoding/base64"
	"sync"
	"time"

	"mobagpdm/internal/config"
	"mobagpdm/internal/mqttproto"
)

func encodeB64(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

type Hub struct {
	mu      sync.Mutex
	conns   map[string]*brokerConn
	emit    EventEmitter
	secrets map[string]string // brokerID|deviceID -> secret
	ptySess map[string]string // brokerID|deviceID|ptyID -> sessionID
}

func NewHub(emit EventEmitter) *Hub {
	return &Hub{
		conns:   map[string]*brokerConn{},
		emit:    emit,
		secrets: map[string]string{},
		ptySess: map[string]string{},
	}
}

func secretKey(brokerID, deviceID string) string {
	return brokerID + "|" + deviceID
}

func ptyKey(brokerID, deviceID, ptyID string) string {
	return brokerID + "|" + deviceID + "|" + ptyID
}

// RememberDeviceSecret guarda el secreto para descifrar RPC/PTY antes de abrir la sesión (p. ej. ping).
func (h *Hub) RememberDeviceSecret(brokerID, deviceID, secret string) {
	if brokerID == "" || deviceID == "" || secret == "" {
		return
	}
	h.mu.Lock()
	h.secrets[secretKey(brokerID, deviceID)] = secret
	h.mu.Unlock()
}

func (h *Hub) RegisterDevice(brokerID, deviceID, secret, sessionID, ptyID string) {
	h.RememberDeviceSecret(brokerID, deviceID, secret)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ptySess[ptyKey(brokerID, deviceID, ptyID)] = sessionID
}

func (h *Hub) UnregisterDevice(brokerID, deviceID, ptyID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.secrets, secretKey(brokerID, deviceID))
	delete(h.ptySess, ptyKey(brokerID, deviceID, ptyID))
}

func (h *Hub) deviceSecret(brokerID, deviceID string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.secrets[secretKey(brokerID, deviceID)]
}

func (h *Hub) sessionIDForPty(brokerID, deviceID, ptyID string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.ptySess[ptyKey(brokerID, deviceID, ptyID)]; s != "" {
		return s
	}
	return ""
}

func (h *Hub) ensureConn(broker config.MqttBroker) (*brokerConn, error) {
	h.mu.Lock()
	c := h.conns[broker.ID]
	if c != nil {
		h.mu.Unlock()
		if err := c.connect(); err != nil {
			return nil, err
		}
		return c, nil
	}
	h.mu.Unlock()

	nc := newBrokerConn(h, broker, h.emit)
	if err := nc.connect(); err != nil {
		return nil, err
	}
	h.mu.Lock()
	if existing := h.conns[broker.ID]; existing != nil {
		h.mu.Unlock()
		nc.release()
		if err := existing.connect(); err != nil {
			return nil, err
		}
		return existing, nil
	}
	h.conns[broker.ID] = nc
	h.mu.Unlock()
	return nc, nil
}

func (h *Hub) Ping(broker config.MqttBroker, deviceID, secret string) error {
	conn, err := h.ensureConn(broker)
	if err != nil {
		return err
	}
	_, err = conn.callRPC(deviceID, secret, mqttPingReq(), 12*time.Second)
	return err
}

func mqttPingReq() mqttproto.RPCRequest {
	return mqttproto.RPCRequest{Op: "ping"}
}

func (h *Hub) CloseAll() {
	h.mu.Lock()
	list := make([]*brokerConn, 0, len(h.conns))
	for _, c := range h.conns {
		list = append(list, c)
	}
	h.conns = map[string]*brokerConn{}
	h.mu.Unlock()
	for _, c := range list {
		c.release()
	}
}
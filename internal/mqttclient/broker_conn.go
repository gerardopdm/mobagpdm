package mqttclient

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"mobagpdm/internal/config"
	"mobagpdm/internal/mqttcrypto"
	"mobagpdm/internal/mqttproto"
)

type EventEmitter func(event string, data interface{})

type rpcWaiter struct {
	ch     chan mqttproto.RPCResponse
	secret string
}

type brokerConn struct {
	broker   config.MqttBroker
	client   mqtt.Client
	emit     EventEmitter
	hub      *Hub
	mu       sync.Mutex
	pending  map[string]*rpcWaiter
	refCount int
}

func newBrokerConn(h *Hub, broker config.MqttBroker, emit EventEmitter) *brokerConn {
	return &brokerConn{
		broker:  broker,
		emit:    emit,
		hub:     h,
		pending: map[string]*rpcWaiter{},
	}
}

func (b *brokerConn) connect() error {
	b.mu.Lock()
	if b.client != nil && b.client.IsConnected() {
		b.refCount++
		b.mu.Unlock()
		return nil
	}
	b.mu.Unlock()

	opts := mqtt.NewClientOptions()
	scheme := "tcp"
	if b.broker.TLS {
		scheme = "ssl"
	}
	port := b.broker.Port
	if port == 0 {
		if b.broker.TLS {
			port = 8883
		} else {
			port = 1883
		}
	}
	addr := fmt.Sprintf("%s://%s:%d", scheme, strings.TrimSpace(b.broker.Host), port)
	opts.AddBroker(addr)

	clientID := strings.TrimSpace(b.broker.ClientID)
	if clientID == "" {
		clientID = "mobagpdm-pc"
	}
	opts.SetClientID(clientID + "-" + randomSuffix(6))
	opts.SetConnectTimeout(15 * time.Second)
	opts.SetKeepAlive(45 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetOrderMatters(false)

	if u := strings.TrimSpace(b.broker.Username); u != "" {
		opts.SetUsername(u)
		opts.SetPassword(b.broker.Password)
	}
	if b.broker.TLS {
		tlsCfg, err := tlsConfigForBroker(b.broker)
		if err != nil {
			return err
		}
		opts.SetTLSConfig(tlsCfg)
	}

	c := mqtt.NewClient(opts)
	token := c.Connect()
	if !token.WaitTimeout(20 * time.Second) {
		return fmt.Errorf("timeout conectando al broker MQTT")
	}
	if err := token.Error(); err != nil {
		return err
	}

	b.mu.Lock()
	b.client = c
	b.refCount = 1
	b.mu.Unlock()

	return b.subscribeGlobals()
}

func (b *brokerConn) subscribeGlobals() error {
	if b.client == nil {
		return fmt.Errorf("sin cliente MQTT")
	}
	handler := func(_ mqtt.Client, msg mqtt.Message) {
		b.onMessage(msg.Topic(), msg.Payload())
	}
	for _, t := range []string{
		mqttproto.WildcardRPCRes(b.broker.TopicPrefix),
		mqttproto.WildcardPtyOut(b.broker.TopicPrefix),
	} {
		token := b.client.Subscribe(t, 1, handler)
		if !token.WaitTimeout(10 * time.Second) {
			return fmt.Errorf("timeout suscribiendo %s", t)
		}
		if err := token.Error(); err != nil {
			return err
		}
	}
	return nil
}

func (b *brokerConn) deviceFromTopic(topic string) string {
	pfx := mqttproto.TopicPrefix(b.broker.TopicPrefix) + "/"
	if !strings.HasPrefix(topic, pfx) {
		return ""
	}
	rest := strings.TrimPrefix(topic, pfx)
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) < 1 || parts[0] == "" {
		return ""
	}
	return parts[0]
}

func ptyFromTopic(topic string) (deviceID, ptyID string) {
	parts := strings.Split(topic, "/")
	for i := 0; i < len(parts); i++ {
		if parts[i] != "pty" || i < 1 || i+2 >= len(parts) || parts[i+2] != "out" {
			continue
		}
		return parts[i-1], parts[i+1]
	}
	return "", ""
}

func (b *brokerConn) onMessage(topic string, payload []byte) {
	if strings.HasSuffix(topic, "/rpc/res") {
		b.handleRPCRes(topic, payload)
		return
	}
	if strings.Contains(topic, "/pty/") && strings.HasSuffix(topic, "/out") {
		deviceID, ptyID := ptyFromTopic(topic)
		if deviceID == "" || ptyID == "" {
			return
		}
		secret := b.hub.deviceSecret(b.broker.ID, deviceID)
		if secret == "" {
			return
		}
		plain, err := mqttcrypto.Open(secret, payload)
		if err != nil {
			return
		}
		sid := b.hub.sessionIDForPty(b.broker.ID, deviceID, ptyID)
		b.emit("terminal-output", map[string]string{
			"sessionId": sid,
			"data":      encodeB64(plain),
		})
	}
}

func (b *brokerConn) handleRPCRes(topic string, encrypted []byte) {
	deviceID := b.deviceFromTopic(topic)
	if deviceID == "" {
		return
	}
	secret := b.hub.deviceSecret(b.broker.ID, deviceID)
	if secret == "" {
		b.mu.Lock()
		for _, w := range b.pending {
			if w.secret != "" {
				secret = w.secret
				break
			}
		}
		b.mu.Unlock()
	}
	if secret == "" {
		return
	}
	plain, err := mqttcrypto.Open(secret, encrypted)
	if err != nil {
		return
	}
	res, err := mqttproto.DecodeRPCResponse(plain)
	if err != nil {
		return
	}
	b.mu.Lock()
	w := b.pending[res.RID]
	delete(b.pending, res.RID)
	b.mu.Unlock()
	if w == nil {
		return
	}
	select {
	case w.ch <- res:
	default:
	}
}

func (b *brokerConn) publishEncrypted(topic, secret string, plain []byte) error {
	b.mu.Lock()
	c := b.client
	b.mu.Unlock()
	if c == nil || !c.IsConnected() {
		return fmt.Errorf("broker MQTT desconectado")
	}
	blob, err := mqttcrypto.Seal(secret, plain)
	if err != nil {
		return err
	}
	token := c.Publish(topic, 1, false, blob)
	if !token.WaitTimeout(15 * time.Second) {
		return fmt.Errorf("timeout publicando MQTT")
	}
	return token.Error()
}

func (b *brokerConn) callRPC(deviceID, secret string, req mqttproto.RPCRequest, timeout time.Duration) (mqttproto.RPCResponse, error) {
	b.hub.RememberDeviceSecret(b.broker.ID, deviceID, secret)
	req.RID = randomSuffix(16)
	raw, err := mqttproto.EncodeRPC(req)
	if err != nil {
		return mqttproto.RPCResponse{}, err
	}
	ch := make(chan mqttproto.RPCResponse, 1)
	b.mu.Lock()
	b.pending[req.RID] = &rpcWaiter{ch: ch, secret: secret}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, req.RID)
		b.mu.Unlock()
	}()

	topic := mqttproto.RPCReqTopic(b.broker.TopicPrefix, deviceID)
	if err := b.publishEncrypted(topic, secret, raw); err != nil {
		return mqttproto.RPCResponse{}, err
	}
	select {
	case res := <-ch:
		if !res.OK {
			if res.Error != "" {
				return res, fmt.Errorf("%s", res.Error)
			}
			return res, fmt.Errorf("RPC falló")
		}
		return res, nil
	case <-time.After(timeout):
		return mqttproto.RPCResponse{}, fmt.Errorf("timeout esperando respuesta del dispositivo")
	}
}

func (b *brokerConn) publishPtyIn(deviceID, secret, ptyID string, data []byte) error {
	topic := mqttproto.PtyInTopic(b.broker.TopicPrefix, deviceID, ptyID)
	return b.publishEncrypted(topic, secret, data)
}

func (b *brokerConn) release() {
	b.mu.Lock()
	b.refCount--
	if b.refCount > 0 {
		b.mu.Unlock()
		return
	}
	c := b.client
	b.client = nil
	b.mu.Unlock()
	if c != nil {
		c.Disconnect(250)
	}
}

func tlsConfigForBroker(b config.MqttBroker) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if ca := strings.TrimSpace(b.CACertPath); ca != "" {
		raw, err := os.ReadFile(ca)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(raw) {
			return nil, fmt.Errorf("CA MQTT no válida")
		}
		cfg.RootCAs = pool
	}
	certPath := strings.TrimSpace(b.ClientCert)
	keyPath := strings.TrimSpace(b.ClientKey)
	if certPath != "" && keyPath != "" {
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return nil, err
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}
package sshclient

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"

	"golang.org/x/crypto/ssh"

	"mobagpdm/internal/config"
)

// LocalTunnelManager mantiene listeners de reenvío local mientras la sesión SSH está activa.
type LocalTunnelManager struct {
	mu        sync.Mutex
	listeners []net.Listener
	stop      chan struct{}
	wg        sync.WaitGroup
}

func StartLocalTunnels(client *ssh.Client, rules []config.LocalTunnel, sessionID string, emit EventEmitter) (*LocalTunnelManager, error) {
	normalized, err := normalizeLocalTunnels(rules)
	if err != nil {
		return nil, err
	}
	if len(normalized) == 0 {
		return nil, nil
	}

	m := &LocalTunnelManager{stop: make(chan struct{})}
	for _, rule := range normalized {
		if err := m.listenOne(client, rule, sessionID, emit); err != nil {
			m.Close()
			return nil, err
		}
	}
	return m, nil
}

func normalizeLocalTunnels(rules []config.LocalTunnel) ([]config.LocalTunnel, error) {
	out := make([]config.LocalTunnel, 0, len(rules))
	seenLocal := map[int]bool{}
	for _, r := range rules {
		if r.LocalPort == 0 && r.RemoteHost == "" && r.RemotePort == 0 {
			continue
		}
		host := trimHost(r.RemoteHost)
		if r.LocalPort < 1 || r.LocalPort > 65535 {
			return nil, fmt.Errorf("puerto local inválido: %d", r.LocalPort)
		}
		if host == "" {
			return nil, fmt.Errorf("destino del túnel en puerto local %d sin host", r.LocalPort)
		}
		if r.RemotePort < 1 || r.RemotePort > 65535 {
			return nil, fmt.Errorf("puerto remoto inválido para túnel local %d", r.LocalPort)
		}
		if seenLocal[r.LocalPort] {
			return nil, fmt.Errorf("puerto local %d duplicado en la configuración", r.LocalPort)
		}
		seenLocal[r.LocalPort] = true
		out = append(out, config.LocalTunnel{
			LocalPort:  r.LocalPort,
			RemoteHost: host,
			RemotePort: r.RemotePort,
			BindAll:    r.BindAll,
		})
	}
	return out, nil
}

func trimHost(h string) string {
	i := 0
	j := len(h)
	for i < j && (h[i] == ' ' || h[i] == '\t') {
		i++
	}
	for j > i && (h[j-1] == ' ' || h[j-1] == '\t') {
		j--
	}
	return h[i:j]
}

func (m *LocalTunnelManager) listenOne(client *ssh.Client, rule config.LocalTunnel, sessionID string, emit EventEmitter) error {
	bind := "127.0.0.1"
	if rule.BindAll {
		bind = "0.0.0.0"
	}
	localAddr := net.JoinHostPort(bind, strconv.Itoa(rule.LocalPort))
	remoteAddr := net.JoinHostPort(rule.RemoteHost, strconv.Itoa(rule.RemotePort))

	ln, err := net.Listen("tcp", localAddr)
	if err != nil {
		return fmt.Errorf("no se pudo abrir %s → %s: %w", localAddr, remoteAddr, err)
	}

	m.mu.Lock()
	m.listeners = append(m.listeners, ln)
	m.mu.Unlock()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer ln.Close()
		for {
			select {
			case <-m.stop:
				return
			default:
			}
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-m.stop:
					return
				default:
				}
				continue
			}
			go pipeThroughSSH(conn, client, remoteAddr)
		}
	}()

	if emit != nil {
		emit("tunnel-started", map[string]interface{}{
			"sessionId":  sessionID,
			"localPort":  rule.LocalPort,
			"remoteHost": rule.RemoteHost,
			"remotePort": rule.RemotePort,
			"bindAll":    rule.BindAll,
		})
	}
	return nil
}

func pipeThroughSSH(local net.Conn, client *ssh.Client, remoteAddr string) {
	defer local.Close()
	remote, err := client.Dial("tcp", remoteAddr)
	if err != nil {
		return
	}
	defer remote.Close()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(remote, local)
		_ = remote.Close()
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(local, remote)
		_ = local.Close()
	}()
	wg.Wait()
}

func (m *LocalTunnelManager) Close() {
	if m == nil {
		return
	}
	select {
	case <-m.stop:
		return
	default:
		close(m.stop)
	}
	m.mu.Lock()
	for _, ln := range m.listeners {
		_ = ln.Close()
	}
	m.listeners = nil
	m.mu.Unlock()
	m.wg.Wait()
}
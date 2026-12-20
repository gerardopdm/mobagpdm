package sshclient

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type KnownHosts struct {
	mu   sync.Mutex
	path string
}

func NewKnownHosts(path string) (*KnownHosts, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
			return nil, err
		}
	}
	return &KnownHosts{path: path}, nil
}

func (k *KnownHosts) Callback() (ssh.HostKeyCallback, error) {
	return knownhosts.New(k.path)
}

type UnknownHostError struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Fingerprint string `json:"fingerprint"`
	KeyLine     string `json:"keyLine"`
}

func (e *UnknownHostError) Error() string {
	return fmt.Sprintf("host key no reconocido para %s:%d (%s)", e.Host, e.Port, e.Fingerprint)
}

func (k *KnownHosts) Check(host string, port int, key ssh.PublicKey) error {
	cb, err := k.VerifyCallback(host, port)
	if err != nil {
		return err
	}
	addr := dialAddr(host, port)
	return cb(addr, &net.TCPAddr{Port: port}, key)
}

// VerifyCallback valida contra known_hosts y devuelve UnknownHostError si falta confiar.
func (k *KnownHosts) VerifyCallback(host string, port int) (ssh.HostKeyCallback, error) {
	cb, err := k.Callback()
	if err != nil {
		return nil, err
	}
	if port == 0 {
		port = 22
	}
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		if err := cb(hostname, remote, key); err != nil {
			var keyErr *knownhosts.KeyError
			if errors.As(err, &keyErr) || strings.Contains(err.Error(), "unknown key") {
				return &UnknownHostError{
					Host:        host,
					Port:        port,
					Fingerprint: ssh.FingerprintSHA256(key),
					KeyLine:     MarshalAuthorizedKeyLine(host, port, key),
				}
			}
			return err
		}
		return nil
	}, nil
}

func (k *KnownHosts) AddLine(line string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	f, err := os.OpenFile(k.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, strings.TrimSpace(line))
	return err
}

func (k *KnownHosts) MarshalAuthorizedKeyLine(host string, port int, key ssh.PublicKey) string {
	return MarshalAuthorizedKeyLine(host, port, key)
}

func MarshalAuthorizedKeyLine(host string, port int, key ssh.PublicKey) string {
	h := host
	if port != 22 {
		h = fmt.Sprintf("[%s]:%d", host, port)
	}
	return fmt.Sprintf("%s %s", h, strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))))
}

func (k *KnownHosts) FingerprintFor(host string, port int) (string, ssh.PublicKey, error) {
	key, err := fetchHostKey(host, port)
	if err != nil {
		return "", nil, err
	}
	return ssh.FingerprintSHA256(key), key, nil
}

func fetchHostKey(host string, port int) (ssh.PublicKey, error) {
	var hostKey ssh.PublicKey
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), dialTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	_, _, _, err = ssh.NewClientConn(conn, dialAddr(host, port), &ssh.ClientConfig{
		User: "probe",
		Auth: []ssh.AuthMethod{ssh.Password("")},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			hostKey = key
			return nil
		},
		Timeout: dialTimeout,
	})
	if hostKey != nil {
		return hostKey, nil
	}
	return nil, err
}

func dialAddr(host string, port int) string {
	if port == 0 {
		port = 22
	}
	return net.JoinHostPort(host, fmt.Sprintf("%d", port))
}

func LoadKnownHostsLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines, sc.Err()
}
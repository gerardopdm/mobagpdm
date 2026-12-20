package sshclient

import (
	"bytes"
	"fmt"
	"time"

	"golang.org/x/crypto/ssh"

	"mobagpdm/internal/config"
)

const defaultExecTimeout = 120 * time.Second

// RunCommand ejecuta un comando en una sesión SSH independiente (no el shell interactivo).
func (s *Session) RunCommand(command string, timeout time.Duration) (stdout, stderr string, exitCode int, err error) {
	if timeout <= 0 {
		timeout = defaultExecTimeout
	}
	s.mu.Lock()
	if s.closed || s.client == nil {
		s.mu.Unlock()
		return "", "", -1, fmt.Errorf("sesión cerrada")
	}
	client := s.client
	s.mu.Unlock()
	return runOnClient(client, command, timeout)
}

// RunCommandOneShot abre conexión, ejecuta el comando y cierra (sin shell interactivo).
func RunCommandOneShot(profile config.ServerProfile, kh *KnownHosts, command string, timeout time.Duration) (stdout, stderr string, exitCode int, err error) {
	if profile.Port == 0 {
		profile.Port = 22
	}
	if timeout <= 0 {
		timeout = defaultExecTimeout
	}
	auth, err := authMethods(profile)
	if err != nil {
		return "", "", -1, err
	}
	addr := dialAddr(profile.Host, profile.Port)
	hostKeyCB, err := kh.VerifyCallback(profile.Host, profile.Port)
	if err != nil {
		return "", "", -1, err
	}
	client, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{
		User:            profile.Username,
		Auth:            auth,
		HostKeyCallback: hostKeyCB,
		Timeout:         dialTimeout,
	})
	if err != nil {
		return "", "", -1, err
	}
	defer client.Close()
	return runOnClient(client, command, timeout)
}

func runOnClient(client *ssh.Client, command string, timeout time.Duration) (stdout, stderr string, exitCode int, err error) {
	sess, err := client.NewSession()
	if err != nil {
		return "", "", -1, err
	}
	defer sess.Close()

	var outBuf, errBuf bytes.Buffer
	sess.Stdout = &outBuf
	sess.Stderr = &errBuf

	type result struct {
		err error
	}
	done := make(chan result, 1)
	go func() {
		done <- result{err: sess.Run(command)}
	}()

	select {
	case res := <-done:
		exitCode = 0
		if res.err != nil {
			if ee, ok := res.err.(*ssh.ExitError); ok {
				exitCode = ee.ExitStatus()
			} else {
				return outBuf.String(), errBuf.String(), -1, res.err
			}
		}
		return outBuf.String(), errBuf.String(), exitCode, nil
	case <-time.After(timeout):
		_ = sess.Close()
		return outBuf.String(), errBuf.String(), -1, fmt.Errorf("tiempo de espera agotado (%s)", timeout)
	}
}
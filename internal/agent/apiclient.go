package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"mobagpdm/internal/config"
	"mobagpdm/internal/sshclient"
)

type APIClient struct {
	BaseURL string
	Token   string
	Source  string
	HTTP    *http.Client
}

func NewAPIClient(baseURL, token string) *APIClient {
	return &APIClient{
		BaseURL: stringsTrimRightSlash(baseURL),
		Token:   token,
		HTTP:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func stringsTrimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func (c *APIClient) req(method, path string, body interface{}, out interface{}) error {
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if c.Source != "" {
		req.Header.Set("X-Mobag-Source", c.Source)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var er map[string]string
		_ = json.Unmarshal(raw, &er)
		if msg := er["error"]; msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func (c *APIClient) Health() error {
	return c.req(http.MethodGet, "/v1/health", nil, nil)
}

func (c *APIClient) ListServers() ([]config.ServerProfile, error) {
	var res struct {
		Servers []config.ServerProfile `json:"servers"`
	}
	if err := c.req(http.MethodGet, "/v1/servers", nil, &res); err != nil {
		return nil, err
	}
	return res.Servers, nil
}

func (c *APIClient) Connect(serverID string) (string, error) {
	var res struct {
		SessionID string `json:"sessionId"`
	}
	err := c.req(http.MethodPost, "/v1/sessions/connect", map[string]string{"serverId": serverID}, &res)
	return res.SessionID, err
}

func (c *APIClient) Exec(serverID, sessionID, command string, timeoutSec int) (ExecResult, error) {
	var res ExecResult
	err := c.req(http.MethodPost, "/v1/exec", map[string]interface{}{
		"serverId": serverID, "sessionId": sessionID, "command": command, "timeoutSec": timeoutSec,
	}, &res)
	return res, err
}

func (c *APIClient) Disconnect(sessionID string) error {
	return c.req(http.MethodPost, "/v1/sessions/disconnect", map[string]string{"sessionId": sessionID}, nil)
}

func (c *APIClient) MqttDiag(serverID string, watchSec int) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := c.req(http.MethodPost, "/v1/mqtt/diag", map[string]interface{}{
		"serverId": serverID, "watchSec": watchSec,
	}, &out)
	return out, err
}

func (c *APIClient) WriteFile(sessionID, path, content string, modTime int64) error {
	return c.req(http.MethodPost, "/v1/files/write", map[string]interface{}{
		"sessionId": sessionID, "path": path, "content": content, "modTime": modTime,
	}, nil)
}

func (c *APIClient) ReadFile(sessionID, path string) (sshclient.RemoteFile, error) {
	q := url.Values{"sessionId": {sessionID}, "path": {path}}
	var f sshclient.RemoteFile
	err := c.req(http.MethodGet, "/v1/files/read?"+q.Encode(), nil, &f)
	return f, err
}

func (c *APIClient) SftpList(sessionID, path string) ([]sshclient.FileEntry, error) {
	q := url.Values{"sessionId": {sessionID}, "path": {path}}
	var res struct {
		Entries []sshclient.FileEntry `json:"entries"`
	}
	err := c.req(http.MethodGet, "/v1/sftp/list?"+q.Encode(), nil, &res)
	return res.Entries, err
}

func ClientFromManifest() (*APIClient, error) {
	m, ok, err := LoadManifest()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("MobagPDM no está en ejecución (falta data/agent.json)")
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", m.Port)
	cli := NewAPIClient(base, m.Token)
	if err := cli.Health(); err != nil {
		return nil, fmt.Errorf("no se pudo contactar la API local (%s): %w", base, err)
	}
	return cli, nil
}
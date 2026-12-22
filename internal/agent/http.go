package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HTTPServer struct {
	bridge   *Bridge
	token    string
	port     int
	srv      *http.Server
	listener net.Listener
	mu       sync.Mutex
}

func NewHTTPServer(bridge *Bridge, port int, token string) *HTTPServer {
	if port <= 0 {
		port = defaultPort
	}
	if token == "" {
		token = "dev"
	}
	return &HTTPServer{bridge: bridge, token: token, port: port}
}

func (h *HTTPServer) Addr() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.listener == nil {
		return fmt.Sprintf("127.0.0.1:%d", h.port)
	}
	return h.listener.Addr().String()
}

func (h *HTTPServer) Port() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.listener != nil {
		if ta, ok := h.listener.Addr().(*net.TCPAddr); ok {
			return ta.Port
		}
	}
	return h.port
}

func (h *HTTPServer) Token() string {
	return h.token
}

func (h *HTTPServer) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.srv != nil {
		return nil
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", h.port))
	if err != nil {
		return err
	}
	h.listener = ln
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", h.handleHealth)
	mux.HandleFunc("/v1/servers", h.handleServers)
	mux.HandleFunc("/v1/sessions/connect", h.handleConnect)
	mux.HandleFunc("/v1/sessions/disconnect", h.handleDisconnect)
	mux.HandleFunc("/v1/exec", h.handleExec)
	mux.HandleFunc("/v1/sftp/list", h.handleSftpList)
	mux.HandleFunc("/v1/files/read", h.handleReadFile)
	mux.HandleFunc("/v1/files/write", h.handleWriteFile)
	mux.HandleFunc("/v1/trust-host", h.handleTrust)
	mux.HandleFunc("/v1/activity", h.handleActivity)
	mux.HandleFunc("/v1/mqtt/diag", h.handleMqttDiag)

	h.srv = &http.Server{
		Handler:           h.auth(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = h.srv.Serve(ln)
	}()
	return nil
}

func (h *HTTPServer) Stop(ctx context.Context) error {
	h.mu.Lock()
	srv := h.srv
	h.srv = nil
	h.listener = nil
	h.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}

func (h *HTTPServer) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/health" {
			next.ServeHTTP(w, r)
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == "" {
			got = r.Header.Get("X-Mobag-Token")
		}
		if got != h.token {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "token inválido"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readBody(r *http.Request, max int64, dest interface{}) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, max))
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return errors.New("cuerpo vacío")
	}
	return json.Unmarshal(body, dest)
}

func (h *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ok":      true,
		"pid":     os.Getpid(),
		"product": "MobagPDM",
	})
}

func sourceFromRequest(r *http.Request) string {
	if s := strings.TrimSpace(r.Header.Get("X-Mobag-Source")); s != "" {
		return s
	}
	return SourceAPI
}

func (h *HTTPServer) handleMqttDiag(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		ServerID string `json:"serverId"`
		WatchSec int    `json:"watchSec"`
	}
	if err := readBody(r, 1<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	out, err := h.bridge.MqttDiag(req.ServerID, req.WatchSec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *HTTPServer) handleServers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"servers": h.bridge.ListServers()})
}

func (h *HTTPServer) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		ServerID string `json:"serverId"`
	}
	if err := readBody(r, 1<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	sid, needsTrust, u, err := h.bridge.Connect(sourceFromRequest(r), req.ServerID)
	if needsTrust && u != nil {
		writeJSON(w, http.StatusConflict, map[string]interface{}{
			"needsTrust": true,
			"unknownHost": map[string]interface{}{
				"host": u.Host, "port": u.Port, "fingerprint": u.Fingerprint, "keyLine": u.KeyLine,
			},
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"sessionId": sid})
}

func (h *HTTPServer) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		SessionID string `json:"sessionId"`
	}
	if err := readBody(r, 1<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := h.bridge.Disconnect(sourceFromRequest(r), req.SessionID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (h *HTTPServer) handleExec(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		ServerID   string `json:"serverId"`
		SessionID  string `json:"sessionId"`
		Command    string `json:"command"`
		TimeoutSec int    `json:"timeoutSec"`
	}
	if err := readBody(r, 1<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	res, err := h.bridge.Exec(sourceFromRequest(r), req.ServerID, req.SessionID, req.Command, req.TimeoutSec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *HTTPServer) handleSftpList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	sid := r.URL.Query().Get("sessionId")
	path := r.URL.Query().Get("path")
	if sid == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sessionId requerido"})
		return
	}
	list, err := h.bridge.SftpList(sourceFromRequest(r), sid, path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"entries": list})
}

func (h *HTTPServer) handleReadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	sid := r.URL.Query().Get("sessionId")
	path := r.URL.Query().Get("path")
	if sid == "" || path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sessionId y path requeridos"})
		return
	}
	f, err := h.bridge.ReadRemote(sourceFromRequest(r), sid, path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (h *HTTPServer) handleWriteFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		SessionID string `json:"sessionId"`
		Path      string `json:"path"`
		Content   string `json:"content"`
		ModTime   int64  `json:"modTime"`
	}
	if err := readBody(r, 12<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := h.bridge.WriteRemote(sourceFromRequest(r), req.SessionID, req.Path, req.Content, req.ModTime); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (h *HTTPServer) handleTrust(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	var req struct {
		KeyLine string `json:"keyLine"`
	}
	if err := readBody(r, 1<<20, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := h.bridge.TrustHostKey(sourceFromRequest(r), req.KeyLine); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (h *HTTPServer) handleActivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	limit := 100
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}
	entries := h.bridge.Activity().Snapshot()
	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"entries": entries})
}
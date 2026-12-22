package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"mobagpdm/internal/apppaths"
	"mobagpdm/internal/config"
	"mobagpdm/internal/sessmgr"
	"mobagpdm/internal/sshclient"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

type MCPRunner struct {
	api     *APIClient
	local   *Bridge
	source  string
	encoder *json.Encoder
}

func NewMCPRunner(out io.Writer) *MCPRunner {
	r := &MCPRunner{source: SourceMCP, encoder: json.NewEncoder(out)}
	if cli, err := ClientFromManifest(); err == nil {
		cli.Source = SourceMCP
		r.api = cli
	} else if b, err := NewLocalBridge(); err == nil {
		r.local = b
	}
	return r
}

func (r *MCPRunner) Run(in io.Reader) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req mcpRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		r.handle(req)
	}
	return sc.Err()
}

func (r *MCPRunner) handle(req mcpRequest) {
	switch req.Method {
	case "initialize":
		r.reply(req.ID, map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{"tools": map[string]interface{}{}},
			"serverInfo": map[string]string{
				"name":    "mobagpdm",
				"version": "1.0.0",
			},
		})
	case "notifications/initialized", "ping":
		// sin respuesta para notificaciones
		if req.ID != nil && string(req.ID) != "null" && len(req.ID) > 0 {
			r.reply(req.ID, map[string]interface{}{})
		}
	case "tools/list":
		r.reply(req.ID, map[string]interface{}{"tools": r.tools()})
	case "tools/call":
		var params struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		_ = json.Unmarshal(req.Params, &params)
		text, isErr := r.callTool(params.Name, params.Arguments)
		r.reply(req.ID, map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": text},
			},
			"isError": isErr,
		})
	default:
		if req.ID != nil {
			r.replyError(req.ID, -32601, "método no soportado")
		}
	}
}

func (r *MCPRunner) reply(id json.RawMessage, result interface{}) {
	_ = r.encoder.Encode(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func (r *MCPRunner) replyError(id json.RawMessage, code int, msg string) {
	_ = r.encoder.Encode(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": msg,
		},
	})
}

func (r *MCPRunner) tools() []mcpTool {
	obj := func(props map[string]interface{}, required []string) map[string]interface{} {
		return map[string]interface{}{
			"type":       "object",
			"properties": props,
			"required":   required,
		}
	}
	return []mcpTool{
		{
			Name:        "mobagpdm_list_servers",
			Description: "Lista servidores SSH configurados en MobagPDM (sin secretos).",
			InputSchema: obj(map[string]interface{}{}, []string{}),
		},
		{
			Name:        "mobagpdm_connect",
			Description: "Abre sesión SSH interactiva+SFTP contra un servidor por serverId.",
			InputSchema: obj(map[string]interface{}{
				"serverId": map[string]string{"type": "string", "description": "ID del servidor"},
			}, []string{"serverId"}),
		},
		{
			Name:        "mobagpdm_disconnect",
			Description: "Cierra una sesión por sessionId.",
			InputSchema: obj(map[string]interface{}{
				"sessionId": map[string]string{"type": "string"},
			}, []string{"sessionId"}),
		},
		{
			Name:        "mobagpdm_exec",
			Description: "Ejecuta un comando remoto. Usa serverId (one-shot) o sessionId (sesión abierta).",
			InputSchema: obj(map[string]interface{}{
				"serverId":   map[string]string{"type": "string"},
				"sessionId":  map[string]string{"type": "string"},
				"command":    map[string]string{"type": "string"},
				"timeoutSec": map[string]interface{}{"type": "integer"},
			}, []string{"command"}),
		},
		{
			Name:        "mobagpdm_sftp_list",
			Description: "Lista un directorio remoto vía SFTP (requiere sessionId de mobagpdm_connect).",
			InputSchema: obj(map[string]interface{}{
				"sessionId": map[string]string{"type": "string"},
				"path":      map[string]string{"type": "string"},
			}, []string{"sessionId", "path"}),
		},
		{
			Name:        "mobagpdm_read_file",
			Description: "Lee texto de un archivo remoto.",
			InputSchema: obj(map[string]interface{}{
				"sessionId": map[string]string{"type": "string"},
				"path":      map[string]string{"type": "string"},
			}, []string{"sessionId", "path"}),
		},
		{
			Name:        "mobagpdm_write_file",
			Description: "Escribe texto en un archivo remoto.",
			InputSchema: obj(map[string]interface{}{
				"sessionId": map[string]string{"type": "string"},
				"path":      map[string]string{"type": "string"},
				"content":   map[string]string{"type": "string"},
				"modTime":   map[string]interface{}{"type": "integer"},
			}, []string{"sessionId", "path", "content"}),
		},
	}
}

func argString(args map[string]interface{}, key string) string {
	if args == nil {
		return ""
	}
	v, _ := args[key].(string)
	return v
}

func argInt(args map[string]interface{}, key string) int {
	if args == nil {
		return 0
	}
	switch t := args[key].(type) {
	case float64:
		return int(t)
	case int:
		return t
	default:
		return 0
	}
}

func (r *MCPRunner) callTool(name string, args map[string]interface{}) (string, bool) {
	if r.api == nil && r.local == nil {
		return "MobagPDM no está en ejecución y no se pudo cargar configuración local.", true
	}
	switch name {
	case "mobagpdm_list_servers":
		var servers []config.ServerProfile
		var err error
		if r.api != nil {
			servers, err = r.api.ListServers()
		} else {
			servers = r.local.ListServers()
		}
		if err != nil {
			return err.Error(), true
		}
		raw, _ := json.MarshalIndent(servers, "", "  ")
		return string(raw), false
	case "mobagpdm_connect":
		sid, err := r.connect(argString(args, "serverId"))
		if err != nil {
			return err.Error(), true
		}
		return fmt.Sprintf(`{"sessionId":%q}`, sid), false
	case "mobagpdm_disconnect":
		sid := argString(args, "sessionId")
		var err error
		if r.api != nil {
			err = r.api.Disconnect(sid)
		} else {
			err = r.local.Disconnect(r.source, sid)
		}
		if err != nil {
			return err.Error(), true
		}
		return `{"ok":true}`, false
	case "mobagpdm_exec":
		cmd := argString(args, "command")
		timeout := argInt(args, "timeoutSec")
		var res ExecResult
		var err error
		if r.api != nil {
			res, err = r.api.Exec(argString(args, "serverId"), argString(args, "sessionId"), cmd, timeout)
		} else {
			res, err = r.local.Exec(r.source, argString(args, "serverId"), argString(args, "sessionId"), cmd, timeout)
		}
		if err != nil {
			return err.Error(), true
		}
		raw, _ := json.MarshalIndent(res, "", "  ")
		return string(raw), false
	case "mobagpdm_sftp_list":
		var list []sshclient.FileEntry
		var err error
		if r.api != nil {
			list, err = r.api.SftpList(argString(args, "sessionId"), argString(args, "path"))
		} else {
			list, err = r.local.SftpList(r.source, argString(args, "sessionId"), argString(args, "path"))
		}
		if err != nil {
			return err.Error(), true
		}
		raw, _ := json.MarshalIndent(list, "", "  ")
		return string(raw), false
	case "mobagpdm_read_file":
		var f sshclient.RemoteFile
		var err error
		if r.api != nil {
			f, err = r.api.ReadFile(argString(args, "sessionId"), argString(args, "path"))
		} else {
			f, err = r.local.ReadRemote(r.source, argString(args, "sessionId"), argString(args, "path"))
		}
		if err != nil {
			return err.Error(), true
		}
		raw, _ := json.MarshalIndent(f, "", "  ")
		return string(raw), false
	case "mobagpdm_write_file":
		sid := argString(args, "sessionId")
		path := argString(args, "path")
		content := argString(args, "content")
		mod := int64(argInt(args, "modTime"))
		var err error
		if r.api != nil {
			err = r.api.WriteFile(sid, path, content, mod)
		} else {
			err = r.local.WriteRemote(r.source, sid, path, content, mod)
		}
		if err != nil {
			return err.Error(), true
		}
		return `{"ok":true}`, false
	default:
		return "herramienta desconocida", true
	}
}

func (r *MCPRunner) connect(serverID string) (string, error) {
	if r.api != nil {
		return r.api.Connect(serverID)
	}
	sid, needsTrust, u, err := r.local.Connect(r.source, serverID)
	if needsTrust && u != nil {
		return "", fmt.Errorf("host desconocido %s: acepta la huella en MobagPDM o usa mobagpdm_connect tras confiar", u.Fingerprint)
	}
	return sid, err
}

// NewLocalBridge carga servers.json sin UI (modo portable / CLI).
func NewLocalBridge() (*Bridge, error) {
	store, err := config.NewStore()
	if err != nil {
		return nil, err
	}
	if store.IsLocked() {
		if err := config.TryUnlockFromEnv(store); err != nil {
			return nil, fmt.Errorf("%w (define MOBAGPDM_MASTER_PASS o abre MobagPDM)", err)
		}
	}
	dataDir, err := apppaths.DataDir()
	if err != nil {
		return nil, err
	}
	kh, err := sshclient.NewKnownHosts(filepath.Join(dataDir, "known_hosts"))
	if err != nil {
		return nil, err
	}
	mgr := sessmgr.New(store, kh, func(string, interface{}) {})
	log := NewActivityLog(200, nil)
	term := NewAgentTerminal(nil)
	bitacora, _ := NewBitacora()
	return NewBridge(store, mgr, kh, log, term, bitacora), nil
}
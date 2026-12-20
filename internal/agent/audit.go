package agent

import "mobagpdm/internal/config"

func (b *Bridge) audit(e BitacoraEntry) {
	if b == nil || b.bitacora == nil {
		return
	}
	_ = b.bitacora.Write(e)
}

func (b *Bridge) auditOK(source, action, serverID, serverName, host, user, sessionID, activityID, detail, message string) {
	b.audit(BitacoraEntry{
		Source: source, Action: action, Status: "ok",
		ServerID: serverID, ServerName: serverName, Host: host, User: user,
		SessionID: sessionID, ActivityID: activityID, Detail: detail, Message: message,
	})
}

func (b *Bridge) auditErr(source, action, serverID, serverName, host, user, sessionID, activityID, detail, message string) {
	b.audit(BitacoraEntry{
		Source: source, Action: action, Status: "error",
		ServerID: serverID, ServerName: serverName, Host: host, User: user,
		SessionID: sessionID, ActivityID: activityID, Detail: detail, Message: message,
	})
}

func (b *Bridge) auditExec(source string, profile ServerAuditInfo, serverID, label, sessionID, activityID, command string, res ExecResult, err error) {
	host, user := profile.Host, profile.User
	if err != nil {
		b.auditErr(source, "exec", serverID, label, host, user, sessionID, activityID, command, err.Error())
		return
	}
	stdout, stderr, trunc := prepareExecFields(res.Stdout, res.Stderr)
	b.audit(BitacoraEntry{
		Source: source, Action: "exec", Status: "ok",
		ServerID: serverID, ServerName: label, Host: host, User: user,
		SessionID: sessionID, ActivityID: activityID, Command: command,
		ExitCode: res.ExitCode, Stdout: stdout, Stderr: stderr, Truncated: trunc,
	})
}

// ServerAuditInfo evita importar config en firmas repetidas.
type ServerAuditInfo struct {
	Host string
	User string
}

func profileAudit(p config.ServerProfile) ServerAuditInfo {
	return ServerAuditInfo{Host: p.Host, User: p.Username}
}
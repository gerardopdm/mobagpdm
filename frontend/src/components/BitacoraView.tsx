import { Fragment, useCallback, useEffect, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import {
  ExportAgentBitacoraCSV,
  GetAgentBitacoraDir,
  GetAgentBitacoraEntries,
  ListAgentBitacoraDays,
} from "../../wailsjs/go/main/App";

export type BitacoraRow = {
  time: string;
  source: string;
  action: string;
  status: string;
  serverName?: string;
  host?: string;
  detail?: string;
  command?: string;
  exitCode?: number;
  message?: string;
  stdout?: string;
  stderr?: string;
  bytes?: number;
  truncated?: boolean;
};

function todayISO() {
  const d = new Date();
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

function formatTime(raw: string) {
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return d.toLocaleString();
}

function summary(r: BitacoraRow) {
  if (r.command) return r.command.length > 120 ? `${r.command.slice(0, 120)}…` : r.command;
  if (r.detail) return r.detail;
  return r.message ?? "—";
}

export function BitacoraView({
  active,
  onStatus,
}: {
  active: boolean;
  onStatus: (msg: string) => void;
}) {
  const [days, setDays] = useState<string[]>([]);
  const [day, setDay] = useState(todayISO());
  const [rows, setRows] = useState<BitacoraRow[]>([]);
  const [dir, setDir] = useState("");
  const [expanded, setExpanded] = useState<number | null>(null);
  const [loading, setLoading] = useState(false);

  const loadDays = useCallback(async () => {
    const list = await ListAgentBitacoraDays();
    const d = (list ?? []).filter(Boolean);
    setDays(d);
    if (d.length > 0 && !d.includes(day)) {
      setDay(d[0]!);
    }
  }, [day]);

  const loadEntries = useCallback(async () => {
    setLoading(true);
    try {
      const entries = await GetAgentBitacoraEntries(day, 500);
      const mapped = ((entries ?? []) as BitacoraRow[]).slice().reverse();
      setRows(mapped);
    } finally {
      setLoading(false);
    }
  }, [day]);

  useEffect(() => {
    void GetAgentBitacoraDir().then(setDir);
    void loadDays();
  }, [loadDays]);

  useEffect(() => {
    if (!active) return;
    void loadEntries();
  }, [active, loadEntries]);

  useEffect(() => {
    if (!active) return;
    return EventsOn("agent-activity", () => {
      void loadDays();
      void loadEntries();
    });
  }, [active, loadDays, loadEntries]);

  const onExport = async () => {
    const path = await ExportAgentBitacoraCSV(day);
    if (path) onStatus(`CSV exportado: ${path}`);
  };

  return (
    <div className={`bitacora-view ${active ? "" : "hidden"}`}>
      <header className="bitacora-toolbar">
        <label>
          Día
          <select value={day} onChange={(e) => setDay(e.target.value)}>
            {days.length === 0 ? <option value={day}>{day}</option> : null}
            {days.map((d) => (
              <option key={d} value={d}>
                {d}
              </option>
            ))}
          </select>
        </label>
        <button type="button" onClick={() => void loadEntries()} disabled={loading}>
          {loading ? "Cargando…" : "Actualizar"}
        </button>
        <button type="button" className="primary" onClick={() => void onExport()}>
          Exportar CSV
        </button>
        {dir ? <span className="muted bitacora-path">{dir}</span> : null}
      </header>
      <div className="bitacora-table-wrap">
        <table className="bitacora-table">
          <thead>
            <tr>
              <th>Hora</th>
              <th>Origen</th>
              <th>Acción</th>
              <th>Estado</th>
              <th>Servidor</th>
              <th>Resumen</th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 ? (
              <tr>
                <td colSpan={6} className="muted bitacora-empty">
                  Sin entradas para este día. Las acciones MCP/CLI se guardan en data/bitacora/.
                </td>
              </tr>
            ) : (
              rows.map((r, i) => (
                <Fragment key={`${r.time}-${i}`}>
                  <tr
                    className={`bitacora-row status-${r.status} ${expanded === i ? "expanded" : ""}`}
                    onClick={() => setExpanded(expanded === i ? null : i)}
                  >
                    <td>{formatTime(r.time)}</td>
                    <td>{r.source}</td>
                    <td>{r.action}</td>
                    <td>{r.status}</td>
                    <td>{r.serverName || r.host || "—"}</td>
                    <td className="bitacora-summary">{summary(r)}</td>
                  </tr>
                  {expanded === i ? (
                    <tr key={`${r.time}-${i}-detail`} className="bitacora-detail-row">
                      <td colSpan={6}>
                        <pre className="bitacora-detail">
                          {r.command ? `Comando:\n${r.command}\n\n` : ""}
                          {r.exitCode !== undefined && r.exitCode !== 0 ? `Exit: ${r.exitCode}\n\n` : ""}
                          {r.stdout ? `stdout:\n${r.stdout}\n\n` : ""}
                          {r.stderr ? `stderr:\n${r.stderr}\n\n` : ""}
                          {r.message ? `mensaje: ${r.message}\n` : ""}
                          {r.truncated ? "(campos truncados en archivo)\n" : ""}
                        </pre>
                      </td>
                    </tr>
                  ) : null}
                </Fragment>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
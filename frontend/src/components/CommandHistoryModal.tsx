import { useCallback, useEffect, useState } from "react";
import { ExecuteServerCommand, GetServerCommandHistory } from "../../wailsjs/go/main/App";
import { config } from "../../wailsjs/go/models";
import { ModalBackdrop } from "./ModalBackdrop";
import { formatAppError } from "../types";

export function CommandHistoryModal({
  serverName,
  serverId,
  sessionId,
  onClose,
}: {
  serverName: string;
  serverId: string;
  sessionId: string;
  onClose: () => void;
}) {
  const [entries, setEntries] = useState<config.CommandHistoryEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const reload = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const list = await GetServerCommandHistory(serverId);
      setEntries(list ?? []);
    } catch (e) {
      setError(formatAppError(e));
    } finally {
      setLoading(false);
    }
  }, [serverId]);

  useEffect(() => {
    void reload();
  }, [reload]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const runCommand = async (command: string) => {
    try {
      await ExecuteServerCommand(sessionId, command);
      await reload();
      onClose();
    } catch (e) {
      setError(formatAppError(e));
    }
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div
        className="modal modal-scroll command-history-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="command-history-title"
        onMouseDown={(e) => e.stopPropagation()}
      >
        <div className="modal-header">
          <h2 id="command-history-title">Comandos frecuentes — {serverName}</h2>
          <button type="button" className="modal-x" onClick={onClose} aria-label="Cerrar">
            ×
          </button>
        </div>
        <p className="muted command-history-hint">Ordenados por frecuencia de uso. Clic para ejecutar en la terminal activa.</p>
        {loading ? <p className="muted">Cargando…</p> : null}
        {error ? <p className="error-inline">{error}</p> : null}
        {!loading && entries.length === 0 ? (
          <p className="muted">Aún no hay comandos guardados para este servidor. Ejecuta comandos en la terminal (Enter) para registrarlos.</p>
        ) : (
          <ul className="command-history-list">
            {entries.map((entry) => (
              <li key={entry.command}>
                <button type="button" className="command-history-item" onClick={() => void runCommand(entry.command ?? "")}>
                  <span className="command-history-cmd">{entry.command}</span>
                  <span className="command-history-count" title="Veces ejecutado">
                    ×{entry.count ?? 0}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cerrar
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
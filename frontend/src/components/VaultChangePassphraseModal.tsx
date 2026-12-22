import { useEffect, useState } from "react";
import { ModalBackdrop } from "./ModalBackdrop";

export function VaultChangePassphraseModal({
  error,
  onClose,
  onSubmit,
}: {
  error?: string;
  onClose: () => void;
  onSubmit: (current: string, next: string) => void | Promise<void>;
}) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);

  const canSubmit =
    current.length > 0 && next.length >= 8 && next === confirm && next !== current;

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const submit = () => {
    if (!canSubmit || busy) return;
    setBusy(true);
    void Promise.resolve(onSubmit(current, next)).finally(() => setBusy(false));
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div className="modal modal-sm" onMouseDown={(e) => e.stopPropagation()}>
        <header className="modal-header">
          <h2>Cambiar frase maestra</h2>
          <button type="button" className="icon-btn modal-x" onClick={onClose} title="Cerrar">
            ×
          </button>
        </header>
        <p className="muted">Se volverá a cifrar <code>servers.json</code> con la frase nueva.</p>
        <label>
          Frase maestra actual
          <input
            autoFocus
            type="password"
            value={current}
            onChange={(e) => setCurrent(e.target.value)}
            autoComplete="current-password"
          />
        </label>
        <label>
          Frase maestra nueva
          <input
            type="password"
            value={next}
            onChange={(e) => setNext(e.target.value)}
            placeholder="Mínimo 8 caracteres"
            autoComplete="new-password"
          />
        </label>
        <label>
          Confirmar frase nueva
          <input
            type="password"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && canSubmit) submit();
            }}
            autoComplete="new-password"
          />
        </label>
        {error && <p className="form-error">{error}</p>}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="primary" disabled={!canSubmit || busy} onClick={submit}>
            {busy ? "Guardando…" : "Actualizar frase"}
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
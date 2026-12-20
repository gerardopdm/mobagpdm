import { useEffect, useState } from "react";
import { ModalBackdrop } from "./ModalBackdrop";

export function PassphraseModal({
  serverName,
  error,
  onClose,
  onSubmit,
}: {
  serverName: string;
  error?: string;
  onClose: () => void;
  onSubmit: (passphrase: string) => void;
}) {
  const [passphrase, setPassphrase] = useState("");

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  useEffect(() => {
    setPassphrase("");
  }, [serverName]);

  const submit = () => {
    if (!passphrase) return;
    onSubmit(passphrase);
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div className="modal modal-sm" onMouseDown={(e) => e.stopPropagation()}>
        <h2>Passphrase de la llave</h2>
        <p>
          La llave privada de <strong>{serverName}</strong> está cifrada. Escribe la passphrase para conectar.
        </p>
        <label>
          Passphrase
          <input
            autoFocus
            type="password"
            value={passphrase}
            onChange={(e) => setPassphrase(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") submit();
            }}
            placeholder="Passphrase de la llave"
          />
        </label>
        {error && <p className="form-error">{error}</p>}
        <p className="hint">También puedes guardarla en Editar servidor → Llave cifrada + passphrase.</p>
        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="primary" disabled={!passphrase} onClick={submit}>
            Conectar
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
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
  onSubmit: (passphrase: string, rememberInProfile: boolean) => void;
}) {
  const [passphrase, setPassphrase] = useState("");
  const [remember, setRemember] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  useEffect(() => {
    setPassphrase("");
    setRemember(false);
  }, [serverName]);

  const submit = () => {
    if (!passphrase) return;
    onSubmit(passphrase, remember);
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
        <label className="checkbox-row">
          <input type="checkbox" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
          Recordar en este servidor (cifrada con la frase maestra)
        </label>
        {error && <p className="form-error">{error}</p>}
        <p className="hint">O actívalo en Editar servidor → «Recordar passphrase de la llave».</p>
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
import { useEffect, useState } from "react";
import { ModalBackdrop } from "./ModalBackdrop";

export function VaultUnlockModal({
  needsSetup,
  error,
  onSubmit,
}: {
  needsSetup: boolean;
  error?: string;
  onSubmit: (passphrase: string) => void | Promise<void>;
}) {
  const [passphrase, setPassphrase] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    setPassphrase("");
    setConfirm("");
  }, [needsSetup]);

  const canSubmit = needsSetup
    ? passphrase.length >= 8 && passphrase === confirm
    : passphrase.length > 0;

  const submit = () => {
    if (!canSubmit || busy) return;
    setBusy(true);
    void Promise.resolve(onSubmit(passphrase)).finally(() => setBusy(false));
  };

  return (
    <ModalBackdrop>
      <div className="modal modal-sm vault-modal" onMouseDown={(e) => e.stopPropagation()}>
        <h2>{needsSetup ? "Frase maestra" : "Desbloquear MobagPDM"}</h2>
        {needsSetup ? (
          <p>
            Cifra contraseñas y passphrases guardadas en <code>servers.json</code>. La necesitarás cada vez que abras
            la aplicación.
          </p>
        ) : (
          <p>Escribe la frase maestra para acceder a tus sesiones SSH.</p>
        )}
        <label>
          Frase maestra
          <input
            autoFocus
            type="password"
            value={passphrase}
            onChange={(e) => setPassphrase(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && canSubmit) submit();
            }}
            placeholder="Mínimo 8 caracteres"
            autoComplete={needsSetup ? "new-password" : "current-password"}
          />
        </label>
        {needsSetup && (
          <label>
            Confirmar frase maestra
            <input
              type="password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && canSubmit) submit();
              }}
              placeholder="Repite la frase maestra"
              autoComplete="new-password"
            />
          </label>
        )}
        {error && <p className="form-error">{error}</p>}
        <div className="modal-actions">
          <button type="button" className="primary" disabled={!canSubmit || busy} onClick={submit}>
            {busy ? "Procesando…" : needsSetup ? "Crear y continuar" : "Desbloquear"}
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
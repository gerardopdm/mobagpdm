import { ModalBackdrop } from "./ModalBackdrop";

export function HostTrustModal({
  host,
  onAccept,
  onCancel,
}: {
  host: { host: string; port: number; fingerprint: string };
  onAccept: () => void;
  onCancel: () => void;
}) {
  return (
    <ModalBackdrop onClose={onCancel}>
      <div className="modal modal-sm" onMouseDown={(e) => e.stopPropagation()}>
        <h2>Huella del servidor desconocida</h2>
        <p>
          ¿Confiar en <strong>{host.host}:{host.port}</strong>?
        </p>
        <pre className="fingerprint">{host.fingerprint}</pre>
        <p className="hint">
          Se guardará en <code>data/known_hosts</code> junto al ejecutable.
        </p>
        <div className="modal-actions">
          <button type="button" onClick={onCancel}>
            Cancelar
          </button>
          <button type="button" className="primary" onClick={onAccept}>
            Confiar y conectar
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
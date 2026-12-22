import { useEffect } from "react";
import { ModalBackdrop } from "./ModalBackdrop";

export function ConnectErrorModal({
  serverName,
  hostLine,
  message,
  onClose,
}: {
  serverName: string;
  hostLine?: string;
  message: string;
  onClose: () => void;
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <ModalBackdrop onClose={onClose}>
      <div
        className="modal modal-sm connect-error-modal"
        role="alertdialog"
        aria-modal="true"
        onMouseDown={(e) => e.stopPropagation()}
      >
        <h2>No se pudo conectar</h2>
        <p className="connecting-server-name">{serverName}</p>
        {hostLine ? <p className="connecting-host muted">{hostLine}</p> : null}
        <p className="connect-error-message">{message}</p>
        <div className="modal-actions">
          <button type="button" className="primary" onClick={onClose} autoFocus>
            Cerrar
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
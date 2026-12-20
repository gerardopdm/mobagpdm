import { useRef, type ReactNode } from "react";

/** Cierra solo con clic real en el fondo (no al soltar tras seleccionar texto en el formulario). */
export function ModalBackdrop({ children, onClose }: { children: ReactNode; onClose?: () => void }) {
  const pressedOnBackdrop = useRef(false);

  return (
    <div
      className="modal-backdrop"
      role="presentation"
      onMouseDown={(e) => {
        pressedOnBackdrop.current = e.target === e.currentTarget;
      }}
      onMouseUp={(e) => {
        if (onClose && pressedOnBackdrop.current && e.target === e.currentTarget) {
          onClose();
        }
        pressedOnBackdrop.current = false;
      }}
    >
      {children}
    </div>
  );
}
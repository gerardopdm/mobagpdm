import { useCallback, useEffect, useRef, type PointerEvent as ReactPointerEvent } from "react";

export function PanelResizeHandle({
  label,
  onDelta,
  onDragEnd,
}: {
  label: string;
  onDelta: (deltaX: number) => void;
  onDragEnd?: () => void;
}) {
  const draggingRef = useRef(false);
  const onDeltaRef = useRef(onDelta);
  const onDragEndRef = useRef(onDragEnd);
  onDeltaRef.current = onDelta;
  onDragEndRef.current = onDragEnd;

  useEffect(() => {
    return () => {
      if (draggingRef.current) {
        document.body.classList.remove("panel-resizing");
      }
    };
  }, []);

  const onPointerDown = useCallback((e: ReactPointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) return;
    e.preventDefault();
    draggingRef.current = true;
    document.body.classList.add("panel-resizing");
    const handle = e.currentTarget;
    handle.setPointerCapture(e.pointerId);
    let lastX = e.clientX;

    const onMove = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      const dx = ev.clientX - lastX;
      lastX = ev.clientX;
      if (dx !== 0) onDeltaRef.current(dx);
    };

    const onUp = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      draggingRef.current = false;
      document.body.classList.remove("panel-resizing");
      handle.releasePointerCapture(e.pointerId);
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
      window.removeEventListener("pointercancel", onUp);
      onDragEndRef.current?.();
    };

    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
    window.addEventListener("pointercancel", onUp);
  }, []);

  return (
    <div
      className="panel-resize-handle"
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      title={label}
      onPointerDown={onPointerDown}
    />
  );
}
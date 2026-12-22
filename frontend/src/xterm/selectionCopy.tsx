import { useCallback, useState } from "react";
import type { Terminal } from "@xterm/xterm";
import { ClipboardSetText } from "../../wailsjs/runtime/runtime";

export type SelectionCopyAnchor = { x: number; y: number } | null;

const BTN_W = 72;
const BTN_H = 28;
const PAD = 6;

function clampAnchor(host: HTMLElement, clientX: number, clientY: number): SelectionCopyAnchor {
  const rect = host.getBoundingClientRect();
  let x = clientX - rect.left + PAD;
  let y = clientY - rect.top + PAD;
  x = Math.min(Math.max(PAD, x), Math.max(PAD, rect.width - BTN_W - PAD));
  y = Math.min(Math.max(PAD, y), Math.max(PAD, rect.height - BTN_H - PAD));
  return { x, y };
}

/** Muestra ancla para el botón Copiar al seleccionar texto (mouseup + cambios de selección). */
export function bindXtermSelectionCopy(
  host: HTMLElement,
  term: Terminal,
  onAnchor: (anchor: SelectionCopyAnchor, text: string) => void,
): () => void {
  const onMouseUp = (e: MouseEvent) => {
    if (e.button !== 0) return;
    requestAnimationFrame(() => {
      const sel = term.getSelection();
      if (!sel) {
        onAnchor(null, "");
        return;
      }
      onAnchor(clampAnchor(host, e.clientX, e.clientY), sel);
    });
  };

  const onSelectionChange = term.onSelectionChange(() => {
    const sel = term.getSelection();
    if (!sel) onAnchor(null, "");
  });

  host.addEventListener("mouseup", onMouseUp);
  return () => {
    host.removeEventListener("mouseup", onMouseUp);
    onSelectionChange.dispose();
  };
}

export async function copyTerminalSelection(term: Terminal, text: string) {
  const payload = text || term.getSelection();
  if (!payload) return;
  try {
    await ClipboardSetText(payload);
  } catch {
    await navigator.clipboard.writeText(payload);
  }
  term.clearSelection();
}

export function useXtermSelectionCopy() {
  const [anchor, setAnchor] = useState<SelectionCopyAnchor>(null);
  const [text, setText] = useState("");

  const onAnchor = useCallback((a: SelectionCopyAnchor, t: string) => {
    setAnchor(a);
    setText(t);
  }, []);

  const clear = useCallback(() => {
    setAnchor(null);
    setText("");
  }, []);

  return { anchor, text, onAnchor, clear };
}

export function XtermSelectionCopyButton({
  anchor,
  text,
  term,
  onCopied,
}: {
  anchor: SelectionCopyAnchor;
  text: string;
  term: Terminal | null;
  onCopied?: () => void;
}) {
  if (!anchor || !text || !term) return null;

  return (
    <button
      type="button"
      className="xterm-selection-copy"
      style={{ left: anchor.x, top: anchor.y }}
      title="Copiar selección al portapapeles (sin enviar Ctrl+C a la sesión)"
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        void copyTerminalSelection(term, text).then(() => onCopied?.());
      }}
    >
      Copiar
    </button>
  );
}
import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import "@xterm/xterm/css/xterm.css";

function toB64(bytes: Uint8Array) {
  let s = "";
  bytes.forEach((b) => {
    s += String.fromCharCode(b);
  });
  return btoa(s);
}

function fromB64(b64: string) {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

export function TerminalView({
  sessionId,
  onData,
  onResize,
}: {
  sessionId: string;
  onData: (b64: string) => void;
  onResize: (cols: number, rows: number) => void;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const onDataRef = useRef(onData);
  const onResizeRef = useRef(onResize);
  onDataRef.current = onData;
  onResizeRef.current = onResize;

  useEffect(() => {
    if (!containerRef.current) return;
    const term = new Terminal({
      cursorBlink: true,
      fontSize: 14,
      fontFamily: "Consolas, 'Cascadia Mono', monospace",
      theme: { background: "#0c0c0c", foreground: "#cccccc", cursor: "#cccccc" },
      rightClickSelectsWord: false,
      allowProposedApi: true,
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(containerRef.current);
    fit.fit();
    termRef.current = term;
    onResizeRef.current(term.cols, term.rows);

    const unsubOut = EventsOn("terminal-output", (payload: { sessionId: string; data: string }) => {
      if (payload.sessionId !== sessionId) return;
      term.write(fromB64(payload.data));
    });
    const unsubClosed = EventsOn("terminal-closed", (payload: { sessionId: string; reason: string }) => {
      if (payload.sessionId !== sessionId) return;
      term.writeln(`\r\n\x1b[33m[sesión cerrada]\x1b[0m ${payload.reason ?? ""}`);
    });

    const onKey = term.onData((data) => {
      const bytes = new TextEncoder().encode(data);
      onDataRef.current(toB64(bytes));
    });

    const ro = new ResizeObserver(() => {
      fit.fit();
      onResizeRef.current(term.cols, term.rows);
    });
    ro.observe(containerRef.current);

    const host = containerRef.current;
    // Estilo MobaXterm/PuTTY: selección + clic derecho = enviar ese texto a la sesión; sin selección = pegar portapapeles.
    const onContextMenu = (e: MouseEvent) => {
      e.preventDefault();
      e.stopPropagation();
      const selected = term.getSelection();
      if (selected) {
        term.paste(selected);
        term.clearSelection();
        term.focus();
        return;
      }
      void navigator.clipboard.readText().then((clip) => {
        if (clip) {
          term.paste(clip);
          term.focus();
        }
      });
    };
    host.addEventListener("contextmenu", onContextMenu, { capture: true });

    return () => {
      host.removeEventListener("contextmenu", onContextMenu, { capture: true });
      onKey.dispose();
      ro.disconnect();
      unsubOut();
      unsubClosed();
      term.dispose();
    };
  }, [sessionId]);

  return <div className="xterm-host" ref={containerRef} />;
}
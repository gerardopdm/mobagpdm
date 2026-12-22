import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import {
  XtermSelectionCopyButton,
  bindXtermSelectionCopy,
  useXtermSelectionCopy,
} from "../xterm/selectionCopy";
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

const SESSION_STOPPED_BANNER = [
  "",
  "Session stopped",
  "    - Press <Return> to exit tab",
  "    - Press R to restart session",
  "    - Press S to save terminal output to file",
  "",
].join("\r\n");

function terminalBufferText(term: Terminal): string {
  const buf = term.buffer.active;
  const lines: string[] = [];
  for (let i = 0; i < buf.length; i++) {
    const line = buf.getLine(i);
    if (line) lines.push(line.translateToString(true));
  }
  return lines.join("\n");
}

function writeSessionStoppedBanner(term: Terminal) {
  term.writeln(`\r\n\x1b[90m${SESSION_STOPPED_BANNER}\x1b[0m`);
}

export function TerminalView({
  sessionId,
  sessionStopped = false,
  active = false,
  interceptSessionSwitchKeys = false,
  onData,
  onResize,
  onSessionStopped,
  onExitTab,
  onRestartSession,
  onSaveOutput,
}: {
  sessionId: string;
  sessionStopped?: boolean;
  active?: boolean;
  interceptSessionSwitchKeys?: boolean;
  onData: (b64: string) => void;
  onResize: (cols: number, rows: number) => void;
  onSessionStopped?: () => void;
  onExitTab?: () => void;
  onRestartSession?: () => void;
  onSaveOutput?: (text: string) => void;
}) {
  const shellRef = useRef<HTMLDivElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const { anchor: copyAnchor, text: copyText, onAnchor: onCopyAnchor, clear: clearCopyUi } =
    useXtermSelectionCopy();
  const stoppedRef = useRef(sessionStopped);
  const bannerShownRef = useRef(false);
  const onDataRef = useRef(onData);
  const onResizeRef = useRef(onResize);
  const onSessionStoppedRef = useRef(onSessionStopped);
  const onExitTabRef = useRef(onExitTab);
  const onRestartSessionRef = useRef(onRestartSession);
  const onSaveOutputRef = useRef(onSaveOutput);
  const activeRef = useRef(active);
  const interceptSessionSwitchKeysRef = useRef(interceptSessionSwitchKeys);
  onDataRef.current = onData;
  onResizeRef.current = onResize;
  onSessionStoppedRef.current = onSessionStopped;
  onExitTabRef.current = onExitTab;
  onRestartSessionRef.current = onRestartSession;
  onSaveOutputRef.current = onSaveOutput;
  stoppedRef.current = sessionStopped;
  activeRef.current = active;
  interceptSessionSwitchKeysRef.current = interceptSessionSwitchKeys;

  useEffect(() => {
    if (!sessionStopped || !termRef.current || bannerShownRef.current) return;
    stoppedRef.current = true;
    bannerShownRef.current = true;
    writeSessionStoppedBanner(termRef.current);
  }, [sessionStopped]);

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
    stoppedRef.current = sessionStopped;
    bannerShownRef.current = sessionStopped;
    if (sessionStopped) {
      writeSessionStoppedBanner(term);
    }
    onResizeRef.current(term.cols, term.rows);
    if (activeRef.current) term.focus();

    term.attachCustomKeyEventHandler((event) => {
      if (
        interceptSessionSwitchKeysRef.current &&
        event.ctrlKey &&
        !event.altKey &&
        !event.metaKey &&
        !event.shiftKey &&
        (event.key === "ArrowLeft" || event.key === "ArrowRight" || event.key === "Left" || event.key === "Right")
      ) {
        return false;
      }
      if (!stoppedRef.current) return true;
      if (event.type !== "keydown") return false;
      if (event.key === "Enter") {
        onExitTabRef.current?.();
        return false;
      }
      if (event.key === "r" || event.key === "R") {
        onRestartSessionRef.current?.();
        return false;
      }
      if (event.key === "s" || event.key === "S") {
        onSaveOutputRef.current?.(terminalBufferText(term));
        return false;
      }
      return false;
    });

    const unsubOut = EventsOn("terminal-output", (payload: { sessionId: string; data: string }) => {
      if (payload.sessionId !== sessionId) return;
      term.write(fromB64(payload.data));
    });
    const unsubClosed = EventsOn("terminal-closed", (payload: { sessionId: string; reason: string }) => {
      if (payload.sessionId !== sessionId) return;
      if (stoppedRef.current) return;
      stoppedRef.current = true;
      bannerShownRef.current = true;
      writeSessionStoppedBanner(term);
      onSessionStoppedRef.current?.();
    });
    const unsubTunnel = EventsOn(
      "tunnel-started",
      (payload: { sessionId: string; localPort: number; remoteHost: string; remotePort: number; bindAll?: boolean }) => {
        if (payload.sessionId !== sessionId) return;
        const bind = payload.bindAll ? "0.0.0.0" : "127.0.0.1";
        term.writeln(
          `\r\n\x1b[90m[MobagPDM] Túnel local ${bind}:${payload.localPort} → ${payload.remoteHost}:${payload.remotePort}\x1b[0m`,
        );
      },
    );

    const onKey = term.onData((data) => {
      if (stoppedRef.current) return;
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
      if (stoppedRef.current) return;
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

    const shell = shellRef.current;
    const unbindCopy = shell ? bindXtermSelectionCopy(shell, term, onCopyAnchor) : () => undefined;

    return () => {
      unbindCopy();
      clearCopyUi();
      host.removeEventListener("contextmenu", onContextMenu, { capture: true });
      onKey.dispose();
      ro.disconnect();
      unsubOut();
      unsubClosed();
      unsubTunnel();
      term.dispose();
      termRef.current = null;
    };
  }, [sessionId, onCopyAnchor, clearCopyUi]);

  useEffect(() => {
    if (!active) return;
    const id = window.requestAnimationFrame(() => {
      termRef.current?.focus();
    });
    return () => window.cancelAnimationFrame(id);
  }, [active]);

  return (
    <div className="xterm-host-shell" ref={shellRef}>
      <div className="xterm-host" ref={containerRef} />
      <XtermSelectionCopyButton
        anchor={copyAnchor}
        text={copyText}
        term={termRef.current}
        onCopied={clearCopyUi}
      />
    </div>
  );
}
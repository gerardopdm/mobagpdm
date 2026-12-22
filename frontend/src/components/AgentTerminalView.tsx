import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { GetAgentTerminalReplay } from "../../wailsjs/go/main/App";
import {
  XtermSelectionCopyButton,
  bindXtermSelectionCopy,
  useXtermSelectionCopy,
} from "../xterm/selectionCopy";
import "@xterm/xterm/css/xterm.css";

export type AgentTerminalEvent = {
  kind: string;
  source?: string;
  serverName?: string;
  user?: string;
  host?: string;
  command?: string;
  stdout?: string;
  stderr?: string;
  exitCode?: number;
  text?: string;
  activityId?: string;
};

const TYPE_MS = 14;

/** SSH/Linux suele enviar solo LF; xterm necesita CRLF o el cursor no vuelve al inicio de línea. */
function lfToCrlf(text: string): string {
  if (!text) return "";
  return text.replace(/\r\n/g, "\n").replace(/\r/g, "\n").replace(/\n/g, "\r\n");
}

function sleep(ms: number) {
  return new Promise<void>((r) => window.setTimeout(r, ms));
}

async function renderEvent(term: Terminal, ev: AgentTerminalEvent, animate: boolean) {
  switch (ev.kind) {
    case "banner":
      term.writeln(`\x1b[36mMobagPDM\x1b[0m — ${ev.text ?? ""}`);
      term.writeln("");
      break;
    case "note": {
      const src = ev.source ? `[${ev.source}] ` : "";
      term.writeln(`\x1b[90m# ${src}${ev.text ?? ""}\x1b[0m`);
      break;
    }
    case "exec_start": {
      const u = ev.user ?? "user";
      const h = ev.host ?? "host";
      const sn = ev.serverName ? ` \x1b[90m(${ev.serverName})\x1b[0m` : "";
      term.write(`\r\n\x1b[90m[${ev.source ?? "agente"}]\x1b[0m \x1b[33m${u}@${h}\x1b[0m${sn}\r\n`);
      term.write("$ ");
      const cmd = ev.command ?? "";
      if (animate && cmd.length > 0) {
        for (let i = 0; i < cmd.length; i++) {
          term.write(cmd[i]!);
          await sleep(TYPE_MS);
        }
      } else {
        term.write(cmd);
      }
      term.write("\r\n");
      break;
    }
    case "exec_output": {
      if (ev.stdout) term.write(lfToCrlf(ev.stdout));
      if (ev.stderr) {
        if (ev.stdout && !/\r?\n$/.test(ev.stdout)) term.write("\r\n");
        term.write(`\x1b[31m${lfToCrlf(ev.stderr)}\x1b[0m`);
      }
      const code = ev.exitCode ?? 0;
      const color = code === 0 ? "90" : "33";
      if (!ev.stdout && !ev.stderr) term.write("\r\n");
      term.writeln(`\x1b[${color}m[exit ${code}]\x1b[0m`);
      break;
    }
    case "exec_error":
      term.writeln(`\x1b[31m[error] ${ev.text ?? "falló el comando"}\x1b[0m`);
      break;
    default:
      if (ev.text) term.write(lfToCrlf(ev.text));
  }
}

export function AgentTerminalView({ onExecStart }: { onExecStart?: () => void }) {
  const shellRef = useRef<HTMLDivElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const { anchor: copyAnchor, text: copyText, onAnchor: onCopyAnchor, clear: clearCopyUi } =
    useXtermSelectionCopy();
  const queueRef = useRef(Promise.resolve());
  const onExecStartRef = useRef(onExecStart);
  onExecStartRef.current = onExecStart;

  useEffect(() => {
    if (!containerRef.current) return;

    const term = new Terminal({
      cursorBlink: false,
      disableStdin: true,
      convertEol: true,
      fontSize: 14,
      fontFamily: "Consolas, 'Cascadia Mono', monospace",
      theme: {
        background: "#0c0c0c",
        foreground: "#cccccc",
        cursor: "#555555",
      },
      rightClickSelectsWord: true,
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(containerRef.current);
    fit.fit();
    termRef.current = term;

    const enqueue = (fn: () => Promise<void>) => {
      queueRef.current = queueRef.current.then(fn).catch(() => undefined);
    };

    const handle = (ev: AgentTerminalEvent, animate: boolean) => {
      enqueue(async () => {
        if (ev.kind === "exec_start") onExecStartRef.current?.();
        await renderEvent(term, ev, animate);
      });
    };

    void GetAgentTerminalReplay().then((events) => {
      const list = (events ?? []) as AgentTerminalEvent[];
      for (const ev of list) handle(ev, false);
    });

    const unsub = EventsOn("agent-terminal", (payload: AgentTerminalEvent) => {
      if (!payload?.kind) return;
      handle(payload, payload.kind === "exec_start");
    });

    const ro = new ResizeObserver(() => fit.fit());
    ro.observe(containerRef.current);

    const shell = shellRef.current;
    const unbindCopy = shell ? bindXtermSelectionCopy(shell, term, onCopyAnchor) : () => undefined;

    return () => {
      unbindCopy();
      clearCopyUi();
      ro.disconnect();
      unsub();
      term.dispose();
      termRef.current = null;
    };
  }, [onCopyAnchor, clearCopyUi]);

  return (
    <div className="agent-terminal-host">
      <div className="agent-terminal-badge">Solo lectura — supervisión del agente</div>
      <div className="xterm-host-shell" ref={shellRef}>
        <div className="xterm-host" ref={containerRef} />
        <XtermSelectionCopyButton
          anchor={copyAnchor}
          text={copyText}
          term={termRef.current}
          onCopied={clearCopyUi}
        />
      </div>
    </div>
  );
}
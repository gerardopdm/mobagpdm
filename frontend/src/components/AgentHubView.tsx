import { useState } from "react";
import { AgentTerminalView } from "./AgentTerminalView";
import { BitacoraView } from "./BitacoraView";

export type AgentHubSubView = "live" | "bitacora";

export function AgentHubView({
  subView,
  onSubViewChange,
  onExecStart,
  onStatus,
}: {
  subView: AgentHubSubView;
  onSubViewChange: (v: AgentHubSubView) => void;
  onExecStart: () => void;
  onStatus: (msg: string) => void;
}) {
  const [mountedLive] = useState(true);

  return (
    <div className="agent-hub">
      <nav className="agent-hub-subtabs" aria-label="Vistas del agente">
        <button
          type="button"
          className={subView === "live" ? "active" : ""}
          onClick={() => onSubViewChange("live")}
        >
          Terminal en vivo
        </button>
        <button
          type="button"
          className={subView === "bitacora" ? "active" : ""}
          onClick={() => onSubViewChange("bitacora")}
        >
          Bitácora
        </button>
      </nav>
      <div className="agent-hub-body">
        {mountedLive ? (
          <div className={subView === "live" ? "agent-hub-pane" : "agent-hub-pane hidden"}>
            <AgentTerminalView onExecStart={onExecStart} />
          </div>
        ) : null}
        <BitacoraView active={subView === "bitacora"} onStatus={onStatus} />
      </div>
    </div>
  );
}
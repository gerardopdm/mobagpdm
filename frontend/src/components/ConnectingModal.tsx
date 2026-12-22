import { ModalBackdrop } from "./ModalBackdrop";

export function ConnectingModal({
  serverName,
  hostLine,
  reconnect,
  transport = "ssh",
}: {
  serverName: string;
  hostLine?: string;
  reconnect?: boolean;
  transport?: "ssh" | "mqtt";
}) {
  const hint =
    transport === "mqtt"
      ? "Conectando al broker MQTT y al agente en el dispositivo…"
      : "Negociando SSH y abriendo terminal…";
  return (
    <ModalBackdrop>
      <div className="modal modal-sm connecting-modal" onMouseDown={(e) => e.stopPropagation()} role="dialog" aria-busy="true">
        <div className="connecting-spinner" aria-hidden />
        <h2>{reconnect ? "Reconectando" : "Conectando"}</h2>
        <p className="connecting-server-name">{serverName}</p>
        {hostLine ? <p className="connecting-host muted">{hostLine}</p> : null}
        <p className="connecting-hint muted">{hint}</p>
      </div>
    </ModalBackdrop>
  );
}
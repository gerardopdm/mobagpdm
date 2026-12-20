import { useEffect, useMemo, useRef, useState, type DragEvent, type MouseEvent } from "react";
import type { ServerProfile, StoreData } from "../types";
import { ContextMenu, type ContextMenuItem } from "./ContextMenu";

const SERVER_DRAG_MIME = "application/x-mobagpdm-server-id";
const ROOT_DROP = "__root__";

function normFolderId(folderId?: string) {
  return folderId ?? "";
}

function readServerDragId(dt: DataTransfer, fallback: string | null) {
  const custom = dt.getData(SERVER_DRAG_MIME);
  if (custom) return custom;
  const plain = dt.getData("text/plain");
  if (plain) return plain;
  return fallback ?? "";
}

function isServerDragEvent(e: DragEvent, draggingServerId: string | null) {
  if (draggingServerId) return true;
  const types = e.dataTransfer.types;
  if (types.includes(SERVER_DRAG_MIME)) return true;
  if (types.includes("text/plain") && e.dataTransfer.effectAllowed === "move") return true;
  return false;
}

type MenuState =
  | { kind: "server"; server: ServerProfile; x: number; y: number }
  | { kind: "folder"; folderId: string; folderName: string; x: number; y: number }
  | null;

export function ServerSidebar({
  store,
  dataDir,
  selectedId,
  connectingId,
  onSelect,
  onConnect,
  onAddServer,
  onAddServerInFolder,
  onEditServer,
  onDeleteServer,
  onAddFolder,
  onDeleteFolder,
  onMoveServerToFolder,
  agentPanelOpen,
  agentBusy,
  showAgentSection,
  onToggleAgentPanel,
  onOpenAgentBitacora,
}: {
  store: StoreData;
  dataDir: string;
  selectedId: string | null;
  connectingId: string | null;
  agentPanelOpen: boolean;
  agentBusy: boolean;
  showAgentSection: boolean;
  onToggleAgentPanel: () => void;
  onOpenAgentBitacora: () => void;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onAddServer: () => void;
  onAddServerInFolder: (folderId: string) => void;
  onEditServer: (s: ServerProfile) => void;
  onDeleteServer: (id: string) => void;
  onAddFolder: () => void;
  onDeleteFolder: (id: string) => void;
  onMoveServerToFolder: (serverId: string, folderId: string) => void;
}) {
  const [filter, setFilter] = useState("");
  const [menu, setMenu] = useState<MenuState>(null);
  const [dropTarget, setDropTarget] = useState<string | null>(null);
  const draggingServerIdRef = useRef<string | null>(null);

  useEffect(() => {
    const clear = () => {
      draggingServerIdRef.current = null;
      setDropTarget(null);
    };
    window.addEventListener("dragend", clear);
    return () => window.removeEventListener("dragend", clear);
  }, []);

  const handleServerDrop = (e: DragEvent, targetFolderId: string) => {
    e.preventDefault();
    e.stopPropagation();
    setDropTarget(null);
    const serverId = readServerDragId(e.dataTransfer, draggingServerIdRef.current);
    draggingServerIdRef.current = null;
    if (!serverId) return;
    const server = store.servers.find((s) => s.id === serverId);
    const target = normFolderId(targetFolderId);
    if (!server || normFolderId(server.folderId) === target) return;
    onMoveServerToFolder(serverId, target);
  };

  const allowServerDrop = (e: DragEvent, highlight: string) => {
    if (!isServerDragEvent(e, draggingServerIdRef.current)) return;
    e.preventDefault();
    e.stopPropagation();
    e.dataTransfer.dropEffect = "move";
    setDropTarget(highlight);
  };

  const allowServerDropPassthrough = (e: DragEvent) => {
    if (!isServerDragEvent(e, draggingServerIdRef.current)) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
  };

  const q = filter.trim().toLowerCase();
  const match = (s: ServerProfile) =>
    !q || s.name.toLowerCase().includes(q) || s.host.toLowerCase().includes(q) || s.username.toLowerCase().includes(q);

  const rootServers = useMemo(() => store.servers.filter((s) => !s.folderId && match(s)), [store.servers, q]);

  const menuItems: ContextMenuItem[] = useMemo(() => {
    if (!menu) return [];
    if (menu.kind === "server") {
      return [
        { label: "Conectar", onClick: () => onConnect(menu.server.id) },
        { label: "Editar sesión", onClick: () => onEditServer(menu.server) },
        { label: "Eliminar", onClick: () => onDeleteServer(menu.server.id), danger: true },
      ];
    }
    return [
      { label: "Nuevo servidor en carpeta", onClick: () => onAddServerInFolder(menu.folderId) },
      { label: "Eliminar carpeta", onClick: () => onDeleteFolder(menu.folderId), danger: true },
    ];
  }, [menu, onConnect, onEditServer, onDeleteServer, onAddServerInFolder, onDeleteFolder]);

  return (
    <aside className="sidebar moba-sidebar">
      <input
        className="quick-connect"
        placeholder="Quick connect…"
        value={filter}
        onChange={(e) => setFilter(e.target.value)}
      />
      <section className="sidebar-agent" aria-label="Agente IA">
        <div className="sidebar-agent-head">
          <span className="sidebar-agent-title">Agente IA</span>
          {agentBusy ? <span className="sidebar-agent-badge">activo</span> : null}
        </div>
        <button
          type="button"
          className={`sidebar-agent-toggle ${agentPanelOpen ? "on" : ""}`}
          onClick={onToggleAgentPanel}
          title={agentPanelOpen ? "Ocultar supervisión del agente" : "Mostrar supervisión del agente"}
        >
          {showAgentSection ? "Ocultar supervisión" : "Mostrar supervisión"}
        </button>
        <button type="button" className="sidebar-agent-link" onClick={onOpenAgentBitacora}>
          Abrir bitácora
        </button>
      </section>
      <div className="sidebar-toolbar">
        <span className="sidebar-toolbar-title">User sessions</span>
        <section className="sidebar-toolbar-actions" aria-label="Acciones de sesiones">
          <button type="button" onClick={onAddFolder} title="Nueva carpeta">
            📁
          </button>
          <button type="button" onClick={onAddServer} title="Nueva sesión SSH">
            +
          </button>
        </section>
      </div>
      <div className="sidebar-list session-tree">
        {store.folders.map((f) => {
          const servers = store.servers.filter((s) => s.folderId === f.id && match(s));
          if (q && servers.length === 0) return null;
          return (
            <FolderBlock
              key={f.id}
              name={f.name}
              servers={servers}
              dropActive={dropTarget === f.id}
              selectedId={selectedId}
              connectingId={connectingId}
              onSelect={onSelect}
              onConnect={onConnect}
              onDragOver={(e) => allowServerDrop(e, f.id)}
              onDrop={(e) => handleServerDrop(e, f.id)}
              onAcceptDragOver={allowServerDropPassthrough}
              onServerDragStart={(id) => {
                draggingServerIdRef.current = id;
              }}
              onServerDragEnd={() => {
                draggingServerIdRef.current = null;
              }}
              onServerContextMenu={(server, e) => {
                e.preventDefault();
                setMenu({ kind: "server", server, x: e.clientX, y: e.clientY });
              }}
              onFolderContextMenu={(e) => {
                e.preventDefault();
                e.stopPropagation();
                setMenu({ kind: "folder", folderId: f.id, folderName: f.name, x: e.clientX, y: e.clientY });
              }}
            />
          );
        })}
        <ul
          className={`tree-children tree-root ${dropTarget === ROOT_DROP ? "drop-target" : ""}`}
          onDragOver={(e) => allowServerDrop(e, ROOT_DROP)}
          onDrop={(e) => handleServerDrop(e, "")}
        >
          {rootServers.map((s) => (
            <ServerRow
              key={s.id}
              server={s}
              selected={s.id === selectedId}
              connecting={connectingId === s.id}
              onSelect={onSelect}
              onConnect={onConnect}
              onDragStart={() => {
                draggingServerIdRef.current = s.id;
              }}
              onDragEnd={() => {
                draggingServerIdRef.current = null;
              }}
              onAcceptDragOver={allowServerDropPassthrough}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ kind: "server", server: s, x: e.clientX, y: e.clientY });
              }}
            />
          ))}
        </ul>
      </div>
      {dataDir && (
        <div className="sidebar-foot" title={dataDir}>
          <code>data/</code> portable
        </div>
      )}
      {menu && <ContextMenu x={menu.x} y={menu.y} items={menuItems} onClose={() => setMenu(null)} />}
    </aside>
  );
}

function FolderBlock({
  name,
  servers,
  dropActive,
  selectedId,
  connectingId,
  onSelect,
  onConnect,
  onDragOver,
  onDrop,
  onAcceptDragOver,
  onServerDragStart,
  onServerDragEnd,
  onServerContextMenu,
  onFolderContextMenu,
}: {
  name: string;
  servers: ServerProfile[];
  dropActive: boolean;
  selectedId: string | null;
  connectingId: string | null;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onDragOver: (e: DragEvent) => void;
  onDrop: (e: DragEvent) => void;
  onAcceptDragOver: (e: DragEvent) => void;
  onServerDragStart: (id: string) => void;
  onServerDragEnd: () => void;
  onServerContextMenu: (s: ServerProfile, e: MouseEvent) => void;
  onFolderContextMenu: (e: MouseEvent) => void;
}) {
  return (
    <details
      className={`folder-block ${dropActive ? "drop-target" : ""}`}
      open
      onDragOver={onDragOver}
      onDrop={onDrop}
    >
      <summary onContextMenu={onFolderContextMenu} onDragOver={onDragOver} onDrop={onDrop}>
        <span className="tree-folder-icon">📂</span>
        {name}
      </summary>
      <ul className="tree-children" onDragOver={onAcceptDragOver} onDrop={onDrop}>
        {servers.map((s) => (
          <ServerRow
            key={s.id}
            server={s}
            selected={s.id === selectedId}
            connecting={connectingId === s.id}
            onSelect={onSelect}
            onConnect={onConnect}
            onDragStart={() => onServerDragStart(s.id)}
            onDragEnd={onServerDragEnd}
            onAcceptDragOver={onAcceptDragOver}
            onContextMenu={(e) => onServerContextMenu(s, e)}
          />
        ))}
      </ul>
    </details>
  );
}

function ServerRow({
  server,
  selected,
  connecting,
  onSelect,
  onConnect,
  onDragStart,
  onDragEnd,
  onAcceptDragOver,
  onContextMenu,
}: {
  server: ServerProfile;
  selected: boolean;
  connecting: boolean;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onDragStart: () => void;
  onDragEnd: () => void;
  onAcceptDragOver: (e: DragEvent) => void;
  onContextMenu: (e: MouseEvent) => void;
}) {
  const tip = `${server.username}@${server.host}:${server.port || 22}`;
  return (
    <li
      draggable={!connecting}
      onDragStart={(e) => {
        onDragStart();
        e.dataTransfer.setData(SERVER_DRAG_MIME, server.id);
        e.dataTransfer.setData("text/plain", server.id);
        e.dataTransfer.effectAllowed = "move";
      }}
      onDragEnd={() => onDragEnd()}
      onDragOver={onAcceptDragOver}
    >
      <button
        type="button"
        className={`session-item ${selected ? "selected" : ""} ${connecting ? "connecting" : ""}`}
        title={tip}
        onClick={() => onSelect(server.id)}
        onDoubleClick={() => onConnect(server.id)}
        onDragStart={(e) => e.preventDefault()}
        onContextMenu={(e) => {
          e.preventDefault();
          e.stopPropagation();
          onContextMenu(e);
        }}
      >
        <span className="session-icon" aria-hidden>
          🔑
        </span>
        <span className="session-label">{server.name}</span>
      </button>
    </li>
  );
}
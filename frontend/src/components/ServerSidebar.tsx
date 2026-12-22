import { useEffect, useMemo, useRef, useState, type DragEvent, type MouseEvent } from "react";
import { canMoveFolder, childFolders, folderVisibleInFilter, normId, serverCountInFolderTree } from "../folderUtils";
import type { Folder, ServerProfile, StoreData } from "../types";
import { isMqttServer } from "../types";
import { ContextMenu, type ContextMenuItem } from "./ContextMenu";
import { MqttBrokersPanel } from "./MqttBrokersPanel";

const SERVER_DRAG_MIME = "application/x-mobagpdm-server-id";
const FOLDER_DRAG_MIME = "application/x-mobagpdm-folder-id";
const ROOT_DROP = "__root__";

function readServerDragId(dt: DataTransfer, fallback: string | null) {
  const custom = dt.getData(SERVER_DRAG_MIME);
  if (custom) return custom;
  const plain = dt.getData("text/plain");
  if (plain && !dt.getData(FOLDER_DRAG_MIME)) return plain;
  return fallback ?? "";
}

function readFolderDragId(dt: DataTransfer, fallback: string | null) {
  return dt.getData(FOLDER_DRAG_MIME) || fallback || "";
}

function isServerDragEvent(e: DragEvent, draggingServerId: string | null) {
  if (draggingServerId) return true;
  const types = e.dataTransfer.types;
  if (types.includes(SERVER_DRAG_MIME)) return true;
  if (types.includes(FOLDER_DRAG_MIME)) return false;
  if (types.includes("text/plain") && e.dataTransfer.effectAllowed === "move") return true;
  return false;
}

function isFolderDragEvent(e: DragEvent, draggingFolderId: string | null) {
  if (draggingFolderId) return true;
  return e.dataTransfer.types.includes(FOLDER_DRAG_MIME);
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
  connectedServerIds,
  onSelect,
  onConnect,
  onAddServer,
  onAddServerInFolder,
  onEditServer,
  onDuplicateServer,
  onDeleteServer,
  onAddFolder,
  onAddSubFolder,
  onDeleteFolder,
  onMoveServerToFolder,
  onMoveFolderToParent,
  agentPanelOpen,
  agentBusy,
  showAgentSection,
  onToggleAgentPanel,
  onOpenAgentBitacora,
  onChangeVaultPassphrase,
  onCollapse,
  onAddMqttBroker,
  onEditMqttBroker,
  onDeleteMqttBroker,
}: {
  store: StoreData;
  dataDir: string;
  selectedId: string | null;
  connectingId: string | null;
  connectedServerIds: ReadonlySet<string>;
  agentPanelOpen: boolean;
  agentBusy: boolean;
  showAgentSection: boolean;
  onToggleAgentPanel: () => void;
  onOpenAgentBitacora: () => void;
  onChangeVaultPassphrase: () => void;
  onCollapse: () => void;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onAddServer: () => void;
  onAddServerInFolder: (folderId: string) => void;
  onEditServer: (s: ServerProfile) => void;
  onDuplicateServer: (s: ServerProfile) => void;
  onDeleteServer: (id: string) => void;
  onAddFolder: () => void;
  onAddSubFolder: (parentFolderId: string) => void;
  onDeleteFolder: (id: string) => void;
  onMoveServerToFolder: (serverId: string, folderId: string) => void;
  onMoveFolderToParent: (folderId: string, parentId: string) => void;
  onAddMqttBroker: () => void;
  onEditMqttBroker: (b: import("../types").MqttBroker) => void;
  onDeleteMqttBroker: (id: string) => void;
}) {
  const [filter, setFilter] = useState("");
  const [menu, setMenu] = useState<MenuState>(null);
  const [dropTarget, setDropTarget] = useState<string | null>(null);
  const draggingServerIdRef = useRef<string | null>(null);
  const draggingFolderIdRef = useRef<string | null>(null);

  useEffect(() => {
    const clear = () => {
      draggingServerIdRef.current = null;
      draggingFolderIdRef.current = null;
      setDropTarget(null);
    };
    window.addEventListener("dragend", clear);
    return () => window.removeEventListener("dragend", clear);
  }, []);

  const handleDropOnParent = (e: DragEvent, targetParentId: string, highlightKey: string) => {
    e.preventDefault();
    e.stopPropagation();
    setDropTarget(null);

    const folderId = readFolderDragId(e.dataTransfer, draggingFolderIdRef.current);
    if (folderId) {
      draggingFolderIdRef.current = null;
      const parentId = normId(targetParentId);
      if (!canMoveFolder(store.folders, folderId, parentId)) return;
      const folder = store.folders.find((f) => f.id === folderId);
      if (!folder || normId(folder.parentId) === parentId) return;
      onMoveFolderToParent(folderId, parentId);
      return;
    }

    const serverId = readServerDragId(e.dataTransfer, draggingServerIdRef.current);
    draggingServerIdRef.current = null;
    if (!serverId) return;
    const server = store.servers.find((s) => s.id === serverId);
    const target = normId(targetParentId);
    if (!server || normId(server.folderId) === target) return;
    onMoveServerToFolder(serverId, target);
  };

  const allowDrop = (e: DragEvent, highlight: string, targetParentId: string) => {
    const folderDrag = isFolderDragEvent(e, draggingFolderIdRef.current);
    const serverDrag = isServerDragEvent(e, draggingServerIdRef.current);
    if (!folderDrag && !serverDrag) return;

    if (folderDrag) {
      const folderId = readFolderDragId(e.dataTransfer, draggingFolderIdRef.current);
      if (folderId && !canMoveFolder(store.folders, folderId, normId(targetParentId))) return;
    }

    e.preventDefault();
    e.stopPropagation();
    e.dataTransfer.dropEffect = "move";
    setDropTarget(highlight);
  };

  const allowDropPassthrough = (e: DragEvent) => {
    const folderDrag = isFolderDragEvent(e, draggingFolderIdRef.current);
    const serverDrag = isServerDragEvent(e, draggingServerIdRef.current);
    if (!folderDrag && !serverDrag) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
  };

  const q = filter.trim().toLowerCase();
  const match = (s: ServerProfile) =>
    !q || s.name.toLowerCase().includes(q) || s.host.toLowerCase().includes(q) || s.username.toLowerCase().includes(q);

  const rootFolders = useMemo(() => childFolders(store.folders, ""), [store.folders]);
  const rootServers = useMemo(() => store.servers.filter((s) => !s.folderId && match(s)), [store.servers, q]);

  const menuItems: ContextMenuItem[] = useMemo(() => {
    if (!menu) return [];
    if (menu.kind === "server") {
      return [
        { label: "Conectar", onClick: () => onConnect(menu.server.id) },
        { label: "Editar sesión", onClick: () => onEditServer(menu.server) },
        { label: "Duplicar", onClick: () => onDuplicateServer(menu.server) },
        { label: "Eliminar", onClick: () => onDeleteServer(menu.server.id), danger: true },
      ];
    }
    return [
      { label: "Nuevo servidor en carpeta", onClick: () => onAddServerInFolder(menu.folderId) },
      { label: "Nueva subcarpeta", onClick: () => onAddSubFolder(menu.folderId) },
      { label: "Eliminar carpeta", onClick: () => onDeleteFolder(menu.folderId), danger: true },
    ];
  }, [menu, onConnect, onEditServer, onDuplicateServer, onDeleteServer, onAddServerInFolder, onAddSubFolder, onDeleteFolder]);

  return (
    <aside className="sidebar moba-sidebar">
      <input
        className="quick-connect"
        placeholder="Quick connect…"
        value={filter}
        onChange={(e) => setFilter(e.target.value)}
      />
      <div className="sidebar-toolbar">
        <span className="sidebar-toolbar-title">User sessions</span>
        <section className="sidebar-toolbar-actions" aria-label="Acciones de sesiones">
          <button type="button" onClick={onAddFolder} title="Nueva carpeta">
            📁
          </button>
          <button type="button" onClick={onAddServer} title="Nueva sesión SSH">
            +
          </button>
          <button type="button" className="panel-collapse-btn" onClick={onCollapse} title="Ocultar panel de sesiones">
            «
          </button>
        </section>
      </div>
      <MqttBrokersPanel
        brokers={store.mqttBrokers ?? []}
        onAdd={onAddMqttBroker}
        onEdit={onEditMqttBroker}
        onDelete={onDeleteMqttBroker}
      />
      <div
        className="sidebar-list session-tree"
        onDragOver={(e) => allowDrop(e, ROOT_DROP, "")}
        onDrop={(e) => handleDropOnParent(e, "", ROOT_DROP)}
      >
        {rootFolders.map((f) => {
          if (q && !folderVisibleInFilter(f, store.folders, store.servers, q, match)) return null;
          return (
            <FolderTreeNode
              key={f.id}
              folder={f}
              tree={{
                folders: store.folders,
                servers: store.servers,
                filterQ: q,
                serverMatches: match,
                dropTarget,
                selectedId,
                connectingId,
                connectedServerIds,
                allowDrop,
                allowDropPassthrough,
                handleDropOnParent,
                onSelect,
                onConnect,
                onServerDragStart: (id) => {
                  draggingServerIdRef.current = id;
                },
                onServerDragEnd: () => {
                  draggingServerIdRef.current = null;
                },
                onFolderDragStart: (id) => {
                  draggingFolderIdRef.current = id;
                },
                onFolderDragEnd: () => {
                  draggingFolderIdRef.current = null;
                },
                onServerContextMenu: (server, e) => {
                  e.preventDefault();
                  setMenu({ kind: "server", server, x: e.clientX, y: e.clientY });
                },
                onFolderContextMenu: (folderId, folderName, e) => {
                  e.preventDefault();
                  e.stopPropagation();
                  setMenu({ kind: "folder", folderId, folderName, x: e.clientX, y: e.clientY });
                },
              }}
            />
          );
        })}
        <ul
          className={`tree-children tree-root ${dropTarget === ROOT_DROP ? "drop-target" : ""}`}
          onDragOver={(e) => allowDrop(e, ROOT_DROP, "")}
          onDrop={(e) => handleDropOnParent(e, "", ROOT_DROP)}
        >
          {rootServers.map((s) => (
            <ServerRow
              key={s.id}
              server={s}
              selected={s.id === selectedId}
              connecting={connectingId === s.id}
              connected={connectedServerIds.has(s.id)}
              onSelect={onSelect}
              onConnect={onConnect}
              onDragStart={() => {
                draggingServerIdRef.current = s.id;
              }}
              onDragEnd={() => {
                draggingServerIdRef.current = null;
              }}
              onAcceptDragOver={allowDropPassthrough}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ kind: "server", server: s, x: e.clientX, y: e.clientY });
              }}
            />
          ))}
        </ul>
      </div>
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
      <section className="sidebar-security" aria-label="Seguridad">
        <button type="button" className="sidebar-agent-link" onClick={onChangeVaultPassphrase}>
          Cambiar frase maestra
        </button>
      </section>
      {dataDir && (
        <div className="sidebar-foot" title={dataDir}>
          <code>data/</code> portable
        </div>
      )}
      {menu && <ContextMenu x={menu.x} y={menu.y} items={menuItems} onClose={() => setMenu(null)} />}
    </aside>
  );
}

type FolderTreeCtx = {
  folders: Folder[];
  servers: ServerProfile[];
  filterQ: string;
  serverMatches: (s: ServerProfile) => boolean;
  dropTarget: string | null;
  selectedId: string | null;
  connectingId: string | null;
  connectedServerIds: ReadonlySet<string>;
  allowDrop: (e: DragEvent, highlight: string, targetParentId: string) => void;
  allowDropPassthrough: (e: DragEvent) => void;
  handleDropOnParent: (e: DragEvent, targetParentId: string, highlightKey: string) => void;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onServerDragStart: (id: string) => void;
  onServerDragEnd: () => void;
  onFolderDragStart: (id: string) => void;
  onFolderDragEnd: () => void;
  onServerContextMenu: (s: ServerProfile, e: MouseEvent) => void;
  onFolderContextMenu: (folderId: string, folderName: string, e: MouseEvent) => void;
};

function FolderTreeNode({ folder, tree }: { folder: Folder; tree: FolderTreeCtx }) {
  const {
    folders,
    servers,
    filterQ,
    serverMatches,
    dropTarget,
    selectedId,
    connectingId,
    connectedServerIds,
    allowDrop,
    allowDropPassthrough,
    handleDropOnParent,
    onSelect,
    onConnect,
    onServerDragStart,
    onServerDragEnd,
    onFolderDragStart,
    onFolderDragEnd,
    onServerContextMenu,
    onFolderContextMenu,
  } = tree;

  const dropActive = dropTarget === folder.id;
  const onDragOver = (e: DragEvent) => allowDrop(e, folder.id, folder.id);
  const onDrop = (e: DragEvent) => handleDropOnParent(e, folder.id, folder.id);

  const [open, setOpen] = useState(true);
  const folderServers = servers.filter((s) => normId(s.folderId) === folder.id && serverMatches(s));
  const nested = childFolders(folders, folder.id).filter(
    (c) => !filterQ || folderVisibleInFilter(c, folders, servers, filterQ, serverMatches),
  );
  const serverCount = serverCountInFolderTree(folders, servers, folder.id);

  return (
    <details
      className={`folder-block ${dropActive ? "drop-target" : ""}`}
      open={open}
      onToggle={(e) => setOpen(e.currentTarget.open)}
      onDragOver={onDragOver}
      onDrop={onDrop}
    >
      <summary
        draggable
        onDragStart={(e) => {
          onFolderDragStart(folder.id);
          e.dataTransfer.setData(FOLDER_DRAG_MIME, folder.id);
          e.dataTransfer.effectAllowed = "move";
          e.stopPropagation();
        }}
        onDragEnd={() => onFolderDragEnd()}
        onContextMenu={(e) => onFolderContextMenu(folder.id, folder.name, e)}
        onDragOver={onDragOver}
        onDrop={onDrop}
      >
        <span className="tree-folder-icon">📂</span>
        <span className="folder-summary-label">
          {folder.name}
          {!open ? <span className="folder-server-count"> ({serverCount})</span> : null}
        </span>
      </summary>
      <ul className="tree-children" onDragOver={allowDropPassthrough} onDrop={onDrop}>
        {nested.map((child) => (
          <li key={child.id} className="tree-nested-folder">
            <FolderTreeNode folder={child} tree={tree} />
          </li>
        ))}
        {folderServers.map((s) => (
          <ServerRow
            key={s.id}
            server={s}
            selected={s.id === selectedId}
            connecting={connectingId === s.id}
            connected={connectedServerIds.has(s.id)}
            onSelect={onSelect}
            onConnect={onConnect}
            onDragStart={() => onServerDragStart(s.id)}
            onDragEnd={onServerDragEnd}
            onAcceptDragOver={allowDropPassthrough}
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
  connected,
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
  connected: boolean;
  onSelect: (id: string) => void;
  onConnect: (id: string) => void;
  onDragStart: () => void;
  onDragEnd: () => void;
  onAcceptDragOver: (e: DragEvent) => void;
  onContextMenu: (e: MouseEvent) => void;
}) {
  const tip = isMqttServer(server)
    ? `MQTT · ${server.deviceId ?? "?"} · user ${server.username}`
    : `${server.username}@${server.host}:${server.port || 22}`;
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
        className={`session-item ${selected ? "selected" : ""} ${connecting ? "connecting" : ""} ${connected ? "connected" : ""}`}
        title={connected ? `${tip} — sesión activa` : tip}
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
          {connected ? "●" : isMqttServer(server) ? "📡" : "🔑"}
        </span>
        <span className="session-label">
          {isMqttServer(server) && <span className="mqtt-tag">MQTT</span>}
          {server.name}
        </span>
      </button>
    </li>
  );
}
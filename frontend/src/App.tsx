import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Connect,
  DeleteFolder,
  DeleteServer,
  Disconnect,
  DisconnectAll,
  GetConfig,
  GetConnectedServerIDs,
  GetDataDir,
  GetVaultStatus,
  SetupVault,
  UnlockVault,
  ChangeVaultPassphrase,
  PickOpenDirectory,
  PickOpenFiles,
  PickSaveFile,
  ReadRemoteFile,
  SaveFolder,
  SaveServer,
  SaveMqttBroker,
  DeleteMqttBroker,
  SaveTerminalOutput,
  SftpDownload,
  SftpDownloadToDir,
  SftpList,
  SftpUpload,
  StartRemoteFileDrag,
  TerminalInput,
  TerminalResize,
  TrustHostKey,
  WriteRemoteFile,
} from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";
import { config } from "../wailsjs/go/models";
import { serverProfileDuplicate } from "./duplicateServer";
import { ServerSidebar } from "./components/ServerSidebar";
import { ServerModal } from "./components/ServerModal";
import { MqttBrokerModal } from "./components/MqttBrokerModal";
import { TabBar } from "./components/TabBar";
import { TerminalView } from "./components/TerminalView";
import { FilePanel } from "./components/FilePanel";
import { EditorView } from "./components/EditorView";
import { HostTrustModal } from "./components/HostTrustModal";
import { PassphraseModal } from "./components/PassphraseModal";
import { FolderNameModal } from "./components/FolderNameModal";
import { ConfirmModal } from "./components/ConfirmModal";
import { CommandHistoryModal } from "./components/CommandHistoryModal";
import { VaultUnlockModal } from "./components/VaultUnlockModal";
import { VaultChangePassphraseModal } from "./components/VaultChangePassphraseModal";
import { ConnectingModal } from "./components/ConnectingModal";
import { ConnectErrorModal } from "./components/ConnectErrorModal";
import { AgentHubView, type AgentHubSubView } from "./components/AgentHubView";
import type { ConnectResult, FileEntry, StoreData, TabState, ServerProfile, MqttBroker } from "./types";
import { formatAppError, isMqttServer } from "./types";
import { AGENT_HUB_TAB, AGENT_HUB_TAB_ID } from "./types";
import { PanelResizeHandle } from "./components/PanelResizeHandle";
import { usePanelLayout } from "./hooks/usePanelLayout";
import "./App.css";

const AGENT_IDLE_MS = 45_000;

function newTabId() {
  return `tab-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

function localBaseName(localPath: string) {
  return localPath.split(/[/\\]/).pop() || "file";
}

function joinRemote(dir: string, name: string) {
  if (!dir || dir === "/") return `/${name}`;
  return `${dir.replace(/\/+$/, "")}/${name}`;
}

function userTabsOnly(tabs: TabState[]) {
  return tabs.filter((t) => t.kind !== "agent-hub");
}

export default function App() {
  const [store, setStore] = useState<StoreData>({ folders: [], servers: [], mqttBrokers: [] });
  const [mqttBrokerModal, setMqttBrokerModal] = useState<MqttBroker | null | undefined>(undefined);
  const [dataDir, setDataDir] = useState("");
  const [tabs, setTabs] = useState<TabState[]>([]);
  const [activeTabId, setActiveTabId] = useState<string | null>(null);
  const [agentPinned, setAgentPinned] = useState(false);
  const [agentLive, setAgentLive] = useState(false);
  const [agentSubView, setAgentSubView] = useState<AgentHubSubView>("live");
  const agentPinnedRef = useRef(agentPinned);
  const agentIdleRef = useRef<number | undefined>(undefined);
  agentPinnedRef.current = agentPinned;

  const showAgentSection = agentPinned || agentLive;

  const [modalServer, setModalServer] = useState<ServerProfile | null | undefined>(undefined);
  const [trust, setTrust] = useState<ConnectResult | null>(null);
  const [pendingServerId, setPendingServerId] = useState<string | null>(null);
  const [pendingConnectPassphrase, setPendingConnectPassphrase] = useState("");
  const [passphrasePrompt, setPassphrasePrompt] = useState<{ serverId: string; error?: string } | null>(null);
  const [pendingReconnectTabId, setPendingReconnectTabId] = useState<string | null>(null);
  const [filesBySession, setFilesBySession] = useState<Record<string, { path: string; entries: FileEntry[] }>>({});
  const [status, setStatus] = useState("");
  const [selectedServerId, setSelectedServerId] = useState<string | null>(null);
  const [connectingId, setConnectingId] = useState<string | null>(null);
  const [folderModalOpen, setFolderModalOpen] = useState(false);
  const [folderModalParentId, setFolderModalParentId] = useState("");
  const [serverToDelete, setServerToDelete] = useState<ServerProfile | null>(null);
  const [commandHistoryOpen, setCommandHistoryOpen] = useState(false);
  const [vaultLocked, setVaultLocked] = useState(true);
  const [vaultNeedsSetup, setVaultNeedsSetup] = useState(false);
  const [vaultError, setVaultError] = useState("");
  const [connectedServerIds, setConnectedServerIds] = useState<ReadonlySet<string>>(() => new Set());
  const [connectingModal, setConnectingModal] = useState<{
    serverId: string;
    reconnect?: boolean;
  } | null>(null);
  const [connectError, setConnectError] = useState<{
    serverName: string;
    hostLine?: string;
    message: string;
  } | null>(null);
  const [vaultChangeOpen, setVaultChangeOpen] = useState(false);
  const [vaultChangeError, setVaultChangeError] = useState("");

  const {
    sidebarWidth,
    filePanelWidth,
    sidebarCollapsed,
    filePanelCollapsed,
    patch: patchPanelLayout,
    nudgeSidebarWidth,
    nudgeFilePanelWidth,
    flushWidths,
  } = usePanelLayout();

  const activeTab = useMemo(() => tabs.find((t) => t.id === activeTabId) ?? null, [tabs, activeTabId]);
  const tabsRef = useRef(tabs);
  const activeTabIdRef = useRef(activeTabId);
  tabsRef.current = tabs;
  activeTabIdRef.current = activeTabId;
  const showFilePanel =
    activeTab?.kind === "terminal" && !activeTab.sessionStopped && !filePanelCollapsed;
  const showFilePanelRail = activeTab?.kind === "terminal" && !activeTab.sessionStopped && filePanelCollapsed;

  const scheduleAgentIdleHide = useCallback(() => {
    window.clearTimeout(agentIdleRef.current);
    if (agentPinnedRef.current) return;
    agentIdleRef.current = window.setTimeout(() => setAgentLive(false), AGENT_IDLE_MS);
  }, []);

  const markAgentActivity = useCallback(() => {
    setAgentLive(true);
    scheduleAgentIdleHide();
  }, [scheduleAgentIdleHide]);

  useEffect(() => {
    const onAgentSignal = () => markAgentActivity();
    const unsubAct = EventsOn("agent-activity", onAgentSignal);
    const unsubTerm = EventsOn("agent-terminal", (payload: { kind?: string }) => {
      if (payload?.kind && payload.kind !== "banner") onAgentSignal();
    });
    const unsubDrag = EventsOn("file-drag-status", (msg: string) => {
      setStatus(msg || "");
    });
    return () => {
      unsubAct();
      unsubTerm();
      unsubDrag();
      window.clearTimeout(agentIdleRef.current);
    };
  }, [markAgentActivity]);

  useEffect(() => {
    setTabs((prev) => {
      const user = userTabsOnly(prev);
      if (!showAgentSection) return user;
      if (prev.some((t) => t.kind === "agent-hub")) return prev;
      return [...user, AGENT_HUB_TAB];
    });
  }, [showAgentSection]);

  useEffect(() => {
    if (showAgentSection) return;
    if (activeTabId === AGENT_HUB_TAB_ID) {
      setTabs((prev) => {
        const user = userTabsOnly(prev);
        setActiveTabId(user.length ? user[user.length - 1]!.id : null);
        return user;
      });
    }
  }, [showAgentSection, activeTabId]);

  const refreshConfig = useCallback(async () => {
    const raw = await GetConfig();
    const cfg = config.StoreData.createFrom(raw);
    setStore({
      folders: [...(cfg.folders ?? [])],
      servers: [...(cfg.servers ?? [])] as ServerProfile[],
      mqttBrokers: [...(cfg.mqttBrokers ?? [])] as MqttBroker[],
    });
  }, []);

  const refreshConnectedServers = useCallback(async () => {
    try {
      const ids = await GetConnectedServerIDs();
      setConnectedServerIds(new Set(ids ?? []));
    } catch {
      setConnectedServerIds(new Set());
    }
  }, []);

  const refreshVaultStatus = useCallback(async () => {
    const raw = await GetVaultStatus();
    const st = config.VaultStatus.createFrom(raw);
    setVaultNeedsSetup(!!st.needsSetup);
    setVaultLocked(!!st.locked);
    if (!st.locked) {
      setVaultError("");
      await refreshConfig();
      await refreshConnectedServers();
    }
  }, [refreshConfig, refreshConnectedServers]);

  useEffect(() => {
    void refreshVaultStatus();
    void GetDataDir().then(setDataDir);
    const unsubCfg = EventsOn("config-updated", () => {
      void refreshConfig();
    });
    const unsubVault = EventsOn("vault-unlocked", () => {
      void refreshVaultStatus();
    });
    const unsubSessions = EventsOn("sessions-updated", (ids: string[]) => {
      setConnectedServerIds(new Set(ids ?? []));
    });
    return () => {
      unsubCfg();
      unsubVault();
      unsubSessions();
    };
  }, [refreshConfig, refreshVaultStatus]);

  useEffect(() => {
    const onPageHide = () => {
      void DisconnectAll();
    };
    window.addEventListener("pagehide", onPageHide);
    return () => {
      window.removeEventListener("pagehide", onPageHide);
      void DisconnectAll();
    };
  }, []);

  useEffect(() => {
    if (!status) return;
    const t = window.setTimeout(() => setStatus(""), 8000);
    return () => window.clearTimeout(t);
  }, [status]);

  const patchTab = useCallback((tabId: string, patch: Partial<TabState>) => {
    setTabs((prev) => prev.map((x) => (x.id === tabId ? { ...x, ...patch } : x)));
  }, []);

  const refreshFiles = useCallback(async (sessionId: string, path: string) => {
    try {
      const list = await SftpList(sessionId, path);
      setFilesBySession((prev) => ({ ...prev, [sessionId]: { path, entries: list } }));
    } catch (e) {
      setStatus(String(e));
    }
  }, []);

  const uploadLocals = useCallback(
    async (sessionId: string, locals: string[], destDir: string, listPath: string) => {
      try {
        for (let i = 0; i < locals.length; i++) {
          const local = locals[i];
          const name = localBaseName(local);
          setStatus(`Subiendo ${i + 1}/${locals.length}: ${name}`);
          await SftpUpload(sessionId, local, joinRemote(destDir, name));
        }
        await refreshFiles(sessionId, listPath);
        setStatus(locals.length === 1 ? `Subido: ${localBaseName(locals[0])}` : `Subidos ${locals.length} elementos`);
      } catch (e) {
        setStatus(String(e));
      }
    },
    [refreshFiles],
  );

  const downloadManyToPickedDir = useCallback(async (sessionId: string, remotes: string[]) => {
    const dir = await PickOpenDirectory();
    if (!dir) return;
    try {
      for (let i = 0; i < remotes.length; i++) {
        const remote = remotes[i];
        const name = remote.split("/").pop() ?? "download";
        setStatus(`Descargando ${i + 1}/${remotes.length}: ${name}`);
        await SftpDownloadToDir(sessionId, remote, dir);
      }
      setStatus(remotes.length === 1 ? `Descargado en ${dir}` : `Descargados ${remotes.length} elementos en ${dir}`);
    } catch (e) {
      setStatus(String(e));
    }
  }, []);

  const startNativeDrag = useCallback(async (sessionId: string, items: FileEntry[]) => {
    if (!items.length) return;
    try {
      setStatus(items.length > 1 ? `Preparando ${items.length} elementos…` : `Preparando ${items[0].name}…`);
      await StartRemoteFileDrag(
        sessionId,
        items.map((item) => item.path),
      );
    } catch (e) {
      setStatus(String(e));
    }
  }, []);

  const activeFiles = activeTab?.sessionId ? filesBySession[activeTab.sessionId] : undefined;
  const filePath = activeFiles?.path ?? "/";
  const fileEntries = activeFiles?.entries ?? [];

  useEffect(() => {
    if (!activeTab || activeTab.kind !== "terminal") return;
    const cached = filesBySession[activeTab.sessionId];
    if (!cached) void refreshFiles(activeTab.sessionId, "/");
  }, [activeTab?.id, activeTab?.kind, activeTab?.sessionId, refreshFiles]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return;
      if (document.querySelector(".modal")) return;

      const isLeft = e.key === "ArrowLeft" || e.key === "Left";
      const isRight = e.key === "ArrowRight" || e.key === "Right";
      if (isLeft || isRight) {
        const cycle = userTabsOnly(tabsRef.current);
        if (cycle.length === 0) return;
        const idx = cycle.findIndex((t) => t.id === activeTabIdRef.current);
        if (cycle.length === 1 && idx === 0) return;
        e.preventDefault();
        e.stopPropagation();
        const delta = isRight ? 1 : -1;
        const nextIdx =
          idx < 0 ? (delta > 0 ? 0 : cycle.length - 1) : (idx + delta + cycle.length) % cycle.length;
        const nextId = cycle[nextIdx]!.id;
        if (nextId !== activeTabIdRef.current) setActiveTabId(nextId);
        return;
      }

      if (e.key.toLowerCase() !== "h") return;
      const tab = tabsRef.current.find((t) => t.id === activeTabIdRef.current);
      if (!tab || tab.kind !== "terminal") return;
      const t = e.target;
      if (t instanceof HTMLElement && t.closest(".monaco-editor")) return;
      e.preventDefault();
      e.stopPropagation();
      setCommandHistoryOpen(true);
    };
    window.addEventListener("keydown", onKey, true);
    return () => window.removeEventListener("keydown", onKey, true);
  }, []);

  const openAgentHub = useCallback(
    (sub: AgentHubSubView = "live", focus = true) => {
      setAgentSubView(sub);
      markAgentActivity();
      if (focus) setActiveTabId(AGENT_HUB_TAB_ID);
    },
    [markAgentActivity],
  );

  const dismissAgentSection = useCallback(() => {
    setAgentPinned(false);
    setAgentLive(false);
    window.clearTimeout(agentIdleRef.current);
    setTabs((prev) => {
      const user = userTabsOnly(prev);
      if (activeTabId === AGENT_HUB_TAB_ID) {
        setActiveTabId(user.length ? user[user.length - 1]!.id : null);
      }
      return user;
    });
  }, [activeTabId]);

  const toggleAgentPanel = useCallback(() => {
    if (showAgentSection) {
      dismissAgentSection();
      return;
    }
    setAgentPinned(true);
    setAgentLive(true);
    window.clearTimeout(agentIdleRef.current);
    setActiveTabId(AGENT_HUB_TAB_ID);
    setAgentSubView("live");
  }, [showAgentSection, dismissAgentSection]);

  const serverConnectHostLine = useCallback((s: ServerProfile) => {
    if (isMqttServer(s)) {
      return `MQTT · ${s.deviceId ?? "?"} · ${s.username}`;
    }
    return `${s.username}@${s.host}:${s.port || 22}`;
  }, []);

  const reportConnectFailure = useCallback(
    (serverId: string, message: string) => {
      const server = store.servers.find((s) => s.id === serverId);
      setConnectError({
        serverName: server?.name ?? "Servidor",
        hostLine: server ? serverConnectHostLine(server) : undefined,
        message,
      });
      setStatus(message);
    },
    [store.servers, serverConnectHostLine],
  );

  const openSessionTab = useCallback(
    async (serverId: string, retryTrust = false, connectPassphrase = "") => {
      setConnectError(null);
      setConnectingId(serverId);
      setConnectingModal({ serverId, reconnect: false });
      let result: ConnectResult;
      try {
        result = await Connect(serverId, connectPassphrase);
      } catch (e) {
        result = { errorMessage: formatAppError(e) };
      } finally {
        setConnectingId(null);
        setConnectingModal(null);
      }
      if (result.needsTrust && result.unknownHost && !retryTrust) {
        setPassphrasePrompt(null);
        setTrust(result);
        setPendingServerId(serverId);
        setPendingConnectPassphrase(connectPassphrase);
        setStatus("Confirma la huella del servidor");
        return;
      }
      if (result.needsPassphrase && !connectPassphrase) {
        setPassphrasePrompt({ serverId });
        setStatus("Se necesita la passphrase de la llave");
        return;
      }
      if (result.errorMessage) {
        if (connectPassphrase) {
          setPassphrasePrompt({ serverId, error: result.errorMessage });
        } else {
          reportConnectFailure(serverId, result.errorMessage);
        }
        return;
      }
      if (!result.sessionId) {
        reportConnectFailure(serverId, "No se obtuvo sesión");
        return;
      }
      const server = store.servers.find((s) => s.id === serverId);
      const tab: TabState = {
        id: newTabId(),
        kind: "terminal",
        title: server?.name ?? (server && isMqttServer(server) ? "MQTT" : "SSH"),
        serverId,
        sessionId: result.sessionId,
        sessionStopped: false,
      };
      setTabs((prev) => [...userTabsOnly(prev), tab]);
      setActiveTabId(tab.id);
      setPassphrasePrompt(null);
      setStatus("Conectado");
      void refreshFiles(result.sessionId, "/");
    },
    [refreshFiles, store.servers, reportConnectFailure],
  );

  const reconnectTerminalTab = useCallback(
    async (tabId: string, connectPassphrase = "") => {
      const tab = tabs.find((t) => t.id === tabId);
      if (!tab || tab.kind !== "terminal") return;
      setConnectError(null);
      setConnectingId(tab.serverId);
      setConnectingModal({ serverId: tab.serverId, reconnect: true });
      let result: ConnectResult;
      try {
        await Disconnect(tab.sessionId);
        result = await Connect(tab.serverId, connectPassphrase);
      } catch (e) {
        result = { errorMessage: formatAppError(e) };
      } finally {
        setConnectingId(null);
        setConnectingModal(null);
      }
      if (result.needsTrust && result.unknownHost) {
        setPassphrasePrompt(null);
        setTrust(result);
        setPendingServerId(tab.serverId);
        setPendingReconnectTabId(tabId);
        setPendingConnectPassphrase(connectPassphrase);
        setStatus("Confirma la huella del servidor");
        return;
      }
      if (result.needsPassphrase && !connectPassphrase) {
        setPendingReconnectTabId(tabId);
        setPassphrasePrompt({ serverId: tab.serverId });
        setStatus("Se necesita la passphrase de la llave");
        return;
      }
      if (result.errorMessage) {
        if (connectPassphrase) {
          setPassphrasePrompt({ serverId: tab.serverId, error: result.errorMessage });
        } else {
          reportConnectFailure(tab.serverId, result.errorMessage);
        }
        return;
      }
      if (!result.sessionId) {
        reportConnectFailure(tab.serverId, "No se obtuvo sesión");
        return;
      }
      setFilesBySession((prev) => {
        const next = { ...prev };
        delete next[tab.sessionId];
        return next;
      });
      patchTab(tabId, { sessionId: result.sessionId, sessionStopped: false });
      setStatus("Conectado");
      void refreshFiles(result.sessionId, "/");
    },
    [tabs, patchTab, refreshFiles, reportConnectFailure],
  );

  const saveTerminalToFile = useCallback(async (tabTitle: string, text: string) => {
    const base = tabTitle.replace(/[^\w.-]+/g, "_").replace(/^_|_$/g, "") || "terminal";
    const defaultName = `${base}-${new Date().toISOString().slice(0, 19).replace(/:/g, "-")}.txt`;
    try {
      const path = await SaveTerminalOutput(defaultName, text);
      if (path) setStatus(`Salida guardada: ${path}`);
    } catch (e) {
      setStatus(String(e));
    }
  }, []);

  const reorderSessionTabs = useCallback((fromId: string, targetId: string, place: "before" | "after") => {
    if (fromId === targetId) return;
    setTabs((prev) => {
      const agent = prev.find((t) => t.kind === "agent-hub");
      const user = userTabsOnly(prev);
      const fromIdx = user.findIndex((t) => t.id === fromId);
      const targetIdx = user.findIndex((t) => t.id === targetId);
      if (fromIdx < 0 || targetIdx < 0) return prev;
      let insertAt = place === "before" ? targetIdx : targetIdx + 1;
      if (fromIdx < insertAt) insertAt -= 1;
      if (fromIdx === insertAt) return prev;
      const next = [...user];
      const [moved] = next.splice(fromIdx, 1);
      next.splice(insertAt, 0, moved!);
      return agent ? [...next, agent] : next;
    });
  }, []);

  const closeTab = useCallback(
    async (tabId: string) => {
      const tab = tabs.find((t) => t.id === tabId);
      if (tab?.kind === "agent-hub") {
        dismissAgentSection();
        return;
      }
      if (tab) {
        const others = tabs.filter((t) => t.sessionId === tab.sessionId && t.id !== tabId);
        if (others.length === 0) {
          await Disconnect(tab.sessionId);
        }
      }
      setTabs((prev) => {
        const next = prev.filter((t) => t.id !== tabId);
        if (activeTabId === tabId) {
          setActiveTabId(next.length ? next[next.length - 1]!.id : null);
        }
        return next;
      });
    },
    [tabs, activeTabId, dismissAgentSection],
  );

  const onTrust = async () => {
    if (!trust?.unknownHost?.keyLine || !pendingServerId) return;
    await TrustHostKey(trust.unknownHost.keyLine);
    setTrust(null);
    const sid = pendingServerId;
    const pass = pendingConnectPassphrase;
    const reconnectTab = pendingReconnectTabId;
    setPendingServerId(null);
    setPendingReconnectTabId(null);
    setPendingConnectPassphrase("");
    if (reconnectTab) {
      await reconnectTerminalTab(reconnectTab, pass);
    } else {
      await openSessionTab(sid, true, pass);
    }
  };

  const openEditor = async (remotePath: string) => {
    if (!activeTab) return;
    const existing = tabs.find(
      (t) => t.kind === "editor" && t.remotePath === remotePath && t.sessionId === activeTab.sessionId,
    );
    if (existing) {
      setActiveTabId(existing.id);
      return;
    }
    const file = await ReadRemoteFile(activeTab.sessionId, remotePath);
    const tab: TabState = {
      id: newTabId(),
      kind: "editor",
      title: remotePath.split("/").pop() ?? remotePath,
      serverId: activeTab.serverId,
      sessionId: activeTab.sessionId,
      remotePath: file.path,
      modTime: file.modTime,
      editorContent: file.content,
    };
    setTabs((prev) => [...userTabsOnly(prev), tab]);
    setActiveTabId(tab.id);
  };

  const connectingServer = connectingModal
    ? store.servers.find((s) => s.id === connectingModal.serverId)
    : undefined;

  const handleVaultSubmit = async (passphrase: string) => {
    setVaultError("");
    try {
      if (vaultNeedsSetup) {
        await SetupVault(passphrase);
      } else {
        await UnlockVault(passphrase);
      }
      await refreshVaultStatus();
    } catch (e) {
      setVaultError(formatAppError(e));
    }
  };

  if (vaultLocked) {
    return (
      <div className="app-root vault-locked-shell">
        <VaultUnlockModal needsSetup={vaultNeedsSetup} error={vaultError} onSubmit={handleVaultSubmit} />
      </div>
    );
  }

  return (
    <div className="app-root">
      {sidebarCollapsed ? (
        <button
          type="button"
          className="panel-rail panel-rail-left"
          title="Mostrar panel de sesiones"
          aria-label="Mostrar panel de sesiones"
          onClick={() => patchPanelLayout({ sidebarCollapsed: false })}
        >
          ›
        </button>
      ) : (
        <>
          <div className="sidebar-shell" style={{ width: sidebarWidth }}>
            <ServerSidebar
              store={store}
              dataDir={dataDir}
              selectedId={selectedServerId}
              connectingId={connectingId}
              connectedServerIds={connectedServerIds}
              agentPanelOpen={agentPinned}
              agentBusy={agentLive && !agentPinned}
              showAgentSection={showAgentSection}
              onCollapse={() => patchPanelLayout({ sidebarCollapsed: true })}
              onToggleAgentPanel={toggleAgentPanel}
        onOpenAgentBitacora={() => {
          setAgentPinned(true);
          setAgentLive(true);
          window.clearTimeout(agentIdleRef.current);
          setAgentSubView("bitacora");
          setActiveTabId(AGENT_HUB_TAB_ID);
        }}
        onChangeVaultPassphrase={() => {
          setVaultChangeError("");
          setVaultChangeOpen(true);
        }}
        onSelect={setSelectedServerId}
        onConnect={(id) => void openSessionTab(id)}
        onAddServer={() => setModalServer(null)}
        onAddServerInFolder={(folderId) =>
          setModalServer({
            id: "",
            name: "",
            folderId,
            host: "",
            port: 22,
            username: "ec2-user",
            authType: "privateKey",
          })
        }
        onEditServer={(s) => setModalServer(s)}
        onDuplicateServer={async (s) => {
          const newId = crypto.randomUUID();
          const copy = serverProfileDuplicate(
            s,
            store.servers.map((x) => x.name),
          );
          await SaveServer(new config.ServerProfile({ ...copy, id: newId }));
          await refreshConfig();
          setSelectedServerId(newId);
          setStatus(`Duplicado: ${copy.name}`);
        }}
        onDeleteServer={(id) => {
          const server = store.servers.find((s) => s.id === id);
          if (server) setServerToDelete(server);
        }}
        onAddFolder={() => {
          setFolderModalParentId("");
          setFolderModalOpen(true);
        }}
        onAddSubFolder={(parentId) => {
          setFolderModalParentId(parentId);
          setFolderModalOpen(true);
        }}
        onDeleteFolder={async (id) => {
          if (!confirm("¿Eliminar carpeta y servidores dentro?")) return;
          await DeleteFolder(id);
          await refreshConfig();
        }}
        onMoveServerToFolder={async (serverId, folderId) => {
          const s = store.servers.find((x) => x.id === serverId);
          const targetFolderId = folderId ?? "";
          if (!s || (s.folderId ?? "") === targetFolderId) return;
          await SaveServer(new config.ServerProfile({ ...s, folderId: targetFolderId, port: s.port || 22 }));
          await refreshConfig();
        }}
        onAddMqttBroker={() => setMqttBrokerModal(null)}
        onEditMqttBroker={(b) => setMqttBrokerModal(b)}
        onDeleteMqttBroker={async (id) => {
          if (!confirm("¿Eliminar este broker MQTT?")) return;
          try {
            await DeleteMqttBroker(id);
            await refreshConfig();
            setStatus("Broker MQTT eliminado");
          } catch (e) {
            setStatus(formatAppError(e));
          }
        }}
        onMoveFolderToParent={async (folderId, parentId) => {
          const f = store.folders.find((x) => x.id === folderId);
          const targetParentId = parentId ?? "";
          if (!f || (f.parentId ?? "") === targetParentId) return;
          await SaveFolder(new config.Folder({ id: f.id, name: f.name, parentId: targetParentId }));
          await refreshConfig();
        }}
            />
          </div>
          <PanelResizeHandle
            label="Redimensionar panel de sesiones"
            onDelta={nudgeSidebarWidth}
            onDragEnd={flushWidths}
          />
        </>
      )}
      <main className="main-pane">
        <TabBar
          tabs={tabs}
          activeId={activeTabId}
          onSelect={setActiveTabId}
          onClose={(id) => void closeTab(id)}
          onReorder={reorderSessionTabs}
        />
        <div className="workspace">
          {tabs.length === 0 ? (
            <div className="empty-state">
              <p>Sesiones de usuario</p>
              <p className="muted">Doble clic en un servidor (SSH o MQTT) para abrir una pestaña.</p>
              <p className="muted">Clic derecho para editar o eliminar.</p>
            </div>
          ) : !activeTab ? null : (
            <>
              <div className="terminal-column">
                {tabs
                  .filter((t) => t.kind === "agent-hub")
                  .map((t) => (
                    <div key={t.id} className={t.id === activeTab.id ? "terminal-wrap" : "terminal-wrap hidden"}>
                      <AgentHubView
                        subView={agentSubView}
                        onSubViewChange={setAgentSubView}
                        onExecStart={() => openAgentHub("live", true)}
                        onStatus={setStatus}
                      />
                    </div>
                  ))}
                {tabs
                  .filter((t) => t.kind === "terminal")
                  .map((t) => (
                    <div key={t.id} className={t.id === activeTab.id ? "terminal-wrap" : "terminal-wrap hidden"}>
                      <TerminalView
                        sessionId={t.sessionId}
                        sessionStopped={t.sessionStopped}
                        active={t.id === activeTab.id}
                        interceptSessionSwitchKeys={userTabsOnly(tabs).length > 1}
                        onData={(b64) => TerminalInput(t.sessionId, b64)}
                        onResize={(c, r) => TerminalResize(t.sessionId, c, r)}
                        onSessionStopped={() => patchTab(t.id, { sessionStopped: true })}
                        onExitTab={() => void closeTab(t.id)}
                        onRestartSession={() => void reconnectTerminalTab(t.id)}
                        onSaveOutput={(text) => void saveTerminalToFile(t.title, text)}
                      />
                    </div>
                  ))}
                {tabs
                  .filter((t) => t.kind === "editor")
                  .map((t) => (
                    <EditorPane
                      key={t.id}
                      tab={t}
                      visible={t.id === activeTab.id}
                      setStatus={setStatus}
                      onTabPatch={patchTab}
                    />
                  ))}
              </div>
              {showFilePanelRail && (
                <button
                  type="button"
                  className="panel-rail panel-rail-right"
                  title="Mostrar panel SFTP"
                  aria-label="Mostrar panel SFTP"
                  onClick={() => patchPanelLayout({ filePanelCollapsed: false })}
                >
                  ‹
                </button>
              )}
              {showFilePanel && (
                <>
                  <PanelResizeHandle
                    label="Redimensionar panel SFTP"
                    onDelta={nudgeFilePanelWidth}
                    onDragEnd={flushWidths}
                  />
                  <div className="file-panel-shell" style={{ width: filePanelWidth }}>
                    <FilePanel
                      path={filePath}
                      entries={fileEntries}
                      onCollapse={() => patchPanelLayout({ filePanelCollapsed: true })}
                      onNavigate={(p) => void refreshFiles(activeTab.sessionId, p)}
                      onOpenFile={(p) => void openEditor(p)}
                      onUpload={async () => {
                        const locals = await PickOpenFiles();
                        if (!locals?.length) return;
                        await uploadLocals(activeTab.sessionId, locals, filePath, filePath);
                      }}
                      onUploadPaths={(locals, dest) => {
                        void uploadLocals(activeTab.sessionId, locals, dest, filePath);
                      }}
                      onDownload={async (remote) => {
                        const name = remote.split("/").pop() ?? "download";
                        const local = await PickSaveFile(name);
                        if (!local) return;
                        await SftpDownload(activeTab.sessionId, remote, local);
                        setStatus(`Descargado: ${local}`);
                      }}
                      onDownloadMany={(remotes) => {
                        void downloadManyToPickedDir(activeTab.sessionId, remotes);
                      }}
                      onNativeDrag={(items) => {
                        void startNativeDrag(activeTab.sessionId, items);
                      }}
                      onRefresh={() => void refreshFiles(activeTab.sessionId, filePath)}
                    />
                  </div>
                </>
              )}
            </>
          )}
        </div>
        {status && <footer className="status-bar">{status}</footer>}
      </main>
      {modalServer !== undefined && (
        <ServerModal
          initial={modalServer}
          folders={store.folders}
          mqttBrokers={store.mqttBrokers ?? []}
          onClose={() => setModalServer(undefined)}
          onSave={async (s) => {
            const port = s.kind === "mqtt" ? s.port || 0 : s.port || 22;
            await SaveServer(new config.ServerProfile({ ...s, port }));
            await refreshConfig();
            setModalServer(undefined);
          }}
        />
      )}
      {mqttBrokerModal !== undefined && (
        <MqttBrokerModal
          initial={mqttBrokerModal}
          onClose={() => setMqttBrokerModal(undefined)}
          onSave={async (b) => {
            await SaveMqttBroker(new config.MqttBroker({ ...b }));
            await refreshConfig();
            setMqttBrokerModal(undefined);
            setStatus("Broker MQTT guardado");
          }}
        />
      )}
      {vaultChangeOpen && (
        <VaultChangePassphraseModal
          error={vaultChangeError}
          onClose={() => {
            setVaultChangeOpen(false);
            setVaultChangeError("");
          }}
          onSubmit={async (current, next) => {
            setVaultChangeError("");
            try {
              await ChangeVaultPassphrase(current, next);
              setVaultChangeOpen(false);
              setStatus("Frase maestra actualizada");
            } catch (e) {
              setVaultChangeError(formatAppError(e));
            }
          }}
        />
      )}
      {connectingModal && connectingServer && (
        <ConnectingModal
          serverName={connectingServer.name}
          hostLine={serverConnectHostLine(connectingServer)}
          reconnect={connectingModal.reconnect}
          transport={isMqttServer(connectingServer) ? "mqtt" : "ssh"}
        />
      )}
      {connectError && (
        <ConnectErrorModal
          serverName={connectError.serverName}
          hostLine={connectError.hostLine}
          message={connectError.message}
          onClose={() => setConnectError(null)}
        />
      )}
      {passphrasePrompt && (
        <PassphraseModal
          serverName={store.servers.find((s) => s.id === passphrasePrompt.serverId)?.name ?? "servidor"}
          error={passphrasePrompt.error}
          onClose={() => {
            setPassphrasePrompt(null);
            setPendingReconnectTabId(null);
            setStatus("");
          }}
          onSubmit={(passphrase, rememberInProfile) => {
            const serverId = passphrasePrompt.serverId;
            const reconnectTab = pendingReconnectTabId;
            setPassphrasePrompt(null);
            setPendingReconnectTabId(null);
            void (async () => {
              if (rememberInProfile) {
                const s = store.servers.find((x) => x.id === serverId);
                if (s) {
                  await SaveServer(
                    new config.ServerProfile({
                      ...s,
                      passphrase,
                      storeKeyPassphrase: true,
                      authType: s.authType === "privateKey" ? "privateKeyWithPass" : s.authType,
                      port: s.port || 22,
                    }),
                  );
                  await refreshConfig();
                }
              }
              if (reconnectTab) {
                await reconnectTerminalTab(reconnectTab, passphrase);
              } else {
                await openSessionTab(serverId, false, passphrase);
              }
            })();
          }}
        />
      )}
      {trust?.unknownHost && (
        <HostTrustModal host={trust.unknownHost} onAccept={() => void onTrust()} onCancel={() => setTrust(null)} />
      )}
      {folderModalOpen && (
        <FolderNameModal
          onClose={() => setFolderModalOpen(false)}
          onSave={async (name) => {
            await SaveFolder(new config.Folder({ id: "", name, parentId: folderModalParentId }));
            await refreshConfig();
            setFolderModalOpen(false);
            setFolderModalParentId("");
          }}
        />
      )}
      {serverToDelete && (
        <ConfirmModal
          title="Eliminar servidor"
          message={`¿Eliminar la sesión «${serverToDelete.name}» (${serverToDelete.username}@${serverToDelete.host})? Esta acción no se puede deshacer.`}
          onClose={() => setServerToDelete(null)}
          onConfirm={() => {
            void (async () => {
              const id = serverToDelete.id;
              await DeleteServer(id);
              if (selectedServerId === id) setSelectedServerId(null);
              setServerToDelete(null);
              await refreshConfig();
            })();
          }}
        />
      )}
      {commandHistoryOpen && activeTab?.kind === "terminal" && (
        <CommandHistoryModal
          serverId={activeTab.serverId}
          serverName={activeTab.title}
          sessionId={activeTab.sessionId}
          onClose={() => setCommandHistoryOpen(false)}
        />
      )}
    </div>
  );
}

function EditorPane({
  tab,
  visible,
  setStatus,
  onTabPatch,
}: {
  tab: TabState;
  visible: boolean;
  setStatus: (s: string) => void;
  onTabPatch: (tabId: string, patch: Partial<TabState>) => void;
}) {
  const [content, setContent] = useState(tab.editorContent ?? "");
  const [loaded, setLoaded] = useState(tab.editorContent != null);

  useEffect(() => {
    if (!tab.remotePath || loaded) return;
    void ReadRemoteFile(tab.sessionId, tab.remotePath)
      .then((f) => {
        setContent(f.content);
        onTabPatch(tab.id, { modTime: f.modTime, editorContent: f.content });
        setLoaded(true);
      })
      .catch((e) => {
        setStatus(`Error al leer ${tab.remotePath}: ${formatAppError(e)}`);
        setLoaded(true);
      });
  }, [tab.remotePath, tab.sessionId, tab.id, loaded, onTabPatch, setStatus]);

  return (
    <div className={visible ? "editor-pane-host" : "editor-pane-host hidden"}>
      <EditorView
        path={tab.remotePath ?? ""}
        value={content}
        active={visible}
        onChange={setContent}
        onSave={async (text) => {
          if (!tab.remotePath) return;
          const expectMtime = tab.modTime ?? 0;
          setStatus("Guardando…");
          try {
            await WriteRemoteFile(tab.sessionId, tab.remotePath, text, expectMtime);
            const refreshed = await ReadRemoteFile(tab.sessionId, tab.remotePath);
            onTabPatch(tab.id, { modTime: refreshed.modTime });
            setContent(text);
            setStatus("Guardado en servidor");
          } catch (e) {
            const msg = formatAppError(e);
            setStatus(msg.startsWith("CONFLICT:") ? `${msg} — vuelve a abrir el archivo` : msg);
            throw e;
          }
        }}
      />
    </div>
  );
}
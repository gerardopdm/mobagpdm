/** Reenvío local (PuTTY «L»): localhost:localPort → destino vía SSH. */
export interface LocalTunnel {
  localPort: number;
  remoteHost: string;
  remotePort: number;
  bindAll?: boolean;
}

export type ServerKind = "ssh" | "mqtt";

export interface MqttBroker {
  id: string;
  name: string;
  host: string;
  port: number;
  tls: boolean;
  username?: string;
  password?: string;
  caCertPath?: string;
  clientCertPath?: string;
  clientKeyPath?: string;
  clientId?: string;
  topicPrefix?: string;
}

export interface ServerProfile {
  id: string;
  name: string;
  folderId: string;
  kind?: ServerKind;
  host: string;
  port: number;
  username: string;
  authType: "password" | "privateKey" | "privateKeyWithPass";
  password?: string;
  privateKeyPath?: string;
  passphrase?: string;
  /** Si es true, la passphrase de la llave se guarda cifrada con la frase maestra. */
  storeKeyPassphrase?: boolean;
  certPath?: string;
  tunnels?: LocalTunnel[];
  mqttBrokerId?: string;
  deviceId?: string;
  deviceSecret?: string;
}

export function isMqttServer(s: ServerProfile): boolean {
  return s.kind === "mqtt";
}

export interface Folder {
  id: string;
  name: string;
  parentId: string;
}

export interface StoreData {
  folders: Folder[];
  servers: ServerProfile[];
  mqttBrokers?: MqttBroker[];
}

export interface FileEntry {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  modTime: number;
}

export interface RemoteFile {
  path: string;
  content: string;
  size: number;
  modTime: number;
  permissions: string;
}

export interface ConnectResult {
  sessionId?: string;
  needsTrust?: boolean;
  needsPassphrase?: boolean;
  unknownHost?: {
    host: string;
    port: number;
    fingerprint: string;
    keyLine: string;
  };
  errorMessage?: string;
}

export type TabKind = "terminal" | "editor" | "agent-hub";

export const AGENT_HUB_TAB_ID = "tab-agent-hub";

export const AGENT_HUB_TAB: TabState = {
  id: AGENT_HUB_TAB_ID,
  kind: "agent-hub",
  title: "Agente",
  serverId: "",
  sessionId: "",
};

export interface TabState {
  id: string;
  kind: TabKind;
  title: string;
  serverId: string;
  sessionId: string;
  remotePath?: string;
  modTime?: number;
  /** Contenido cargado al abrir la pestaña (evita releer y condiciones de carrera). */
  editorContent?: string;
  /** SSH/shell finalizó; mostrar menú estilo MobaXterm en la terminal. */
  sessionStopped?: boolean;
}

export function formatAppError(e: unknown): string {
  if (e == null) return "Error desconocido";
  if (typeof e === "string") return e;
  if (e instanceof Error && e.message) return e.message;
  if (typeof e === "object" && "message" in e && typeof (e as { message: unknown }).message === "string") {
    return (e as { message: string }).message;
  }
  return String(e);
}
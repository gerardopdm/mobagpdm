export namespace agent {
	
	export class ActivityEvent {
	    id: string;
	    time: number;
	    source: string;
	    action: string;
	    serverId?: string;
	    serverName?: string;
	    detail: string;
	    status: string;
	    message?: string;
	    sessionId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ActivityEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.source = source["source"];
	        this.action = source["action"];
	        this.serverId = source["serverId"];
	        this.serverName = source["serverName"];
	        this.detail = source["detail"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.sessionId = source["sessionId"];
	    }
	}
	export class AgentTerminalEvent {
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
	
	    static createFrom(source: any = {}) {
	        return new AgentTerminalEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.source = source["source"];
	        this.serverName = source["serverName"];
	        this.user = source["user"];
	        this.host = source["host"];
	        this.command = source["command"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.exitCode = source["exitCode"];
	        this.text = source["text"];
	        this.activityId = source["activityId"];
	    }
	}

}

export namespace config {
	
	export class CommandHistoryEntry {
	    command: string;
	    count: number;
	    lastUsed: number;
	
	    static createFrom(source: any = {}) {
	        return new CommandHistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.count = source["count"];
	        this.lastUsed = source["lastUsed"];
	    }
	}
	export class Folder {
	    id: string;
	    name: string;
	    parentId: string;
	
	    static createFrom(source: any = {}) {
	        return new Folder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	    }
	}
	export class LocalTunnel {
	    localPort: number;
	    remoteHost: string;
	    remotePort: number;
	    bindAll?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LocalTunnel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.localPort = source["localPort"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	        this.bindAll = source["bindAll"];
	    }
	}
	export class MqttBroker {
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
	
	    static createFrom(source: any = {}) {
	        return new MqttBroker(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.tls = source["tls"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.caCertPath = source["caCertPath"];
	        this.clientCertPath = source["clientCertPath"];
	        this.clientKeyPath = source["clientKeyPath"];
	        this.clientId = source["clientId"];
	        this.topicPrefix = source["topicPrefix"];
	    }
	}
	export class ServerProfile {
	    id: string;
	    name: string;
	    folderId: string;
	    kind?: string;
	    host: string;
	    port: number;
	    username: string;
	    authType: string;
	    password?: string;
	    privateKeyPath?: string;
	    passphrase?: string;
	    storeKeyPassphrase?: boolean;
	    certPath?: string;
	    tunnels?: LocalTunnel[];
	    mqttBrokerId?: string;
	    deviceId?: string;
	    deviceSecret?: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.folderId = source["folderId"];
	        this.kind = source["kind"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.authType = source["authType"];
	        this.password = source["password"];
	        this.privateKeyPath = source["privateKeyPath"];
	        this.passphrase = source["passphrase"];
	        this.storeKeyPassphrase = source["storeKeyPassphrase"];
	        this.certPath = source["certPath"];
	        this.tunnels = this.convertValues(source["tunnels"], LocalTunnel);
	        this.mqttBrokerId = source["mqttBrokerId"];
	        this.deviceId = source["deviceId"];
	        this.deviceSecret = source["deviceSecret"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StoreData {
	    folders: Folder[];
	    servers: ServerProfile[];
	    mqttBrokers?: MqttBroker[];
	
	    static createFrom(source: any = {}) {
	        return new StoreData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folders = this.convertValues(source["folders"], Folder);
	        this.servers = this.convertValues(source["servers"], ServerProfile);
	        this.mqttBrokers = this.convertValues(source["mqttBrokers"], MqttBroker);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VaultStatus {
	    needsSetup: boolean;
	    locked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new VaultStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.needsSetup = source["needsSetup"];
	        this.locked = source["locked"];
	    }
	}

}

export namespace main {
	
	export class AgentInfo {
	    enabled: boolean;
	    addr: string;
	    port: number;
	    token: string;
	    mcpCommand: string;
	    cliHint: string;
	    bitacoraDir: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.addr = source["addr"];
	        this.port = source["port"];
	        this.token = source["token"];
	        this.mcpCommand = source["mcpCommand"];
	        this.cliHint = source["cliHint"];
	        this.bitacoraDir = source["bitacoraDir"];
	    }
	}
	export class BitacoraRow {
	    time: string;
	    source: string;
	    action: string;
	    status: string;
	    serverId?: string;
	    serverName?: string;
	    host?: string;
	    user?: string;
	    sessionId?: string;
	    activityId?: string;
	    detail?: string;
	    message?: string;
	    command?: string;
	    exitCode?: number;
	    stdout?: string;
	    stderr?: string;
	    bytes?: number;
	    truncated?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BitacoraRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.source = source["source"];
	        this.action = source["action"];
	        this.status = source["status"];
	        this.serverId = source["serverId"];
	        this.serverName = source["serverName"];
	        this.host = source["host"];
	        this.user = source["user"];
	        this.sessionId = source["sessionId"];
	        this.activityId = source["activityId"];
	        this.detail = source["detail"];
	        this.message = source["message"];
	        this.command = source["command"];
	        this.exitCode = source["exitCode"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.bytes = source["bytes"];
	        this.truncated = source["truncated"];
	    }
	}
	export class UnknownHostPayload {
	    host: string;
	    port: number;
	    fingerprint: string;
	    keyLine: string;
	
	    static createFrom(source: any = {}) {
	        return new UnknownHostPayload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.fingerprint = source["fingerprint"];
	        this.keyLine = source["keyLine"];
	    }
	}
	export class ConnectResult {
	    sessionId?: string;
	    unknownHost?: UnknownHostPayload;
	    needsTrust: boolean;
	    needsPassphrase: boolean;
	    errorMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.unknownHost = this.convertValues(source["unknownHost"], UnknownHostPayload);
	        this.needsTrust = source["needsTrust"];
	        this.needsPassphrase = source["needsPassphrase"];
	        this.errorMessage = source["errorMessage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sshclient {
	
	export class FileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    modTime: number;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}
	export class RemoteFile {
	    path: string;
	    content: string;
	    size: number;
	    modTime: number;
	    permissions: string;
	
	    static createFrom(source: any = {}) {
	        return new RemoteFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.content = source["content"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	        this.permissions = source["permissions"];
	    }
	}

}


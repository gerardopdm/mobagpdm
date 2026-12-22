import { useEffect, useMemo, useState } from "react";
import { PickCertFile, PickPrivateKeyFile } from "../../wailsjs/go/main/App";
import { folderOptionsTree } from "../folderUtils";
import type { Folder, LocalTunnel, MqttBroker, ServerKind, ServerProfile } from "../types";
import { isMqttServer } from "../types";
import { ModalBackdrop } from "./ModalBackdrop";

const AWS_USERS = [
  { label: "Amazon Linux / RHEL", user: "ec2-user" },
  { label: "Ubuntu", user: "ubuntu" },
  { label: "Debian", user: "admin" },
  { label: "CentOS", user: "centos" },
  { label: "Fedora", user: "fedora" },
  { label: "Bitnami", user: "bitnami" },
] as const;

const emptySsh: ServerProfile = {
  id: "",
  name: "",
  folderId: "",
  kind: "ssh",
  host: "",
  port: 22,
  username: "ec2-user",
  authType: "privateKey",
};

const emptyMqtt: ServerProfile = {
  id: "",
  name: "",
  folderId: "",
  kind: "mqtt",
  host: "",
  port: 0,
  username: "pi",
  authType: "password",
  mqttBrokerId: "",
  deviceId: "",
  deviceSecret: "",
};

function keyHint(path?: string) {
  if (!path) return "Soporta .pem (AWS/OpenSSH) y .ppk (PuTTY)";
  const lower = path.toLowerCase();
  if (lower.endsWith(".ppk")) return "Formato PuTTY (.ppk); usa passphrase si está cifrada.";
  if (lower.endsWith(".pem")) return "Formato habitual en EC2 (.pem).";
  return "PEM, OpenSSH o PPK";
}

export function ServerModal({
  initial,
  folders,
  mqttBrokers,
  onClose,
  onSave,
}: {
  initial: ServerProfile | null;
  folders: Folder[];
  mqttBrokers: MqttBroker[];
  onClose: () => void;
  onSave: (s: ServerProfile) => void | Promise<void>;
}) {
  const [form, setForm] = useState<ServerProfile>(() => {
    if (!initial) return { ...emptySsh, tunnels: [] };
    const storeKeyPassphrase =
      !!initial.storeKeyPassphrase || initial.authType === "privateKeyWithPass" || !!initial.passphrase;
    return {
      ...initial,
      kind: initial.kind ?? (isMqttServer(initial) ? "mqtt" : "ssh"),
      port: initial.port || (initial.kind === "mqtt" ? 0 : 22),
      tunnels: initial.tunnels ? [...initial.tunnels] : [],
      storeKeyPassphrase,
    };
  });
  const isMqtt = form.kind === "mqtt";
  const [error, setError] = useState("");

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const keyHelp = useMemo(() => keyHint(form.privateKeyPath), [form.privateKeyPath]);

  const [saving, setSaving] = useState(false);

  const updateTunnel = (index: number, patch: Partial<LocalTunnel>) => {
    setForm((f) => {
      const list = [...(f.tunnels ?? [])];
      list[index] = { ...list[index], ...patch };
      return { ...f, tunnels: list };
    });
  };

  const removeTunnel = (index: number) => {
    setForm((f) => ({ ...f, tunnels: (f.tunnels ?? []).filter((_, i) => i !== index) }));
  };

  const submit = () => {
    if (saving) return;
    if (!form.name.trim()) {
      setError("El nombre es obligatorio.");
      return;
    }
    if (isMqtt) {
      if (!form.mqttBrokerId) {
        setError("Elige un broker MQTT.");
        return;
      }
      if (!form.deviceId?.trim() || !form.deviceSecret?.trim()) {
        setError("Device ID y secreto compartido son obligatorios.");
        return;
      }
      if (!form.username.trim()) {
        setError("Indica el usuario de shell en el dispositivo.");
        return;
      }
    } else {
      if (!form.host.trim() || !form.username.trim()) {
        setError("Host y usuario son obligatorios.");
        return;
      }
      if (form.authType !== "password" && !form.privateKeyPath?.trim()) {
        setError("Indica la ruta de la llave privada (.pem o .ppk).");
        return;
      }
      const rememberPass = !!(form.storeKeyPassphrase || form.authType === "privateKeyWithPass");
      if (rememberPass && !form.passphrase?.trim()) {
        setError("Indica la passphrase de la llave o desmarca «Recordar passphrase».");
        return;
      }
    }
    let tunnels: LocalTunnel[] | undefined;
    if (!isMqtt) {
      try {
        tunnels = normalizeTunnelsForSave(form.tunnels);
      } catch (e) {
        setError(String(e));
        return;
      }
    }
    setError("");
    setSaving(true);
    void Promise.resolve(
      onSave({
        ...form,
        kind: isMqtt ? "mqtt" : "ssh",
        name: form.name.trim(),
        host: isMqtt ? "" : form.host.trim(),
        username: form.username.trim(),
        deviceId: form.deviceId?.trim(),
        deviceSecret: form.deviceSecret,
        storeKeyPassphrase: isMqtt ? false : !!(form.storeKeyPassphrase || form.authType === "privateKeyWithPass"),
        tunnels: isMqtt ? undefined : tunnels,
      }),
    )
      .catch((e) => setError(String(e)))
      .finally(() => setSaving(false));
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div className="modal modal-scroll" onMouseDown={(e) => e.stopPropagation()}>
        <header className="modal-header">
          <h2>{initial?.id ? "Editar servidor" : "Nuevo servidor"}</h2>
          <button type="button" className="icon-btn modal-x" onClick={onClose} title="Cerrar">
            ×
          </button>
        </header>

        <section className="form-section">
          <h3>Conexión</h3>
          <label>
            Tipo de sesión
            <select
              value={form.kind ?? "ssh"}
              onChange={(e) => {
                const kind = e.target.value as ServerKind;
                if (kind === "mqtt") {
                  setForm((f) => ({
                    ...emptyMqtt,
                    id: f.id,
                    name: f.name,
                    folderId: f.folderId,
                    mqttBrokerId: mqttBrokers[0]?.id ?? "",
                  }));
                } else {
                  setForm((f) => ({
                    ...emptySsh,
                    id: f.id,
                    name: f.name,
                    folderId: f.folderId,
                    tunnels: f.tunnels ?? [],
                  }));
                }
              }}
            >
              <option value="ssh">SSH (host directo)</option>
              <option value="mqtt">MQTT (agente en Raspberry / Linux)</option>
            </select>
          </label>
          <label>
            Nombre
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="AWS prod" />
          </label>
          {isMqtt ? (
            <>
              <label>
                Broker MQTT
                <select
                  value={form.mqttBrokerId ?? ""}
                  onChange={(e) => setForm({ ...form, mqttBrokerId: e.target.value })}
                >
                  <option value="">(elige uno)</option>
                  {mqttBrokers.map((b) => (
                    <option key={b.id} value={b.id}>
                      {b.name}
                    </option>
                  ))}
                </select>
              </label>
              {mqttBrokers.length === 0 && (
                <p className="muted">Añade un broker MQTT desde el panel lateral antes de guardar.</p>
              )}
              <label>
                Device ID (del agente)
                <input
                  value={form.deviceId ?? ""}
                  onChange={(e) => setForm({ ...form, deviceId: e.target.value })}
                  placeholder="rpi-… desde --show-device-id"
                />
              </label>
              <label>
                Secreto compartido
                <input
                  type="password"
                  value={form.deviceSecret ?? ""}
                  onChange={(e) => setForm({ ...form, deviceSecret: e.target.value })}
                />
              </label>
              <label>
                Usuario shell remoto
                <input value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
              </label>
            </>
          ) : (
            <>
              <div className="form-row">
                <label className="grow">
                  Host
                  <input
                    value={form.host}
                    onChange={(e) => setForm({ ...form, host: e.target.value })}
                    placeholder="ec2-xx.compute.amazonaws.com o IP"
                  />
                </label>
                <label className="port-field">
                  Puerto
                  <input
                    type="number"
                    value={form.port}
                    onChange={(e) => setForm({ ...form, port: Number(e.target.value) || 22 })}
                  />
                </label>
              </div>
              <label>
                Usuario
                <input value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
              </label>
              <AwsPresets onPick={(user) => setForm((f) => ({ ...f, username: user }))} />
            </>
          )}
          <label>
            Carpeta
            <select value={form.folderId} onChange={(e) => setForm({ ...form, folderId: e.target.value })}>
              <option value="">(ninguna)</option>
              {folderOptionsTree(folders).map((f) => (
                <option key={f.id} value={f.id}>
                  {f.label}
                </option>
              ))}
            </select>
          </label>
        </section>

        {!isMqtt && (
        <section className="form-section">
          <h3>Autenticación</h3>
          <label>
            Método
            <select
              value={form.authType}
              onChange={(e) => {
                const authType = e.target.value as ServerProfile["authType"];
                setForm((f) => ({
                  ...f,
                  authType,
                  storeKeyPassphrase: authType === "privateKeyWithPass" ? true : f.storeKeyPassphrase,
                  passphrase: authType === "password" ? "" : f.passphrase,
                }));
              }}
            >
              <option value="privateKey">Llave privada (.pem / .ppk)</option>
              <option value="privateKeyWithPass">Llave cifrada + passphrase (guardada)</option>
              <option value="password">Contraseña</option>
            </select>
          </label>
          {form.authType === "password" && (
            <label>
              Contraseña
              <input
                type="password"
                value={form.password ?? ""}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
              />
            </label>
          )}
          {form.authType !== "password" && (
            <>
              <label>
                Archivo de llave
                <div className="row">
                  <input
                    value={form.privateKeyPath ?? ""}
                    onChange={(e) => setForm({ ...form, privateKeyPath: e.target.value })}
                    placeholder="C:\Users\...\mi-key.pem"
                  />
                  <button
                    type="button"
                    title="Buscar archivo"
                    onClick={async () => {
                      const p = await PickPrivateKeyFile();
                      if (p) {
                        setForm((f) => ({
                          ...f,
                          privateKeyPath: p,
                          authType: f.authType === "password" ? "privateKey" : f.authType,
                        }));
                      }
                    }}
                  >
                    Examinar
                  </button>
                </div>
                <span className="field-hint">{keyHelp}</span>
              </label>
              <label className="checkbox-row">
                <input
                  type="checkbox"
                  checked={!!(form.storeKeyPassphrase || form.authType === "privateKeyWithPass")}
                  onChange={(e) => {
                    const on = e.target.checked;
                    setForm((f) => ({
                      ...f,
                      storeKeyPassphrase: on,
                      authType:
                        on && f.authType === "privateKey"
                          ? "privateKeyWithPass"
                          : !on && f.authType === "privateKeyWithPass"
                            ? "privateKey"
                            : f.authType,
                      passphrase: on ? f.passphrase : "",
                    }));
                  }}
                />
                Recordar passphrase de la llave (cifrada con la frase maestra)
              </label>
              {(form.storeKeyPassphrase || form.authType === "privateKeyWithPass") && (
                <label>
                  Passphrase de la llave
                  <input
                    type="password"
                    value={form.passphrase ?? ""}
                    onChange={(e) => setForm({ ...form, passphrase: e.target.value })}
                    placeholder=".ppk / .pem cifrados"
                    autoComplete="off"
                  />
                </label>
              )}
              <label>
                Certificado OpenSSH (opcional)
                <div className="row">
                  <input
                    value={form.certPath ?? ""}
                    onChange={(e) => setForm({ ...form, certPath: e.target.value })}
                  />
                  <button
                    type="button"
                    onClick={async () => {
                      const p = await PickCertFile();
                      if (p) setForm((f) => ({ ...f, certPath: p }));
                    }}
                  >
                    Examinar
                  </button>
                </div>
              </label>
            </>
          )}
        </section>
        )}

        {!isMqtt && (
        <section className="form-section">
          <h3>Túneles locales</h3>
          <p className="field-hint">
            Estilo PuTTY (L): al abrir la sesión, un puerto en esta PC se reenvía al destino a través del servidor SSH
            (p. ej. 3307 → RDS:3306).
          </p>
          {(form.tunnels ?? []).map((t, idx) => (
            <div key={idx} className="tunnel-row">
              <label className="tunnel-port">
                Puerto local
                <input
                  type="number"
                  value={t.localPort || ""}
                  onChange={(e) => updateTunnel(idx, { localPort: Number(e.target.value) || 0 })}
                  placeholder="3307"
                />
              </label>
              <label className="grow">
                Destino (host)
                <input
                  value={t.remoteHost}
                  onChange={(e) => updateTunnel(idx, { remoteHost: e.target.value })}
                  placeholder="mi-db.rds.amazonaws.com"
                />
              </label>
              <label className="tunnel-port">
                Puerto
                <input
                  type="number"
                  value={t.remotePort || ""}
                  onChange={(e) => updateTunnel(idx, { remotePort: Number(e.target.value) || 0 })}
                  placeholder="3306"
                />
              </label>
              <label className="tunnel-bind" title="Equivalente a «Local ports accept connections from other hosts»">
                <input
                  type="checkbox"
                  checked={!!t.bindAll}
                  onChange={(e) => updateTunnel(idx, { bindAll: e.target.checked })}
                />
                LAN
              </label>
              <button type="button" className="tunnel-remove" title="Quitar" onClick={() => removeTunnel(idx)}>
                ×
              </button>
            </div>
          ))}
          <button
            type="button"
            className="tunnel-add"
            onClick={() => setForm((f) => ({ ...f, tunnels: [...(f.tunnels ?? []), defaultTunnel()] }))}
          >
            + Añadir túnel
          </button>
        </section>
        )}

        {error && <p className="form-error">{error}</p>}

        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="primary" onClick={submit} disabled={saving}>
            {saving ? "Guardando…" : "Guardar"}
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}

function defaultTunnel(): LocalTunnel {
  return { localPort: 0, remoteHost: "", remotePort: 3306 };
}

function tunnelIsEmpty(t: LocalTunnel): boolean {
  return !t.localPort && !t.remoteHost.trim() && !t.remotePort;
}

function normalizeTunnelsForSave(tunnels?: LocalTunnel[]): LocalTunnel[] | undefined {
  const list = (tunnels ?? []).filter((t) => !tunnelIsEmpty(t));
  if (list.length === 0) return undefined;
  const ports = new Set<number>();
  for (const t of list) {
    if (t.localPort < 1 || t.localPort > 65535) {
      throw new Error(`Puerto local inválido (${t.localPort || "vacío"}).`);
    }
    if (!t.remoteHost.trim()) {
      throw new Error(`Indica el host de destino para el túnel local ${t.localPort}.`);
    }
    if (t.remotePort < 1 || t.remotePort > 65535) {
      throw new Error(`Puerto remoto inválido en el túnel local ${t.localPort}.`);
    }
    if (ports.has(t.localPort)) {
      throw new Error(`Puerto local ${t.localPort} duplicado.`);
    }
    ports.add(t.localPort);
  }
  return list.map((t) => ({
    localPort: t.localPort,
    remoteHost: t.remoteHost.trim(),
    remotePort: t.remotePort,
    ...(t.bindAll ? { bindAll: true } : {}),
  }));
}

function AwsPresets({ onPick }: { onPick: (user: string) => void }) {
  return (
    <div className="aws-presets">
      <span className="aws-presets-label">Usuarios EC2:</span>
      {AWS_USERS.map((item) => (
        <button key={item.user} type="button" className="chip" title={item.label} onClick={() => onPick(item.user)}>
          {item.user}
        </button>
      ))}
    </div>
  );
}
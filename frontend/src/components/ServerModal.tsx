import { useEffect, useMemo, useState } from "react";
import { PickCertFile, PickPrivateKeyFile } from "../../wailsjs/go/main/App";
import type { Folder, ServerProfile } from "../types";
import { ModalBackdrop } from "./ModalBackdrop";

const AWS_USERS = [
  { label: "Amazon Linux / RHEL", user: "ec2-user" },
  { label: "Ubuntu", user: "ubuntu" },
  { label: "Debian", user: "admin" },
  { label: "CentOS", user: "centos" },
  { label: "Fedora", user: "fedora" },
  { label: "Bitnami", user: "bitnami" },
] as const;

const empty: ServerProfile = {
  id: "",
  name: "",
  folderId: "",
  host: "",
  port: 22,
  username: "ec2-user",
  authType: "privateKey",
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
  onClose,
  onSave,
}: {
  initial: ServerProfile | null;
  folders: Folder[];
  onClose: () => void;
  onSave: (s: ServerProfile) => void;
}) {
  const [form, setForm] = useState<ServerProfile>(initial ? { ...initial, port: initial.port || 22 } : { ...empty });
  const [error, setError] = useState("");

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const keyHelp = useMemo(() => keyHint(form.privateKeyPath), [form.privateKeyPath]);

  const submit = () => {
    if (!form.name.trim() || !form.host.trim() || !form.username.trim()) {
      setError("Nombre, host y usuario son obligatorios.");
      return;
    }
    if (form.authType !== "password" && !form.privateKeyPath?.trim()) {
      setError("Indica la ruta de la llave privada (.pem o .ppk).");
      return;
    }
    setError("");
    onSave({ ...form, name: form.name.trim(), host: form.host.trim(), username: form.username.trim() });
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div className="modal modal-scroll" onMouseDown={(e) => e.stopPropagation()}>
        <header className="modal-header">
          <h2>{initial ? "Editar servidor" : "Nuevo servidor"}</h2>
          <button type="button" className="icon-btn modal-x" onClick={onClose} title="Cerrar">
            ×
          </button>
        </header>

        <section className="form-section">
          <h3>Conexión</h3>
          <label>
            Nombre
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="AWS prod" />
          </label>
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
          <label>
            Carpeta
            <select value={form.folderId} onChange={(e) => setForm({ ...form, folderId: e.target.value })}>
              <option value="">(ninguna)</option>
              {folders.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </label>
        </section>

        <section className="form-section">
          <h3>Autenticación</h3>
          <label>
            Método
            <select
              value={form.authType}
              onChange={(e) => setForm({ ...form, authType: e.target.value as ServerProfile["authType"] })}
            >
              <option value="privateKey">Llave privada (.pem / .ppk)</option>
              <option value="privateKeyWithPass">Llave cifrada + passphrase</option>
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
              {form.authType === "privateKeyWithPass" && (
                <label>
                  Passphrase
                  <input
                    type="password"
                    value={form.passphrase ?? ""}
                    onChange={(e) => setForm({ ...form, passphrase: e.target.value })}
                    placeholder="Obligatoria para .ppk cifrado"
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

        {error && <p className="form-error">{error}</p>}

        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="primary" onClick={submit}>
            Guardar
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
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
import { useEffect, useState } from "react";
import { TestMqttBroker } from "../../wailsjs/go/main/App";
import type { MqttBroker } from "../types";
import { formatAppError } from "../types";
import { ModalBackdrop } from "./ModalBackdrop";

const empty: MqttBroker = {
  id: "",
  name: "",
  host: "",
  port: 8883,
  tls: true,
  topicPrefix: "mobagpdm/v1",
  clientId: "mobagpdm-pc",
};

export function MqttBrokerModal({
  initial,
  onClose,
  onSave,
}: {
  initial: MqttBroker | null;
  onClose: () => void;
  onSave: (b: MqttBroker) => void | Promise<void>;
}) {
  const [form, setForm] = useState<MqttBroker>(() => (initial ? { ...initial } : { ...empty }));
  const [error, setError] = useState("");
  const [testing, setTesting] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const submit = () => {
    if (saving) return;
    if (!form.name.trim() || !form.host.trim()) {
      setError("Nombre y host son obligatorios.");
      return;
    }
    setError("");
    setSaving(true);
    void Promise.resolve(
      onSave({
        ...form,
        name: form.name.trim(),
        host: form.host.trim(),
        port: form.port || (form.tls ? 8883 : 1883),
        topicPrefix: form.topicPrefix?.trim() || "mobagpdm/v1",
      }),
    )
      .catch((e) => setError(formatAppError(e)))
      .finally(() => setSaving(false));
  };

  const test = async () => {
    if (!form.id) {
      setError("Guarda el broker antes de probar, o usa «Guardar» primero.");
      return;
    }
    setTesting(true);
    setError("");
    try {
      await TestMqttBroker(form.id, "", "");
      setError("Conexión al broker OK.");
    } catch (e) {
      setError(formatAppError(e));
    } finally {
      setTesting(false);
    }
  };

  return (
    <ModalBackdrop onClose={onClose}>
      <div className="modal modal-scroll" onMouseDown={(e) => e.stopPropagation()}>
        <header className="modal-header">
          <h2>{initial?.id ? "Editar broker MQTT" : "Nuevo broker MQTT"}</h2>
          <button type="button" className="icon-btn modal-x" onClick={onClose} title="Cerrar">
            ×
          </button>
        </header>
        <section className="form-section">
          <label>
            Nombre
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </label>
          <div className="form-row">
            <label className="grow">
              Host
              <input value={form.host} onChange={(e) => setForm({ ...form, host: e.target.value })} />
            </label>
            <label className="port-field">
              Puerto
              <input
                type="number"
                value={form.port}
                onChange={(e) => setForm({ ...form, port: Number(e.target.value) || 8883 })}
              />
            </label>
          </div>
          <label className="checkbox-row">
            <input
              type="checkbox"
              checked={!!form.tls}
              onChange={(e) => setForm({ ...form, tls: e.target.checked })}
            />
            Usar TLS
          </label>
          <label>
            Usuario (opcional)
            <input value={form.username ?? ""} onChange={(e) => setForm({ ...form, username: e.target.value })} />
          </label>
          <label>
            Contraseña (opcional)
            <input
              type="password"
              value={form.password ?? ""}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
            />
          </label>
          <label>
            Prefijo de temas
            <input
              value={form.topicPrefix ?? "mobagpdm/v1"}
              onChange={(e) => setForm({ ...form, topicPrefix: e.target.value })}
            />
          </label>
          <label>
            Client ID (prefijo PC)
            <input value={form.clientId ?? ""} onChange={(e) => setForm({ ...form, clientId: e.target.value })} />
          </label>
        </section>
        {error && <p className="form-error">{error}</p>}
        <div className="modal-actions">
          {form.id ? (
            <button type="button" className="secondary" disabled={testing} onClick={() => void test()}>
              {testing ? "Probando…" : "Probar broker"}
            </button>
          ) : null}
          <button type="button" className="secondary" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" onClick={submit} disabled={saving}>
            {saving ? "Guardando…" : "Guardar"}
          </button>
        </div>
      </div>
    </ModalBackdrop>
  );
}
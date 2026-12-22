import type { MqttBroker } from "../types";

export function MqttBrokersPanel({
  brokers,
  onAdd,
  onEdit,
  onDelete,
}: {
  brokers: MqttBroker[];
  onAdd: () => void;
  onEdit: (b: MqttBroker) => void;
  onDelete: (id: string) => void;
}) {
  return (
    <div className="mqtt-brokers-panel">
      <BrokersToolbar onAdd={onAdd} />
      {brokers.length === 0 ? (
        <p className="muted mqtt-brokers-empty">No hay brokers MQTT. Añade uno para sesiones vía agente.</p>
      ) : (
        <ul className="mqtt-broker-list">
          {brokers.map((b) => (
            <li key={b.id} className="mqtt-broker-item">
              <button type="button" className="mqtt-broker-name" onClick={() => onEdit(b)}>
                <span className="mqtt-badge">MQTT</span>
                {b.name}
                <span className="muted mqtt-broker-host">
                  {b.host}:{b.port || (b.tls ? 8883 : 1883)}
                </span>
              </button>
              <button type="button" className="icon-btn" title="Eliminar" onClick={() => onDelete(b.id)}>
                ×
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function BrokersToolbar({ onAdd }: { onAdd: () => void }) {
  return (
    <div className="mqtt-brokers-toolbar">
      <span className="sidebar-toolbar-title">Brokers MQTT</span>
      <button type="button" onClick={onAdd} title="Nuevo broker MQTT">
        +
      </button>
    </div>
  );
}
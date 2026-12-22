#!/usr/bin/env bash
# Instalación desatendida del agente MQTT MobagPDM (Raspberry Pi / Debian).
# Requisito: el contenido de cmd/mobagpdm-pi-agent/ ya debe estar en INSTALL_DIR.
set -euo pipefail

INSTALL_DIR="${MOBAGPDM_INSTALL_DIR:-/opt/mobagpdm-agent}"
CONFIG_PATH="${MOBAGPDM_AGENT_CONFIG:-/etc/mobagpdm/agent.json}"
AGENT_USER="${MOBAGPDM_AGENT_USER:-pi}"
UNIT_PATH="/etc/systemd/system/mobagpdm-agent.service"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Ejecuta como root: sudo bash install.sh" >&2
  exit 1
fi

if [[ ! -f "$INSTALL_DIR/requirements.txt" ]] || [[ ! -d "$INSTALL_DIR/mobagpdm_pi_agent" ]]; then
  echo "Faltan archivos en $INSTALL_DIR (requirements.txt y mobagpdm_pi_agent/). Copia el paquete antes de instalar." >&2
  exit 1
fi

if ! command -v python3 >/dev/null; then
  echo "Instala Python 3 (p. ej. apt install -y python3 python3-venv python3-pip)" >&2
  exit 1
fi

id "$AGENT_USER" >/dev/null 2>&1 || { echo "Usuario inexistente: $AGENT_USER" >&2; exit 1; }

chown -R "$AGENT_USER:$AGENT_USER" "$INSTALL_DIR"

if [[ ! -d "$INSTALL_DIR/venv" ]]; then
  sudo -u "$AGENT_USER" python3 -m venv "$INSTALL_DIR/venv"
fi
sudo -u "$AGENT_USER" "$INSTALL_DIR/venv/bin/pip" install -q --upgrade pip
sudo -u "$AGENT_USER" "$INSTALL_DIR/venv/bin/pip" install -q -r "$INSTALL_DIR/requirements.txt"

mkdir -p "$(dirname "$CONFIG_PATH")"

write_config_from_env() {
  export MOBAGPDM_DEVICE_SECRET="${MOBAGPDM_DEVICE_SECRET:?MOBAGPDM_DEVICE_SECRET requerido}"
  export MOBAGPDM_BROKER_HOST="${MOBAGPDM_BROKER_HOST:?MOBAGPDM_BROKER_HOST requerido}"
  export MOBAGPDM_BROKER_PORT="${MOBAGPDM_BROKER_PORT:-1883}"
  export MOBAGPDM_BROKER_TLS="${MOBAGPDM_BROKER_TLS:-false}"
  export MOBAGPDM_BROKER_USER="${MOBAGPDM_BROKER_USER:-}"
  export MOBAGPDM_BROKER_PASSWORD="${MOBAGPDM_BROKER_PASSWORD:-}"
  export MOBAGPDM_TOPIC_PREFIX="${MOBAGPDM_TOPIC_PREFIX:-mobagpdm/v1}"
  export MOBAGPDM_DEVICE_ID="${MOBAGPDM_DEVICE_ID:-}"
  export MOBAGPDM_CONFIG_OUT="$CONFIG_PATH"

  python3 - <<'PY'
import json, os, pathlib
path = pathlib.Path(os.environ["MOBAGPDM_CONFIG_OUT"])
tls = os.environ.get("MOBAGPDM_BROKER_TLS", "false").lower() in ("1", "true", "yes")
cfg = {
    "deviceSecret": os.environ["MOBAGPDM_DEVICE_SECRET"],
    "deviceId": os.environ.get("MOBAGPDM_DEVICE_ID", ""),
    "broker": {
        "host": os.environ["MOBAGPDM_BROKER_HOST"],
        "port": int(os.environ.get("MOBAGPDM_BROKER_PORT", "1883")),
        "tls": tls,
        "username": os.environ.get("MOBAGPDM_BROKER_USER", ""),
        "password": os.environ.get("MOBAGPDM_BROKER_PASSWORD", ""),
        "topicPrefix": os.environ.get("MOBAGPDM_TOPIC_PREFIX", "mobagpdm/v1"),
    },
}
path.write_text(json.dumps(cfg, indent=2) + "\n", encoding="utf-8")
PY
  chmod 640 "$CONFIG_PATH"
  chown root:"$AGENT_USER" "$CONFIG_PATH"
}

if [[ -n "${MOBAGPDM_AGENT_CONFIG_SRC:-}" ]]; then
  install -m 640 -o root -g "$AGENT_USER" "$MOBAGPDM_AGENT_CONFIG_SRC" "$CONFIG_PATH"
elif [[ -n "${MOBAGPDM_WRITE_CONFIG:-}" ]] || [[ ! -f "$CONFIG_PATH" ]]; then
  if [[ -z "${MOBAGPDM_BROKER_HOST:-}" ]] || [[ -z "${MOBAGPDM_DEVICE_SECRET:-}" ]]; then
    if [[ ! -f "$CONFIG_PATH" ]]; then
      echo "Define MOBAGPDM_BROKER_HOST y MOBAGPDM_DEVICE_SECRET, o coloca agent.json en $CONFIG_PATH" >&2
      exit 1
    fi
  else
    write_config_from_env
  fi
fi

if [[ ! -f "$CONFIG_PATH" ]]; then
  echo "No hay configuración en $CONFIG_PATH" >&2
  exit 1
fi

cat >"$UNIT_PATH" <<EOF
[Unit]
Description=MobagPDM MQTT Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$AGENT_USER
WorkingDirectory=$INSTALL_DIR
Environment=MOBAGPDM_AGENT_CONFIG=$CONFIG_PATH
ExecStart=$INSTALL_DIR/venv/bin/python -m mobagpdm_pi_agent --config $CONFIG_PATH
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable mobagpdm-agent.service
systemctl restart mobagpdm-agent.service

sleep 2
if ! systemctl is-active --quiet mobagpdm-agent.service; then
  journalctl -u mobagpdm-agent -n 20 --no-pager >&2 || true
  exit 1
fi

DEVICE_ID="$(sudo -u "$AGENT_USER" bash -lc "cd '$INSTALL_DIR' && '$INSTALL_DIR/venv/bin/python' -m mobagpdm_pi_agent --config '$CONFIG_PATH' --show-device-id")"
echo "OK mobagpdm-agent activo"
echo "device_id=$DEVICE_ID"
echo "Configura en MobagPDM un servidor MQTT con ese deviceId y el mismo deviceSecret."
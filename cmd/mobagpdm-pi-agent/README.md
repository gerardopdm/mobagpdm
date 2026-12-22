# Agente MQTT MobagPDM (Raspberry Pi / Linux)

Conecta el dispositivo a un broker MQTT y atiende terminal y archivos para MobagPDM.

## Qué necesitas en MobagPDM (PC)

1. **Broker MQTT** (host, puerto, usuario, prefijo de temas, p. ej. `mobagpdm/v1`).
2. **Servidor tipo MQTT** con:
   - el mismo **broker**;
   - **deviceSecret** idéntico al de la Pi;
   - **deviceId** = el que imprime el agente (`rpi-…` con método `hardware`), salvo que fijes uno en JSON.

## Instalación desatendida (recomendada)

Pensada para Raspberrys donde solo puedes **lanzar comandos remotos** (sin `nano`, sin sesión interactiva).

### Paso A — Subir el paquete (una vez por imagen o por actualización)

Desde tu PC, con el repo MobagPDM:

```powershell
scp -r cmd\mobagpdm-pi-agent\* pi@IP_DE_LA_PI:/opt/mobagpdm-agent/
```

En Linux/macOS:

```bash
scp -r cmd/mobagpdm-pi-agent/* pi@IP_DE_LA_PI:/opt/mobagpdm-agent/
```

Crea la carpeta en la Pi si no existe (comando remoto):

```bash
sudo mkdir -p /opt/mobagpdm-agent && sudo chown pi:pi /opt/mobagpdm-agent
```

También puedes empaquetar `cmd/mobagpdm-pi-agent` en un `.tar.gz` y descomprimirlo en `/opt/mobagpdm-agent` con el mismo efecto.

### Paso B — Instalar con una sola orden (en la Pi)

**Opción 1 — Variables de entorno** (sin editar JSON a mano):

```bash
sudo MOBAGPDM_DEVICE_SECRET='tu-secreto-compartido' \
  MOBAGPDM_BROKER_HOST='dash.itred.mx' \
  MOBAGPDM_BROKER_PORT=1883 \
  MOBAGPDM_BROKER_TLS=false \
  MOBAGPDM_BROKER_USER='vision' \
  MOBAGPDM_BROKER_PASSWORD='contraseña-mqtt' \
  MOBAGPDM_TOPIC_PREFIX='mobagpdm/v1' \
  MOBAGPDM_WRITE_CONFIG=1 \
  bash /opt/mobagpdm-agent/install.sh
```

El script imprime `device_id=rpi-…`. Copia ese valor al servidor MQTT en MobagPDM.

**Opción 2 — Ya tienes `/etc/mobagpdm/agent.json`** (generado por tu automatización):

```bash
sudo bash /opt/mobagpdm-agent/install.sh
```

Si el JSON aún no está en su sitio:

```bash
sudo MOBAGPDM_AGENT_CONFIG_SRC=/ruta/agent.json bash /opt/mobagpdm-agent/install.sh
```

### Paso C — Comprobar (comandos remotos)

```bash
systemctl is-active mobagpdm-agent
cd /opt/mobagpdm-agent && /opt/mobagpdm-agent/venv/bin/python -m mobagpdm_pi_agent --config /etc/mobagpdm/agent.json --show-device-id
sudo journalctl -u mobagpdm-agent -n 30 --no-pager
```

Desde el PC, con MobagPDM abierto y el vault desbloqueado:

```text
mobagpdm-mqttdiag.exe -server <id-servidor-mqtt> -watch 5
```

Debe mostrar `"ping": "ok"`.

## Despliegue vía MobagPDM (SSH sin clave en tu PC)

Si la Pi ya está en MobagPDM como servidor **SSH** (usuario/contraseña en el vault), puedes encadenar todo con `mobagpdm-cli exec` sin `ssh` local:

```powershell
# 1) Subir archivos (scp desde tu máquina sigue siendo lo habitual)
# 2) Instalar en la Pi:
.\mobagpdm-cli.exe exec <id-servidor-ssh> 'sudo MOBAGPDM_DEVICE_SECRET=... MOBAGPDM_BROKER_HOST=... MOBAGPDM_WRITE_CONFIG=1 bash /opt/mobagpdm-agent/install.sh'
```

Usa comillas simples en el comando remoto para evitar problemas con PowerShell.

**No uses `nohup … &` por SSH one-shot**: la sesión puede colgarse. Usa siempre **systemd** (`install.sh` ya lo configura).

## Dependencias del sistema (primera vez en la Pi)

```bash
sudo apt-get update
sudo apt-get install -y python3 python3-venv python3-pip
```

## Device ID

Por defecto: método **`hardware`** (serial RPi → machine-id → MAC → `rpi-…`).

```bash
cd /opt/mobagpdm-agent
/opt/mobagpdm-agent/venv/bin/python -m mobagpdm_pi_agent --config /etc/mobagpdm/agent.json --show-device-id
```

Para forzar un id, pon `"deviceId": "mi-id"` en `agent.json` (debe coincidir con MobagPDM).

Otros métodos: ver `mobagpdm_pi_agent/device_id.py`.

## Actualizar el agente

1. Vuelve a copiar `cmd/mobagpdm-pi-agent/*` a `/opt/mobagpdm-agent/`.
2. Ejecuta de nuevo `sudo bash /opt/mobagpdm-agent/install.sh` (reinstala dependencias y reinicia el servicio; **no** sobrescribe `agent.json` si ya existe y no pasas `MOBAGPDM_WRITE_CONFIG=1`).

## Errores frecuentes

| Síntoma | Causa | Solución |
|--------|--------|----------|
| `No module named mobagpdm_pi_agent` | Python sin `WorkingDirectory` / sin `cd` | Usar systemd del `install.sh` o `cd /opt/mobagpdm-agent` antes de `-m mobagpdm_pi_agent` |
| `No module named paho` | `sudo python3` del sistema | Usar solo `$INSTALL_DIR/venv/bin/python` |
| Timeout en MobagPDM | Agente parado o secreto distinto | `systemctl status mobagpdm-agent`; revisar secret y broker |
| Dos procesos del agente | `nohup` + systemd | `sudo systemctl restart mobagpdm-agent`; matar procesos huérfanos |

## Referencia manual (sin script)

<details>
<summary>Estructura y comandos equivalentes al install.sh</summary>

Archivos en la Pi:

- `requirements.txt`
- `mobagpdm_pi_agent/`
- `agent.example.json` (plantilla)
- `install.sh` (recomendado)

Entorno virtual:

```bash
cd /opt/mobagpdm-agent
python3 -m venv /opt/mobagpdm-agent/venv
/opt/mobagpdm-agent/venv/bin/pip install -r requirements.txt
```

Configuración: `/etc/mobagpdm/agent.json` (ver `agent.example.json`).

Servicio systemd: generado automáticamente por `install.sh` en `/etc/systemd/system/mobagpdm-agent.service`.

</details>

## Variables de `install.sh`

| Variable | Descripción | Por defecto |
|----------|-------------|-------------|
| `MOBAGPDM_INSTALL_DIR` | Carpeta del agente | `/opt/mobagpdm-agent` |
| `MOBAGPDM_AGENT_CONFIG` | Ruta del JSON | `/etc/mobagpdm/agent.json` |
| `MOBAGPDM_AGENT_USER` | Usuario del servicio | `pi` |
| `MOBAGPDM_DEVICE_SECRET` | Secreto compartido con MobagPDM | — |
| `MOBAGPDM_BROKER_HOST` | Host del broker | — |
| `MOBAGPDM_BROKER_PORT` | Puerto | `1883` |
| `MOBAGPDM_BROKER_TLS` | `true` / `false` | `false` |
| `MOBAGPDM_BROKER_USER` / `MOBAGPDM_BROKER_PASSWORD` | Credenciales MQTT | vacío |
| `MOBAGPDM_TOPIC_PREFIX` | Prefijo de temas | `mobagpdm/v1` |
| `MOBAGPDM_DEVICE_ID` | Id fijo (opcional) | vacío → hardware |
| `MOBAGPDM_WRITE_CONFIG` | Regenerar JSON desde env | no |
| `MOBAGPDM_AGENT_CONFIG_SRC` | Copiar JSON desde otra ruta | — |
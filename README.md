# MobagPDM

Cliente SSH portable para Windows (terminal, SFTP, editor remoto), inspirado en el panel de sesiones de MobaXterm.

## Uso portable

1. Copia `build/bin/MobagPDM.exe` y `PORTABLE.txt` a la carpeta que quieras (USB, escritorio, etc.).
2. Ejecuta el `.exe`. **No hay instalador.**
3. Se crea automáticamente la carpeta `data` **al lado del ejecutable** con:
   - `servers.json` — servidores y carpetas (cifrado con **frase maestra**; contraseñas y, si lo eliges, passphrases de llaves `.pem`/`.ppk` van dentro del cifrado)
   - `known_hosts` — huellas SSH aceptadas

Al abrir la app por primera vez (o tras actualizar con un `servers.json` antiguo en claro) se pide crear una frase maestra; en cada arranque posterior, desbloquear con la misma frase. En el panel de sesiones, **Cambiar frase maestra** re-cifra el archivo (necesitas la frase actual). Para CLI/MCP sin ventana abierta puedes definir `MOBAGPDM_MASTER_PASS` (actualízala manualmente si la cambias en la app).

Para llevar tu configuración a otro equipo, copia el `.exe` y toda la carpeta `data`.

## Compilar

```powershell
wails build -nopackage -nsis=false -webview2 embed
```

Salida: `build/bin/MobagPDM.exe` (WebView2 embebido, más portable en Windows 10).

Con `-nopackage`, Wails **no** embebe el icono en el `.exe`; el proyecto incluye `rsrc_windows_amd64.syso` en la raíz (generado con `go-winres`). Si cambias el icono, ejecuta `python scripts/generate_app_icon.py` antes de compilar.

## Desarrollo

```powershell
wails dev
```

En desarrollo, `data/` se usa en la raíz del repositorio.

## Agente IA (MCP y CLI)

Con **MobagPDM abierto**, se activa una API HTTP local (`127.0.0.1`, puerto por defecto **18765**). El token y el puerto quedan en `data/agent.json`. En la ventana, la pestaña **Agente IA** (terminal central de solo lectura) muestra cada comando como si se escribiera en SSH, más la salida del remoto (origen `mcp`, `cli` o `api`).

### Servidor MCP (Cursor, Grok, etc.)

Compila los auxiliares junto al `.exe`:

```powershell
go build -o build/bin/mobagpdm-mcp.exe ./cmd/mobagpdm-mcp
go build -o build/bin/mobagpdm-cli.exe ./cmd/mobagpdm-cli
```

Los tres `.exe` usan el mismo icono (`build/appicon.png`). Tras cambiar el diseño: `python scripts/generate_app_icon.py`, luego `go generate ./cmd/mobagpdm-cli ./cmd/mobagpdm-mcp` y recompilar.

Ejemplo de configuración MCP en Cursor (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "mobagpdm": {
      "command": "C:\\ruta\\a\\build\\bin\\mobagpdm-mcp.exe",
      "args": []
    }
  }
}
```

**Recomendado:** tener MobagPDM en ejecución para que el MCP use tu API local, registre actividad en el panel y reutilice sesiones. Si la GUI no está abierta, el MCP/CLI puede leer `data/servers.json` y ejecutar comandos en modo *one-shot* (sin panel de supervisión).

### Bitácora (auditoría)

Toda acción del agente vía **MCP**, **CLI** o **API** se appendea en `data/bitacora/`, un archivo por día:

- `data/bitacora/2026-12-19.jsonl` — una línea JSON por evento (`exec` incluye comando, `exitCode`, `stdout`/`stderr` hasta 512 KiB cada uno; `read_file`/`write_file` registran ruta y tamaño, no el contenido completo).

Copia la carpeta `data` para conservar historial en modo portable.

Herramientas MCP: `mobagpdm_list_servers`, `mobagpdm_connect`, `mobagpdm_exec`, `mobagpdm_disconnect`, `mobagpdm_sftp_list`, `mobagpdm_read_file`, `mobagpdm_write_file`.

### CLI

```powershell
.\build\bin\mobagpdm-cli.exe servers
.\build\bin\mobagpdm-cli.exe exec <serverId> "uname -a"
.\build\bin\mobagpdm-cli.exe agent-status
```

## Funciones

- Lista de servidores con carpetas
- Terminal SSH (xterm.js)
- Autenticación por contraseña, llave **PEM** (EC2/AWS), **PPK** (PuTTY), passphrase y certificado OpenSSH
- **Túneles locales** por sesión (estilo PuTTY): reenvío `127.0.0.1:puerto` → destino vía SSH (p. ej. bastión → RDS)
- Atajos de usuario habituales en EC2 (`ec2-user`, `ubuntu`, etc.)
- Panel SFTP: navegar, subir y descargar
- **Sesiones MQTT**: brokers configurables y dispositivos (agente en Raspberry/Linux) con terminal y archivos cuando no hay SSH directo. Ver `cmd/mobagpdm-pi-agent/`.
- Editor remoto (Monaco) con guardado seguro en servidor
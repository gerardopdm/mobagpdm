from __future__ import annotations

import argparse
import json
import os
import sys

from .agent import MobagPiAgent
from .device_id import list_methods, resolve_device_id


def load_config(path: str) -> dict:
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def main(argv: list[str] | None = None) -> int:
    p = argparse.ArgumentParser(description="Agente MQTT MobagPDM para Raspberry Pi / Linux")
    p.add_argument("--config", default=os.environ.get("MOBAGPDM_AGENT_CONFIG", "/etc/mobagpdm/agent.json"))
    p.add_argument("--show-device-id", action="store_true", help="Imprime device_id y sale")
    p.add_argument("--device-id-method", default=os.environ.get("MOBAGPDM_DEVICE_ID_METHOD", "hardware"))
    args = p.parse_args(argv)

    cfg_path = args.config
    if not os.path.isfile(cfg_path):
        print(f"No existe configuración: {cfg_path}", file=sys.stderr)
        return 1
    cfg = load_config(cfg_path)

    explicit_id = cfg.get("deviceId") or cfg.get("device_id")
    try:
        device_id = resolve_device_id(args.device_id_method, explicit_id)
    except Exception as e:
        print(f"device_id: {e}", file=sys.stderr)
        return 1

    if args.show_device_id:
        print(device_id)
        return 0

    secret = cfg.get("deviceSecret") or cfg.get("device_secret")
    if not secret:
        print("Falta deviceSecret en la configuración", file=sys.stderr)
        return 1

    broker = cfg.get("broker") or {}
    host = broker.get("host")
    if not host:
        print("Falta broker.host", file=sys.stderr)
        return 1

    agent = MobagPiAgent(
        host=host,
        port=int(broker.get("port") or (8883 if broker.get("tls", True) else 1883)),
        tls=bool(broker.get("tls", True)),
        username=str(broker.get("username") or ""),
        password=str(broker.get("password") or ""),
        topic_prefix_val=str(broker.get("topicPrefix") or broker.get("topic_prefix") or "mobagpdm/v1"),
        device_id=device_id,
        device_secret=str(secret),
        client_id=str(cfg.get("clientId") or cfg.get("client_id") or ""),
    )
    print(f"Agente MQTT device_id={device_id} broker={host} métodos={list_methods()}", flush=True)
    agent.start()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
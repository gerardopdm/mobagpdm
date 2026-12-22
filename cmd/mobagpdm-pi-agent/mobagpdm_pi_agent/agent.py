from __future__ import annotations

import base64
import json
import os
import threading
from typing import Any

import paho.mqtt.client as mqtt

from .crypto_util import open_blob, seal
from .fs_ops import list_dir, mkdir, read_chunk, stat_path, write_chunk
from .pty_manager import PtyManager


def topic_prefix(prefix: str) -> str:
    p = (prefix or "mobagpdm/v1").strip("/")
    return p or "mobagpdm/v1"


class MobagPiAgent:
    def __init__(
        self,
        *,
        host: str,
        port: int,
        tls: bool,
        username: str,
        password: str,
        topic_prefix_val: str,
        device_id: str,
        device_secret: str,
        client_id: str,
    ) -> None:
        self.host = host
        self.port = port
        self.tls = tls
        self.username = username
        self.password = password
        self.pfx = topic_prefix(topic_prefix_val)
        self.device_id = device_id
        self.secret = device_secret
        self.client_id = client_id
        self._pty = PtyManager(self._publish_pty_out)
        self._client: mqtt.Client | None = None
        self._lock = threading.Lock()

    def _t(self, *parts: str) -> str:
        return "/".join([self.pfx, self.device_id, *parts])

    def _publish_encrypted(self, topic: str, plain: bytes, qos: int = 1, retain: bool = False) -> None:
        if not self._client:
            return
        blob = seal(self.secret, plain)
        self._client.publish(topic, blob, qos=qos, retain=retain)

    def _publish_pty_out(self, pty_id: str, data: bytes) -> None:
        topic = self._t("pty", pty_id, "out")
        self._publish_encrypted(topic, data, qos=0)

    def _presence_payload(self, online: bool) -> bytes:
        return json.dumps({"online": online, "v": "mobagpdm-mqtt-v1", "deviceId": self.device_id}).encode()

    def start(self) -> None:
        cid = self.client_id or f"mobagpdm-pi-{self.device_id[:12]}"
        self._client = mqtt.Client(client_id=cid, protocol=mqtt.MQTTv311)
        if self.username:
            self._client.username_pw_set(self.username, self.password or None)
        if self.tls:
            self._client.tls_set()
        self._client.will_set(
            self._t("presence"),
            payload=seal(self.secret, self._presence_payload(False)),
            qos=1,
            retain=True,
        )
        self._client.on_connect = self._on_connect
        self._client.on_message = self._on_message
        self._client.connect(self.host, self.port, keepalive=45)
        self._client.loop_forever()

    def _on_connect(self, _client, _userdata, _flags, rc) -> None:
        if rc != 0:
            raise RuntimeError(f"MQTT connect rc={rc}")
        self._publish_encrypted(
            self._t("presence"),
            self._presence_payload(True),
            qos=1,
            retain=True,
        )
        self._client.subscribe(self._t("rpc", "req"), qos=1)
        self._client.subscribe(self._t("pty", "+", "in"), qos=1)

    def _on_message(self, _client, _userdata, msg) -> None:
        try:
            plain = open_blob(self.secret, msg.payload)
        except Exception:
            return
        topic = msg.topic
        if topic.endswith("/rpc/req"):
            self._handle_rpc(plain)
        elif "/pty/" in topic and topic.endswith("/in"):
            parts = topic.split("/")
            try:
                idx = parts.index("pty")
                pty_id = parts[idx + 1]
            except (ValueError, IndexError):
                return
            if os.environ.get("MOBAGPDM_AGENT_DEBUG"):
                import sys
                print(
                    f"DEBUG pty_in pty_id={pty_id} len={len(plain)}",
                    file=sys.stderr,
                    flush=True,
                )
            self._pty.write(pty_id, plain)

    def _handle_rpc(self, plain: bytes) -> None:
        try:
            req = json.loads(plain.decode("utf-8"))
        except json.JSONDecodeError:
            return
        rid = req.get("rid", "")
        op = req.get("op", "")
        res: dict[str, Any] = {"rid": rid, "ok": True}
        try:
            if op == "ping":
                res["data"] = "pong"
            elif op == "pty.open":
                pid = req.get("ptyId") or "default"
                self._pty.open(pid, req.get("user") or "", int(req.get("cols") or 120), int(req.get("rows") or 32))
            elif op == "pty.resize":
                self._pty.resize(req.get("ptyId", ""), int(req.get("cols") or 80), int(req.get("rows") or 24))
            elif op == "pty.close":
                self._pty.close(req.get("ptyId", ""))
            elif op == "fs.list":
                res["entries"] = list_dir(req.get("path") or "/")
            elif op == "fs.stat":
                st = stat_path(req.get("path", ""))
                res.update(st)
            elif op == "fs.mkdir":
                mkdir(req.get("path", ""))
            elif op == "fs.read":
                data, more = read_chunk(req.get("path", ""), int(req.get("off") or 0))
                res["data"] = base64.b64encode(data).decode()
                res["more"] = more
            elif op == "fs.write":
                write_chunk(req.get("path", ""), int(req.get("off") or 0), req.get("data") or "")
            else:
                res["ok"] = False
                res["error"] = f"op desconocida: {op}"
        except Exception as e:
            res["ok"] = False
            res["error"] = str(e)
        self._publish_encrypted(self._t("rpc", "res"), json.dumps(res).encode(), qos=1)
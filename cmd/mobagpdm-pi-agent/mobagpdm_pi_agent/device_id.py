"""Generación de device_id: varios métodos registrables."""

from __future__ import annotations

import os
import uuid
from typing import Callable

ID_METHODS: dict[str, Callable[[], str]] = {}


def register_method(name: str, fn: Callable[[], str]) -> None:
    ID_METHODS[name] = fn


def list_methods() -> list[str]:
    return sorted(ID_METHODS.keys())


def resolve_device_id(method: str, explicit: str | None = None) -> str:
    if explicit and explicit.strip():
        return explicit.strip()
    if method not in ID_METHODS:
        known = ", ".join(list_methods()) or "(ninguno)"
        raise ValueError(f"Método device_id desconocido: {method!r}. Disponibles: {known}")
    return ID_METHODS[method]()


def _rpi_cpu_serial() -> str | None:
    try:
        with open("/proc/cpuinfo", encoding="utf-8", errors="ignore") as f:
            for line in f:
                if line.lower().startswith("serial"):
                    parts = line.split(":", 1)
                    if len(parts) == 2:
                        serial = parts[1].strip()
                        if serial and serial != "0000000000000000":
                            return f"rpi-{serial}"
    except OSError:
        pass
    return None


def _linux_machine_id() -> str | None:
    for path in ("/etc/machine-id", "/var/lib/dbus/machine-id"):
        try:
            with open(path, encoding="utf-8", errors="ignore") as f:
                mid = f.read().strip()
                if mid:
                    return f"mid-{mid}"
        except OSError:
            continue
    return None


def _network_node_id() -> str | None:
    node = uuid.getnode()
    if (node >> 40) % 2:
        return None
    mac = f"{node:012x}"
    return f"mac-{mac}"


def hardware_device_id() -> str:
    """Devuelve un ID único y estable ligado al hardware."""
    for candidate in (_rpi_cpu_serial(), _linux_machine_id(), _network_node_id()):
        if candidate:
            return candidate
    raise RuntimeError(
        "No se pudo obtener un device_id de hardware "
        "(ni Serial de /proc/cpuinfo, ni /etc/machine-id, ni MAC de red)"
    )


def _pending_example_id() -> str:
    raise NotImplementedError("Método de device_id pendiente por definir")


register_method("hardware", hardware_device_id)
register_method("pending_example", _pending_example_id)
from __future__ import annotations

import base64
import os
import stat
from typing import Any

CHUNK = 48 * 1024


def stat_path(path: str) -> dict[str, Any]:
    st = os.stat(path)
    return {
        "size": st.st_size,
        "modTime": int(st.st_mtime),
        "mode": stat.filemode(st.st_mode),
        "isDir": stat.S_ISDIR(st.st_mode),
    }


def list_dir(path: str) -> list[dict[str, Any]]:
    if not path:
        path = "/"
    entries = []
    for name in sorted(os.listdir(path)):
        if name in (".", ".."):
            continue
        full = os.path.join(path, name)
        if path.endswith("/"):
            full = path + name
        try:
            st = os.stat(full)
        except OSError:
            continue
        entries.append(
            {
                "name": name,
                "path": full.replace("\\", "/"),
                "isDir": stat.S_ISDIR(st.st_mode),
                "size": st.st_size,
                "modTime": int(st.st_mtime),
            }
        )
    return entries


def read_chunk(path: str, off: int) -> tuple[bytes, bool]:
    size = os.path.getsize(path)
    with open(path, "rb") as f:
        f.seek(off)
        data = f.read(CHUNK)
    more = off + len(data) < size
    return data, more


def write_chunk(path: str, off: int, data_b64: str) -> None:
    os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
    raw = base64.b64decode(data_b64) if data_b64 else b""
    flags = os.O_WRONLY | os.O_CREAT
    if off == 0 and not raw:
        open(path, "wb").close()
        return
    fd = os.open(path, flags)
    try:
        if off:
            os.lseek(fd, off, os.SEEK_SET)
        if raw:
            os.write(fd, raw)
    finally:
        os.close(fd)


def mkdir(path: str) -> None:
    os.makedirs(path, exist_ok=True)
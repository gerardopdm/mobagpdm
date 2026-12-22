from __future__ import annotations

import errno
import fcntl
import os
import pty
import select
import struct
import termios
import threading
from typing import Callable


class PtySession:
    def __init__(
        self,
        pty_id: str,
        on_output: Callable[[bytes], None],
        shell_user: str | None = None,
        cols: int = 120,
        rows: int = 32,
    ) -> None:
        self.pty_id = pty_id
        self.on_output = on_output
        self._master: int | None = None
        self._thread: threading.Thread | None = None
        self._stop = threading.Event()
        self._open(shell_user, cols, rows)

    def _open(self, shell_user: str | None, cols: int, rows: int) -> None:
        pid, master = pty.fork()
        if pid == 0:
            if shell_user:
                try:
                    import pwd

                    pw = pwd.getpwnam(shell_user)
                    os.setgid(pw.pw_gid)
                    os.initgroups(shell_user, pw.pw_gid)
                    os.setuid(pw.pw_uid)
                    os.environ["HOME"] = pw.pw_dir
                    os.environ["USER"] = shell_user
                    os.environ["LOGNAME"] = shell_user
                except OSError:
                    pass
            os.chdir(os.environ.get("HOME", "/"))
            os.execlp("bash", "bash", "-l")
            os._exit(127)
        self._master = master
        self.resize(cols, rows)
        self._thread = threading.Thread(target=self._pump, args=(pid,), daemon=True)
        self._thread.start()
        self._pid = pid

    def resize(self, cols: int, rows: int) -> None:
        if self._master is None:
            return
        if cols < 1:
            cols = 80
        if rows < 1:
            rows = 24
        winsz = struct.pack("HHHH", rows, cols, 0, 0)
        try:
            fcntl.ioctl(self._master, termios.TIOCSWINSZ, winsz)
        except OSError:
            pass

    def write(self, data: bytes) -> None:
        if self._master is None:
            return
        try:
            os.write(self._master, data)
        except OSError as e:
            if e.errno != errno.EIO:
                raise

    def _pump(self, pid: int) -> None:
        assert self._master is not None
        while not self._stop.is_set():
            r, _, _ = select.select([self._master], [], [], 0.02)
            if not r:
                try:
                    wp, _status = os.waitpid(pid, os.WNOHANG)
                    if wp == pid:
                        break
                except ChildProcessError:
                    break
                continue
            try:
                chunk = os.read(self._master, 8192)
            except OSError:
                break
            if not chunk:
                break
            self._flush_buf(chunk)
        self.on_output(b"\r\n[shell finalizado]\r\n")

    def _flush_buf(self, data: bytes) -> None:
        if data:
            import os
            import sys

            if os.environ.get("MOBAGPDM_AGENT_DEBUG"):
                print(f"DEBUG pty_out len={len(data)}", file=sys.stderr, flush=True)
            self.on_output(data)

    def close(self) -> None:
        self._stop.set()
        if self._master is not None:
            try:
                os.write(self._master, b"exit\n")
            except OSError:
                pass
            try:
                os.close(self._master)
            except OSError:
                pass
            self._master = None
        if hasattr(self, "_pid"):
            try:
                os.waitpid(self._pid, os.WNOHANG)
            except ChildProcessError:
                pass


class PtyManager:
    def __init__(self, publish_out: Callable[[str, bytes], None]) -> None:
        self._sessions: dict[str, PtySession] = {}
        self._publish = publish_out

    def open(self, pty_id: str, user: str, cols: int, rows: int) -> None:
        if pty_id in self._sessions:
            self._sessions[pty_id].close()
        sess = PtySession(
            pty_id,
            lambda data, pid=pty_id: self._publish(pid, data),
            shell_user=user or None,
            cols=cols,
            rows=rows,
        )
        self._sessions[pty_id] = sess

    def write(self, pty_id: str, data: bytes) -> None:
        sess = self._sessions.get(pty_id)
        if sess:
            sess.write(data)

    def resize(self, pty_id: str, cols: int, rows: int) -> None:
        sess = self._sessions.get(pty_id)
        if sess:
            sess.resize(cols, rows)

    def close(self, pty_id: str) -> None:
        sess = self._sessions.pop(pty_id, None)
        if sess:
            sess.close()
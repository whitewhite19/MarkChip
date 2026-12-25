# -*- coding: utf-8 -*-
"""MarkChip (AI图坊) — 零第三方依赖本地桌面服务（纯 Python 标准库，关窗自动退出）。"""
from __future__ import annotations

import argparse
import base64
import json
import os
import re
import shutil
import socket
import subprocess
import threading
import time
import urllib.request
import webbrowser
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

DESKTOP_DIR = Path(__file__).resolve().parent
ROOT_DIR = DESKTOP_DIR.parent
INDEX_HTML = ROOT_DIR / "index.html"
OUTPUT_DIR = ROOT_DIR / "output"

DEFAULT_PORT = 18766
IDLE_TIMEOUT_SEC = 10.0

_last_heartbeat = time.monotonic()
_shutdown_event = threading.Event()


def touch_heartbeat() -> None:
    global _last_heartbeat
    _last_heartbeat = time.monotonic()


def sanitize_filename(name: str, fallback: str = "MarkChip_Card") -> str:
    s = re.sub(r'[\\/:*?"<>|\r\n]+', "_", (name or "").strip()).strip(" ._")
    return s[:64] if s else fallback


def unique_output_path(directory: Path, filename: str) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    p = Path(filename)
    stem = sanitize_filename(p.stem)
    ext = p.suffix.lower() if p.suffix.lower() in (".png", ".jpg", ".jpeg", ".webp") else ".png"
    candidate = directory / f"{stem}{ext}"
    if not candidate.exists():
        return candidate
    idx = 2
    while True:
        candidate = directory / f"{stem}_{idx}{ext}"
        if not candidate.exists():
            return candidate
        idx += 1


def find_chromium_browser() -> str | None:
    for name in ("msedge", "chrome", "google-chrome", "chromium"):
        found = shutil.which(name)
        if found:
            return found
    for p in (
        Path("C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe"),
        Path("C:/Program Files/Microsoft/Edge/Application/msedge.exe"),
        Path("C:/Program Files/Google/Chrome/Application/chrome.exe"),
        Path("C:/Program Files (x86)/Google/Chrome/Application/chrome.exe"),
        Path("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"),
        Path("/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"),
    ):
        if p.exists():
            return str(p)
    return None


def read_system_clipboard() -> str:
    try:
        import tkinter as tk

        r = tk.Tk()
        r.withdraw()
        try:
            return r.clipboard_get()
        finally:
            r.destroy()
    except Exception:
        return ""


def open_path_in_os(target: Path) -> None:
    if hasattr(os, "startfile"):
        os.startfile(str(target))
    elif shutil.which("open"):
        subprocess.Popen(["open", str(target)])
    elif shutil.which("xdg-open"):
        subprocess.Popen(["xdg-open", str(target)])


class Handler(BaseHTTPRequestHandler):
    server_version = "MarkChip/2.0"

    def log_message(self, format: str, *args) -> None:
        if getattr(self.server, "verbose", False):
            super().log_message(format, *args)

    def _send_json(self, data: dict, status: int = 200) -> None:
        raw = json.dumps(data, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(raw)

    def _read_json(self) -> dict:
        length = int(self.headers.get("Content-Length", "0"))
        body = self.rfile.read(length) if length > 0 else b"{}"
        return json.loads(body.decode("utf-8"))

    def do_GET(self) -> None:
        touch_heartbeat()
        if self.path in ("/", "/index.html"):
            raw = INDEX_HTML.read_bytes()
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(raw)))
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            self.wfile.write(raw)
            return

        if self.path == "/api/health":
            self._send_json(
                {
                    "ok": True,
                    "app": "MarkChip",
                    "version": 2,
                    "api_save_image": True,
                    "output_dir": str(OUTPUT_DIR),
                }
            )
            return

        if self.path == "/api/clipboard":
            self._send_json({"ok": True, "text": read_system_clipboard()})
            return

        self.send_error(HTTPStatus.NOT_FOUND)

    def do_POST(self) -> None:
        try:
            if self.path == "/api/ping":
                touch_heartbeat()
                self._send_json({"ok": True})
                return

            if self.path == "/api/bye":
                self._send_json({"ok": True})

                def _delayed_check() -> None:
                    before = _last_heartbeat
                    time.sleep(2.5)
                    if _last_heartbeat == before:
                        _shutdown_event.set()
                        threading.Thread(target=self.server.shutdown, daemon=True).start()

                threading.Thread(target=_delayed_check, daemon=True).start()
                return

            touch_heartbeat()
            payload = self._read_json()

            if self.path == "/api/save-image":
                fname = str(payload.get("filename", "MarkChip_Card.png"))
                b64 = str(payload.get("data_base64", ""))
                if not b64:
                    self._send_json({"ok": False, "error": "图片数据为空"}, 400)
                    return
                img_bytes = base64.b64decode(b64)
                out = unique_output_path(OUTPUT_DIR, fname)
                out.write_bytes(img_bytes)
                self._send_json({"ok": True, "path": str(out), "filename": out.name})
                return

            if self.path == "/api/open-file":
                target = Path(str(payload.get("path", ""))).resolve()
                if target.exists() and str(target).startswith(str(OUTPUT_DIR.resolve())):
                    open_path_in_os(target)
                    self._send_json({"ok": True})
                else:
                    self._send_json({"ok": False, "error": "文件不存在或路径越界"}, 400)
                return

            if self.path == "/api/open-folder":
                OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
                open_path_in_os(OUTPUT_DIR)
                self._send_json({"ok": True})
                return

            self.send_error(HTTPStatus.NOT_FOUND)
        except Exception as exc:
            self._send_json({"ok": False, "error": str(exc)}, 500)


def is_our_server_running(port: int) -> bool:
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/health", timeout=0.45) as resp:
            data = json.loads(resp.read().decode("utf-8"))
            return (
                data.get("ok") is True
                and data.get("app") == "MarkChip"
                and data.get("api_save_image") is True
            )
    except Exception:
        return False


def pick_port(preferred: int) -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        if s.connect_ex(("127.0.0.1", preferred)) != 0:
            return preferred
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def launch_desktop_window(url: str) -> None:
    browser = find_chromium_browser()
    if browser:
        kwargs = {}
        if hasattr(subprocess, "DETACHED_PROCESS"):
            kwargs["creationflags"] = subprocess.DETACHED_PROCESS
        subprocess.Popen([browser, f"--app={url}", "--window-size=1280,840"], **kwargs)
    else:
        webbrowser.open(url)


def start_idle_watchdog(httpd: ThreadingHTTPServer) -> None:
    """窗口关闭超过 IDLE_TIMEOUT_SEC 未收到心跳后自动退出，杜绝僵尸进程。"""

    def _watch() -> None:
        time.sleep(20.0)
        while not _shutdown_event.is_set():
            if time.monotonic() - _last_heartbeat > IDLE_TIMEOUT_SEC:
                _shutdown_event.set()
                httpd.shutdown()
                return
            time.sleep(2.0)

    threading.Thread(target=_watch, daemon=True).start()


def main() -> None:
    parser = argparse.ArgumentParser(description="MarkChip 本地桌面服务")
    parser.add_argument("--port", type=int, default=DEFAULT_PORT)
    parser.add_argument("--no-browser", action="store_true")
    parser.add_argument("--no-auto-exit", action="store_true")
    parser.add_argument("--verbose", action="store_true")
    args = parser.parse_args()

    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

    if is_our_server_running(args.port):
        if not args.no_browser:
            launch_desktop_window(f"http://127.0.0.1:{args.port}/")
        return

    port = pick_port(args.port)
    httpd = ThreadingHTTPServer(("127.0.0.1", port), Handler)
    httpd.verbose = args.verbose  # type: ignore[attr-defined]
    url = f"http://127.0.0.1:{port}/"

    if not args.no_browser:
        threading.Timer(0.25, launch_desktop_window, args=(url,)).start()
    if not args.no_auto_exit:
        start_idle_watchdog(httpd)

    if args.verbose:
        print(f"MarkChip desktop server running at {url}", flush=True)

    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        httpd.server_close()


if __name__ == "__main__":
    main()

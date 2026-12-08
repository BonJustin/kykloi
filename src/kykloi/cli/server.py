"""
kykloi.cli.server - Embedded HTTP Preview Server & Streaming Protocol Handler.
Part of Project Kykloi.
Features defensive MIME registration, RFC 7233 byte-range serving,
compilation backpressure handling (503), and threaded socket orchestration.
"""

import http.server
import logging
import mimetypes
import os
import re
import socketserver
import sys
import threading
import urllib.parse
from pathlib import Path

from kykloi.core.logger import ConsoleSubsystemFilter, get_logger
from kykloi.paths import DIST_DIR

mimetypes.init()
mimetypes.add_type("application/wasm", ".wasm")
mimetypes.add_type("font/woff2", ".woff2")
mimetypes.add_type("application/manifest+json", ".webmanifest")
mimetypes.add_type("application/octet-stream", ".enc")
mimetypes.add_type("image/svg+xml", ".svg")
mimetypes.add_type("text/css", ".css")
mimetypes.add_type("application/javascript", ".js")

RANGE_REGEX = re.compile(r"^bytes=(\d*)-(\d*)$")
IS_COMPILING: bool = False


def set_compiling_state(compiling: bool) -> None:
    """Sets the global compilation state to trigger 503 backpressure on HTTP requests."""
    global IS_COMPILING
    IS_COMPILING = bool(compiling)


def get_compiling_state() -> bool:
    """Returns the current global compilation state."""
    return IS_COMPILING


class KykloiVaultHandler(http.server.BaseHTTPRequestHandler):
    """
    HTTP handler serving compiled static assets from dist/ with support for
    RFC 7233 byte ranges, custom MIME types, and compilation 503 backpressure.
    """

    server_version = "KykloiServer/0.7.0"
    protocol_version = "HTTP/1.1"
    dist_dir: Path = DIST_DIR

    def guess_mime(self, filepath: str) -> str:
        mime, _ = mimetypes.guess_type(filepath)
        return mime or "application/octet-stream"

    def log_message(self, format: str, *args):
        logger = get_logger("server")
        msg = format % args
        code_match = re.search(r'(?:"\s+|code\s+)(\d{3})', msg)
        status_code = int(code_match.group(1)) if code_match else 200

        if status_code >= 500:
            if IS_COMPILING:
                logger.debug("%s - %s", self.address_string(), msg)
            else:
                logger.error("%s - %s", self.address_string(), msg)
        elif status_code >= 400:
            logger.warning("%s - %s", self.address_string(), msg)
        else:
            logger.debug("%s - %s", self.address_string(), msg)

    def do_HEAD(self):
        self._dispatch_get(send_body=False)

    def do_GET(self):
        self._dispatch_get(send_body=True)

    def _dispatch_get(self, send_body: bool):
        parsed = urllib.parse.urlsplit(self.path)
        clean_path = urllib.parse.unquote(parsed.path)

        if IS_COMPILING:
            body = b"Vault compilation in progress. Please refresh in a moment.\n"
            self.send_response(503)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Retry-After", "1")
            self.send_header("Content-Length", str(len(body)))
            self.send_header("Connection", "close")
            self.end_headers()
            if send_body:
                self.wfile.write(body)
            return

        active_dist = getattr(self, "dist_dir", DIST_DIR)
        if not active_dist.exists() or not (active_dist / "index.html").is_file():
            body = b"Vault unbuilt. Run compilation in CLI.\n"
            self.send_response(503)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.send_header("Connection", "close")
            self.end_headers()
            if send_body:
                self.wfile.write(body)
            return

        target_file = self._translate_dist_path(clean_path)
        if target_file is None or not os.path.isfile(target_file):
            self.send_error(404, "File Not Found")
            return

        self._serve_static_file(target_file, send_body)

    def _translate_dist_path(self, clean_path: str) -> str | None:
        active_dist = getattr(self, "dist_dir", DIST_DIR).resolve()
        stripped = clean_path.lstrip("/")
        target = (active_dist / stripped).resolve()

        try:
            target.relative_to(active_dist)
        except ValueError:
            return None

        if target.is_dir():
            index_candidate = target / "index.html"
            if index_candidate.is_file():
                return str(index_candidate)

        return str(target) if target.exists() else None

    def _serve_static_file(self, filepath: str, send_body: bool):
        try:
            file_size = os.path.getsize(filepath)
        except OSError:
            self.send_error(404, "File Inaccessible")
            return

        mime_type = self.guess_mime(filepath)
        range_header = self.headers.get("Range")

        if not range_header:
            self.send_response(200)
            self.send_header("Content-Type", mime_type)
            self.send_header("Content-Length", str(file_size))
            self.send_header("Accept-Ranges", "bytes")
            self.send_header("Cache-Control", "no-cache")
            self.end_headers()

            if send_body:
                self._stream_slice(filepath, start=0, length=file_size)
            return

        match = RANGE_REGEX.match(range_header.strip())
        if not match:
            self._send_416(file_size)
            return

        raw_start, raw_end = match.groups()
        if raw_start and raw_end:
            start = int(raw_start)
            end = int(raw_end)
        elif raw_start:
            start = int(raw_start)
            end = file_size - 1
        elif raw_end:
            suffix_len = int(raw_end)
            start = max(0, file_size - suffix_len)
            end = file_size - 1
        else:
            self._send_416(file_size)
            return

        if start > end or start >= file_size or start < 0:
            self._send_416(file_size)
            return

        end = min(end, file_size - 1)
        content_length = (end - start) + 1

        self.send_response(206)
        self.send_header("Content-Type", mime_type)
        self.send_header("Content-Range", f"bytes {start}-{end}/{file_size}")
        self.send_header("Content-Length", str(content_length))
        self.send_header("Accept-Ranges", "bytes")
        self.send_header("Cache-Control", "no-cache")
        self.end_headers()

        if send_body:
            self._stream_slice(filepath, start=start, length=content_length)

    def _send_416(self, file_size: int):
        self.send_response(416)
        self.send_header("Content-Range", f"bytes */{file_size}")
        self.send_header("Content-Length", "0")
        self.send_header("Connection", "close")
        self.end_headers()

    def _stream_slice(self, filepath: str, start: int, length: int):
        chunk_size = 65536
        remaining = length
        try:
            with open(filepath, "rb") as f:
                f.seek(start)
                while remaining > 0:
                    read_len = min(chunk_size, remaining)
                    data = f.read(read_len)
                    if not data:
                        break
                    self.wfile.write(data)
                    remaining -= len(data)
        except (BrokenPipeError, ConnectionResetError):
            pass


class ThreadedServer(socketserver.ThreadingMixIn, socketserver.TCPServer):
    """Multi-threaded TCP server allowing address reuse and fast background execution."""

    allow_reuse_address = True
    daemon_threads = True

    def handle_error(self, request, client_address):
        """Handle an error gracefully by routing to the logger instead of standard error."""
        exc_type, exc_val, _ = sys.exc_info()
        logger = get_logger("server")

        if exc_type and issubclass(
            exc_type, (BrokenPipeError, ConnectionResetError, ConnectionAbortedError)
        ):
            logger.debug(
                "Client %s disconnected prematurely: %s", client_address, exc_val
            )
            return

        logger.error(
            "Exception occurred during processing of request from %s",
            client_address,
            exc_info=True,
        )


def start_background_server(
    host: str, start_port: int, dist_dir: Path | None = None
) -> tuple[ThreadedServer, int, str]:
    """
    Spawns an asynchronous background HTTP daemon, hunting sequentially for
    an available port across 15 candidate ports.
    """
    root_logger = logging.getLogger("kykloi")
    for handler in root_logger.handlers:
        if isinstance(handler, logging.StreamHandler) and not isinstance(
            handler, logging.FileHandler
        ):
            has_filter = any(
                isinstance(f, ConsoleSubsystemFilter) for f in handler.filters
            )
            if not has_filter:
                handler.addFilter(ConsoleSubsystemFilter(("server",)))

    handler_class = KykloiVaultHandler
    if dist_dir is not None:
        target_dist = dist_dir

        class BoundVaultHandler(KykloiVaultHandler):
            dist_dir = target_dist

        handler_class = BoundVaultHandler

    max_attempts = 15
    for offset in range(max_attempts):
        candidate_port = start_port + offset
        try:
            server = ThreadedServer((host, candidate_port), handler_class)
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            url = f"http://{host}:{candidate_port}/"
            return server, candidate_port, url
        except OSError as e:
            if e.errno in (98, 48, 10048):
                continue
            raise
    raise RuntimeError(
        f"Unable to bind to an open port between {start_port} and {start_port + max_attempts - 1}"
    )


def run_server_foreground(host: str, port: int, dist_dir: Path | None = None) -> None:
    """Runs the preview server in the foreground until interrupted (Ctrl+C)."""
    logger = get_logger("server")
    handler_class = KykloiVaultHandler
    if dist_dir is not None:
        target_dist = dist_dir

        class ConfiguredVaultHandler(KykloiVaultHandler):
            dist_dir = target_dist

        handler_class = ConfiguredVaultHandler

    server = ThreadedServer((host, port), handler_class)
    target_dist = getattr(handler_class, "dist_dir", DIST_DIR)
    url = f"http://{host}:{port}/"
    logger.info("Serving Kykloi vault at %s (root: %s)", url, target_dist)
    print(f"\n[Kykloi] Server running at {url} (Serving: {target_dist})")
    print("        Press Ctrl+C to terminate.")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\n[Kykloi] Server shutting down...")
    finally:
        server.shutdown()
        server.server_close()
        logger.info("Server cleanly terminated.")


__all__ = [
    "IS_COMPILING",
    "KykloiVaultHandler",
    "ThreadedServer",
    "get_compiling_state",
    "run_server_foreground",
    "set_compiling_state",
    "start_background_server",
]

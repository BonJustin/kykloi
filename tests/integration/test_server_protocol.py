"""
Integration tests for HTTP preview server, RFC 7233 partial byte-range streaming, custom MIME types, and 503 backpressure.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import http.client
import mimetypes
import tempfile
import threading
import unittest
from pathlib import Path

from kykloi.cli.server import (
    KykloiVaultHandler,
    ThreadedServer,
    set_compiling_state,
)


class TestServerProtocol(unittest.TestCase):
    """Integration test suite for embedded HTTP preview daemon and transport protocol compliance."""

    def setUp(self):
        set_compiling_state(False)
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_server_test_")
        self.dist_path = Path(self.temp_dir.name)

        # Create minimal built site fixture
        self.index_file = self.dist_path / "index.html"
        self.payload_bytes = (
            b"0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
        )
        self.index_file.write_bytes(self.payload_bytes)

        # Configure handler subclass targeting isolated dist directory
        dist_dir_ref = self.dist_path

        class ConfiguredVaultHandler(KykloiVaultHandler):
            dist_dir = dist_dir_ref

        # Bind to ephemeral port
        self.server = ThreadedServer(("127.0.0.1", 0), ConfiguredVaultHandler)
        addr = self.server.server_address
        self.host: str = str(addr[0])
        self.port: int = int(addr[1])

        self.server_thread = threading.Thread(
            target=self.server.serve_forever, daemon=True
        )
        self.server_thread.start()

    def tearDown(self):
        set_compiling_state(False)
        self.server.shutdown()
        self.server.server_close()
        self.server_thread.join(timeout=3.0)
        self.temp_dir.cleanup()

    def test_mime_type_registration(self):
        """Verifies custom MIME type associations for WebAssembly, WOFF2 fonts, and encrypted envelopes."""
        self.assertEqual(mimetypes.guess_type("bundle.wasm")[0], "application/wasm")
        self.assertEqual(mimetypes.guess_type("font.woff2")[0], "font/woff2")
        self.assertEqual(
            mimetypes.guess_type("payload.enc")[0], "application/octet-stream"
        )
        self.assertEqual(
            mimetypes.guess_type("manifest.webmanifest")[0], "application/manifest+json"
        )

    def test_rfc7233_byte_range_serving(self):
        """Verifies RFC 7233 byte-range request processing and 206 Partial Content response."""
        conn = http.client.HTTPConnection(self.host, self.port, timeout=5)
        try:
            # Request byte range 0-15 (16 bytes total)
            headers = {"Range": "bytes=0-15"}
            conn.request("GET", "/index.html", headers=headers)
            response = conn.getresponse()

            self.assertEqual(response.status, 206)
            self.assertEqual(
                response.getheader("Content-Range"),
                f"bytes 0-15/{len(self.payload_bytes)}",
            )
            self.assertEqual(response.getheader("Content-Length"), "16")

            data = response.read()
            self.assertEqual(data, self.payload_bytes[0:16])
            self.assertEqual(len(data), 16)
        finally:
            conn.close()

    def test_compilation_backpressure_503(self):
        """Verifies server issues 503 backpressure with Retry-After during compilation and recovers to 200 OK."""
        conn = http.client.HTTPConnection(self.host, self.port, timeout=5)
        try:
            # 1. Trigger compilation backpressure
            set_compiling_state(True)
            conn.request("GET", "/index.html")
            response = conn.getresponse()
            _ = response.read()

            self.assertEqual(response.status, 503)
            retry_after = response.getheader("Retry-After")
            self.assertIsNotNone(retry_after)

            # 2. Reset compilation state
            set_compiling_state(False)
            conn.request("GET", "/index.html")
            response_ok = conn.getresponse()
            body_ok = response_ok.read()

            self.assertEqual(response_ok.status, 200)
            self.assertEqual(body_ok, self.payload_bytes)
        finally:
            conn.close()

    def test_handle_error_routed_to_logger(self):
        """Verifies ThreadedServer.handle_error intercepts exceptions and logs instead of dumping to stderr."""
        import io
        from unittest.mock import MagicMock, patch

        mock_req = MagicMock()
        captured_stderr = io.StringIO()
        with patch("sys.stderr", captured_stderr):
            try:
                raise ConnectionResetError("Simulated client drop")
            except ConnectionResetError:
                self.server.handle_error(mock_req, ("127.0.0.1", 12345))

            try:
                raise RuntimeError("Simulated unhandled server crash")
            except RuntimeError:
                self.server.handle_error(mock_req, ("127.0.0.1", 12345))

        # Stderr must remain completely empty (no default socketserver traceback printed)
        self.assertEqual(captured_stderr.getvalue(), "")


if __name__ == "__main__":
    unittest.main()

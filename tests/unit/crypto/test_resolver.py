"""
Unit tests for kykloi.crypto.resolver.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import os
import unittest
from unittest.mock import patch

from kykloi.crypto.kat import test_engine_kat
from kykloi.crypto.pure import pure_aes_gcm_encrypt
from kykloi.crypto.resolver import (
    ACTIVE_ENCRYPT_FN,
    ACTIVE_ENGINE_NAME,
    _resolve_active_crypto_engine,
    aes_gcm_encrypt,
    verify_cryptographic_engine,
)


class TestCryptoResolver(unittest.TestCase):
    """Test suite for dynamic cryptographic engine resolution and fallback cascade."""

    def test_active_engine_initialized(self):
        """Validates that the runtime environment resolves a valid KAT-compliant engine."""
        self.assertIsInstance(ACTIVE_ENGINE_NAME, str)
        self.assertTrue(len(ACTIVE_ENGINE_NAME) > 0)
        self.assertTrue(callable(ACTIVE_ENCRYPT_FN))
        self.assertTrue(
            test_engine_kat(ACTIVE_ENCRYPT_FN),
            f"Active engine '{ACTIVE_ENGINE_NAME}' failed NIST KAT validation",
        )

        # aes_gcm_encrypt delegate dispatches successfully
        key = bytes(range(32))
        iv = bytes(range(12))
        pt = b"Kykloi crypto resolver dispatch test."
        ct, tag = aes_gcm_encrypt(key, iv, pt)
        self.assertEqual(len(ct), len(pt))
        self.assertEqual(len(tag), 16)

    def test_forced_pure_engine_env(self):
        """Verifies that setting KYKLOI_CRYPTO_ENGINE=pure forces the Pure-Python fallback."""
        with patch.dict(os.environ, {"KYKLOI_CRYPTO_ENGINE": "pure"}):
            name, fn = _resolve_active_crypto_engine()
            self.assertEqual(name, "Pure-Python AES-GCM (Forced Fallback)")
            self.assertIs(fn, pure_aes_gcm_encrypt)
            self.assertTrue(test_engine_kat(fn))

    def test_fallback_cascade_mock(self):
        """Verifies graceful cascade to Tier 3 Pure-Python when Tier 1 and Tier 2 engines are unavailable."""
        env_clean = {k: v for k, v in os.environ.items() if k != "KYKLOI_CRYPTO_ENGINE"}
        with patch.dict(os.environ, env_clean, clear=True):
            with (
                patch(
                    "kykloi.crypto.resolver._init_darwin_commoncrypto",
                    return_value=None,
                ),
                patch("kykloi.crypto.resolver._init_posix_openssl", return_value=None),
                patch("kykloi.crypto.resolver._init_windows_cng", return_value=None),
                patch(
                    "kykloi.crypto.resolver._init_py_cryptography", return_value=None
                ),
                patch("kykloi.crypto.resolver._init_py_cryptodome", return_value=None),
            ):
                name, fn = _resolve_active_crypto_engine()
                self.assertEqual(name, "Pure-Python AES-GCM (Zero-Dependency Fallback)")
                self.assertIs(fn, pure_aes_gcm_encrypt)
                self.assertTrue(test_engine_kat(fn))

    def test_verify_cryptographic_engine_success(self):
        """Verifies that verify_cryptographic_engine executes cleanly for KAT-passing engines and raises on failure."""
        # 1. Normal active engine passes
        verify_cryptographic_engine()

        # 2. Corrupted active engine raises RuntimeError
        def mock_corrupt_engine(k: bytes, iv: bytes, pt: bytes) -> tuple[bytes, bytes]:
            return (b"\x00" * len(pt), b"\x00" * 16)

        with patch("kykloi.crypto.resolver.ACTIVE_ENCRYPT_FN", mock_corrupt_engine):
            with self.assertRaises(RuntimeError) as ctx:
                verify_cryptographic_engine()
            self.assertIn("NIST KAT verification failed", str(ctx.exception))


if __name__ == "__main__":
    unittest.main()

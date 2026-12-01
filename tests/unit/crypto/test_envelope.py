"""
Unit tests for kykloi.crypto.envelope.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import base64
import tempfile
import unittest
from pathlib import Path

from kykloi.crypto.envelope import (
    compute_passphrase_fingerprint,
    derive_key,
    encrypt_binary_file,
    encrypt_payload,
)


class TestCryptoEnvelope(unittest.TestCase):
    """Test suite for cryptographic envelope packaging, key derivation, and file encryption."""

    def test_compute_passphrase_fingerprint(self):
        """Verifies determinism, formatting, and collision resistance of passphrase fingerprints."""
        passphrase_a = "correct-horse-battery-staple"
        passphrase_b = "Tr0ub4dor&3"

        # Deterministic: Identical passphrase produces identical fingerprint
        fp_a1 = compute_passphrase_fingerprint(passphrase_a)
        fp_a2 = compute_passphrase_fingerprint(passphrase_a)
        self.assertEqual(fp_a1, fp_a2)
        self.assertIsInstance(fp_a1, str)
        self.assertEqual(len(fp_a1), 64)  # 256-bit SHA-256 hex string

        # Valid hex characters only
        int(fp_a1, 16)

        # Collision resistance: Different passphrases produce different fingerprints
        fp_b = compute_passphrase_fingerprint(passphrase_b)
        self.assertNotEqual(fp_a1, fp_b)

    def test_derive_key_length_and_salt(self):
        """Validates PBKDF2-HMAC-SHA256 key derivation output length and salt variance."""
        passphrase = "secure-vault-passphrase-2026"
        salt1 = b"\x01" * 16
        salt2 = b"\x02" * 16

        # Produces exactly 32 bytes (256 bits)
        key1 = derive_key(passphrase, salt1)
        self.assertIsInstance(key1, bytes)
        self.assertEqual(len(key1), 32)

        # Deterministic for identical salt and passphrase
        key1_rep = derive_key(passphrase, salt1)
        self.assertEqual(key1, key1_rep)

        # Distinct salts produce distinct 32-byte keys
        key2 = derive_key(passphrase, salt2)
        self.assertEqual(len(key2), 32)
        self.assertNotEqual(key1, key2)

    def test_encrypt_payload_format(self):
        """Verifies Base64 serialization and internal envelope binary layout."""
        html_sample = "<h1>Classified Content</h1>"
        passphrase = "test-encryption-key"

        encoded_envelope = encrypt_payload(html_sample, passphrase)
        self.assertIsInstance(encoded_envelope, str)

        # Validate Base64 decodability
        decoded = base64.b64decode(encoded_envelope)
        pt_bytes = html_sample.encode("utf-8")

        # Binary layout: salt(16) + iv(12) + ct(len(pt)) + tag(16)
        expected_len = 16 + 12 + len(pt_bytes) + 16  # 44 + len(pt)
        self.assertEqual(len(decoded), expected_len)

        salt = decoded[:16]
        iv = decoded[16:28]
        ciphertext = decoded[28 : 28 + len(pt_bytes)]
        tag = decoded[28 + len(pt_bytes) :]

        self.assertEqual(len(salt), 16)
        self.assertEqual(len(iv), 12)
        self.assertEqual(len(ciphertext), len(pt_bytes))
        self.assertEqual(len(tag), 16)

        # Plaintext must not be present in cleartext in the envelope
        self.assertNotIn(pt_bytes, decoded)

        # Successive calls with identical plaintext use random salts/IVs producing distinct envelopes
        encoded_envelope2 = encrypt_payload(html_sample, passphrase)
        self.assertNotEqual(encoded_envelope, encoded_envelope2)

    def test_encrypt_binary_file_atomic(self):
        """Verifies atomic binary file encryption, destination generation, and cleanup."""
        raw_binary_content = bytes(range(256)) * 4  # 1,024 bytes
        passphrase = "binary-asset-secret"

        with tempfile.TemporaryDirectory(prefix="kykloi_envelope_test_") as tmp_dir:
            tmp_path = Path(tmp_dir)
            src_file = tmp_path / "original_image.png"
            dst_file = tmp_path / "encrypted_output" / "protected_image.png.enc"

            src_file.write_bytes(raw_binary_content)

            # Invoke atomic binary encryption
            encrypt_binary_file(src_file, dst_file, passphrase)

            # Target file exists
            self.assertTrue(dst_file.exists())
            self.assertTrue(dst_file.is_file())

            # No leftover atomic .tmp file remains in parent directory
            leftover_tmp = dst_file.with_suffix(dst_file.suffix + ".tmp")
            self.assertFalse(leftover_tmp.exists())

            # Read encrypted content
            encrypted_data = dst_file.read_bytes()

            # Binary envelope layout: salt(16) + iv(12) + ct(1024) + tag(16)
            expected_total_len = 16 + 12 + len(raw_binary_content) + 16
            self.assertEqual(len(encrypted_data), expected_total_len)

            # Plaintext data must not appear in cleartext
            self.assertNotIn(raw_binary_content, encrypted_data)


if __name__ == "__main__":
    unittest.main()

"""
Unit tests for kykloi.crypto.pure.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.crypto.kat import (
    KAT_EXPECTED_CT,
    KAT_EXPECTED_TAG,
    KAT_IV,
    KAT_KEY,
    KAT_PT,
    test_engine_kat,
)
from kykloi.crypto.pure import (
    _GHASH_TABLES_CACHE,
    _ghash_block,
    _ghash_mult,
    _init_ghash_tables,
    pure_aes_gcm_encrypt,
)


class TestPurePythonAESGCM(unittest.TestCase):
    """Test suite for Pure-Python AES-256-GCM baseline encryption and table-driven GHASH."""

    def test_pure_aes_gcm_kat_compliance(self):
        """Validates that pure_aes_gcm_encrypt strictly passes NIST SP 800-38D KAT test vector #1."""
        self.assertTrue(
            test_engine_kat(pure_aes_gcm_encrypt),
            "pure_aes_gcm_encrypt failed NIST SP 800-38D KAT compliance check",
        )
        # Direct verification of exact ciphertext and tag matches
        ct, tag = pure_aes_gcm_encrypt(KAT_KEY, KAT_IV, KAT_PT)
        self.assertEqual(ct, KAT_EXPECTED_CT)
        self.assertEqual(tag, KAT_EXPECTED_TAG)

    def test_pure_aes_gcm_variable_payload_sizes(self):
        """Verifies AES-256-GCM encryption across boundary payload lengths."""
        key = bytes(range(32))  # 32-byte key
        iv = bytes(range(12))  # 12-byte IV

        # 1. Empty plaintext (0 bytes)
        ct_empty, tag_empty = pure_aes_gcm_encrypt(key, iv, b"")
        self.assertEqual(len(ct_empty), 0)
        self.assertEqual(len(tag_empty), 16)
        self.assertIsInstance(ct_empty, bytes)
        self.assertIsInstance(tag_empty, bytes)

        # 2. Sub-block plaintext (7 bytes)
        pt_7 = b"1234567"
        ct_7, tag_7 = pure_aes_gcm_encrypt(key, iv, pt_7)
        self.assertEqual(len(ct_7), 7)
        self.assertEqual(len(tag_7), 16)
        self.assertNotEqual(ct_7, pt_7)

        # 3. Exact 16-byte block plaintext
        pt_16 = b"0123456789abcdef"
        ct_16, tag_16 = pure_aes_gcm_encrypt(key, iv, pt_16)
        self.assertEqual(len(ct_16), 16)
        self.assertEqual(len(tag_16), 16)
        self.assertNotEqual(ct_16, pt_16)

        # 4. Multi-block plaintext (1,000 bytes)
        pt_1000 = bytes((i % 256) for i in range(1000))
        ct_1000, tag_1000 = pure_aes_gcm_encrypt(key, iv, pt_1000)
        self.assertEqual(len(ct_1000), 1000)
        self.assertEqual(len(tag_1000), 16)
        self.assertNotEqual(ct_1000, pt_1000)

        # 5. Deterministic reproducibility
        ct_1000_rep, tag_1000_rep = pure_aes_gcm_encrypt(key, iv, pt_1000)
        self.assertEqual(ct_1000, ct_1000_rep)
        self.assertEqual(tag_1000, tag_1000_rep)

        # 6. Divergence on IV or Key mutation
        alt_iv = bytes([(b ^ 0x01) for b in iv])
        ct_alt_iv, tag_alt_iv = pure_aes_gcm_encrypt(key, alt_iv, pt_16)
        self.assertNotEqual(ct_16, ct_alt_iv)
        self.assertNotEqual(tag_16, tag_alt_iv)

        alt_key = bytes([(b ^ 0x01) for b in key])
        ct_alt_key, tag_alt_key = pure_aes_gcm_encrypt(alt_key, iv, pt_16)
        self.assertNotEqual(ct_16, ct_alt_key)
        self.assertNotEqual(tag_16, tag_alt_key)

        # 7. Invalid parameter lengths raise ValueError
        with self.assertRaises(ValueError):
            pure_aes_gcm_encrypt(bytes(31), iv, pt_16)
        with self.assertRaises(ValueError):
            pure_aes_gcm_encrypt(bytes(33), iv, pt_16)
        with self.assertRaises(ValueError):
            pure_aes_gcm_encrypt(key, bytes(11), pt_16)
        with self.assertRaises(ValueError):
            pure_aes_gcm_encrypt(key, bytes(13), pt_16)

    def test_pure_aes_gcm_ghash_deterministic(self):
        """Validates that _ghash_mult and table-driven precomputations produce deterministic results."""
        h1 = 0x66E94BD4EF8A2C3B884CFA59CA342B2E
        h2 = 0xDEADBEEFCAFEBABE0123456789ABCDEF

        # 1. Identity and zero properties of _ghash_mult
        self.assertEqual(_ghash_mult(0, h1), 0)
        self.assertEqual(_ghash_mult(h1, 0), 0)
        self.assertEqual(_ghash_mult(0, 0), 0)

        # 2. Determinism across repeated multiplications
        res1_a = _ghash_mult(h1, h2)
        res1_b = _ghash_mult(h1, h2)
        self.assertEqual(res1_a, res1_b)
        self.assertIsInstance(res1_a, int)

        # 3. Table initialization structure and caching
        tables1 = _init_ghash_tables(h1)
        self.assertEqual(len(tables1), 16)
        for t in tables1:
            self.assertEqual(len(t), 256)
            self.assertEqual(t[0], 0)

        # Assert table cache contains entry
        self.assertIn(h1, _GHASH_TABLES_CACHE)
        tables1_cached = _init_ghash_tables(h1)
        self.assertIs(tables1, tables1_cached)

        # Different H produces distinct tables
        tables2 = _init_ghash_tables(h2)
        self.assertNotEqual(tables1, tables2)

        # 4. _ghash_block consistency
        block_val = 0x0123456789ABCDEF0123456789ABCDEF
        ghash_out1 = _ghash_block(tables1, block_val)
        ghash_out2 = _ghash_block(tables1, block_val)
        self.assertEqual(ghash_out1, ghash_out2)


if __name__ == "__main__":
    unittest.main()

"""
Unit tests for kykloi.crypto.kat.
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
    _test_engine_kat,
    test_engine_kat,
)


class TestNistKAT(unittest.TestCase):
    """Test suite for NIST SP 800-38D Known Answer Test vectors and engine validator."""

    def test_kat_vectors_defined(self):
        """Verifies that NIST SP 800-38D test vector #1 constants are strictly defined."""
        # Key: 256-bit all-zero key (32 bytes)
        self.assertIsInstance(KAT_KEY, bytes)
        self.assertEqual(len(KAT_KEY), 32)
        self.assertEqual(KAT_KEY, bytes(32))

        # IV: 96-bit all-zero initialization vector (12 bytes)
        self.assertIsInstance(KAT_IV, bytes)
        self.assertEqual(len(KAT_IV), 12)
        self.assertEqual(KAT_IV, bytes(12))

        # Plaintext: 128-bit all-zero payload (16 bytes)
        self.assertIsInstance(KAT_PT, bytes)
        self.assertEqual(len(KAT_PT), 16)
        self.assertEqual(KAT_PT, bytes(16))

        # Expected Ciphertext: 16 bytes matching NIST SP 800-38D vector #1
        expected_ct = bytes.fromhex("cea7403d4d606b6e074ec5d3baf39d18")
        self.assertIsInstance(KAT_EXPECTED_CT, bytes)
        self.assertEqual(len(KAT_EXPECTED_CT), 16)
        self.assertEqual(KAT_EXPECTED_CT, expected_ct)

        # Expected Authentication Tag: 16 bytes matching NIST SP 800-38D vector #1
        expected_tag = bytes.fromhex("d0d1c8a799996bf0265b98b5d48ab919")
        self.assertIsInstance(KAT_EXPECTED_TAG, bytes)
        self.assertEqual(len(KAT_EXPECTED_TAG), 16)
        self.assertEqual(KAT_EXPECTED_TAG, expected_tag)

    def test_engine_kat_validator(self):
        """Verifies test_engine_kat validation behavior against correct, corrupted, and failing engines."""
        # Alias consistency check
        self.assertIs(_test_engine_kat, test_engine_kat)

        # 1. Valid engine outputting exact NIST CT and Tag returns True
        received_args = {}

        def mock_valid_engine(key: bytes, iv: bytes, pt: bytes) -> tuple[bytes, bytes]:
            received_args["key"] = key
            received_args["iv"] = iv
            received_args["pt"] = pt
            return (KAT_EXPECTED_CT, KAT_EXPECTED_TAG)

        self.assertTrue(test_engine_kat(mock_valid_engine))
        self.assertEqual(received_args["key"], KAT_KEY)
        self.assertEqual(received_args["iv"], KAT_IV)
        self.assertEqual(received_args["pt"], KAT_PT)

        # 2. Ciphertext mutated by 1 bit returns False
        for byte_idx in (0, 7, 15):
            for bit_offset in (0, 7):
                mutated_ct = bytearray(KAT_EXPECTED_CT)
                mutated_ct[byte_idx] ^= 1 << bit_offset
                ct_bytes = bytes(mutated_ct)

                def mock_bad_ct(
                    k: bytes, iv: bytes, pt: bytes, ct: bytes = ct_bytes
                ) -> tuple[bytes, bytes]:
                    return (ct, KAT_EXPECTED_TAG)

                self.assertFalse(
                    test_engine_kat(mock_bad_ct),
                    f"Expected test_engine_kat to fail on mutated CT at byte {byte_idx}, bit {bit_offset}",
                )

        # 3. Authentication tag mutated by 1 bit returns False
        for byte_idx in (0, 7, 15):
            for bit_offset in (0, 7):
                mutated_tag = bytearray(KAT_EXPECTED_TAG)
                mutated_tag[byte_idx] ^= 1 << bit_offset
                tag_bytes = bytes(mutated_tag)

                def mock_bad_tag(
                    k: bytes, iv: bytes, pt: bytes, tag: bytes = tag_bytes
                ) -> tuple[bytes, bytes]:
                    return (KAT_EXPECTED_CT, tag)

                self.assertFalse(
                    test_engine_kat(mock_bad_tag),
                    f"Expected test_engine_kat to fail on mutated Tag at byte {byte_idx}, bit {bit_offset}",
                )

        # 4. Truncated / empty outputs return False
        self.assertFalse(test_engine_kat(lambda k, iv, pt: (b"", b"")))
        self.assertFalse(
            test_engine_kat(lambda k, iv, pt: (KAT_EXPECTED_CT[:15], KAT_EXPECTED_TAG))
        )
        self.assertFalse(
            test_engine_kat(lambda k, iv, pt: (KAT_EXPECTED_CT, KAT_EXPECTED_TAG[:15]))
        )

        # 5. Engine raising exceptions returns False
        def mock_runtime_error_engine(
            k: bytes, iv: bytes, pt: bytes
        ) -> tuple[bytes, bytes]:
            raise RuntimeError("Engine execution crashed")

        def mock_type_error_engine(
            k: bytes, iv: bytes, pt: bytes
        ) -> tuple[bytes, bytes]:
            raise TypeError("Unsupported argument types")

        def mock_os_error_engine(k: bytes, iv: bytes, pt: bytes) -> tuple[bytes, bytes]:
            raise OSError("Hardware crypto unavailable")

        self.assertFalse(test_engine_kat(mock_runtime_error_engine))
        self.assertFalse(test_engine_kat(mock_type_error_engine))
        self.assertFalse(test_engine_kat(mock_os_error_engine))


if __name__ == "__main__":
    unittest.main()

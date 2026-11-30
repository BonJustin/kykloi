"""
kykloi.crypto.kat - NIST Known Answer Test vectors and cryptographic engine self-test.
Part of Project Kykloi.
"""

from typing import Callable, Tuple

KAT_KEY = bytes.fromhex("00" * 32)
KAT_IV = bytes.fromhex("00" * 12)
KAT_PT = bytes.fromhex("00" * 16)
KAT_EXPECTED_CT = bytes.fromhex("cea7403d4d606b6e074ec5d3baf39d18")
KAT_EXPECTED_TAG = bytes.fromhex("d0d1c8a799996bf0265b98b5d48ab919")


def test_engine_kat(fn: Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]) -> bool:
    """Verifies that an encryption engine produces exact NIST AES-256-GCM test vector output."""
    try:
        ct, tag = fn(KAT_KEY, KAT_IV, KAT_PT)
        return ct == KAT_EXPECTED_CT and tag == KAT_EXPECTED_TAG
    except Exception:
        return False


_test_engine_kat = test_engine_kat

__all__ = [
    "KAT_KEY",
    "KAT_IV",
    "KAT_PT",
    "KAT_EXPECTED_CT",
    "KAT_EXPECTED_TAG",
    "test_engine_kat",
    "_test_engine_kat",
]

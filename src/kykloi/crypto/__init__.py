"""
kykloi.crypto - Multi-tier hardware-accelerated cryptographic subsystem.
Part of Project Kykloi.
"""

from .envelope import (
    compute_passphrase_fingerprint,
    derive_key,
    encrypt_binary_file,
    encrypt_payload,
)
from .kat import test_engine_kat
from .resolver import (
    ACTIVE_ENGINE_NAME,
    _resolve_active_crypto_engine,
    aes_gcm_encrypt,
    verify_cryptographic_engine,
)

__all__ = [
    "ACTIVE_ENGINE_NAME",
    "aes_gcm_encrypt",
    "compute_passphrase_fingerprint",
    "derive_key",
    "encrypt_binary_file",
    "encrypt_payload",
    "test_engine_kat",
    "verify_cryptographic_engine",
    "_resolve_active_crypto_engine",
]

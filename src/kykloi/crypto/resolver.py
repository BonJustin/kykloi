"""
kykloi.crypto.resolver - Cryptographic Engine Dispatcher & Dynamic Fallback Resolution.
Part of Project Kykloi.
"""

import os
import sys
from typing import Callable, Tuple

from .c_abi import (
    _init_darwin_commoncrypto,
    _init_posix_openssl,
    _init_py_cryptodome,
    _init_py_cryptography,
    _init_windows_cng,
)
from .kat import test_engine_kat
from .pure import pure_aes_gcm_encrypt


def _resolve_active_crypto_engine() -> Tuple[
    str, Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    if os.environ.get("KYKLOI_CRYPTO_ENGINE") == "pure":
        if test_engine_kat(pure_aes_gcm_encrypt):
            return "Pure-Python AES-GCM (Forced Fallback)", pure_aes_gcm_encrypt

    # Priority Tier 1: Native OS C-ABI via ctypes
    if sys.platform == "darwin":
        darwin_fn = _init_darwin_commoncrypto()
        if darwin_fn and test_engine_kat(darwin_fn):
            return "Apple CommonCrypto (libSystem / NEON / AES-NI)", darwin_fn

        openssl_fn = _init_posix_openssl()
        if openssl_fn and test_engine_kat(openssl_fn):
            return "Safe OpenSSL EVP (MacPorts / Homebrew / sys.prefix)", openssl_fn

    elif sys.platform == "win32":
        cng_fn = _init_windows_cng()
        if cng_fn and test_engine_kat(cng_fn):
            return "Windows CNG (bcrypt.dll / AES-NI)", cng_fn
    else:
        openssl_fn = _init_posix_openssl()
        if openssl_fn and test_engine_kat(openssl_fn):
            return "System OpenSSL EVP (libcrypto / AES-NI / NEON)", openssl_fn

    # Priority Tier 2: Compiled Site Packages
    crypto_fn = _init_py_cryptography()
    if crypto_fn and test_engine_kat(crypto_fn):
        return "Python cryptography (OpenSSL C-Extension)", crypto_fn

    cryptodome_fn = _init_py_cryptodome()
    if cryptodome_fn and test_engine_kat(cryptodome_fn):
        return "Python pycryptodome (Hardware Accelerated)", cryptodome_fn

    # Priority Tier 3: Pure-Python Fallback Baseline
    if test_engine_kat(pure_aes_gcm_encrypt):
        return "Pure-Python AES-GCM (Zero-Dependency Fallback)", pure_aes_gcm_encrypt

    raise RuntimeError("CRITICAL: All cryptographic engines failed NIST KAT self-test.")


ACTIVE_ENGINE_NAME, ACTIVE_ENCRYPT_FN = _resolve_active_crypto_engine()


def aes_gcm_encrypt(key: bytes, iv: bytes, plaintext: bytes) -> Tuple[bytes, bytes]:
    """Encrypts plaintext with AES-256-GCM using the active hardware or C-ABI engine."""
    return ACTIVE_ENCRYPT_FN(key, iv, plaintext)


def verify_cryptographic_engine() -> None:
    """Verifies that the active cryptographic engine passes NIST KAT validation."""
    if not test_engine_kat(ACTIVE_ENCRYPT_FN):
        raise RuntimeError(
            f"CRITICAL: NIST KAT verification failed for active engine: {ACTIVE_ENGINE_NAME}"
        )


__all__ = [
    "_resolve_active_crypto_engine",
    "ACTIVE_ENGINE_NAME",
    "ACTIVE_ENCRYPT_FN",
    "aes_gcm_encrypt",
    "verify_cryptographic_engine",
]

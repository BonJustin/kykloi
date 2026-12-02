"""
kykloi.crypto.envelope - Key derivation and cryptographic envelope packaging routines.
Part of Project Kykloi.
"""

import base64
import hashlib
import os
from pathlib import Path

from .resolver import aes_gcm_encrypt


def compute_passphrase_fingerprint(passphrase: str) -> str:
    """Computes a collision-resistant fingerprint of the passphrase for rotation and caching."""
    salt = b"kykloi:key_rotation_fingerprint:v1"
    return hashlib.sha256(salt + passphrase.encode("utf-8")).hexdigest()


def derive_key(passphrase: str, salt: bytes) -> bytes:
    """Derives a 256-bit symmetric encryption key using PBKDF2-HMAC-SHA256 (100k rounds)."""
    return hashlib.pbkdf2_hmac(
        "sha256", passphrase.encode("utf-8"), salt, 100_000, dklen=32
    )


def encrypt_payload(html_content: str, passphrase: str) -> str:
    """
    Encrypts UTF-8 plaintext HTML with AES-256-GCM.
    Envelope format: salt(16) + iv(12) + ciphertext(N) + tag(16) -> Base64 string.
    """
    salt = os.urandom(16)
    iv = os.urandom(12)
    key = derive_key(passphrase, salt)
    pt_bytes = html_content.encode("utf-8")
    ciphertext, tag = aes_gcm_encrypt(key, iv, pt_bytes)
    envelope = salt + iv + ciphertext + tag
    return base64.b64encode(envelope).decode("ascii")


def encrypt_binary_file(src_path: Path, dst_path: Path, passphrase: str) -> None:
    """
    Encrypts a binary media/asset file with AES-256-GCM.
    Binary envelope layout: salt(16) + iv(12) + ciphertext(N) + tag(16).
    """
    with open(src_path, "rb") as f:
        plaintext = f.read()

    salt = os.urandom(16)
    iv = os.urandom(12)
    key = derive_key(passphrase, salt)
    ciphertext, tag = aes_gcm_encrypt(key, iv, plaintext)
    envelope = salt + iv + ciphertext + tag

    dst_path.parent.mkdir(parents=True, exist_ok=True)
    tmp_path = dst_path.with_suffix(dst_path.suffix + ".tmp")
    with open(tmp_path, "wb") as f:
        f.write(envelope)
    tmp_path.replace(dst_path)


__all__ = [
    "compute_passphrase_fingerprint",
    "derive_key",
    "encrypt_payload",
    "encrypt_binary_file",
]

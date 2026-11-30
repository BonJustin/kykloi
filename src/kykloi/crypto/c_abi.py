"""
kykloi.crypto.c_abi - Accelerated C-ABI and Extension Crypto Engine Loaders.
Part of Project Kykloi.
Supports Apple CommonCrypto (macOS), Windows CNG (Windows), OpenSSL EVP (POSIX),
and Python cryptography / pycryptodome fallback packages.
"""

import ctypes
import ctypes.util
import os
import sys
from pathlib import Path
from typing import Callable, Optional, Tuple


def _init_darwin_commoncrypto() -> Optional[
    Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    if sys.platform != "darwin":
        return None

    try:
        lib = ctypes.CDLL("/usr/lib/libSystem.B.dylib")
        if not hasattr(lib, "CCCryptorGCMOneshotEncrypt"):
            return None

        fn = lib.CCCryptorGCMOneshotEncrypt
        fn.restype = ctypes.c_int32
        fn.argtypes = [
            ctypes.c_uint32,
            ctypes.c_void_p,
            ctypes.c_size_t,
            ctypes.c_void_p,
            ctypes.c_size_t,
            ctypes.c_void_p,
            ctypes.c_size_t,
            ctypes.c_void_p,
            ctypes.c_size_t,
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.c_size_t,
        ]

        def _encrypt_commoncrypto(
            key: bytes, iv: bytes, plaintext: bytes
        ) -> Tuple[bytes, bytes]:
            pt_len = len(plaintext)
            ct = ctypes.create_string_buffer(max(1, pt_len))
            tag = ctypes.create_string_buffer(16)

            st = fn(
                0,
                key,
                len(key),
                iv,
                len(iv),
                None,
                0,
                plaintext if pt_len > 0 else None,
                pt_len,
                ct,
                tag,
                16,
            )
            if st != 0:
                raise RuntimeError(f"CommonCrypto error code: {st}")

            return bytes(ct.raw[:pt_len]), bytes(tag.raw)

        return _encrypt_commoncrypto
    except Exception:
        return None


class _BCRYPT_AUTHENTICATED_CIPHER_MODE_INFO(ctypes.Structure):
    _fields_ = [
        ("cbSize", ctypes.c_ulong),
        ("dwInfoVersion", ctypes.c_ulong),
        ("pbNonce", ctypes.c_void_p),
        ("cbNonce", ctypes.c_ulong),
        ("pbAuthData", ctypes.c_void_p),
        ("cbAuthData", ctypes.c_ulong),
        ("pbTag", ctypes.c_void_p),
        ("cbTag", ctypes.c_ulong),
        ("pbMacContext", ctypes.c_void_p),
        ("cbMacContext", ctypes.c_ulong),
        ("cbAAD", ctypes.c_ulong),
        ("cbData", ctypes.c_ulonglong),
        ("dwFlags", ctypes.c_ulong),
    ]


_CNG_ALG_HANDLE: Optional[ctypes.c_void_p] = None


def _init_windows_cng() -> Optional[
    Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    global _CNG_ALG_HANDLE
    if sys.platform != "win32":
        return None

    try:
        bcrypt = ctypes.windll.bcrypt  # type: ignore[attr-defined]

        alg_handle = ctypes.c_void_p()
        status = bcrypt.BCryptOpenAlgorithmProvider(
            ctypes.byref(alg_handle),
            ctypes.c_wchar_p("AES"),
            None,
            ctypes.c_ulong(0),
        )
        if status != 0:
            return None

        chain_mode = "ChainingModeGCM\0".encode("utf-16le")
        status = bcrypt.BCryptSetProperty(
            alg_handle,
            ctypes.c_wchar_p("ChainingMode"),
            chain_mode,
            ctypes.c_ulong(len(chain_mode)),
            ctypes.c_ulong(0),
        )
        if status != 0:
            bcrypt.BCryptCloseAlgorithmProvider(alg_handle, ctypes.c_ulong(0))
            return None

        _CNG_ALG_HANDLE = alg_handle

        def _encrypt_cng(
            key: bytes, iv: bytes, plaintext: bytes
        ) -> Tuple[bytes, bytes]:
            key_handle = ctypes.c_void_p()
            st = bcrypt.BCryptGenerateSymmetricKey(
                _CNG_ALG_HANDLE,
                ctypes.byref(key_handle),
                None,
                ctypes.c_ulong(0),
                ctypes.c_char_p(key),
                ctypes.c_ulong(len(key)),
                ctypes.c_ulong(0),
            )
            if st != 0:
                raise RuntimeError(f"BCryptGenerateSymmetricKey error: {hex(st)}")

            try:
                c_iv = ctypes.create_string_buffer(iv, len(iv))
                c_tag = ctypes.create_string_buffer(16)

                auth_info = _BCRYPT_AUTHENTICATED_CIPHER_MODE_INFO()
                auth_info.cbSize = ctypes.sizeof(_BCRYPT_AUTHENTICATED_CIPHER_MODE_INFO)
                auth_info.dwInfoVersion = 1
                auth_info.pbNonce = ctypes.cast(c_iv, ctypes.c_void_p)
                auth_info.cbNonce = len(iv)
                auth_info.pbTag = ctypes.cast(c_tag, ctypes.c_void_p)
                auth_info.cbTag = 16

                pt_len = len(plaintext)
                out_buf = ctypes.create_string_buffer(max(1, pt_len))
                bytes_done = ctypes.c_ulong(0)

                st = bcrypt.BCryptEncrypt(
                    key_handle,
                    ctypes.c_char_p(plaintext) if pt_len > 0 else None,
                    ctypes.c_ulong(pt_len),
                    ctypes.byref(auth_info),
                    None,
                    ctypes.c_ulong(0),
                    out_buf,
                    ctypes.c_ulong(pt_len),
                    ctypes.byref(bytes_done),
                    ctypes.c_ulong(0),
                )
                if st != 0:
                    raise RuntimeError(f"BCryptEncrypt error: {hex(st)}")

                return bytes(out_buf.raw[: bytes_done.value]), bytes(c_tag.raw)
            finally:
                bcrypt.BCryptDestroyKey(key_handle)

        return _encrypt_cng
    except Exception:
        return None


def _is_safe_posix_libcrypto_path(path: str) -> bool:
    if sys.platform == "darwin":
        clean = path.strip()
        if clean in ("crypto", "libcrypto", "libcrypto.dylib", "libcrypto.35.dylib"):
            return False
        try:
            resolved = str(Path(clean).resolve())
        except Exception:
            resolved = clean
        if resolved.startswith(("/usr/lib/", "/System/", "/Library/Apple/")):
            return False
    return True


def _find_posix_libcrypto() -> Optional[ctypes.CDLL]:
    candidates: list[str] = []

    py_lib_dir = Path(sys.prefix) / "lib"
    if py_lib_dir.is_dir():
        for pattern in ("libcrypto*.dylib", "libcrypto*.so*"):
            for found in sorted(py_lib_dir.glob(pattern)):
                candidates.append(str(found))

    if sys.platform == "darwin":
        candidates.extend(
            [
                "/opt/homebrew/opt/openssl@3/lib/libcrypto.dylib",
                "/opt/homebrew/opt/openssl@1.1/lib/libcrypto.dylib",
                "/opt/homebrew/lib/libcrypto.dylib",
                "/usr/local/opt/openssl@3/lib/libcrypto.dylib",
                "/usr/local/opt/openssl@1.1/lib/libcrypto.dylib",
                "/usr/local/lib/libcrypto.dylib",
                "/opt/local/lib/libcrypto.dylib",
                "/opt/local/lib/openssl-3/libcrypto.dylib",
                "/opt/local/lib/openssl-1.1/libcrypto.dylib",
            ]
        )
    else:
        for name in ("crypto", "libcrypto"):
            path = ctypes.util.find_library(name)
            if path:
                candidates.append(path)

        candidates.extend(
            [
                "libcrypto.so.3",
                "libcrypto.so.1.1",
                "libcrypto.so",
                "/lib/libcrypto.so.3",
                "/lib/libcrypto.so.1.1",
                "/lib64/libcrypto.so.3",
                "/lib64/libcrypto.so.1.1",
                "/usr/lib/x86_64-linux-gnu/libcrypto.so.3",
                "/usr/lib/aarch64-linux-gnu/libcrypto.so.3",
                "/usr/lib/x86_64-linux-gnu/libcrypto.so.1.1",
                "/usr/lib/aarch64-linux-gnu/libcrypto.so.1.1",
                "/usr/lib64/libcrypto.so.3",
                "/usr/lib64/libcrypto.so.1.1",
                "/usr/lib/libcrypto.so.3",
                "/usr/lib/libcrypto.so.1.1",
                "/usr/lib/libcrypto.so",
                "/usr/local/lib/libcrypto.so.3",
                "/usr/local/lib/libcrypto.so.1.1",
                "/usr/local/lib/libcrypto.so",
                "/usr/local/lib64/libcrypto.so",
            ]
        )

    required_symbols = (
        "EVP_CIPHER_CTX_new",
        "EVP_CIPHER_CTX_free",
        "EVP_aes_256_gcm",
        "EVP_EncryptInit_ex",
        "EVP_CIPHER_CTX_ctrl",
        "EVP_EncryptUpdate",
        "EVP_EncryptFinal_ex",
    )

    for p in candidates:
        if not _is_safe_posix_libcrypto_path(p):
            continue
        if "/" in p and not os.path.isfile(p):
            continue
        try:
            lib = ctypes.CDLL(p)
            if all(hasattr(lib, sym) for sym in required_symbols):
                return lib
        except OSError:
            continue

    return None


def _init_posix_openssl() -> Optional[
    Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    lib = _find_posix_libcrypto()
    if not lib:
        return None

    try:
        lib.EVP_CIPHER_CTX_new.restype = ctypes.c_void_p
        lib.EVP_CIPHER_CTX_new.argtypes = []

        lib.EVP_CIPHER_CTX_free.restype = None
        lib.EVP_CIPHER_CTX_free.argtypes = [ctypes.c_void_p]

        lib.EVP_aes_256_gcm.restype = ctypes.c_void_p
        lib.EVP_aes_256_gcm.argtypes = []

        lib.EVP_EncryptInit_ex.restype = ctypes.c_int
        lib.EVP_EncryptInit_ex.argtypes = [
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.c_char_p,
            ctypes.c_char_p,
        ]

        lib.EVP_CIPHER_CTX_ctrl.restype = ctypes.c_int
        lib.EVP_CIPHER_CTX_ctrl.argtypes = [
            ctypes.c_void_p,
            ctypes.c_int,
            ctypes.c_int,
            ctypes.c_void_p,
        ]

        lib.EVP_EncryptUpdate.restype = ctypes.c_int
        lib.EVP_EncryptUpdate.argtypes = [
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.POINTER(ctypes.c_int),
            ctypes.c_char_p,
            ctypes.c_int,
        ]

        lib.EVP_EncryptFinal_ex.restype = ctypes.c_int
        lib.EVP_EncryptFinal_ex.argtypes = [
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.POINTER(ctypes.c_int),
        ]

        EVP_CTRL_GCM_SET_IVLEN = 0x9
        EVP_CTRL_GCM_GET_TAG = 0x10

        def _encrypt_openssl(
            key: bytes, iv: bytes, plaintext: bytes
        ) -> Tuple[bytes, bytes]:
            ctx = lib.EVP_CIPHER_CTX_new()
            if not ctx:
                raise RuntimeError("EVP_CIPHER_CTX_new allocation failure.")

            try:
                cipher = lib.EVP_aes_256_gcm()
                if lib.EVP_EncryptInit_ex(ctx, cipher, None, None, None) != 1:
                    raise RuntimeError("EVP_EncryptInit_ex cipher bind failed.")

                if (
                    lib.EVP_CIPHER_CTX_ctrl(ctx, EVP_CTRL_GCM_SET_IVLEN, len(iv), None)
                    != 1
                ):
                    raise RuntimeError(
                        "EVP_CIPHER_CTX_ctrl IV length assignment failed."
                    )

                if lib.EVP_EncryptInit_ex(ctx, None, None, key, iv) != 1:
                    raise RuntimeError(
                        "EVP_EncryptInit_ex key/iv initialization failed."
                    )

                pt_len = len(plaintext)
                c_ct = ctypes.create_string_buffer(max(1, pt_len + 16))
                out_len = ctypes.c_int(0)

                if pt_len > 0:
                    if (
                        lib.EVP_EncryptUpdate(
                            ctx, c_ct, ctypes.byref(out_len), plaintext, pt_len
                        )
                        != 1
                    ):
                        raise RuntimeError("EVP_EncryptUpdate failed.")

                total_len = out_len.value
                final_buf = ctypes.create_string_buffer(16)
                final_len = ctypes.c_int(0)
                if (
                    lib.EVP_EncryptFinal_ex(ctx, final_buf, ctypes.byref(final_len))
                    != 1
                ):
                    raise RuntimeError("EVP_EncryptFinal_ex failed.")

                tag = ctypes.create_string_buffer(16)
                if lib.EVP_CIPHER_CTX_ctrl(ctx, EVP_CTRL_GCM_GET_TAG, 16, tag) != 1:
                    raise RuntimeError("EVP_CIPHER_CTX_ctrl tag extraction failed.")

                return bytes(c_ct.raw[:total_len]), bytes(tag.raw)
            finally:
                lib.EVP_CIPHER_CTX_free(ctx)

        return _encrypt_openssl
    except Exception:
        return None


def _init_py_cryptography() -> Optional[
    Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    try:
        from cryptography.hazmat.primitives.ciphers.aead import AESGCM

        def _encrypt(key: bytes, iv: bytes, plaintext: bytes) -> Tuple[bytes, bytes]:
            ct_tag = AESGCM(key).encrypt(iv, plaintext, None)
            return ct_tag[:-16], ct_tag[-16:]

        return _encrypt
    except ImportError:
        return None


def _init_py_cryptodome() -> Optional[
    Callable[[bytes, bytes, bytes], Tuple[bytes, bytes]]
]:
    try:
        from Cryptodome.Cipher import AES  # type: ignore[import-not-found]

        def _encrypt(key: bytes, iv: bytes, plaintext: bytes) -> Tuple[bytes, bytes]:
            cipher = AES.new(key, AES.MODE_GCM, nonce=iv)
            ct, tag = cipher.encrypt_and_digest(plaintext)
            return ct, tag

        return _encrypt
    except ImportError:
        return None


__all__ = [
    "_init_darwin_commoncrypto",
    "_init_windows_cng",
    "_is_safe_posix_libcrypto_path",
    "_find_posix_libcrypto",
    "_init_posix_openssl",
    "_init_py_cryptography",
    "_init_py_cryptodome",
]

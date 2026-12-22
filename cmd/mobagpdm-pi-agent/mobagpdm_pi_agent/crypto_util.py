from __future__ import annotations

import hashlib
import os

from cryptography.hazmat.primitives.ciphers.aead import AESGCM


def derive_key(secret: str) -> bytes:
    return hashlib.sha256(secret.encode("utf-8")).digest()


def seal(secret: str, plain: bytes) -> bytes:
    key = derive_key(secret)
    aesgcm = AESGCM(key)
    nonce = os.urandom(12)
    ct = aesgcm.encrypt(nonce, plain, None)
    return nonce + ct


def open_blob(secret: str, blob: bytes) -> bytes:
    key = derive_key(secret)
    aesgcm = AESGCM(key)
    if len(blob) < 13:
        raise ValueError("blob demasiado corto")
    nonce, ct = blob[:12], blob[12:]
    return aesgcm.decrypt(nonce, ct, None)
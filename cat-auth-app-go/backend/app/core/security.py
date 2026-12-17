"""Utilidades de seguridad: hashing de contraseñas (bcrypt) y tokens JWT."""
from datetime import datetime, timedelta, timezone

import bcrypt
import jwt

from app.core.config import settings


def hash_password(password: str) -> str:
    return bcrypt.hashpw(password.encode("utf-8"), bcrypt.gensalt()).decode("utf-8")


def verify_password(password: str, hashed: str) -> bool:
    try:
        return bcrypt.checkpw(password.encode("utf-8"), hashed.encode("utf-8"))
    except ValueError:
        # Hash corrupto o contraseña > 72 bytes
        return False


# Hash ficticio para igualar tiempos de respuesta cuando el usuario no existe
# (mitiga la enumeración de usuarios por timing).
DUMMY_HASH = hash_password("dummy-password-timing-attack")


def create_access_token(subject: str | int, expires_minutes: int | None = None) -> tuple[str, int]:
    """Crea un JWT firmado. Devuelve (token, segundos_de_expiración)."""
    minutes = expires_minutes or settings.access_token_expire_minutes
    now = datetime.now(timezone.utc)
    payload = {
        "sub": str(subject),
        "iat": now,
        "exp": now + timedelta(minutes=minutes),
        "type": "access",
    }
    token = jwt.encode(payload, settings.secret_key, algorithm=settings.algorithm)
    return token, minutes * 60


def decode_access_token(token: str) -> str | None:
    """Devuelve el 'sub' del token si es válido; None si es inválido o expiró."""
    try:
        payload = jwt.decode(token, settings.secret_key, algorithms=[settings.algorithm])
    except jwt.PyJWTError:
        return None
    if payload.get("type") != "access":
        return None
    return payload.get("sub")

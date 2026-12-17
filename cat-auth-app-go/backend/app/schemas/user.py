"""Esquemas Pydantic de usuario y autenticación (validaciones de entrada/salida)."""
import re
from datetime import datetime

from pydantic import (
    BaseModel,
    ConfigDict,
    EmailStr,
    Field,
    ValidationInfo,
    field_validator,
)

# Letras (incluye acentos y ñ), separadas por un espacio, guion o apóstrofe.
NAME_PATTERN = re.compile(r"^[A-Za-zÀ-ÖØ-öø-ÿ]+(?:[ '\-][A-Za-zÀ-ÖØ-öø-ÿ]+)*$")


def _clean_name(value: str, label: str) -> str:
    if not isinstance(value, str):
        raise ValueError(f"El {label} debe ser texto")
    value = " ".join(value.split())  # trim + colapsa espacios
    if value and not NAME_PATTERN.match(value):
        raise ValueError(f"El {label} solo puede contener letras, espacios, guiones o apóstrofes")
    return value


class UserCreate(BaseModel):
    """Datos de registro."""

    first_name: str = Field(min_length=2, max_length=50, examples=["Ana"])
    last_name: str = Field(min_length=2, max_length=50, examples=["Pérez"])
    email: EmailStr = Field(examples=["ana@example.com"])
    password: str = Field(min_length=8, max_length=72, examples=["Gatito123"])
    confirm_password: str = Field(examples=["Gatito123"])

    @field_validator("first_name", mode="before")
    @classmethod
    def validate_first_name(cls, v):
        return _clean_name(v, "nombre")

    @field_validator("last_name", mode="before")
    @classmethod
    def validate_last_name(cls, v):
        return _clean_name(v, "apellido")

    @field_validator("email")
    @classmethod
    def normalize_email(cls, v: str) -> str:
        return v.strip().lower()

    @field_validator("password")
    @classmethod
    def validate_password_strength(cls, v: str) -> str:
        problems = []
        if not re.search(r"[A-Z]", v):
            problems.append("una mayúscula")
        if not re.search(r"[a-z]", v):
            problems.append("una minúscula")
        if not re.search(r"\d", v):
            problems.append("un número")
        if problems:
            raise ValueError("La contraseña debe contener al menos " + ", ".join(problems))
        if re.search(r"\s", v):
            raise ValueError("La contraseña no puede contener espacios")
        if len(v.encode("utf-8")) > 72:  # límite de bcrypt
            raise ValueError("La contraseña es demasiado larga")
        return v

    @field_validator("confirm_password")
    @classmethod
    def passwords_match(cls, v: str, info: ValidationInfo) -> str:
        password = info.data.get("password")
        # Si 'password' falló su propia validación no estará en info.data
        if password is not None and v != password:
            raise ValueError("Las contraseñas no coinciden")
        return v


class UserLogin(BaseModel):
    email: EmailStr = Field(examples=["ana@example.com"])
    password: str = Field(min_length=1, max_length=128, examples=["Gatito123"])

    @field_validator("email")
    @classmethod
    def normalize_email(cls, v: str) -> str:
        return v.strip().lower()


class UserOut(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: int
    first_name: str
    last_name: str
    email: EmailStr
    created_at: datetime


class Token(BaseModel):
    access_token: str
    token_type: str = "bearer"
    expires_in: int = Field(description="Segundos hasta la expiración")
    user: UserOut


class EmailAvailability(BaseModel):
    email: EmailStr
    available: bool

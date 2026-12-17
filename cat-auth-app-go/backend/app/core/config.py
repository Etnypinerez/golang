"""Configuración centralizada de la aplicación (variables de entorno / .env)."""
from functools import lru_cache
from pathlib import Path

from pydantic_settings import BaseSettings, SettingsConfigDict

BACKEND_DIR = Path(__file__).resolve().parents[2]
PROJECT_DIR = BACKEND_DIR.parent
FRONTEND_DIR = PROJECT_DIR / "frontend"


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=BACKEND_DIR / ".env", env_file_encoding="utf-8", extra="ignore"
    )

    app_name: str = "Cat Explorer API"
    app_version: str = "1.0.0"

    # Seguridad / JWT
    secret_key: str = "dev-secret-key-cambiar-en-produccion-0123456789abcdef"
    algorithm: str = "HS256"
    access_token_expire_minutes: int = 60

    # Base de datos
    database_url: str = f"sqlite:///{(BACKEND_DIR / 'app.db').as_posix()}"

    # The Cat API
    cat_api_base_url: str = "https://api.thecatapi.com/v1"
    cat_api_key: str | None = None
    cat_api_timeout: float = 10.0
    # Fallback sin API key (razas y datos curiosos)
    cat_facts_base_url: str = "https://catfact.ninja"

    # CORS (útil si el frontend se sirve desde otro origen, p. ej. Live Server)
    cors_origins: list[str] = [
        "http://localhost:8000",
        "http://127.0.0.1:8000",
        "http://localhost:5500",
        "http://127.0.0.1:5500",
    ]


@lru_cache
def get_settings() -> Settings:
    return Settings()


settings = get_settings()

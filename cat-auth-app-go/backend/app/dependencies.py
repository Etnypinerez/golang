"""Dependencias reutilizables (inyección de dependencias de FastAPI)."""
from fastapi import Depends, HTTPException, Request, status
from fastapi.security import OAuth2PasswordBearer
from sqlalchemy.orm import Session

from app.core.config import settings
from app.core.security import decode_access_token
from app.db.database import get_db
from app.models.user import User
from app.services import user_service
from app.services.cat_api import CatAPIService

# tokenUrl habilita el botón "Authorize" de Swagger (/docs)
oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/api/auth/token", auto_error=False)


def get_current_user(
    token: str | None = Depends(oauth2_scheme),
    db: Session = Depends(get_db),
) -> User:
    credentials_exc = HTTPException(
        status_code=status.HTTP_401_UNAUTHORIZED,
        detail="No autenticado: token ausente, inválido o expirado",
        headers={"WWW-Authenticate": "Bearer"},
    )
    if not token:
        raise credentials_exc
    subject = decode_access_token(token)
    if subject is None or not subject.isdigit():
        raise credentials_exc
    user = user_service.get_user_by_id(db, int(subject))
    if user is None or not user.is_active:
        raise credentials_exc
    return user


def get_cat_service(request: Request) -> CatAPIService:
    state = request.app.state
    return CatAPIService(state.cat_client, state.facts_client, has_api_key=bool(settings.cat_api_key))

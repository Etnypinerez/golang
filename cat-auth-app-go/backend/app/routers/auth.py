"""Rutas de autenticación: registro, login y verificación de correo."""
from fastapi import APIRouter, Depends, HTTPException, Query, status
from fastapi.security import OAuth2PasswordRequestForm
from pydantic import EmailStr
from sqlalchemy.exc import IntegrityError
from sqlalchemy.orm import Session

from app.core.security import create_access_token
from app.db.database import get_db
from app.models.user import User
from app.schemas.user import EmailAvailability, Token, UserCreate, UserLogin, UserOut
from app.services import user_service

router = APIRouter(prefix="/api/auth", tags=["Autenticación"])

EMAIL_TAKEN = "El correo electrónico ya está registrado"
BAD_CREDENTIALS = "Correo o contraseña incorrectos"


def _build_token(user: User) -> Token:
    token, expires_in = create_access_token(user.id)
    return Token(access_token=token, expires_in=expires_in, user=UserOut.model_validate(user))


@router.post(
    "/register",
    response_model=UserOut,
    status_code=status.HTTP_201_CREATED,
    summary="Registrar un nuevo usuario",
    responses={409: {"description": EMAIL_TAKEN}, 422: {"description": "Datos inválidos"}},
)
def register(payload: UserCreate, db: Session = Depends(get_db)):
    if user_service.get_user_by_email(db, payload.email):
        raise HTTPException(status_code=status.HTTP_409_CONFLICT, detail=EMAIL_TAKEN)
    try:
        return user_service.create_user(db, payload)
    except IntegrityError:
        # Condición de carrera: otro registro con el mismo correo se insertó antes
        db.rollback()
        raise HTTPException(status_code=status.HTTP_409_CONFLICT, detail=EMAIL_TAKEN)


@router.post(
    "/login",
    response_model=Token,
    summary="Iniciar sesión (JSON)",
    responses={401: {"description": BAD_CREDENTIALS}},
)
def login(payload: UserLogin, db: Session = Depends(get_db)):
    user = user_service.authenticate_user(db, payload.email, payload.password)
    if not user:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail=BAD_CREDENTIALS,
            headers={"WWW-Authenticate": "Bearer"},
        )
    if not user.is_active:
        raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="Usuario inactivo")
    return _build_token(user)


@router.post(
    "/token",
    response_model=Token,
    summary="Iniciar sesión (formulario OAuth2, usado por Swagger UI)",
)
def login_form(form: OAuth2PasswordRequestForm = Depends(), db: Session = Depends(get_db)):
    """`username` corresponde al correo electrónico."""
    user = user_service.authenticate_user(db, form.username, form.password)
    if not user:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail=BAD_CREDENTIALS,
            headers={"WWW-Authenticate": "Bearer"},
        )
    return _build_token(user)


@router.get(
    "/check-email",
    response_model=EmailAvailability,
    summary="Comprobar si un correo está disponible",
)
def check_email(email: EmailStr = Query(...), db: Session = Depends(get_db)):
    email = email.strip().lower()
    return EmailAvailability(email=email, available=user_service.get_user_by_email(db, email) is None)

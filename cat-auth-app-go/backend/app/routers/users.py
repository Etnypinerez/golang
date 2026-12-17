from fastapi import APIRouter, Depends

from app.dependencies import get_current_user
from app.models.user import User
from app.schemas.user import UserOut

router = APIRouter(prefix="/api/users", tags=["Usuarios"])


@router.get("/me", response_model=UserOut, summary="Datos del usuario autenticado")
def read_me(current_user: User = Depends(get_current_user)):
    return current_user

"""Rutas protegidas que consumen las APIs de gatos a través del servicio."""
from typing import Annotated

from fastapi import APIRouter, Depends, Path, Query

from app.dependencies import get_cat_service, get_current_user
from app.schemas.cat import Breed, CatFact, CatImage, DataSource
from app.services.cat_api import CatAPIService

# Todas las rutas de este router exigen un JWT válido
router = APIRouter(
    prefix="/api/cats",
    tags=["Gatos (The Cat API)"],
    dependencies=[Depends(get_current_user)],
    responses={401: {"description": "No autenticado"}, 502: {"description": "Error de la API externa"}},
)

ID_PATTERN = r"^[a-zA-Z0-9-]{2,60}$"
BreedId = Annotated[str, Path(pattern=ID_PATTERN, description="ID de raza, p. ej. 'beng'")]


@router.get("/source", response_model=DataSource, summary="Proveedor de datos activo")
def data_source(service: CatAPIService = Depends(get_cat_service)):
    return service.source()


@router.get("/breeds", response_model=list[Breed], summary="Listar razas (paginado)")
async def list_breeds(
    page: int = Query(0, ge=0, le=100),
    limit: int = Query(20, ge=1, le=100),
    service: CatAPIService = Depends(get_cat_service),
):
    return await service.list_breeds(page=page, limit=limit)


@router.get("/breeds/search", response_model=list[Breed], summary="Buscar razas por nombre")
async def search_breeds(
    q: str = Query(..., min_length=1, max_length=50, description="Texto a buscar"),
    service: CatAPIService = Depends(get_cat_service),
):
    query = q.strip()
    if not query:
        return []
    return await service.search_breeds(query)


@router.get("/breeds/{breed_id}", response_model=Breed, summary="Detalle de una raza")
async def get_breed(breed_id: BreedId, service: CatAPIService = Depends(get_cat_service)):
    return await service.get_breed(breed_id.lower())


@router.get("/images", response_model=list[CatImage], summary="Imágenes aleatorias (opcional por raza)")
async def get_images(
    limit: int = Query(9, ge=1, le=10),
    breed_id: str | None = Query(None, pattern=ID_PATTERN),
    service: CatAPIService = Depends(get_cat_service),
):
    return await service.get_images(limit=limit, breed_id=breed_id.lower() if breed_id else None)


@router.get("/fact", response_model=CatFact, summary="Dato curioso aleatorio (Cat Facts API)")
async def random_fact(service: CatAPIService = Depends(get_cat_service)):
    return await service.random_fact()

"""Punto de entrada de la aplicación FastAPI."""
from contextlib import asynccontextmanager

import httpx
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from fastapi.staticfiles import StaticFiles

from app.core.config import FRONTEND_DIR, settings
from app.core.errors import register_exception_handlers
from app.db.database import init_db
from app.routers import auth, cats, users


@asynccontextmanager
async def lifespan(app: FastAPI):
    init_db()
    headers = {"x-api-key": settings.cat_api_key} if settings.cat_api_key else {}
    # Clientes HTTP reutilizables (pool de conexiones) para toda la app
    app.state.cat_client = httpx.AsyncClient(
        base_url=settings.cat_api_base_url, headers=headers, timeout=settings.cat_api_timeout
    )
    app.state.facts_client = httpx.AsyncClient(
        base_url=settings.cat_facts_base_url, timeout=settings.cat_api_timeout
    )
    yield
    await app.state.cat_client.aclose()
    await app.state.facts_client.aclose()


app = FastAPI(
    title=settings.app_name,
    version=settings.app_version,
    description="API con registro, login (JWT) y consumo de The Cat API.",
    lifespan=lifespan,
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.cors_origins,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

register_exception_handlers(app)

app.include_router(auth.router)
app.include_router(users.router)
app.include_router(cats.router)


@app.get("/api/health", tags=["Sistema"], summary="Estado del servicio")
def health():
    return {"status": "ok"}


# El frontend estático se monta al final para no tapar las rutas /api
if FRONTEND_DIR.exists():
    app.mount("/", StaticFiles(directory=FRONTEND_DIR, html=True), name="frontend")

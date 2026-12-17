"""Esquemas normalizados de los datos devueltos por The Cat API."""
from pydantic import BaseModel


class Breed(BaseModel):
    id: str
    name: str
    origin: str | None = None
    temperament: str | None = None
    description: str | None = None
    life_span: str | None = None
    weight_kg: str | None = None
    wikipedia_url: str | None = None
    image_url: str | None = None
    # Puntuaciones 1-5 que entrega The Cat API
    affection_level: int | None = None
    energy_level: int | None = None
    intelligence: int | None = None
    child_friendly: int | None = None
    dog_friendly: int | None = None
    # Campos extra disponibles en el fallback (Cat Facts API)
    coat: str | None = None
    pattern: str | None = None


class BreedSummary(BaseModel):
    id: str
    name: str


class CatImage(BaseModel):
    id: str
    url: str
    width: int | None = None
    height: int | None = None
    breeds: list[BreedSummary] = []


class CatFact(BaseModel):
    fact: str


class DataSource(BaseModel):
    breeds_provider: str
    images_provider: str
    api_key_configured: bool

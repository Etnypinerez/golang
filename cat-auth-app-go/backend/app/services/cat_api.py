"""Cliente de APIs de gatos.

Proveedor principal: The Cat API (https://thecatapi.com).
  - Los endpoints de razas (/breeds, /breeds/search) requieren API key.
  - /images/search funciona sin key.
Fallback sin key: Cat Facts API (https://catfact.ninja) para razas y datos curiosos.

El frontend nunca llama directamente a las APIs externas: el backend actúa como
proxy autenticado, oculta la API key, normaliza las respuestas y traduce errores.
"""
import re
import unicodedata
from typing import Any

import httpx

from app.schemas.cat import Breed, BreedSummary, CatFact, CatImage, DataSource

CDN_IMAGE_URL = "https://cdn2.thecatapi.com/images/{id}.jpg"


class CatAPIError(Exception):
    def __init__(self, status_code: int, detail: str):
        self.status_code = status_code
        self.detail = detail
        super().__init__(detail)


def slugify(text: str) -> str:
    text = unicodedata.normalize("NFKD", text).encode("ascii", "ignore").decode()
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


# ---------- Normalizadores ----------

def _breed_from_catapi(raw: dict[str, Any]) -> Breed:
    image = raw.get("image") or {}
    image_url = image.get("url")
    if not image_url and raw.get("reference_image_id"):
        image_url = CDN_IMAGE_URL.format(id=raw["reference_image_id"])
    return Breed(
        id=raw["id"],
        name=raw["name"],
        origin=raw.get("origin"),
        temperament=raw.get("temperament"),
        description=raw.get("description"),
        life_span=raw.get("life_span"),
        weight_kg=(raw.get("weight") or {}).get("metric"),
        wikipedia_url=raw.get("wikipedia_url"),
        image_url=image_url,
        affection_level=raw.get("affection_level"),
        energy_level=raw.get("energy_level"),
        intelligence=raw.get("intelligence"),
        child_friendly=raw.get("child_friendly"),
        dog_friendly=raw.get("dog_friendly"),
    )


def _breed_from_catfacts(raw: dict[str, Any]) -> Breed:
    name = raw.get("breed", "").strip()
    return Breed(
        id=slugify(name),
        name=name,
        origin=raw.get("country") or None,
        coat=raw.get("coat") or None,
        pattern=raw.get("pattern") or None,
        description=f"Tipo de origen: {raw['origin']}." if raw.get("origin") else None,
    )


def _image_from_raw(raw: dict[str, Any]) -> CatImage:
    return CatImage(
        id=raw["id"],
        url=raw["url"],
        width=raw.get("width"),
        height=raw.get("height"),
        breeds=[BreedSummary(id=b["id"], name=b["name"]) for b in raw.get("breeds") or []],
    )


class CatAPIService:
    def __init__(self, cat_client: httpx.AsyncClient, facts_client: httpx.AsyncClient, has_api_key: bool):
        self.cat_client = cat_client
        self.facts_client = facts_client
        self.has_api_key = has_api_key

    # ---------- HTTP con traducción de errores ----------
    @staticmethod
    async def _get(client: httpx.AsyncClient, path: str, params: dict[str, Any] | None = None) -> Any:
        source = "API externa"
        try:
            source = str(client.base_url.host)
            response = await client.get(path, params=params)
            response.raise_for_status()
            return response.json()
        except httpx.TimeoutException as exc:
            raise CatAPIError(504, f"{source} tardó demasiado en responder") from exc
        except httpx.HTTPStatusError as exc:
            code = exc.response.status_code
            if code in (400, 404):
                raise CatAPIError(404, "Recurso no encontrado en la API externa") from exc
            if code in (401, 403):
                raise CatAPIError(502, "API key de The Cat API inválida o sin permisos") from exc
            if code == 429:
                raise CatAPIError(429, "Límite de peticiones a la API externa alcanzado") from exc
            raise CatAPIError(502, f"Error al consultar {source}") from exc
        except httpx.RequestError as exc:
            raise CatAPIError(503, f"No se pudo conectar con {source}") from exc
        except ValueError as exc:  # JSON inválido
            raise CatAPIError(502, f"Respuesta inválida de {source}") from exc

    # ---------- Fallback Cat Facts ----------
    async def _catfacts_breeds(self) -> list[Breed]:
        breeds: list[Breed] = []
        page = 1
        while page <= 5:  # salvaguarda
            data = await self._get(self.facts_client, "/breeds", {"limit": 100, "page": page})
            breeds.extend(_breed_from_catfacts(b) for b in data.get("data", []) if b.get("breed"))
            if not data.get("next_page_url"):
                break
            page += 1
        return breeds

    # ---------- API pública del servicio ----------
    def source(self) -> DataSource:
        if self.has_api_key:
            return DataSource(breeds_provider="The Cat API", images_provider="The Cat API", api_key_configured=True)
        return DataSource(breeds_provider="Cat Facts API", images_provider="The Cat API", api_key_configured=False)

    async def list_breeds(self, page: int = 0, limit: int = 20) -> list[Breed]:
        if self.has_api_key:
            data = await self._get(self.cat_client, "/breeds", {"page": page, "limit": limit})
            return [_breed_from_catapi(b) for b in data]
        breeds = await self._catfacts_breeds()
        return breeds[page * limit:(page + 1) * limit]

    async def search_breeds(self, query: str) -> list[Breed]:
        if self.has_api_key:
            data = await self._get(self.cat_client, "/breeds/search", {"q": query, "attach_image": 1})
            return [_breed_from_catapi(b) for b in data]
        # Cat Facts no tiene endpoint de búsqueda: se consulta y se filtra en el backend
        q = query.lower()
        return [
            b for b in await self._catfacts_breeds()
            if q in b.name.lower() or q in (b.origin or "").lower()
        ]

    async def get_breed(self, breed_id: str) -> Breed:
        if self.has_api_key:
            data = await self._get(self.cat_client, f"/breeds/{breed_id}")
            if not data or "id" not in data:
                raise CatAPIError(404, f"La raza '{breed_id}' no existe")
            return _breed_from_catapi(data)
        for b in await self._catfacts_breeds():
            if b.id == breed_id:
                return b
        raise CatAPIError(404, f"La raza '{breed_id}' no existe")

    async def get_images(self, limit: int = 9, breed_id: str | None = None) -> list[CatImage]:
        params: dict[str, Any] = {"limit": limit}
        # breed_ids solo tiene sentido con IDs de The Cat API (modo con key)
        if breed_id and self.has_api_key:
            params["breed_ids"] = breed_id
        data = await self._get(self.cat_client, "/images/search", params)
        return [_image_from_raw(img) for img in data][:limit]

    async def random_fact(self) -> CatFact:
        data = await self._get(self.facts_client, "/fact")
        return CatFact(fact=data.get("fact", ""))

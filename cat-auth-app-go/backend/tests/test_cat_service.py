"""Tests unitarios del servicio de APIs externas usando httpx.MockTransport (sin red)."""
import asyncio

import httpx
import pytest

from app.services.cat_api import CatAPIError, CatAPIService, slugify

CATFACTS_BREEDS = {
    "data": [
        {"breed": "Abyssinian", "country": "Ethiopia", "origin": "Natural/Standard", "coat": "Short", "pattern": "Ticked"},
        {"breed": "American Curl", "country": "United States", "origin": "Mutation", "coat": "Short/Long", "pattern": "All"},
    ],
    "next_page_url": None,
}


def make_service(handler, has_key=False):
    transport = httpx.MockTransport(handler)
    cat = httpx.AsyncClient(base_url="https://api.thecatapi.com/v1", transport=transport)
    facts = httpx.AsyncClient(base_url="https://catfact.ninja", transport=transport)
    return CatAPIService(cat, facts, has_api_key=has_key)


def run(coro):
    return asyncio.run(coro)


def test_slugify():
    assert slugify("American Curl") == "american-curl"
    assert slugify("Ragdoll ñandú") == "ragdoll-nandu"


def test_fallback_search_without_key():
    def handler(req: httpx.Request):
        assert req.url.host == "catfact.ninja"
        return httpx.Response(200, json=CATFACTS_BREEDS)

    service = make_service(handler)
    result = run(service.search_breeds("curl"))
    assert [b.id for b in result] == ["american-curl"]
    assert result[0].origin == "United States"
    # también busca por país
    assert [b.name for b in run(service.search_breeds("ethio"))] == ["Abyssinian"]


def test_catapi_search_with_key():
    def handler(req: httpx.Request):
        assert req.url.path == "/v1/breeds/search" and req.url.params["q"] == "beng"
        return httpx.Response(200, json=[{"id": "beng", "name": "Bengal", "reference_image_id": "O3btzLlsO",
                                          "weight": {"metric": "3 - 7"}}])

    result = run(make_service(handler, has_key=True).search_breeds("beng"))
    assert result[0].image_url == "https://cdn2.thecatapi.com/images/O3btzLlsO.jpg"
    assert result[0].weight_kg == "3 - 7"


@pytest.mark.parametrize(
    "status,expected", [(403, 502), (404, 404), (429, 429), (500, 502)]
)
def test_error_translation(status, expected):
    service = make_service(lambda req: httpx.Response(status, json={}), has_key=True)
    with pytest.raises(CatAPIError) as exc:
        run(service.list_breeds())
    assert exc.value.status_code == expected


def test_connection_error():
    def handler(req):
        raise httpx.ConnectError("boom")

    with pytest.raises(CatAPIError) as exc:
        run(make_service(handler).get_images())
    assert exc.value.status_code == 503

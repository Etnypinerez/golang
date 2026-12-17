def test_cats_require_auth(client):
    for path in ("/api/cats/breeds", "/api/cats/breeds/search?q=ben", "/api/cats/images"):
        assert client.get(path).status_code == 401


def test_search_breeds(client, auth_headers):
    r = client.get("/api/cats/breeds/search", params={"q": "ben"}, headers=auth_headers)
    assert r.status_code == 200
    assert [b["id"] for b in r.json()] == ["beng"]


def test_search_validation(client, auth_headers):
    r = client.get("/api/cats/breeds/search", params={"q": ""}, headers=auth_headers)
    assert r.status_code == 422
    r = client.get("/api/cats/breeds/search", params={"q": "x" * 51}, headers=auth_headers)
    assert r.status_code == 422


def test_breed_detail_and_not_found(client, auth_headers):
    assert client.get("/api/cats/breeds/beng", headers=auth_headers).json()["name"] == "Bengal"
    r = client.get("/api/cats/breeds/zzzz", headers=auth_headers)
    assert r.status_code == 404
    assert client.get("/api/cats/breeds/a", headers=auth_headers).status_code == 422
    assert client.get("/api/cats/breeds/bad_id!", headers=auth_headers).status_code == 422


def test_source_and_fact(client, auth_headers):
    assert client.get("/api/cats/source", headers=auth_headers).json()["breeds_provider"] == "Fake"
    assert client.get("/api/cats/fact", headers=auth_headers).json()["fact"]


def test_images(client, auth_headers):
    r = client.get("/api/cats/images", params={"limit": 3}, headers=auth_headers)
    assert r.status_code == 200 and len(r.json()) == 3
    assert client.get("/api/cats/images", params={"limit": 50}, headers=auth_headers).status_code == 422

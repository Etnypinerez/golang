from tests.conftest import VALID_USER


def fields(response):
    return {e["field"]: e["message"] for e in response.json()["errors"]}


# ---------- Registro ----------

def test_register_ok(client):
    r = client.post("/api/auth/register", json=VALID_USER)
    assert r.status_code == 201
    body = r.json()
    assert body["email"] == "ana@example.com"
    assert "password" not in body and "hashed_password" not in body


def test_register_duplicate_email_case_insensitive(client):
    client.post("/api/auth/register", json=VALID_USER)
    r = client.post("/api/auth/register", json={**VALID_USER, "email": "ANA@Example.com"})
    assert r.status_code == 409
    assert r.json()["detail"] == "El correo electrónico ya está registrado"


def test_register_passwords_mismatch(client):
    r = client.post("/api/auth/register", json={**VALID_USER, "confirm_password": "Otra1234"})
    assert r.status_code == 422
    assert fields(r)["confirm_password"] == "Las contraseñas no coinciden"


def test_register_weak_password(client):
    r = client.post("/api/auth/register", json={**VALID_USER, "password": "abcdefgh", "confirm_password": "abcdefgh"})
    assert r.status_code == 422
    assert "password" in fields(r)


def test_register_invalid_email_and_names(client):
    r = client.post(
        "/api/auth/register",
        json={**VALID_USER, "email": "no-es-correo", "first_name": "A", "last_name": "P3rez"},
    )
    assert r.status_code == 422
    errs = fields(r)
    assert errs["email"] == "Correo electrónico inválido"
    assert errs["first_name"] == "Debe tener al menos 2 caracteres"
    assert "apellido" in errs["last_name"]


def test_register_missing_fields(client):
    r = client.post("/api/auth/register", json={})
    assert r.status_code == 422
    errs = fields(r)
    for f in ("first_name", "last_name", "email", "password", "confirm_password"):
        assert errs[f] == "Este campo es obligatorio"


def test_check_email(client):
    assert client.get("/api/auth/check-email", params={"email": "ana@example.com"}).json()["available"]
    client.post("/api/auth/register", json=VALID_USER)
    assert not client.get("/api/auth/check-email", params={"email": "ana@example.com"}).json()["available"]


# ---------- Login ----------

def test_login_ok_and_me(client):
    client.post("/api/auth/register", json=VALID_USER)
    r = client.post("/api/auth/login", json={"email": "Ana@Example.com", "password": "Gatito123"})
    assert r.status_code == 200
    data = r.json()
    assert data["token_type"] == "bearer" and data["user"]["first_name"] == "Ana"
    me = client.get("/api/users/me", headers={"Authorization": f"Bearer {data['access_token']}"})
    assert me.status_code == 200 and me.json()["email"] == "ana@example.com"


def test_login_wrong_password(client):
    client.post("/api/auth/register", json=VALID_USER)
    r = client.post("/api/auth/login", json={"email": VALID_USER["email"], "password": "Incorrecta1"})
    assert r.status_code == 401
    assert r.json()["detail"] == "Correo o contraseña incorrectos"


def test_login_unknown_user(client):
    r = client.post("/api/auth/login", json={"email": "nadie@example.com", "password": "Gatito123"})
    assert r.status_code == 401


def test_oauth2_token_form(client):
    client.post("/api/auth/register", json=VALID_USER)
    r = client.post("/api/auth/token", data={"username": VALID_USER["email"], "password": VALID_USER["password"]})
    assert r.status_code == 200


def test_me_requires_token(client):
    assert client.get("/api/users/me").status_code == 401
    assert client.get("/api/users/me", headers={"Authorization": "Bearer basura"}).status_code == 401

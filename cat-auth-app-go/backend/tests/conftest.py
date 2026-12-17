import pytest
from fastapi.testclient import TestClient
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker
from sqlalchemy.pool import StaticPool

from app.db.database import Base, get_db
from app.dependencies import get_cat_service
from app.main import app
from app.schemas.cat import Breed, BreedSummary, CatFact, CatImage, DataSource
from app.services.cat_api import CatAPIError


class FakeCatService:
    """Sustituye a The Cat API en los tests (sin red)."""

    breeds = [
        Breed(id="beng", name="Bengal", origin="United States", image_url="https://x/beng.jpg"),
        Breed(id="sibe", name="Siberian", origin="Russia"),
    ]

    async def list_breeds(self, page=0, limit=20):
        return self.breeds[:limit]

    async def search_breeds(self, query):
        return [b for b in self.breeds if query.lower() in b.name.lower()]

    async def get_breed(self, breed_id):
        for b in self.breeds:
            if b.id == breed_id:
                return b
        raise CatAPIError(404, f"La raza '{breed_id}' no existe")

    async def get_images(self, limit=9, breed_id=None):
        return [
            CatImage(id=f"img{i}", url=f"https://x/{i}.jpg", breeds=[BreedSummary(id="beng", name="Bengal")])
            for i in range(limit)
        ]

    def source(self):
        return DataSource(breeds_provider="Fake", images_provider="Fake", api_key_configured=False)

    async def random_fact(self):
        return CatFact(fact="Los gatos duermen mucho.")


@pytest.fixture()
def client():
    engine = create_engine(
        "sqlite://", connect_args={"check_same_thread": False}, poolclass=StaticPool
    )
    TestingSession = sessionmaker(bind=engine, autoflush=False, expire_on_commit=False)
    Base.metadata.create_all(bind=engine)

    def override_get_db():
        db = TestingSession()
        try:
            yield db
        finally:
            db.close()

    app.dependency_overrides[get_db] = override_get_db
    app.dependency_overrides[get_cat_service] = lambda: FakeCatService()
    with TestClient(app) as c:
        yield c
    app.dependency_overrides.clear()


VALID_USER = {
    "first_name": "Ana",
    "last_name": "Pérez",
    "email": "ana@example.com",
    "password": "Gatito123",
    "confirm_password": "Gatito123",
}


@pytest.fixture()
def auth_headers(client):
    client.post("/api/auth/register", json=VALID_USER)
    r = client.post("/api/auth/login", json={"email": VALID_USER["email"], "password": VALID_USER["password"]})
    return {"Authorization": f"Bearer {r.json()['access_token']}"}

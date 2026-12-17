# 🐾 Cat Explorer — FastAPI + Auth JWT + The Cat API

Aplicación web con **registro e inicio de sesión** (FastAPI + SQLite + JWT) y una vista protegida
que consume **The Cat API** (con fallback a **Cat Facts API**) e incluye un **buscador en tiempo real**.
El frontend es HTML/CSS/JS puro, sin dependencias, y lo sirve el propio FastAPI.

## Ejecución rápida

### Con un clic (Windows)
Haz doble clic en `iniciar.bat` (crea el entorno virtual si falta, instala dependencias, levanta FastAPI y abre Chrome en http://127.0.0.1:8000).

### Manual (terminal)
```powershell
cd backend
python -m venv .venv
.\.venv\Scripts\activate          # Linux/Mac: source .venv/bin/activate
pip install -r requirements.txt
copy .env.example .env            # opcional: agrega tu CAT_API_KEY
uvicorn app.main:app --reload
```

- App: http://127.0.0.1:8000
- Swagger (documentación interactiva): http://127.0.0.1:8000/docs
- Tests: `pytest -q` (26 tests, no requieren red)

> **API key de The Cat API:** hoy los endpoints de razas (`/breeds`, `/breeds/search`) piden key.
> Puedes conseguir una gratis en https://thecatapi.com/signup y ponerla en `CAT_API_KEY`.
> **Sin key la app funciona igual**: las razas se obtienen de Cat Facts API y las fotos del endpoint
> público de The Cat API. La vista principal indica qué proveedor está activo.

## Estructura

```
backend/
  app/
    main.py              # App, lifespan (BD + clientes httpx), CORS, routers, frontend estático
    dependencies.py      # get_current_user (JWT), get_cat_service
    core/
      config.py          # Configuración con pydantic-settings (.env)
      security.py        # bcrypt + JWT (PyJWT)
      errors.py          # Errores 422 uniformes y en español, errores de API externa
    db/database.py       # SQLAlchemy 2.0, sesión por request
    models/user.py       # Tabla users (email UNIQUE)
    schemas/             # Pydantic: user.py (validaciones), cat.py (respuestas normalizadas)
    services/
      user_service.py    # Lógica de usuarios (crear, autenticar)
      cat_api.py         # Cliente The Cat API / Cat Facts, traducción de errores
    routers/
      auth.py            # /api/auth/*
      users.py           # /api/users/*
      cats.py            # /api/cats/* (protegido)
  tests/                 # pytest: auth, rutas de gatos, servicio con MockTransport
frontend/
  index.html  js/auth.js        # Login / Registro
  dashboard.html  js/dashboard.js  # Vista principal + buscador
  js/api.js  css/styles.css     # Cliente HTTP (token, errores), estilos
```

## Endpoints

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| POST | `/api/auth/register` | – | Registro → `201` · `409` correo duplicado · `422` validación |
| POST | `/api/auth/login` | – | Login JSON → `{access_token, token_type, expires_in, user}` · `401` |
| POST | `/api/auth/token` | – | Login OAuth2 form (botón *Authorize* de Swagger) |
| GET | `/api/auth/check-email?email=` | – | Disponibilidad del correo (feedback en vivo) |
| GET | `/api/users/me` | ✅ | Usuario autenticado |
| GET | `/api/cats/breeds?page=&limit=` | ✅ | Listado de razas |
| GET | `/api/cats/breeds/search?q=` | ✅ | **Búsqueda** (q: 1–50 caracteres) |
| GET | `/api/cats/breeds/{breed_id}` | ✅ | Detalle de raza · `404` |
| GET | `/api/cats/images?limit=&breed_id=` | ✅ | Imágenes (limit 1–10) |
| GET | `/api/cats/fact` | ✅ | Dato curioso aleatorio |
| GET | `/api/cats/source` | ✅ | Proveedor de datos activo |
| GET | `/api/health` | – | Health check |

## Validaciones del backend

- **Nombre / Apellido:** obligatorios, 2–50 caracteres, solo letras (con acentos/ñ), espacios, guiones o apóstrofes; se recortan espacios.
- **Correo:** formato válido (`EmailStr`), normalizado a minúsculas; **único** (comprobado antes de insertar + restricción `UNIQUE` en BD + captura de `IntegrityError` por si dos registros llegan a la vez) → `409`.
- **Contraseña:** 8–72 caracteres, al menos una mayúscula, una minúscula y un número, sin espacios (72 bytes es el límite de bcrypt).
- **Confirmación:** debe coincidir con la contraseña → error en el campo `confirm_password`.
- **Login:** mensaje genérico `401` (no revela si el correo existe) y hash ficticio para que la respuesta tarde lo mismo exista o no el usuario.
- **Rutas protegidas:** JWT HS256 con expiración; token ausente, inválido o expirado → `401`.
- **Parámetros de búsqueda:** `q`, `limit`, `page` y `breed_id` validados con `Query`/`Path`.
- **Errores de API externa:** timeout → `504`, sin conexión → `503`, límite de peticiones → `429`, otros → `502`.

Formato de los errores de validación (el frontend los muestra junto a cada campo):

```json
{ "detail": "Datos inválidos. Revisa los campos marcados.",
  "errors": [{ "field": "confirm_password", "message": "Las contraseñas no coinciden" }] }
```

## Comunicación frontend ↔ backend

- `js/api.js` centraliza `fetch`: agrega el `Authorization: Bearer <token>`, convierte los errores en `ApiError` con los errores de cada campo y, si recibe un `401`, borra la sesión y vuelve al login.
- El frontend valida en el navegador para dar feedback rápido (reglas de contraseña, si las contraseñas coinciden, si el correo está libre), pero quien decide es siempre el backend.
- El buscador espera 350 ms después de la última tecla y cancela con `AbortController` la petición anterior, para que una respuesta vieja no pise a una nueva.
- El navegador nunca llama a las APIs externas directamente: el backend hace de intermediario, así la API key no queda expuesta.

# 🐾 Cat Explorer — Go (Golang) + Auth JWT + The Cat API

Aplicación web con **registro e inicio de sesión** (Go `net/http` + SQLite + JWT + bcrypt) y una vista protegida
que consume **The Cat API** (con fallback automático a **Cat Facts API**) e incluye un **buscador en tiempo real**.
El frontend es HTML/CSS/JS puro, sin frameworks, y lo sirve el propio servidor de Go.

## Ejecución rápida

```powershell
cd backend
copy .env.example .env            # opcional: agrega tu CAT_API_KEY
go mod tidy
go run ./cmd/server
```

- App: http://127.0.0.1:8000
- Health check: http://127.0.0.1:8000/api/health
- Tests: `go test ./...` (no requieren internet)

> **API key de The Cat API:** los endpoints de razas (`/breeds`, `/breeds/search`) requieren una key
> gratuita de https://thecatapi.com/signup en `CAT_API_KEY`.
> **Sin key la app funciona igual**: las razas se obtienen de Cat Facts API y las fotos del endpoint
> público de The Cat API.

## Estructura

```
backend/
  go.mod / go.sum                      # Dependencias de Go
  .env.example                         # Variables de entorno de ejemplo
  cmd/server/main.go                   # Punto de entrada del servidor HTTP
  internal/
    config/config.go                   # Carga .env y variables de entorno
    security/security.go               # Hashing bcrypt y tokens JWT HS256
    database/database.go               # Conexión SQLite (Go puro) y tabla users
    models/
      user.go                          # Estructuras de usuario y validaciones
      cat.go                           # Estructuras normalizadas de gatos
    services/
      user_service.go                  # Creación y autenticación de usuarios
      cat_service.go                   # Cliente The Cat API + fallback Cat Facts
    handlers/
      response.go                      # Helpers JSON y formato uniforme de errores
      auth_handler.go                  # Registro, login, check-email y /me
      cat_handler.go                   # Rutas de razas, búsqueda, imágenes y dato curioso
    server/
      server.go                        # Router, middleware CORS, middleware JWT y frontend
      server_test.go                   # Pruebas automatizadas (go test)
frontend/
  index.html  js/auth.js               # Login / Registro
  dashboard.html  js/dashboard.js      # Vista principal + buscador en tiempo real
  js/api.js  css/styles.css            # Cliente HTTP (token, errores) y estilos
```

## Endpoints

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| POST | `/api/auth/register` | – | Registro → `201` · `409` correo duplicado · `422` validación |
| POST | `/api/auth/login` | – | Login JSON → `{access_token, token_type, expires_in, user}` · `401` |
| GET | `/api/auth/check-email?email=` | – | Disponibilidad del correo en vivo |
| GET | `/api/users/me` | ✅ | Datos del usuario autenticado |
| GET | `/api/cats/breeds?page=&limit=` | ✅ | Listado de razas |
| GET | `/api/cats/breeds/search?q=` | ✅ | **Búsqueda en tiempo real** (`q`: 1–50 caracteres) |
| GET | `/api/cats/breeds/{breed_id}` | ✅ | Detalle de raza · `404` |
| GET | `/api/cats/images?limit=&breed_id=` | ✅ | Imágenes (`limit`: 1–10) |
| GET | `/api/cats/fact` | ✅ | Dato curioso aleatorio |
| GET | `/api/cats/source` | ✅ | Proveedor de datos activo |
| GET | `/api/health` | – | Estado del servidor |

## Despliegue en Render (gratis)

1. Sube el proyecto a GitHub.
2. En [render.com](https://render.com) crea un **Web Service** conectado al repo:
   - **Runtime:** `Go`
   - **Root Directory:** `backend`
   - **Build Command:** `go build -o server ./cmd/server`
   - **Start Command:** `./server`
3. Añade las variables de entorno `SECRET_KEY` y `CAT_API_KEY`.

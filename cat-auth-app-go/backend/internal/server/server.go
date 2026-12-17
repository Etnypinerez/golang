// Package server ensambla el router HTTP, los middlewares (CORS y JWT) y el frontend estático.
package server

import (
	"context"
	"net/http"
	"strings"

	"cat-explorer/internal/config"
	"cat-explorer/internal/handlers"
	"cat-explorer/internal/security"
	"cat-explorer/internal/services"
)

func New(cfg config.Config, users *services.UserService, cats services.CatProvider) http.Handler {
	mux := http.NewServeMux()

	authHandler := handlers.NewAuthHandler(users, cfg.SecretKey, cfg.AccessTokenExpireMinutes)
	catHandler := handlers.NewCatHandler(cats)
	requireAuth := authMiddleware(cfg.SecretKey, users)

	// Sistema
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		handlers.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Autenticación (rutas públicas)
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/auth/check-email", authHandler.CheckEmail)

	// Usuario autenticado (protegida)
	mux.Handle("GET /api/users/me", requireAuth(http.HandlerFunc(authHandler.Me)))

	// Gatos / API externa (todas protegidas por JWT)
	mux.Handle("GET /api/cats/source", requireAuth(http.HandlerFunc(catHandler.Source)))
	mux.Handle("GET /api/cats/breeds", requireAuth(http.HandlerFunc(catHandler.ListBreeds)))
	mux.Handle("GET /api/cats/breeds/search", requireAuth(http.HandlerFunc(catHandler.SearchBreeds)))
	mux.Handle("GET /api/cats/breeds/{breed_id}", requireAuth(http.HandlerFunc(catHandler.GetBreed)))
	mux.Handle("GET /api/cats/images", requireAuth(http.HandlerFunc(catHandler.GetImages)))
	mux.Handle("GET /api/cats/fact", requireAuth(http.HandlerFunc(catHandler.RandomFact)))

	// Frontend estático en la raíz (si existe la carpeta frontend/)
	if cfg.FrontendDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(cfg.FrontendDir)))
	}

	return corsMiddleware(cfg.CORSOrigins)(mux)
}

func authMiddleware(secret string, users *services.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				w.Header().Set("WWW-Authenticate", "Bearer")
				handlers.WriteError(w, http.StatusUnauthorized, "No autenticado: token ausente, inválido o expirado")
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			userID, err := security.ParseAccessToken(tokenStr, secret)
			if err != nil {
				w.Header().Set("WWW-Authenticate", "Bearer")
				handlers.WriteError(w, http.StatusUnauthorized, "No autenticado: token ausente, inválido o expirado")
				return
			}

			user, err := users.GetByID(userID)
			if err != nil || user == nil || !user.IsActive {
				w.Header().Set("WWW-Authenticate", "Bearer")
				handlers.WriteError(w, http.StatusUnauthorized, "No autenticado: token ausente, inválido o expirado")
				return
			}

			ctx := context.WithValue(r.Context(), handlers.UserContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func corsMiddleware(allowed []string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		allowedSet[o] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (allowedSet[origin] || allowedSet["*"]) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

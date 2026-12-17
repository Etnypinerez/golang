package handlers

import (
	"context"
	"errors"
	"net/http"

	"cat-explorer/internal/models"
	"cat-explorer/internal/security"
	"cat-explorer/internal/services"
)

type ctxKey string

const UserContextKey ctxKey = "current_user"

// CurrentUser obtiene el usuario autenticado guardado en el contexto por el middleware JWT.
func CurrentUser(ctx context.Context) *models.User {
	u, _ := ctx.Value(UserContextKey).(*models.User)
	return u
}

type AuthHandler struct {
	users         *services.UserService
	jwtSecret     string
	expireMinutes int
}

func NewAuthHandler(users *services.UserService, jwtSecret string, expireMinutes int) *AuthHandler {
	return &AuthHandler{
		users:         users,
		jwtSecret:     jwtSecret,
		expireMinutes: expireMinutes,
	}
}

// POST /api/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteValidationErrors(w, []models.FieldError{{Field: "body", Message: "El cuerpo de la petición no es un JSON válido"}})
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		WriteValidationErrors(w, errs)
		return
	}

	user, err := h.users.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			WriteError(w, http.StatusConflict, "El correo electrónico ya está registrado")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Error interno al crear el usuario")
		return
	}

	WriteJSON(w, http.StatusCreated, user.ToOut())
}

// POST /api/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteValidationErrors(w, []models.FieldError{{Field: "body", Message: "El cuerpo de la petición no es un JSON válido"}})
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		WriteValidationErrors(w, errs)
		return
	}

	user, err := h.users.Authenticate(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrBadCredentials) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			WriteError(w, http.StatusUnauthorized, "Correo o contraseña incorrectos")
			return
		}
		if errors.Is(err, services.ErrUserInactive) {
			WriteError(w, http.StatusForbidden, "Usuario inactivo")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Error interno al iniciar sesión")
		return
	}

	token, expiresIn, err := security.CreateAccessToken(user.ID, h.jwtSecret, h.expireMinutes)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "No se pudo generar el token de sesión")
		return
	}

	WriteJSON(w, http.StatusOK, models.TokenResponse{
		AccessToken: token,
		TokenType:   "bearer",
		ExpiresIn:   expiresIn,
		User:        user.ToOut(),
	})
}

// GET /api/auth/check-email?email=...
func (h *AuthHandler) CheckEmail(w http.ResponseWriter, r *http.Request) {
	email := models.NormalizeEmail(r.URL.Query().Get("email"))
	if email == "" {
		WriteValidationErrors(w, []models.FieldError{{Field: "email", Message: "Este campo es obligatorio"}})
		return
	}
	if !models.IsValidEmail(email) {
		WriteValidationErrors(w, []models.FieldError{{Field: "email", Message: "Correo electrónico inválido"}})
		return
	}

	existing, err := h.users.GetByEmail(email)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Error verificando el correo")
		return
	}

	WriteJSON(w, http.StatusOK, models.EmailAvailability{
		Email:     email,
		Available: existing == nil,
	})
}

// GET /api/users/me (protegido por JWT)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := CurrentUser(r.Context())
	if user == nil {
		WriteError(w, http.StatusUnauthorized, "No autenticado: token ausente, inválido o expirado")
		return
	}
	WriteJSON(w, http.StatusOK, user.ToOut())
}

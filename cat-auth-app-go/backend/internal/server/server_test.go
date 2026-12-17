package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cat-explorer/internal/config"
	"cat-explorer/internal/database"
	"cat-explorer/internal/models"
	"cat-explorer/internal/server"
	"cat-explorer/internal/services"
)

// fakeCatService sustituye las APIs externas para pruebas rápidas sin red.
type fakeCatService struct {
	breeds []models.Breed
}

func newFakeCatService() *fakeCatService {
	us := "United States"
	ru := "Russia"
	img := "https://x/beng.jpg"
	return &fakeCatService{
		breeds: []models.Breed{
			{ID: "beng", Name: "Bengal", Origin: &us, ImageURL: &img},
			{ID: "sibe", Name: "Siberian", Origin: &ru},
		},
	}
}

func (f *fakeCatService) Source() models.DataSource {
	return models.DataSource{BreedsProvider: "Fake", ImagesProvider: "Fake", APIKeyConfigured: false}
}

func (f *fakeCatService) ListBreeds(_ context.Context, _, limit int) ([]models.Breed, error) {
	if limit > len(f.breeds) {
		limit = len(f.breeds)
	}
	return f.breeds[:limit], nil
}

func (f *fakeCatService) SearchBreeds(_ context.Context, query string) ([]models.Breed, error) {
	q := strings.ToLower(query)
	var out []models.Breed
	for _, b := range f.breeds {
		if strings.Contains(strings.ToLower(b.Name), q) {
			out = append(out, b)
		}
	}
	return out, nil
}

func (f *fakeCatService) GetBreed(_ context.Context, breedID string) (*models.Breed, error) {
	for _, b := range f.breeds {
		if b.ID == breedID {
			found := b
			return &found, nil
		}
	}
	return nil, &services.CatAPIError{StatusCode: http.StatusNotFound, Detail: "La raza '" + breedID + "' no existe"}
}

func (f *fakeCatService) GetImages(_ context.Context, limit int, _ string) ([]models.CatImage, error) {
	out := make([]models.CatImage, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, models.CatImage{
			ID:     "img",
			URL:    "https://x/img.jpg",
			Breeds: []models.BreedSummary{{ID: "beng", Name: "Bengal"}},
		})
	}
	return out, nil
}

func (f *fakeCatService) RandomFact(_ context.Context) (*models.CatFact, error) {
	return &models.CatFact{Fact: "Los gatos duermen mucho."}, nil
}

func setupTestServer(t *testing.T) http.Handler {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("error abriendo SQLite en memoria: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.Config{
		SecretKey:                "test-secret-key-0123456789abcdef",
		AccessTokenExpireMinutes: 60,
	}
	return server.New(cfg, services.NewUserService(db), newFakeCatService())
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func validUser() map[string]string {
	return map[string]string{
		"first_name":       "Ana",
		"last_name":        "Pérez",
		"email":            "ana@example.com",
		"password":         "Gatito123",
		"confirm_password": "Gatito123",
	}
}

func parseFieldErrors(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var payload struct {
		Detail string              `json:"detail"`
		Errors []models.FieldError `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal errors: %v (body=%s)", err, rec.Body.String())
	}
	out := make(map[string]string, len(payload.Errors))
	for _, e := range payload.Errors {
		out[e.Field] = e.Message
	}
	return out
}

func registerAndLogin(t *testing.T, h http.Handler) string {
	t.Helper()
	u := validUser()
	doJSON(t, h, http.MethodPost, "/api/auth/register", u, "")
	rec := doJSON(t, h, http.MethodPost, "/api/auth/login", map[string]string{
		"email": u["email"], "password": u["password"],
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var tok models.TokenResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &tok)
	return tok.AccessToken
}

func TestAuthRegisterValidations(t *testing.T) {
	h := setupTestServer(t)

	// Registro correcto
	rec := doJSON(t, h, http.MethodPost, "/api/auth/register", validUser(), "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "Gatito123") || strings.Contains(rec.Body.String(), "hashed_password") {
		t.Fatalf("la respuesta no debe exponer contraseñas: %s", rec.Body.String())
	}

	// Correo duplicado (insensible a mayúsculas)
	dup := validUser()
	dup["email"] = "ANA@Example.com"
	rec = doJSON(t, h, http.MethodPost, "/api/auth/register", dup, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("esperado 409, obtenido %d", rec.Code)
	}

	// Contraseñas distintas
	mismatch := validUser()
	mismatch["email"] = "otro@example.com"
	mismatch["confirm_password"] = "Otra1234"
	rec = doJSON(t, h, http.MethodPost, "/api/auth/register", mismatch, "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperado 422, obtenido %d", rec.Code)
	}
	if errs := parseFieldErrors(t, rec); errs["confirm_password"] != "Las contraseñas no coinciden" {
		t.Fatalf("error inesperado: %v", errs)
	}

	// Contraseña débil
	weak := validUser()
	weak["email"] = "weak@example.com"
	weak["password"] = "abcdefgh"
	weak["confirm_password"] = "abcdefgh"
	rec = doJSON(t, h, http.MethodPost, "/api/auth/register", weak, "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperado 422, obtenido %d", rec.Code)
	}
	if errs := parseFieldErrors(t, rec); errs["password"] == "" {
		t.Fatalf("se esperaba error en password: %v", errs)
	}

	// Campos faltantes
	rec = doJSON(t, h, http.MethodPost, "/api/auth/register", map[string]string{}, "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperado 422, obtenido %d", rec.Code)
	}
	errs := parseFieldErrors(t, rec)
	for _, f := range []string{"first_name", "last_name", "email", "password", "confirm_password"} {
		if errs[f] != "Este campo es obligatorio" {
			t.Fatalf("campo %s esperaba obligatorio, obtenido %q", f, errs[f])
		}
	}
}

func TestAuthLoginAndMe(t *testing.T) {
	h := setupTestServer(t)

	// check-email antes y después
	rec := doJSON(t, h, http.MethodGet, "/api/auth/check-email?email=ana@example.com", nil, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"available":true`) {
		t.Fatalf("esperado available=true: %d %s", rec.Code, rec.Body.String())
	}

	token := registerAndLogin(t, h)

	rec = doJSON(t, h, http.MethodGet, "/api/auth/check-email?email=ana@example.com", nil, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"available":false`) {
		t.Fatalf("esperado available=false: %d %s", rec.Code, rec.Body.String())
	}

	// /api/users/me con token válido
	rec = doJSON(t, h, http.MethodGet, "/api/users/me", nil, token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ana@example.com"`) {
		t.Fatalf("esperado 200 en /me: %d %s", rec.Code, rec.Body.String())
	}

	// Sin token y token inválido
	if doJSON(t, h, http.MethodGet, "/api/users/me", nil, "").Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 sin token")
	}
	if doJSON(t, h, http.MethodGet, "/api/users/me", nil, "basura").Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 con token inválido")
	}

	// Contraseña incorrecta
	rec = doJSON(t, h, http.MethodPost, "/api/auth/login", map[string]string{
		"email": "ana@example.com", "password": "Incorrecta1",
	}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401, obtenido %d", rec.Code)
	}
}

func TestCatEndpoints(t *testing.T) {
	h := setupTestServer(t)

	// Rutas protegidas sin token -> 401
	for _, p := range []string{"/api/cats/breeds", "/api/cats/breeds/search?q=ben", "/api/cats/images", "/api/cats/fact"} {
		if rec := doJSON(t, h, http.MethodGet, p, nil, ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s sin token esperaba 401, obtuvo %d", p, rec.Code)
		}
	}

	token := registerAndLogin(t, h)

	// Búsqueda
	rec := doJSON(t, h, http.MethodGet, "/api/cats/breeds/search?q=ben", nil, token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Bengal"`) {
		t.Fatalf("búsqueda falló: %d %s", rec.Code, rec.Body.String())
	}

	// Validación de búsqueda vacía y muy larga
	if doJSON(t, h, http.MethodGet, "/api/cats/breeds/search?q=", nil, token).Code != http.StatusUnprocessableEntity {
		t.Fatalf("q vacía esperaba 422")
	}
	if doJSON(t, h, http.MethodGet, "/api/cats/breeds/search?q="+strings.Repeat("x", 51), nil, token).Code != http.StatusUnprocessableEntity {
		t.Fatalf("q > 50 esperaba 422")
	}

	// Detalle, 404 y formato inválido
	if doJSON(t, h, http.MethodGet, "/api/cats/breeds/beng", nil, token).Code != http.StatusOK {
		t.Fatalf("detalle beng esperaba 200")
	}
	if doJSON(t, h, http.MethodGet, "/api/cats/breeds/zzzz", nil, token).Code != http.StatusNotFound {
		t.Fatalf("detalle zzzz esperaba 404")
	}
	if doJSON(t, h, http.MethodGet, "/api/cats/breeds/a", nil, token).Code != http.StatusUnprocessableEntity {
		t.Fatalf("breed_id corto esperaba 422")
	}

	// Imágenes y validación de limit
	rec = doJSON(t, h, http.MethodGet, "/api/cats/images?limit=3", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("images esperaba 200, obtuvo %d", rec.Code)
	}
	if doJSON(t, h, http.MethodGet, "/api/cats/images?limit=50", nil, token).Code != http.StatusUnprocessableEntity {
		t.Fatalf("images limit=50 esperaba 422")
	}

	// Source y fact
	if doJSON(t, h, http.MethodGet, "/api/cats/source", nil, token).Code != http.StatusOK {
		t.Fatalf("source esperaba 200")
	}
	if doJSON(t, h, http.MethodGet, "/api/cats/fact", nil, token).Code != http.StatusOK {
		t.Fatalf("fact esperaba 200")
	}
}

func TestCatServiceHTTPClient(t *testing.T) {
	// Simula The Cat API con API key
	catServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "secret-key" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == "/breeds/search" {
			_, _ = w.Write([]byte(`[{"id":"beng","name":"Bengal","reference_image_id":"O3btzLlsO","weight":{"metric":"3 - 7"}}]`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer catServer.Close()

	// Simula Cat Facts API (fallback sin key)
	factsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/breeds" {
			_, _ = w.Write([]byte(`{"data":[{"breed":"Abyssinian","country":"Ethiopia","origin":"Natural","coat":"Short","pattern":"Ticked"}],"next_page_url":null}`))
			return
		}
		_, _ = w.Write([]byte(`{"fact":"Los gatos ronronean."}`))
	}))
	defer factsServer.Close()

	// Modo con key
	svcWithKey := services.NewCatService(catServer.URL, "secret-key", factsServer.URL, 5*time.Second)
	res, err := svcWithKey.SearchBreeds(context.Background(), "beng")
	if err != nil || len(res) != 1 || res[0].ImageURL == nil || !strings.Contains(*res[0].ImageURL, "O3btzLlsO.jpg") {
		t.Fatalf("búsqueda con key falló: res=%+v err=%v", res, err)
	}

	// Modo sin key (fallback a Cat Facts)
	svcNoKey := services.NewCatService(catServer.URL, "", factsServer.URL, 5*time.Second)
	res, err = svcNoKey.SearchBreeds(context.Background(), "ethio")
	if err != nil || len(res) != 1 || res[0].ID != "abyssinian" {
		t.Fatalf("fallback sin key falló: res=%+v err=%v", res, err)
	}

	// Key inválida -> 502
	svcBadKey := services.NewCatService(catServer.URL, "bad-key", factsServer.URL, 5*time.Second)
	_, err = svcBadKey.SearchBreeds(context.Background(), "beng")
	apiErr, ok := err.(*services.CatAPIError)
	if !ok || apiErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("esperado 502 con key inválida, obtenido: %v", err)
	}
}

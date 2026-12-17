package handlers

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"cat-explorer/internal/models"
	"cat-explorer/internal/services"
)

var breedIDPattern = regexp.MustCompile(`^[a-zA-Z0-9-]{2,60}$`)

type CatHandler struct {
	cats services.CatProvider
}

func NewCatHandler(cats services.CatProvider) *CatHandler {
	return &CatHandler{cats: cats}
}

// GET /api/cats/source
func (h *CatHandler) Source(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, h.cats.Source())
}

// GET /api/cats/breeds?page=0&limit=20
func (h *CatHandler) ListBreeds(w http.ResponseWriter, r *http.Request) {
	page, err := parseIntParam(r, "page", 0, 0, 100)
	if err != nil {
		WriteValidationErrors(w, []models.FieldError{*err})
		return
	}
	limit, err := parseIntParam(r, "limit", 20, 1, 100)
	if err != nil {
		WriteValidationErrors(w, []models.FieldError{*err})
		return
	}

	breeds, callErr := h.cats.ListBreeds(r.Context(), page, limit)
	if callErr != nil {
		WriteCatAPIError(w, callErr)
		return
	}
	WriteJSON(w, http.StatusOK, breeds)
}

// GET /api/cats/breeds/search?q=...
func (h *CatHandler) SearchBreeds(w http.ResponseWriter, r *http.Request) {
	rawQ := r.URL.Query().Get("q")
	if rawQ == "" {
		WriteValidationErrors(w, []models.FieldError{{Field: "q", Message: "Debe tener al menos 1 caracteres"}})
		return
	}
	if len([]rune(rawQ)) > 50 {
		WriteValidationErrors(w, []models.FieldError{{Field: "q", Message: "Debe tener como máximo 50 caracteres"}})
		return
	}
	query := strings.TrimSpace(rawQ)
	if query == "" {
		WriteJSON(w, http.StatusOK, []models.Breed{})
		return
	}

	breeds, err := h.cats.SearchBreeds(r.Context(), query)
	if err != nil {
		WriteCatAPIError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, breeds)
}

// GET /api/cats/breeds/{breed_id}
func (h *CatHandler) GetBreed(w http.ResponseWriter, r *http.Request) {
	breedID := r.PathValue("breed_id")
	if !breedIDPattern.MatchString(breedID) {
		WriteValidationErrors(w, []models.FieldError{{Field: "breed_id", Message: "Formato inválido"}})
		return
	}

	breed, err := h.cats.GetBreed(r.Context(), strings.ToLower(breedID))
	if err != nil {
		WriteCatAPIError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, breed)
}

// GET /api/cats/images?limit=9&breed_id=...
func (h *CatHandler) GetImages(w http.ResponseWriter, r *http.Request) {
	limit, fe := parseIntParam(r, "limit", 9, 1, 10)
	if fe != nil {
		WriteValidationErrors(w, []models.FieldError{*fe})
		return
	}

	breedID := r.URL.Query().Get("breed_id")
	if breedID != "" && !breedIDPattern.MatchString(breedID) {
		WriteValidationErrors(w, []models.FieldError{{Field: "breed_id", Message: "Formato inválido"}})
		return
	}

	images, err := h.cats.GetImages(r.Context(), limit, strings.ToLower(breedID))
	if err != nil {
		WriteCatAPIError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, images)
}

// GET /api/cats/fact
func (h *CatHandler) RandomFact(w http.ResponseWriter, r *http.Request) {
	fact, err := h.cats.RandomFact(r.Context())
	if err != nil {
		WriteCatAPIError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, fact)
}

func parseIntParam(r *http.Request, name string, def, minVal, maxVal int) (int, *models.FieldError) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &models.FieldError{Field: name, Message: "Debe ser un número entero"}
	}
	if v < minVal {
		return 0, &models.FieldError{Field: name, Message: "Debe ser mayor o igual a " + strconv.Itoa(minVal)}
	}
	if v > maxVal {
		return 0, &models.FieldError{Field: name, Message: "Debe ser menor o igual a " + strconv.Itoa(maxVal)}
	}
	return v, nil
}

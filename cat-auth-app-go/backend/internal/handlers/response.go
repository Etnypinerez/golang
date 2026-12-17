// Package handlers implementa los controladores HTTP de autenticación y gatos.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"cat-explorer/internal/models"
	"cat-explorer/internal/services"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, status int, detail string) {
	WriteJSON(w, status, map[string]any{"detail": detail})
}

func WriteValidationErrors(w http.ResponseWriter, errs []models.FieldError) {
	WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"detail": "Datos inválidos. Revisa los campos marcados.",
		"errors": errs,
	})
}

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20)) // máx 1 MB
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func WriteCatAPIError(w http.ResponseWriter, err error) {
	var apiErr *services.CatAPIError
	if errors.As(err, &apiErr) {
		WriteError(w, apiErr.StatusCode, apiErr.Detail)
		return
	}
	WriteError(w, http.StatusInternalServerError, "Error interno del servidor")
}

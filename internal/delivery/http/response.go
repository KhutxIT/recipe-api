package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/godgroup/recipe-api/internal/domain"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			slog.Error("encode response", "error", err)
		}
	}
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"data": data})
}

func writeList(w http.ResponseWriter, data any, meta domain.Pagination) {
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

// writeError maps domain errors to HTTP status codes with a consistent body.
func writeError(w http.ResponseWriter, err error) {
	var status int
	var code string
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrValidation):
		status, code = http.StatusBadRequest, "validation_error"
	case errors.Is(err, domain.ErrUnauthorized):
		status, code = http.StatusUnauthorized, "unauthorized"
	default:
		status, code = http.StatusInternalServerError, "internal_error"
		slog.Error("internal error", "error", err)
		// Do not leak internals to the client.
		err = errors.New("internal server error")
	}
	writeJSON(w, status, map[string]any{"error": errorBody{Code: code, Message: err.Error()}})
}

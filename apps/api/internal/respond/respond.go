package respond

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
)

type errorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	var appError *apperr.Error
	if errors.As(err, &appError) {
		JSON(w, appError.Status, errorBody{Error: appError.Message, Fields: appError.Fields})
		return
	}
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	JSON(w, http.StatusInternalServerError, errorBody{Error: "something went wrong"})
}

func Handle(handler func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			Error(w, r, err)
		}
	}
}

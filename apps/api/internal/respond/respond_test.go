package respond

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
)

func TestHandleMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"not found", apperr.NotFound("employee not found"), http.StatusNotFound, `{"error":"employee not found"}`},
		{"invalid fields", apperr.Invalid(map[string]string{"email": "is required"}), http.StatusUnprocessableEntity,
			`{"error":"some fields are invalid","fields":{"email":"is required"}}`},
		{"hides internal details", errors.New("password=secret"), http.StatusInternalServerError, `{"error":"something went wrong"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler := Handle(func(http.ResponseWriter, *http.Request) error { return tt.err })
			handler(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if body := strings.TrimSpace(recorder.Body.String()); body != tt.wantBody {
				t.Errorf("body = %s, want %s", body, tt.wantBody)
			}
		})
	}
}

package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/auth"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/mailer"
)

func TestRouter(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"health is ok", http.MethodGet, "/health", http.StatusOK, `{"status":"ok"}`},
		{"unknown route", http.MethodGet, "/nope", http.StatusNotFound, `{"error":"route not found"}`},
		{"employees need a session", http.MethodGet, "/api/v1/employees", http.StatusUnauthorized, `{"error":"sign in to continue"}`},
		{"insights need a session", http.MethodGet, "/api/v1/insights/overview", http.StatusUnauthorized, `{"error":"sign in to continue"}`},
		{"wrong method", http.MethodPost, "/health", http.StatusMethodNotAllowed, `{"error":"method not allowed"}`},
	}

	router := NewRouter(nil, auth.NewTokens("secret"), mailer.Log{}, "secret")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(tt.method, tt.path, nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if body := strings.TrimSpace(recorder.Body.String()); body != tt.wantBody {
				t.Errorf("body = %s, want %s", body, tt.wantBody)
			}
		})
	}
}

package mailer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResendSendsCode(t *testing.T) {
	var received message
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&received)
	}))
	defer server.Close()

	mailer := NewResend("test-key", "ACME <no-reply@acme.example>")
	mailer.endpoint = server.URL
	if err := mailer.SendCode(context.Background(), "asha@acme.example", "<b>Asha</b>", "012345"); err != nil {
		t.Fatal(err)
	}
	if authorization != "Bearer test-key" || received.To[0] != "asha@acme.example" {
		t.Errorf("unexpected request: %s %+v", authorization, received)
	}
	if !strings.Contains(received.Text, "012345") || strings.Contains(received.HTML, "<b>Asha</b>") {
		t.Errorf("unexpected message: %+v", received)
	}
}

func TestResendReportsFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "domain not verified", http.StatusForbidden)
	}))
	defer server.Close()

	mailer := NewResend("test-key", "ACME <no-reply@acme.example>")
	mailer.endpoint = server.URL
	err := mailer.SendCode(context.Background(), "asha@acme.example", "Asha", "012345")
	if err == nil || !strings.Contains(err.Error(), "domain not verified") {
		t.Errorf("error = %v", err)
	}
}

package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const (
	resendURL        = "https://api.resend.com/emails"
	sendTimeout      = 10 * time.Second
	maxErrorBodySize = 1024
)

type Resend struct {
	apiKey   string
	from     string
	endpoint string
	client   *http.Client
}

type message struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	HTML    string   `json:"html"`
}

func NewResend(apiKey, from string) *Resend {
	return &Resend{apiKey: apiKey, from: from, endpoint: resendURL, client: &http.Client{Timeout: sendTimeout}}
}

func (m *Resend) SendCode(ctx context.Context, email, name, code string) error {
	body, err := json.Marshal(message{
		From:    m.from,
		To:      []string{email},
		Subject: code + " is your ACME HRMS code",
		Text:    fmt.Sprintf("Hi %s,\n\nYour verification code is %s. It expires in 10 minutes.\n\nIf you did not sign up, ignore this email.", name, code),
		HTML:    codeHTML(name, code),
	})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+m.apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := m.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		details, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBodySize))
		return fmt.Errorf("resend returned %d: %s", response.StatusCode, details)
	}
	return nil
}

func codeHTML(name, code string) string {
	return fmt.Sprintf(`<div style="font-family:system-ui,sans-serif;max-width:440px;margin:0 auto;padding:32px;color:#171717">
<p style="font-weight:600;font-size:16px;margin:0 0 24px">ACME HRMS</p>
<p style="margin:0 0 16px">Hi %s, use this code to verify your email.</p>
<p style="font-size:32px;font-weight:600;letter-spacing:8px;margin:0 0 16px">%s</p>
<p style="color:#666;font-size:14px;margin:0">It expires in 10 minutes. If you did not sign up, ignore this email.</p>
</div>`, html.EscapeString(name), code)
}

type Log struct{}

func (Log) SendCode(_ context.Context, email, _, code string) error {
	slog.Info("verification code", "email", email, "code", code)
	return nil
}

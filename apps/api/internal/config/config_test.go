package config

import (
	"errors"
	"strings"
	"testing"
)

func TestFromEnv(t *testing.T) {
	const databaseURL = "postgres://localhost/hrms"

	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr error
	}{
		{
			name: "uses provided values",
			env:  map[string]string{"PORT": "9000", "DATABASE_URL": databaseURL},
			want: Config{Port: "9000", DatabaseURL: databaseURL},
		},
		{
			name: "falls back to default port",
			env:  map[string]string{"DATABASE_URL": databaseURL},
			want: Config{Port: defaultPort, DatabaseURL: databaseURL},
		},
		{
			name:    "requires database url",
			env:     map[string]string{},
			wantErr: ErrMissingDatabaseURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fromEnv(func(key string) string { return tt.env[key] })
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("config = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestValidateServer(t *testing.T) {
	strongSecret := strings.Repeat("s", minSecretLength)
	tests := []struct {
		name    string
		config  Config
		wantErr error
	}{
		{"complete", Config{AuthSecret: strongSecret, ResendAPIKey: "key", EmailFrom: "hr@acme.example"}, nil},
		{"email is optional", Config{AuthSecret: strongSecret}, nil},
		{"short secret", Config{AuthSecret: "short"}, ErrWeakAuthSecret},
		{"missing sender", Config{AuthSecret: strongSecret, ResendAPIKey: "key"}, ErrMissingEmailFrom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.ValidateServer(); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

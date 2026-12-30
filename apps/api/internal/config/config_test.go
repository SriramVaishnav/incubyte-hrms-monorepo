package config

import (
	"errors"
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

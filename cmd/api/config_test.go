package main

import (
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	good := strings.Repeat("s", 32)

	tests := []struct {
		name     string
		env      map[string]string
		wantErr  bool
		wantMock bool
	}{
		{name: "mock on", env: map[string]string{"JWT_SECRET": good, "MOCK_AUTH": "true"}, wantMock: true},
		{name: "mock off when unset", env: map[string]string{"JWT_SECRET": good}},
		{name: "mock off when not exactly true", env: map[string]string{"JWT_SECRET": good, "MOCK_AUTH": "TRUE"}},
		{name: "secret missing", env: map[string]string{"MOCK_AUTH": "true"}, wantErr: true},
		{name: "secret too short", env: map[string]string{"JWT_SECRET": good[:31]}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadConfig(func(k string) string { return tt.env[k] })

			if tt.wantErr {
				if err == nil {
					t.Fatal("err = nil, want error")
				}
				if strings.Contains(err.Error(), good) {
					t.Fatal("error leaks the secret")
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if cfg.MockAuth != tt.wantMock {
				t.Fatalf("MockAuth = %v, want %v", cfg.MockAuth, tt.wantMock)
			}
			if string(cfg.JWTSecret) != good {
				t.Fatal("JWTSecret not set")
			}
		})
	}
}

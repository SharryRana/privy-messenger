package config_test

import (
	"os"
	"testing"

	"github.com/privatemessenger/backend/internal/config"
)

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("APP_ENV", "test")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing, got nil")
	}
}

func TestLoad_InvalidAppEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "invalid")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV, got nil")
	}
}

func TestLoad_InvalidRegistrationMode(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "test")
	t.Setenv("REGISTRATION_MODE", "public")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid REGISTRATION_MODE, got nil")
	}
}

func TestLoad_Defaults(t *testing.T) {
	// Clear env keys this test cares about.
	for _, k := range []string{
		"HTTP_ADDR", "LOG_LEVEL", "REGISTRATION_MODE",
		"DATABASE_MAX_CONNS", "DATABASE_MIN_CONNS",
	} {
		os.Unsetenv(k)
	}

	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "test")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr: want :8080, got %s", cfg.HTTP.Addr)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("Log.Level: want info, got %s", cfg.Log.Level)
	}
	if cfg.Registration.Mode != "closed" {
		t.Errorf("Registration.Mode: want closed, got %s", cfg.Registration.Mode)
	}
	if cfg.Database.MaxConns != 25 {
		t.Errorf("Database.MaxConns: want 25, got %d", cfg.Database.MaxConns)
	}
}

func TestLoad_CustomValues(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@db:5432/mydb?sslmode=require")
	t.Setenv("APP_ENV", "staging")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("REGISTRATION_MODE", "invite_only")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.AppEnv != "staging" {
		t.Errorf("AppEnv: want staging, got %s", cfg.AppEnv)
	}
	if cfg.HTTP.Addr != ":9090" {
		t.Errorf("HTTP.Addr: want :9090, got %s", cfg.HTTP.Addr)
	}
	if cfg.Registration.Mode != "invite_only" {
		t.Errorf("Registration.Mode: want invite_only, got %s", cfg.Registration.Mode)
	}
}

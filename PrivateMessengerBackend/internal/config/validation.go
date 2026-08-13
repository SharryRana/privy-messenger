package config

import "fmt"

var validRegistrationModes = map[string]bool{
	"open":        true,
	"invite_only": true,
	"closed":      true,
}

var validAppEnvs = map[string]bool{
	"development": true,
	"test":        true,
	"staging":     true,
	"production":  true,
}

func (c *Config) validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if !validAppEnvs[c.AppEnv] {
		return fmt.Errorf("APP_ENV must be one of: development, test, staging, production (got %q)", c.AppEnv)
	}

	if !validRegistrationModes[c.Registration.Mode] {
		return fmt.Errorf("REGISTRATION_MODE must be one of: open, invite_only, closed (got %q)", c.Registration.Mode)
	}

	if c.HTTP.Addr == "" {
		return fmt.Errorf("HTTP_ADDR must not be empty")
	}

	if c.Database.MaxConns < 1 {
		return fmt.Errorf("DATABASE_MAX_CONNS must be at least 1")
	}

	if c.Database.MinConns < 0 || c.Database.MinConns > c.Database.MaxConns {
		return fmt.Errorf("DATABASE_MIN_CONNS must be between 0 and DATABASE_MAX_CONNS")
	}

	if c.AppEnv == "production" && c.Auth.AccessTokenSecret == "" {
		return fmt.Errorf("ACCESS_TOKEN_SECRET is required in production")
	}
	if c.Auth.AccessTokenSecret == "" {
		// Safe default for development/test only.
		c.Auth.AccessTokenSecret = "dev-insecure-secret-do-not-use-in-production"
	}

	return nil
}

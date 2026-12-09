package config_test

import (
	"testing"

	"github.com/sauryah/eka-id/services/api/internal/config"
)

func TestConfig_Validate(t *testing.T) {
	devCfg := config.Load()
	if devCfg.IsProduction() {
		t.Fatal("expected default config not to be production")
	}
	if err := devCfg.Validate(); err != nil {
		t.Fatalf("expected default dev config to validate, got: %v", err)
	}

	shortSecretCfg := config.Load()
	shortSecretCfg.JWTSecret = "too-short"
	if err := shortSecretCfg.Validate(); err == nil {
		t.Fatal("expected error for short JWT_SECRET")
	}

	prodDefaultSecret := config.Load()
	prodDefaultSecret.Environment = "production"
	if err := prodDefaultSecret.Validate(); err == nil {
		t.Fatal("expected error when production uses default JWT_SECRET")
	}

	prodWildcardCors := config.Load()
	prodWildcardCors.Environment = "production"
	prodWildcardCors.JWTSecret = "a-very-strong-production-secret-key-at-least-32-bytes"
	prodWildcardCors.CorsAllowedOrigins = "*"
	if err := prodWildcardCors.Validate(); err == nil {
		t.Fatal("expected error when production uses wildcard CORS")
	}

	prodValid := config.Load()
	prodValid.Environment = "production"
	prodValid.JWTSecret = "a-very-strong-production-secret-key-at-least-32-bytes"
	prodValid.CorsAllowedOrigins = "https://id.eka.dev"
	if err := prodValid.Validate(); err != nil {
		t.Fatalf("expected valid production config, got: %v", err)
	}
}

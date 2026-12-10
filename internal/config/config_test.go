package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Hidayathamir/storee/internal/config"
)

func TestConfig_ValidateAuthJWTSecret(t *testing.T) {
	validSecret := "0123456789abcdef0123456789abcdef"

	testCases := []struct {
		name    string
		secret  string
		wantErr bool
	}{
		{name: "rejects a typical short placeholder", secret: "change-me", wantErr: true},
		{name: "rejects a short placeholder in another case", secret: "Change-Me", wantErr: true},
		{name: "rejects an empty secret", secret: "", wantErr: true},
		{name: "rejects a secret shorter than the HMAC minimum", secret: "test-secret", wantErr: true},
		{name: "rejects a secret one byte short of the minimum", secret: validSecret[:31], wantErr: true},
		{name: "accepts a secret at the minimum length", secret: validSecret[:32], wantErr: false},
		{name: "accepts a long random secret", secret: validSecret, wantErr: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.NewConfig()
			cfg.SetAuthJWTSecret(tc.secret)

			err := cfg.ValidateAuthJWTSecret()

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), config.AuthJWTSecret)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestConfig_GetAuthEnforceEmailVerification_DefaultsToFalse(t *testing.T) {
	cfg := config.NewConfig()

	assert.False(t, cfg.GetAuthEnforceEmailVerification())
}

func TestConfig_DerivesADevelopmentSecretWhenNoneIsSet(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "")

	cfg := config.NewConfig()

	require.NoError(t, cfg.ValidateAuthJWTSecret())
	assert.NotEmpty(t, cfg.GetAuthJWTSecret())
	assert.NotEqual(t, "change-me", cfg.GetAuthJWTSecret())
}

func TestConfig_DevelopmentSecretIsStableAcrossConfigInstances(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "")

	first := config.NewConfig()
	second := config.NewConfig()

	assert.Equal(t, first.GetAuthJWTSecret(), second.GetAuthJWTSecret())
}

func TestConfig_AuthJWTSecretEnvOverridesTheFile(t *testing.T) {
	const fromEnv = "0123456789abcdef0123456789abcdef"
	t.Setenv("AUTH_JWT_SECRET", fromEnv)

	cfg := config.NewConfig()

	assert.Equal(t, fromEnv, cfg.GetAuthJWTSecret())
}

func TestConfig_NonDevelopmentWithoutASecretFailsValidation(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "")

	cfg := config.NewConfig()
	cfg.SetAppEnv("production")
	cfg.SetAuthJWTSecret("")

	require.Error(t, cfg.ValidateAuthJWTSecret())
}

func TestConfig_IsDevelopment(t *testing.T) {
	cfg := config.NewConfig()

	cfg.SetAppEnv("")
	assert.True(t, cfg.IsDevelopment())

	cfg.SetAppEnv("development")
	assert.True(t, cfg.IsDevelopment())

	cfg.SetAppEnv("Production")
	assert.False(t, cfg.IsDevelopment())
}

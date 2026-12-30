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

func TestConfig_OutboxCleanupDefaults(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxProducedRetentionSeconds, 0)
	cfg.Set(config.OutboxCleanupIntervalSeconds, 0)
	cfg.Set(config.OutboxCleanupBatchSize, 0)
	cfg.Set(config.OutboxCleanupMaxBatches, 0)

	assert.Equal(t, 604800, cfg.GetOutboxProducedRetentionSeconds(), "7 days of produced rows for debug/replay")
	assert.Equal(t, 3600, cfg.GetOutboxCleanupIntervalSeconds())
	assert.Equal(t, 500, cfg.GetOutboxCleanupBatchSize())
	assert.Equal(t, 20, cfg.GetOutboxCleanupMaxBatches())
}

func TestConfig_OutboxCleanupIsClampedAndDisableable(t *testing.T) {
	cfg := config.NewConfig()

	cfg.Set(config.OutboxCleanupBatchSize, 999999)
	assert.Equal(t, 5000, cfg.GetOutboxCleanupBatchSize())

	cfg.Set(config.OutboxCleanupMaxBatches, 9999)
	assert.Equal(t, 200, cfg.GetOutboxCleanupMaxBatches())

	cfg.Set(config.OutboxProducedRetentionSeconds, -1)
	assert.Equal(t, -1, cfg.GetOutboxProducedRetentionSeconds(), "negative retention disables cleanup")

	cfg.Set(config.OutboxCleanupIntervalSeconds, -5)
	assert.Equal(t, 3600, cfg.GetOutboxCleanupIntervalSeconds())

	cfg.Set(config.OutboxProducedRetentionSeconds, 9999999999)
	assert.Equal(t, 1000000000, cfg.GetOutboxProducedRetentionSeconds(), "absurd retention must not overflow time.Duration")

	cfg.Set(config.OutboxCleanupIntervalSeconds, 9999999999)
	assert.Equal(t, 86400, cfg.GetOutboxCleanupIntervalSeconds(), "absurd interval must not overflow into ticker panic")
}

func TestConfig_OutboxPollIntervalIsValid(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxPollIntervalSeconds, 0)
	assert.Equal(t, 5, cfg.GetOutboxPollIntervalSeconds())
	cfg.Set(config.OutboxPollIntervalSeconds, -1)
	assert.Equal(t, 5, cfg.GetOutboxPollIntervalSeconds())
	cfg.Set(config.OutboxPollIntervalSeconds, 9999999999)
	assert.Equal(t, 3600, cfg.GetOutboxPollIntervalSeconds())
	cfg.Set(config.OutboxPollIntervalSeconds, 12)
	assert.Equal(t, 12, cfg.GetOutboxPollIntervalSeconds())
}

func TestConfig_OrderPaymentDefaults(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OrderPaymentTTLSeconds, 0)
	cfg.Set(config.OrderExpiryPollIntervalSeconds, 0)
	cfg.Set(config.OrderExpiryBatchSize, 0)
	cfg.Set(config.OrderExpiryMaxBatches, 0)
	assert.Equal(t, 1800, cfg.GetOrderPaymentTTLSeconds())
	assert.Equal(t, 10, cfg.GetOrderExpiryPollIntervalSeconds())
	assert.Equal(t, 100, cfg.GetOrderExpiryBatchSize())
	assert.Equal(t, 10, cfg.GetOrderExpiryMaxBatches())
}

func TestConfig_GetWebCORSAllowedOrigins_EmptyEnvFallsBackToFile(t *testing.T) {
	t.Setenv("WEB_CORS_ALLOWED_ORIGINS", "")

	cfg := config.NewConfig()

	assert.Equal(t, "http://localhost:5173,http://127.0.0.1:5173", cfg.GetWebCORSAllowedOrigins())
}

func TestConfig_GetWebCORSAllowedOrigins_SetEmptyStaysEmpty(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("")

	assert.Equal(t, "", cfg.GetWebCORSAllowedOrigins())
}

func TestConfig_NewConfigToleratesEmptyEnv(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("AUTH_JWT_SECRET", "")
	t.Setenv("DATABASE_HOST", "")
	t.Setenv("EMAIL_VERIFICATION_URL", "")
	t.Setenv("AWS_EXTERNAL_ENDPOINT", "")

	cfg := config.NewConfig()

	assert.True(t, cfg.IsDevelopment())
}

func TestConfig_GetWebCORSAllowedOrigins_FromEnv(t *testing.T) {
	t.Setenv("WEB_CORS_ALLOWED_ORIGINS", "http://localhost:5173")

	cfg := config.NewConfig()

	assert.Equal(t, "http://localhost:5173", cfg.GetWebCORSAllowedOrigins())
}

func TestConfig_OrderPaymentClamps(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OrderPaymentTTLSeconds, -5)
	assert.Equal(t, 1800, cfg.GetOrderPaymentTTLSeconds())
	cfg.Set(config.OrderPaymentTTLSeconds, 9999999999)
	assert.Equal(t, 86400, cfg.GetOrderPaymentTTLSeconds())
	cfg.Set(config.OrderExpiryPollIntervalSeconds, 9999999999)
	assert.Equal(t, 86400, cfg.GetOrderExpiryPollIntervalSeconds())
	cfg.Set(config.OrderExpiryBatchSize, 999999)
	assert.Equal(t, 5000, cfg.GetOrderExpiryBatchSize())
	cfg.Set(config.OrderExpiryMaxBatches, 9999)
	assert.Equal(t, 200, cfg.GetOrderExpiryMaxBatches())
}

func TestLoginLastsThirtyDays(t *testing.T) {
	require.Equal(t, 30*24*60*60, config.NewConfig().GetAuthJWTExpireSeconds())
}

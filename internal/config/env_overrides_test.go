package config_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Hidayathamir/storee/internal/config"
)

func TestVerificationDeliveryRequired(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAuthEnforceEmailVerification(true)
	cfg.Set(config.KafkaProducerEnabled, true)
	assert.NoError(t, cfg.ValidateVerificationDelivery())
	cfg.Set(config.KafkaProducerEnabled, false)
	assert.Error(t, cfg.ValidateVerificationDelivery())
	cfg.Set(config.KafkaProducerEnabled, true)
	cfg.Set(config.EmailSMTPPort, 0)
	assert.Error(t, cfg.ValidateVerificationDelivery())
	cfg.Set(config.EmailSMTPPort, 25)
	cfg.SetAppEnv("production")
	cfg.Set(config.EmailSMTPHost, "mailpit")
	assert.Error(t, cfg.ValidateVerificationDelivery(), "a mail catcher delivers nothing to users")
	cfg.Set(config.EmailSMTPHost, "smtp.example.com")
	assert.NoError(t, cfg.ValidateVerificationDelivery())
	cfg.Set(config.EmailSMTPPort, 0)
	cfg.SetAuthEnforceEmailVerification(false)
	assert.NoError(t, cfg.ValidateVerificationDelivery())
}

func TestRejectedURLsOmitInput(t *testing.T) {
	for key, label := range map[string]string{
		"EMAIL_VERIFICATION_URL": "email.verification_url",
		"AWS_EXTERNAL_ENDPOINT":  "aws.external_endpoint",
	} {
		for _, value := range []string{"https://canary@example.com", "https://example.com/?canary", "https://example.com/#canary"} {
			t.Run(key, func(t *testing.T) {
				t.Setenv(key, value)
				defer func() {
					message := fmt.Sprint(recover())
					assert.Contains(t, message, label)
					assert.NotContains(t, message, "canary")
				}()
				config.NewConfig()
			})
		}
	}
}

func TestConfig_EnvOverridesDockerHosts(t *testing.T) {
	t.Setenv("DATABASE_HOST", "postgres")
	t.Setenv("DATABASE_PORT", "5432")
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("ELASTICSEARCH_ADDRESS", "http://elasticsearch:9200")
	t.Setenv("KAFKA_BOOTSTRAP_SERVERS", "kafka:29092")
	t.Setenv("EMAIL_SMTP_HOST", "mailpit")
	t.Setenv("AWS_BASE_ENDPOINT", "http://minio:9000")
	t.Setenv("AWS_EXTERNAL_ENDPOINT", "http://localhost:23001/image")
	t.Setenv("TELEMETRY_OTLP_ENDPOINT", "lgtm:4317")

	cfg := config.NewConfig()

	assert.Equal(t, "postgres", cfg.GetDatabaseHost())
	assert.Equal(t, 5432, cfg.GetDatabasePort())
	assert.Equal(t, "redis", cfg.GetRedisHost())
	assert.Equal(t, "http://elasticsearch:9200", cfg.GetElasticsearchAddress())
	assert.Equal(t, "kafka:29092", cfg.GetKafkaBootstrapServers())
	assert.Equal(t, "mailpit", cfg.GetEmailSMTPHost())
	assert.Equal(t, "http://minio:9000", cfg.GetAWSBaseEndpoint())
	assert.Equal(t, "http://localhost:23001/image", cfg.GetAWSExternalEndpoint())
	assert.Equal(t, "http://localhost:23001/image", cfg.GetAWSBrowserEndpoint())
	assert.Equal(t, "lgtm:4317", cfg.GetTelemetryOTLPEndpoint())
	assert.Equal(t, []string{"http://localhost:23001/image", "http://minio:9000"}, cfg.GetAWSEndpoints())
}

func TestConfig_AutomaticEnvOverridesFile(t *testing.T) {
	t.Setenv("RATELIMIT_ENABLED", "false")
	t.Setenv("RATELIMIT_GUEST_MAX", "99")
	t.Setenv("LOG_LEVEL", "error")
	t.Setenv("DATABASE_POOL_MAX", "7")
	t.Setenv("APP_ENV", "production")

	cfg := config.NewConfig()

	assert.False(t, cfg.GetRateLimitEnabled())
	assert.Equal(t, 99, cfg.GetRateLimitGuestMax())
	assert.Equal(t, "error", cfg.GetLogLevel())
	assert.Equal(t, 7, cfg.GetInt(config.DatabasePoolMax))
	assert.Equal(t, "production", cfg.GetAppEnv())
	assert.False(t, cfg.IsDevelopment())
}

func TestConfig_ExternalOriginNormalization(t *testing.T) {
	cases := map[string]string{
		"http://localhost:23001":         "http://localhost:23001/image",
		"http://localhost:23001/":        "http://localhost:23001/image",
		"http://localhost:23001//":       "http://localhost:23001/image",
		"http://localhost:23001/image":   "http://localhost:23001/image",
		"http://localhost:23001/image/":  "http://localhost:23001/image",
		"http://localhost:23001/image//": "http://localhost:23001/image",
		"http://localhost:23001//image":  "http://localhost:23001/image",
	}
	for raw, want := range cases {
		cfg := config.NewConfig()
		cfg.SetAWSExternalEndpoint(raw)
		assert.Equal(t, want, cfg.GetAWSExternalEndpoint(), raw)
	}
}

func TestConfig_ExternalOriginRejectsPath(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("http://localhost:23001/app")
	assert.Panics(t, func() { _ = cfg.GetAWSExternalEndpoint() })
}

func TestConfig_EmailURLUsesNormalizedOrigin(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("http://localhost:23001/image/")
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_ExternalOriginRejectsQueryFragmentCredentials(t *testing.T) {
	for _, raw := range []string{
		"http://localhost:23001?x=1",
		"http://localhost:23001?",
		"http://localhost:23001#frag",
		"http://localhost:23001#",
		"http://user:pass@localhost:23001",
		"http://localhost:23001/app",
		"ftp://localhost:23001",
		"http://localhost:99999",
	} {
		cfg := config.NewConfig()
		cfg.SetAWSExternalEndpoint(raw)
		assert.Panics(t, func() { _ = cfg.GetAWSExternalEndpoint() }, raw)
	}
}

func TestConfig_ExplicitEmailURLWins(t *testing.T) {
	t.Setenv("EMAIL_VERIFICATION_URL", "https://example.com/custom-verify")
	t.Setenv("AWS_EXTERNAL_ENDPOINT", "http://localhost:23001")
	cfg := config.NewConfig()
	assert.Equal(t, "https://example.com/custom-verify", cfg.GetEmailVerificationURL())
}

func TestConfig_ConfiguredEmailURLWinsOverDerivedOrigin(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("http://localhost:23001")
	cfg.Set(config.EmailVerificationURL, "http://localhost:3000/api/users/_verify_email")
	assert.Equal(t, "http://localhost:3000/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_BareOriginEmailValueGainsVerifyPath(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.EmailVerificationURL, "http://localhost:23001")
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_NewConfigPanicsOnBadOrigin(t *testing.T) {
	t.Setenv("AWS_EXTERNAL_ENDPOINT", "http://localhost:23001/app")
	assert.Panics(t, func() { _ = config.NewConfig() })
}

func TestConfig_EnvBareOriginEmailGainsVerifyPath(t *testing.T) {
	t.Setenv("EMAIL_VERIFICATION_URL", "http://localhost:23001/")
	cfg := config.NewConfig()
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_EnvEmailURLTrimsAllTrailingSlashes(t *testing.T) {
	t.Setenv("EMAIL_VERIFICATION_URL", "https://example.com/verify//")
	cfg := config.NewConfig()
	assert.Equal(t, "https://example.com/verify", cfg.GetEmailVerificationURL())
}

func TestConfig_EnvEmailURLRejectsGarbage(t *testing.T) {
	for _, raw := range []string{
		"not-a-url",
		"ftp://localhost:23001/verify",
		"javascript://localhost/verify",
		"//localhost:23001/verify",
		"http://localhost:99999/verify",
		"http://localhost/a b",
		"http://localhost:23001?x=1",
		"http://user:pass@localhost:23001/verify",
	} {
		t.Setenv("EMAIL_VERIFICATION_URL", raw)
		assert.Panics(t, func() { _ = config.NewConfig() }, raw)
	}
}

func TestConfig_ExternalOriginCanonicalizesScheme(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("HTTP://LOCALHOST:23001/")
	assert.Equal(t, "http://LOCALHOST:23001/image", cfg.GetAWSExternalEndpoint())
}

func TestConfig_ConfiguredEmailURLValidated(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.EmailVerificationURL, "ftp://localhost/verify")
	assert.Panics(t, func() { _ = cfg.GetEmailVerificationURL() })
	cfg.Set(config.EmailVerificationURL, "http://localhost:23001/api/users/_verify_email")
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_EnvEmailURLPreservesEncodedPath(t *testing.T) {
	t.Setenv("EMAIL_VERIFICATION_URL", "http://localhost:23001/a%2Fb%3Fc")
	cfg := config.NewConfig()
	assert.Equal(t, "http://localhost:23001/a%2Fb%3Fc", cfg.GetEmailVerificationURL())
}

func TestConfig_ExternalOriginPreservesIPv6Zone(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("http://[fe80::1%25eth0]:23001/")
	assert.Equal(t, "http://[fe80::1%25eth0]:23001/image", cfg.GetAWSExternalEndpoint())
}

func TestConfig_EmptyHostnameRejected(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAWSExternalEndpoint("http://:8080/")
	assert.Panics(t, func() { _ = cfg.GetAWSExternalEndpoint() })
}

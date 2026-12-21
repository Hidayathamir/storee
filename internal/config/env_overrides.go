package config

import (
	"os"
	"strconv"
	"strings"
)

// The reason EMAIL_VERIFICATION_URL is resolved here, before the derived-origin fallback, is because an explicit env value must win even when the config file also carries a full URL.
func applyEnvOverrides(c *Config) {
	// The reason the explicit email URL is tracked separately is because GetEmailVerificationURL must prefer it over the origin-derived URL, while the file value yields to the derived one.
	if value := strings.TrimSpace(os.Getenv("EMAIL_VERIFICATION_URL")); value != "" {
		c.Set(EmailVerificationURL, value)
		c.Set(EmailVerificationURLEnvSet, true)
	}

	// The reason an emptied CORS_ALLOWED_ORIGINS clears the file value is because Compose forwards an explicit empty string, and only an explicit clear may fail closed here.
	if value, present := os.LookupEnv("CORS_ALLOWED_ORIGINS"); present && strings.TrimSpace(value) == "" {
		c.Set(WebCORSAllowedOrigins, "")
	}

	for _, override := range []struct{ env, key string }{
		{"DATABASE_HOST", DatabaseHost},
		{"DATABASE_USERNAME", DatabaseUsername},
		{"DATABASE_PASSWORD", DatabasePassword},
		{"DATABASE_NAME", DatabaseName},
		{"REDIS_HOST", RedisHost},
		{"ELASTICSEARCH_ADDRESS", ElasticsearchAddress},
		{"KAFKA_BOOTSTRAP_SERVERS", KafkaBootstrapServers},
		{"EMAIL_SMTP_HOST", EmailSMTPHost},
		{"APP_EXTERNAL_URL", AWSExternalEndpoint},
		{"AWS_BASE_ENDPOINT", AWSBaseEndpoint},
		{"AWS_EXTERNAL_ENDPOINT", AWSExternalEndpoint},
		{"TELEMETRY_OTLP_ENDPOINT", TelemetryOTLPEndpoint},
		{"WEB_PORT", WebPort},
		{"CORS_ALLOWED_ORIGINS", WebCORSAllowedOrigins},
	} {
		if value := strings.TrimSpace(os.Getenv(override.env)); value != "" {
			c.Set(override.key, value)
		}
	}

	// The reason AWS_EXTERNAL_ENDPOINT is listed after APP_EXTERNAL_URL is because the specific variable must win when both are set.
	for _, override := range []struct{ env, key string }{
		{"DATABASE_PORT", DatabasePort},
		{"REDIS_PORT", RedisPort},
		{"EMAIL_SMTP_PORT", EmailSMTPPort},
	} {
		value := strings.TrimSpace(os.Getenv(override.env))
		if value == "" {
			continue
		}
		port, err := strconv.Atoi(value)
		if err != nil {
			panic("invalid port env " + override.env + "=" + value + ": " + err.Error())
		}
		c.Set(override.key, port)
	}
}

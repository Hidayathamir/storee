package config

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"

	"github.com/Hidayathamir/storee/pkg/errkit"
)

type Config struct {
	*viper.Viper
}

func NewConfig() *Config {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("json")
	v.AddConfigPath("./settings")
	v.AddConfigPath("./../settings")
	v.AddConfigPath("./../../settings")
	v.AddConfigPath("./../../../settings")
	v.AddConfigPath("./../../../../settings")

	config := &Config{Viper: v}

	err := config.ReadInConfig()
	if err != nil {
		panic(err)
	}

	if secret := os.Getenv("AUTH_JWT_SECRET"); secret != "" {
		config.SetAuthJWTSecret(secret)
	}

	if config.GetAuthJWTSecret() == "" && config.IsDevelopment() {
		config.SetAuthJWTSecret(developmentJWTSecret())
	}

	return config
}

const appEnvDevelopment = "development"

func (c *Config) GetAppEnv() string {
	return c.GetString(AppEnv)
}

func (c *Config) SetAppEnv(value string) {
	c.Set(AppEnv, value)
}

func (c *Config) IsDevelopment() bool {
	env := strings.ToLower(strings.TrimSpace(c.GetAppEnv()))
	return env == "" || env == appEnvDevelopment
}

// developmentJWTSecret derives a key that every process on this machine agrees
// on, so the servers and the e2e suite sign with the same key without putting a
// published value in the repository. It is a developer convenience only: any
// process on the host can recompute it, which is why a deployment must set
// AUTH_JWT_SECRET and a non-development app.env refuses to boot without one.
func developmentJWTSecret() string {
	hostname, _ := os.Hostname()

	seed := strings.Join([]string{
		"storee",
		hostname,
		os.Getenv("USER"),
		os.Getenv("HOME"),
	}, "|")

	sum := sha256.Sum256([]byte(seed))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (c *Config) GetAppName() string {
	return c.GetString(AppName)
}

func (c *Config) GetAuthEnforceEmailVerification() bool {
	return c.GetBool(AuthEnforceEmailVerification)
}

func (c *Config) SetAuthEnforceEmailVerification(value bool) {
	c.Set(AuthEnforceEmailVerification, value)
}

func (c *Config) GetAuthJWTSecret() string {
	return c.GetString(AuthJWTSecret)
}

func (c *Config) SetAuthJWTSecret(value string) {
	c.Set(AuthJWTSecret, value)
}

// UsesDerivedDevelopmentSecret reports whether nothing configured a signing key
// and development fell back to the host-derived one.
func (c *Config) UsesDerivedDevelopmentSecret() bool {
	return c.GetAuthJWTSecret() == developmentJWTSecret()
}

const jwtMinSecretBytes = 32

func (c *Config) ValidateAuthJWTSecret() error {
	secret := strings.TrimSpace(c.GetAuthJWTSecret())

	if secret == "" {
		err := fmt.Errorf("%s is empty: set AUTH_JWT_SECRET (or app.env=development) to a random value of at least %d bytes, for example `openssl rand -base64 48`", AuthJWTSecret, jwtMinSecretBytes)
		return errkit.AddFuncName(err, "config.(*Config).ValidateAuthJWTSecret")
	}

	if len(secret) < jwtMinSecretBytes {
		err := fmt.Errorf("%s is %d bytes long but must be at least %d: set it to a random value, for example `openssl rand -base64 48`", AuthJWTSecret, len(secret), jwtMinSecretBytes)
		return errkit.AddFuncName(err, "config.(*Config).ValidateAuthJWTSecret")
	}

	return nil
}

func (c *Config) GetAuthJWTIssuer() string {
	return c.GetString(AuthJWTIssuer)
}

func (c *Config) SetAuthJWTIssuer(value string) {
	c.Set(AuthJWTIssuer, value)
}

func (c *Config) GetAuthJWTExpireSeconds() int {
	return c.GetInt(AuthJWTExpireSeconds)
}

func (c *Config) SetAuthJWTExpireSeconds(value int) {
	c.Set(AuthJWTExpireSeconds, value)
}

func (c *Config) GetAWSRegion() string {
	return c.GetString(AWSRegion)
}

func (c *Config) GetAWSBaseEndpoint() string {
	return c.GetString(AWSBaseEndpoint)
}

func (c *Config) GetDatabaseMigrations() string {
	return c.GetString(DatabaseMigrations)
}

func (c *Config) SetDatabaseMigrations(value string) {
	c.Set(DatabaseMigrations, value)
}

func (c *Config) GetDatabaseSeeds() string {
	return c.GetString(DatabaseSeeds)
}

func (c *Config) SetDatabaseSeeds(value string) {
	c.Set(DatabaseSeeds, value)
}

func (c *Config) GetDatabaseUsername() string {
	return c.GetString(DatabaseUsername)
}

func (c *Config) GetDatabasePassword() string {
	return c.GetString(DatabasePassword)
}

func (c *Config) GetDatabaseHost() string {
	return c.GetString(DatabaseHost)
}

func (c *Config) GetDatabasePort() int {
	return c.GetInt(DatabasePort)
}

func (c *Config) GetDatabaseName() string {
	return c.GetString(DatabaseName)
}

func (c *Config) GetDatabasePoolIdle() int {
	return c.GetInt(DatabasePoolIdle)
}

func (c *Config) GetDatabasePoolMax() int {
	return c.GetInt(DatabasePoolMax)
}

func (c *Config) GetDatabasePoolLifetime() int {
	return c.GetInt(DatabasePoolLifetime)
}

func (c *Config) GetElasticsearchAddress() string {
	return c.GetString(ElasticsearchAddress)
}

func (c *Config) GetEmailSMTPHost() string {
	return c.GetString(EmailSMTPHost)
}

func (c *Config) GetEmailSMTPPort() int {
	return c.GetInt(EmailSMTPPort)
}

func (c *Config) GetEmailFrom() string {
	return c.GetString(EmailFrom)
}

func (c *Config) GetEmailVerificationURL() string {
	return c.GetString(EmailVerificationURL)
}

func (c *Config) GetKafkaBootstrapServers() string {
	return c.GetString(KafkaBootstrapServers)
}

func (c *Config) GetKafkaAutoOffsetReset() string {
	return c.GetString(KafkaAutoOffsetReset)
}

func (c *Config) GetKafkaConsumerMaxRetries() int {
	v := c.GetInt(KafkaConsumerMaxRetries)
	if v > 0 {
		return v
	}
	return 3
}

func (c *Config) GetKafkaProducerEnabled() bool {
	return c.GetBool(KafkaProducerEnabled)
}

func (c *Config) GetOutboxPollIntervalSeconds() int {
	return c.GetInt(OutboxPollIntervalSeconds)
}

func (c *Config) GetOutboxBatchSize() int {
	v := c.GetInt(OutboxBatchSize)
	if v > 0 {
		return v
	}
	return 100
}

func (c *Config) GetOutboxMaxAttempts() int {
	v := c.GetInt(OutboxMaxAttempts)
	if v > 0 {
		return v
	}
	return 10
}

func (c *Config) GetOutboxRetryBaseSeconds() int {
	v := c.GetInt(OutboxRetryBaseSeconds)
	if v > 0 {
		return v
	}
	return 10
}

func (c *Config) GetOutboxRetryMaxSeconds() int {
	v := c.GetInt(OutboxRetryMaxSeconds)
	if v > 0 {
		return v
	}
	return 300
}

// GetOutboxProducedRetentionSeconds returns how long produced rows stay
// before cleanup. Zero falls back to the safe default; negative disables
// cleanup entirely (audit hold).
func (c *Config) GetOutboxProducedRetentionSeconds() int {
	v := c.GetInt(OutboxProducedRetentionSeconds)
	if v < 0 {
		return -1
	}
	if v == 0 {
		return 604800
	}
	// The reason the cap is ~31 years is because beyond this,
	// seconds * time.Second overflows time.Duration and the cutoff would
	// jump into the future.
	if v > 1000000000 {
		return 1000000000
	}
	return v
}

func (c *Config) GetOutboxCleanupIntervalSeconds() int {
	v := c.GetInt(OutboxCleanupIntervalSeconds)
	if v <= 0 {
		return 3600
	}
	// The reason the cap is far below the overflow point is because a
	// negative ticker interval panics at startup.
	if v > 86400 {
		return 86400
	}
	return v
}

func (c *Config) GetOutboxCleanupBatchSize() int {
	v := c.GetInt(OutboxCleanupBatchSize)
	if v <= 0 {
		return 500
	}
	if v > 5000 {
		return 5000
	}
	return v
}

func (c *Config) GetOutboxCleanupMaxBatches() int {
	v := c.GetInt(OutboxCleanupMaxBatches)
	if v <= 0 {
		return 20
	}
	if v > 200 {
		return 200
	}
	return v
}

func (c *Config) GetIdempotencyCleanupIntervalSeconds() int {
	v := c.GetInt(IdempotencyCleanupIntervalSeconds)
	if v > 0 {
		return v
	}
	return 3600
}

// GetOrderPaymentTTLSeconds returns how long a pending_payment order holds
// its stock before the expiry sweep may cancel it. Zero/negative falls back
// to 1800 (30m); absurd values clamp to 24h so now+TTL cannot overflow.
func (c *Config) GetOrderPaymentTTLSeconds() int {
	v := c.GetInt(OrderPaymentTTLSeconds)
	if v <= 0 {
		return 1800
	}
	if v > 86400 {
		return 86400
	}
	return v
}

func (c *Config) GetOrderExpiryPollIntervalSeconds() int {
	v := c.GetInt(OrderExpiryPollIntervalSeconds)
	if v <= 0 {
		return 10
	}
	if v > 86400 {
		return 86400
	}
	return v
}

func (c *Config) GetOrderExpiryBatchSize() int {
	v := c.GetInt(OrderExpiryBatchSize)
	if v <= 0 {
		return 100
	}
	if v > 5000 {
		return 5000
	}
	return v
}

func (c *Config) GetOrderExpiryMaxBatches() int {
	v := c.GetInt(OrderExpiryMaxBatches)
	if v <= 0 {
		return 10
	}
	if v > 200 {
		return 200
	}
	return v
}

func (c *Config) GetLogLevel() string {
	return c.GetString(LogLevel)
}

func (c *Config) GetRateLimitEnabled() bool {
	return c.GetBool(RateLimitEnabled)
}

func (c *Config) SetRateLimitEnabled(value bool) {
	c.Set(RateLimitEnabled, value)
}

func (c *Config) GetRateLimitGuestMax() int {
	return c.GetInt(RateLimitGuestMax)
}

func (c *Config) SetRateLimitGuestMax(value int) {
	c.Set(RateLimitGuestMax, value)
}

func (c *Config) GetRateLimitGuestWindowSeconds() int {
	return c.GetInt(RateLimitGuestWindowSeconds)
}

func (c *Config) SetRateLimitGuestWindowSeconds(value int) {
	c.Set(RateLimitGuestWindowSeconds, value)
}

func (c *Config) GetRateLimitLoginMax() int {
	return c.GetInt(RateLimitLoginMax)
}

func (c *Config) SetRateLimitLoginMax(value int) {
	c.Set(RateLimitLoginMax, value)
}

func (c *Config) GetRateLimitLoginWindowSeconds() int {
	return c.GetInt(RateLimitLoginWindowSeconds)
}

func (c *Config) SetRateLimitLoginWindowSeconds(value int) {
	c.Set(RateLimitLoginWindowSeconds, value)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.GetRedisHost(), c.GetRedisPort())
}

func (c *Config) GetRedisHost() string {
	return c.GetString(RedisHost)
}

func (c *Config) GetRedisPort() int {
	return c.GetInt(RedisPort)
}

func (c *Config) GetRedisDB() int {
	return c.GetInt(RedisDB)
}

func (c *Config) GetRedisUsername() string {
	return c.GetString(RedisUsername)
}

func (c *Config) GetRedisPassword() string {
	return c.GetString(RedisPassword)
}

func (c *Config) GetTelemetryOTLPEndpoint() string {
	return c.GetString(TelemetryOTLPEndpoint)
}

func (c *Config) GetWebPort() string {
	return c.GetString(WebPort)
}

func (c *Config) GetWebPrefork() bool {
	return c.GetBool(WebPrefork)
}

func (c *Config) GetWebExposeErrorDetail() bool {
	return c.GetBool(WebExposeErrorDetail)
}

func (c *Config) SetWebExposeErrorDetail(value bool) {
	c.Set(WebExposeErrorDetail, value)
}

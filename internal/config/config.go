package config

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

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
	// The reason env binding is automatic with "." replaced by "_" is because every config key must be overridable per environment (ratelimit.enabled, log.level, database.pool.max, ...) without editing settings/config.json.
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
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

	// The reason validation runs here is because every binary must fail at boot on a bad origin or email URL, not panic per-message inside a consumer.
	_ = config.GetAWSExternalEndpoint()
	_ = config.GetEmailVerificationURL()
	_ = config.GetEmailPasswordResetURL()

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

// ValidateVerificationDelivery checks that required verification can enqueue and send mail.
func (c *Config) ValidateVerificationDelivery() error {
	if !c.GetAuthEnforceEmailVerification() {
		return nil
	}
	if !c.GetKafkaProducerEnabled() || strings.TrimSpace(c.GetEmailSMTPHost()) == "" ||
		c.GetEmailSMTPPort() <= 0 || c.GetEmailSMTPPort() > 65535 || strings.TrimSpace(c.GetEmailFrom()) == "" {
		return fmt.Errorf("email verification requires kafka.producer.enabled and valid email delivery settings")
	}
	if !c.IsDevelopment() && strings.EqualFold(strings.TrimSpace(c.GetEmailSMTPHost()), "mailpit") {
		return fmt.Errorf("email verification in production requires a real mail server: set EMAIL_SMTP_HOST")
	}
	return nil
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

// The reason one parse helper serves all three validators is because their checks differ only in path policy, and duplicated checks drift.
func parseHTTPURL(value string, label string) *url.URL {
	parsed, err := url.Parse(value)
	if err != nil || !isHTTPorHTTPS(parsed.Scheme) || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || strings.ContainsAny(value, "?#") || strings.ContainsAny(value, " \t\r\n") || !validParsedPort(parsed) {
		panic("invalid " + label + ": want http(s)://host[/path] with no query, fragment, whitespace, or credentials")
	}
	return parsed
}

func canonicalURL(parsed *url.URL) string {
	copied := *parsed
	copied.Scheme = strings.ToLower(copied.Scheme)
	return copied.String()
}

// The reason normalization lives here is because Compose derives both the image endpoint and the email URL from one AWS_EXTERNAL_ENDPOINT origin.
func normalizeExternalOrigin(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for {
		trimmed := strings.TrimSuffix(strings.TrimRight(value, "/"), "/image")
		if trimmed == value {
			break
		}
		value = trimmed
	}
	if value == "" {
		panic("invalid aws.external_endpoint: origin is empty after trimming")
	}
	parsed := parseHTTPURL(value, "aws.external_endpoint")
	if parsed.Path != "" {
		panic("invalid aws.external_endpoint: want http(s)://host origin with no path")
	}
	return canonicalURL(parsed)
}

// GetAWSExternalEndpoint returns the browser-facing origin plus /image.
// Empty means the internal endpoint is browser-reachable (host dev).
func (c *Config) GetAWSExternalEndpoint() string {
	origin := normalizeExternalOrigin(c.GetString(AWSExternalEndpoint))
	if origin == "" {
		return ""
	}
	return origin + "/image"
}

func (c *Config) SetAWSExternalEndpoint(value string) {
	c.Set(AWSExternalEndpoint, value)
}

// GetAWSBrowserEndpoint returns the endpoint for URLs handed to browsers:
// the external endpoint when set, else the internal one.
func (c *Config) GetAWSBrowserEndpoint() string {
	if external := c.GetAWSExternalEndpoint(); external != "" {
		return external
	}
	return c.GetAWSBaseEndpoint()
}

// GetAWSProxyEndpoint returns the internal endpoint the image proxy forwards
// to. It is the internal endpoint only when a browser-facing external
// endpoint is set, because otherwise the browser reaches MinIO directly.
func (c *Config) GetAWSProxyEndpoint() string {
	if c.GetAWSExternalEndpoint() == "" {
		return ""
	}
	return c.GetAWSBaseEndpoint()
}

// GetAWSEndpoints returns every endpoint a stored image URL may carry:
// browser-facing first, then the internal one.
func (c *Config) GetAWSEndpoints() []string {
	endpoints := []string{}
	if external := c.GetAWSExternalEndpoint(); external != "" {
		endpoints = append(endpoints, external)
	}
	return append(endpoints, c.GetAWSBaseEndpoint())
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

func (c *Config) SetDatabaseHost(value string) {
	c.Set(DatabaseHost, value)
}

func (c *Config) GetDatabasePort() int {
	return c.GetInt(DatabasePort)
}

func (c *Config) SetDatabasePort(value int) {
	c.Set(DatabasePort, value)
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

func (c *Config) GetEmailSMTPUsername() string {
	return c.GetString(EmailSMTPUsername)
}

func (c *Config) GetEmailSMTPPassword() string {
	return c.GetString(EmailSMTPPassword)
}

func (c *Config) GetEmailSMTPPort() int {
	return c.GetInt(EmailSMTPPort)
}

func (c *Config) GetEmailFrom() string {
	return c.GetString(EmailFrom)
}

func (c *Config) GetEmailVerificationURL() string {
	// The reason a configured value wins outright is because EMAIL_VERIFICATION_URL is the operator's explicit override, and settings/config.json no longer carries this key.
	if value := strings.TrimSpace(c.GetString(EmailVerificationURL)); value != "" {
		return normalizeVerificationURL(value)
	}
	// The reason the fallback derives from the normalized origin is because Compose passes one raw AWS_EXTERNAL_ENDPOINT that may carry a trailing slash or /image suffix.
	if external := c.GetAWSExternalEndpoint(); external != "" {
		origin := strings.TrimSuffix(external, "/image")
		return origin + "/api/users/_verify_email"
	}
	// The reason a localhost literal is the last resort is because host-dev has no external origin and no configured URL, and boot must not panic for a missing optional override.
	return "http://localhost:23001/api/users/_verify_email"
}

// GetEmailPasswordResetURL returns the page of the website where a user chooses a new
// password.
func (c *Config) GetEmailPasswordResetURL() string {
	return canonicalURL(parseHTTPURL(strings.TrimSpace(c.GetString(EmailPasswordResetURL)), "email.password_reset_url"))
}

func isHTTPorHTTPS(scheme string) bool {
	scheme = strings.ToLower(scheme)
	return scheme == "http" || scheme == "https"
}

func validParsedPort(parsed *url.URL) bool {
	port := parsed.Port()
	if port == "" {
		return true
	}
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}

// The reason a bare-origin value gains the verify path is because operators migrating the old Compose habit pass an origin, and a link without the path silently breaks verification.
func normalizeVerificationURL(value string) string {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	parsed := parseHTTPURL(value, "email.verification_url")
	if parsed.Path == "" {
		parsed.Path = "/api/users/_verify_email"
	}
	return canonicalURL(parsed)
}

func (c *Config) GetKafkaBootstrapServers() string {
	return c.GetString(KafkaBootstrapServers)
}

func (c *Config) GetKafkaAutoOffsetReset() string {
	v := strings.ToLower(strings.TrimSpace(c.GetString(KafkaAutoOffsetReset)))
	switch v {
	case "", "earliest":
		return "earliest"
	case "latest":
		return "latest"
	default:
		panic("invalid kafka.auto.offset.reset: want earliest or latest")
	}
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
	v := c.GetInt(OutboxPollIntervalSeconds)
	if v <= 0 {
		return 5
	}
	if v > 3600 {
		return 3600
	}
	return v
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
	if v <= 0 {
		return 3600
	}
	// The reason the cap is far below the overflow point is because a negative ticker interval panics at startup.
	if v > 86400 {
		return 86400
	}
	return v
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

// GetOrderShipTTL returns how long a seller has to ship a paid order. After it
// the order is cancelled and refunded.
func (c *Config) GetOrderShipTTL() time.Duration {
	return c.orderPeriod(OrderShipTTLSeconds, 3*24*time.Hour)
}

// GetOrderAutoComplete returns how long a shipped order waits for the buyer
// before it completes by itself.
func (c *Config) GetOrderAutoComplete() time.Duration {
	return c.orderPeriod(OrderAutoCompleteSeconds, 7*24*time.Hour)
}

// GetOrderCourierStep returns how long the simulated courier needs for each step of a
// parcel.
func (c *Config) GetOrderCourierStep() time.Duration {
	return c.orderPeriod(OrderCourierStepSeconds, time.Minute)
}

// GetOrderReturnAnswer returns how long a seller has to answer a return request.
// After it the buyer gets the refund.
func (c *Config) GetOrderReturnAnswer() time.Duration {
	return c.orderPeriod(OrderReturnAnswerSeconds, 3*24*time.Hour)
}

// orderPeriod reads seconds. Zero or less gives the fallback, and the maximum is
// 90 days.
func (c *Config) orderPeriod(key string, fallback time.Duration) time.Duration {
	v := c.GetInt(key)
	if v <= 0 {
		return fallback
	}
	return time.Duration(min(v, 90*24*60*60)) * time.Second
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

func (c *Config) SetRedisHost(value string) {
	c.Set(RedisHost, value)
}

func (c *Config) GetRedisPort() int {
	return c.GetInt(RedisPort)
}

func (c *Config) SetRedisPort(value int) {
	c.Set(RedisPort, value)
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

// GetWebCORSAllowedOrigins returns the comma-separated CORS allow-list.
// The reason an empty value yields no origins is because a typo or missing variable must fail closed, not silently allow every site; "*" stays available as an explicit value.
func (c *Config) GetWebCORSAllowedOrigins() string {
	return strings.TrimSpace(c.GetString(WebCORSAllowedOrigins))
}

func (c *Config) SetWebCORSAllowedOrigins(value string) {
	c.Set(WebCORSAllowedOrigins, value)
}

// GetWebTrustedProxies returns the addresses and ranges of the reverse proxies in front
// of the API. Only they can tell the address of the client.
func (c *Config) GetWebTrustedProxies() []string {
	proxies := []string{}
	for _, proxy := range strings.Split(c.GetString(WebTrustedProxies), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}
	return proxies
}

func (c *Config) SetWebTrustedProxies(value string) {
	c.Set(WebTrustedProxies, value)
}

// GetWebProxyHeader returns the header in which a trusted proxy sends the client address.
func (c *Config) GetWebProxyHeader() string {
	return c.GetString(WebProxyHeader)
}

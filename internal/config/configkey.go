package config

const (
	AppName = "app.name"
	AppEnv  = "app.env"

	AuthEnforceEmailVerification = "auth.enforce_email_verification"

	AuthJWTSecret        = "auth.jwt.secret"
	AuthJWTIssuer        = "auth.jwt.issuer"
	AuthJWTExpireSeconds = "auth.jwt.expire_seconds"

	AWSRegion           = "aws.region"
	AWSBaseEndpoint     = "aws.base_endpoint"
	AWSExternalEndpoint = "aws.external_endpoint"

	DatabaseMigrations   = "database.migrations"
	DatabaseSeeds        = "database.seeds"
	DatabaseUsername     = "database.username"
	DatabasePassword     = "database.password"
	DatabaseHost         = "database.host"
	DatabasePort         = "database.port"
	DatabaseName         = "database.name"
	DatabasePoolIdle     = "database.pool.idle"
	DatabasePoolMax      = "database.pool.max"
	DatabasePoolLifetime = "database.pool.lifetime"

	ElasticsearchAddress = "elasticsearch.address"

	EmailSMTPHost        = "email.smtp.host"
	EmailSMTPPort        = "email.smtp.port"
	EmailFrom            = "email.from"
	EmailVerificationURL = "email.verification_url"
	// EmailVerificationURLEnvSet marks an env-provided email.verification_url so GetEmailVerificationURL can prefer it over the origin-derived URL.
	EmailVerificationURLEnvSet = "email.verification_url_env_set"

	KafkaBootstrapServers   = "kafka.bootstrap.servers"
	KafkaAutoOffsetReset    = "kafka.auto.offset.reset"
	KafkaConsumerMaxRetries = "kafka.consumer.max_retries"
	KafkaProducerEnabled    = "kafka.producer.enabled"

	OutboxPollIntervalSeconds      = "outbox.poll_interval_seconds"
	OutboxBatchSize                = "outbox.batch_size"
	OutboxMaxAttempts              = "outbox.max_attempts"
	OutboxRetryBaseSeconds         = "outbox.retry_base_seconds"
	OutboxRetryMaxSeconds          = "outbox.retry_max_seconds"
	OutboxProducedRetentionSeconds = "outbox.produced_retention_seconds"
	OutboxCleanupIntervalSeconds   = "outbox.cleanup_interval_seconds"
	OutboxCleanupBatchSize         = "outbox.cleanup_batch_size"
	OutboxCleanupMaxBatches        = "outbox.cleanup_max_batches"

	LogLevel = "log.level"

	IdempotencyCleanupIntervalSeconds = "idempotency.cleanup_interval_seconds"

	OrderPaymentTTLSeconds         = "order.payment_ttl_seconds"
	OrderExpiryPollIntervalSeconds = "order.expiry_poll_interval_seconds"
	OrderExpiryBatchSize           = "order.expiry_batch_size"
	OrderExpiryMaxBatches          = "order.expiry_max_batches"

	RateLimitEnabled            = "ratelimit.enabled"
	RateLimitGuestMax           = "ratelimit.guest_max"
	RateLimitGuestWindowSeconds = "ratelimit.guest_window_seconds"
	RateLimitLoginMax           = "ratelimit.login_max"
	RateLimitLoginWindowSeconds = "ratelimit.login_window_seconds"

	RedisHost     = "redis.host"
	RedisPort     = "redis.port"
	RedisDB       = "redis.db"
	RedisUsername = "redis.username"
	RedisPassword = "redis.password"

	TelemetryOTLPEndpoint = "telemetry.otlp.endpoint"

	WebPort               = "web.port"
	WebPrefork            = "web.prefork"
	WebExposeErrorDetail  = "web.expose_error_detail"
	WebCORSAllowedOrigins = "web.cors.allowed_origins"
)

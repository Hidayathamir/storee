package main

import (
	"fmt"
	"os"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/otelkit"
	"github.com/Hidayathamir/storee/pkg/shutdown"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

//	@title	Storee

//	@securityDefinitions.apikey	SimpleApiKeyAuth
//	@in							header
//	@name						Authorization
//	@description				Simple token authorization

func main() {
	cfg := config.NewConfig()

	if err := cfg.ValidateAuthJWTSecret(); err != nil {
		fmt.Fprintf(os.Stderr, "refusing to start: %v\n", err)
		os.Exit(1)
	}

	if err := cfg.ValidateVerificationDelivery(); err != nil {
		fmt.Fprintf(os.Stderr, "refusing to start: %v\n", err)
		os.Exit(1)
	}

	if cfg.UsesDerivedDevelopmentSecret() {
		fmt.Fprintln(os.Stderr, "auth.jwt.secret is not set: using the derived development key; set AUTH_JWT_SECRET for a deployment")
	}

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)
	awsS3Client := provider.NewAWSS3Client(cfg)
	redisClient := provider.NewRedisClient(cfg)

	repositories := dependency_injection.SetupRepositories(cfg)
	messagings := dependency_injection.SetupMessagings(cfg, repositories)
	caches := dependency_injection.SetupCaches(redisClient)
	storages := dependency_injection.SetupStorages(cfg, awsS3Client)
	emails := dependency_injection.SetupEmails(cfg)
	elasticClient := provider.NewElasticsearchClient(cfg)
	searches := dependency_injection.SetupSearches(cfg, elasticClient)

	usecases := dependency_injection.SetupUsecases(cfg, db, caches, messagings, repositories, storages, emails, searches)

	controllers := dependency_injection.SetupControllers(cfg, usecases)
	middlewares := dependency_injection.SetupMiddlewares(cfg, redisClient, usecases)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	otelkit.ValidateAbleToExportSpan()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runHTTPServer(cfg, controllers, middlewares)
}

func runHTTPServer(cfg *config.Config, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	app := provider.NewFiber(cfg)
	route.Setup(app, controllers, middlewares, cfg.GetAWSProxyEndpoint(), 10*1024*1024)

	ctx, cancel := shutdown.Signal()
	defer cancel()

	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		err := app.ShutdownWithTimeout(shutdown.Drain)
		if err != nil {
			logkit.Logger.WithError(err).Warn("open requests did not finish in time")
		}
	}()

	webPort := cfg.GetWebPort()
	fmt.Printf("Go to swagger http://localhost:%s/swagger\n", webPort)
	err := app.Listen(":" + webPort)
	errkit.PanicIfErr(err)
	// The reason the drain is awaited is because Listen returns as soon as the port closes, while requests are still running.
	<-drained
}

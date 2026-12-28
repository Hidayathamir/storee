package integration_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	controller "github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/testkit"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestHandleIdentityPostgres(t *testing.T) {
	cfg, db := testkit.DisposableSchema(t)
	require.NoError(t, db.Exec("CREATE TABLE users (LIKE public.users INCLUDING DEFAULTS INCLUDING INDEXES)").Error)
	repo := repository.NewUserRepository(cfg)
	ctx := context.Background()
	require.NoError(t, repo.Create(ctx, db, &entity.User{ID: 1, Username: "Mira"}))
	require.Error(t, repo.Create(ctx, db, &entity.User{ID: 2, Username: "mira"}))
	var user entity.User
	require.NoError(t, repo.FindByUsername(ctx, db, &user, "MIRA"))
	require.Equal(t, int64(1), user.ID)
}

func TestVerificationRecoveryPostgres(t *testing.T) {
	cfg, db := testkit.DisposableSchema(t)
	cfg.SetAuthEnforceEmailVerification(true)
	cfg.Set(config.KafkaProducerEnabled, true)
	cfg.SetAuthJWTSecret("verification-recovery-fixture-key-0123456789")
	validatorkit.SetupValidator(cfg)
	require.NoError(t, db.Exec("CREATE TABLE users (LIKE public.users INCLUDING DEFAULTS)").Error)
	repo := repository.NewUserRepositoryMwLogger(repository.NewUserRepository(cfg))
	service := userusecase.NewUserUsecaseMwLogger(&userusecase.UserUsecaseImpl{
		Config: cfg, DB: db, UserRepository: repo,
		UserCache:     &mock.UserCacheMock{DeleteFunc: func(context.Context, int64) error { return nil }},
		EmailProducer: messaging.NewEmailProducer(cfg, repository.NewOutboxRepository(cfg)),
	})
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("password-fixture"), bcrypt.DefaultCost)
	require.NoError(t, err)
	expired := time.Now().Add(-time.Hour)
	user := entity.User{ID: 1, Username: "fixture", Name: "User", Password: string(hash), Email: "user@example.org",
		VerificationToken: "expired", VerificationTokenExpiresAt: &expired}
	require.NoError(t, repo.Create(ctx, db, &user))
	login := dto.LoginUserRequest{Username: user.Username, Password: "password-fixture"}
	_, err = service.Login(ctx, login)
	require.Error(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	old := dto.VerifyEmailRequest{Token: user.VerificationToken}
	require.Error(t, service.VerifyEmail(ctx, old))
	req := dto.ResendVerificationRequest{Email: user.Email}
	require.Error(t, service.ResendVerification(ctx, req))
	var saved entity.User
	require.NoError(t, repo.FindByID(ctx, db, &saved, user.ID))
	require.Equal(t, old.Token, saved.VerificationToken)
	require.NoError(t, db.Exec("CREATE TABLE outboxes (LIKE public.outboxes INCLUDING DEFAULTS)").Error)
	app := fiber.New(fiber.Config{ErrorHandler: response.NewErrorHandler(cfg)})
	next := func(ctx *fiber.Ctx) error { return ctx.Next() }
	route.Setup(app, &dependency_injection.Controllers{UserController: controller.NewUserController(cfg, service)}, &dependency_injection.Middlewares{
		RecoverMiddleware: next, AuthMiddleware: next, CORSMiddleware: next, TraceIDMiddleware: next,
		OtelFiberMiddleware: next, LoginRateLimitMiddleware: next,
		RateLimitGuestMiddleware: middleware.NewRateLimit(5, time.Minute, func(ctx *fiber.Ctx) string { return ctx.IP() }, nil),
	}, "", 0)
	resend := func(email string) string {
		request := httptest.NewRequest(http.MethodPost, "/api/users/_resend_verification", strings.NewReader(`{"email":"`+email+`"}`))
		request.Header.Set("Content-Type", "application/json")
		res, err := app.Test(request)
		require.NoError(t, err)
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, res.StatusCode)
		return string(body)
	}
	unknown := resend("unknown@example.org")
	require.Equal(t, unknown, resend(user.Email))
	require.Equal(t, unknown, resend(user.Email))
	var rows []entity.Outbox
	require.NoError(t, db.Find(&rows).Error)
	require.Len(t, rows, 1)
	var event dto.EmailVerificationEvent
	require.NoError(t, json.Unmarshal(rows[0].Payload, &event))
	require.Equal(t, user.Email, event.Email)
	require.NotEmpty(t, event.Token)
	require.NotEqual(t, old.Token, event.Token)
	require.NoError(t, db.Exec("UPDATE users SET verification_sent_at = now() - interval '2 minutes'").Error)
	require.Equal(t, unknown, resend(user.Email))
	var repeated entity.User
	require.NoError(t, repo.FindByID(ctx, db, &repeated, user.ID))
	require.Equal(t, event.Token, repeated.VerificationToken)
	stale := saved
	now := time.Now()
	stale.EmailVerifiedAt = &now
	stale.ExpectedVerificationToken = &old.Token
	stale.UpdateFields = []string{"email_verified_at"}
	require.Error(t, repo.Update(ctx, db, &stale))
	require.Error(t, service.VerifyEmail(ctx, old))
	require.NoError(t, service.VerifyEmail(ctx, dto.VerifyEmailRequest{Token: event.Token}))
	result, err := service.Login(ctx, login)
	require.NoError(t, err)
	require.NotEmpty(t, result.Token)
	require.Equal(t, unknown, resend(user.Email))
	var count int64
	require.NoError(t, db.Model(&entity.Outbox{}).Count(&count).Error)
	require.Equal(t, int64(2), count)
	res, err := app.Test(httptest.NewRequest(http.MethodPost, "/api/users/_resend_verification", nil))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusTooManyRequests, res.StatusCode)
}

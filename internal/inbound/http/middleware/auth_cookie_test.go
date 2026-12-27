package middleware_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAuthApp(t *testing.T, usecase *mock.UserUsecaseMock, optional bool) *fiber.App {
	t.Helper()
	handler := middleware.NewAuth(usecase)
	if optional {
		handler = middleware.NewOptionalAuth(usecase)
	}
	app := fiber.New()
	app.Get("/", handler, func(ctx *fiber.Ctx) error {
		auth := ctxuserauth.Get(ctx.UserContext())
		if auth == nil {
			return ctx.SendString("guest")
		}
		return ctx.SendString(auth.Username)
	})
	return app
}

func okVerify(t *testing.T, token string) func(context.Context, dto.VerifyUserRequest) (dto.UserAuth, error) {
	t.Helper()
	return func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		require.Equal(t, token, req.Token)
		return dto.UserAuth{ID: 7, Username: "alice"}, nil
	}
}

// The reason these tests read the response body is because the user-visible behaviour is the clean client message, not the internal error text.
func TestAuth_CookieOnlyAuthenticates(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = okVerify(t, "cookie-token")

	app := newAuthApp(t, usecase, false)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "alice", string(body))
}

func TestAuth_BearerStillWorksAlongsideCookie(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		if req.Token == "bearer-token" {
			return dto.UserAuth{ID: 7, Username: "alice"}, nil
		}
		return dto.UserAuth{}, assert.AnError
	}

	app := newAuthApp(t, usecase, false)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer bearer-token")
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "stale-cookie-token"})

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "alice", string(body))
}

func TestOptionalAuth_CookieAuthenticates(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = okVerify(t, "cookie-token")

	app := newAuthApp(t, usecase, true)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "alice", string(body))
}

func TestAuth_NoCredentials_YieldsUnauthorizedMessage(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}

	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(config.NewConfig()),
	})
	app.Get("/", middleware.NewAuth(usecase), func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, string(body), "unauthorized")
	assert.NotContains(t, string(body), "header auth not found")
	assert.NotContains(t, string(body), "middleware.NewAuth")
}

// The reason a malformed header stays a client error is because silently ignoring garbage credentials hides a broken client.
func TestAuth_MalformedHeader_YieldsUnauthorizedNotInternal(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}

	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(config.NewConfig()),
	})
	app.Get("/", middleware.NewAuth(usecase), func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer one two three")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, string(body), "unauthorized")
	assert.NotContains(t, strings.ToLower(string(body)), "internal server error")
}

func TestAuth_BadToken_YieldsUnauthorizedMessage(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(_ context.Context, _ dto.VerifyUserRequest) (dto.UserAuth, error) {
		return dto.UserAuth{}, errkit.SetCode(assert.AnError, http.StatusUnauthorized)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(config.NewConfig()),
	})
	app.Get("/", middleware.NewAuth(usecase), func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, string(body), "unauthorized")
	assert.NotContains(t, strings.ToLower(string(body)), "internal server error")
}

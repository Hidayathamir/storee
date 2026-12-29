package route_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	inboundhttp "github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newUserControllerForRouteTestWithCfg(usecase *mock.UserUsecaseMock, cfg *config.Config) *inboundhttp.UserController {
	return inboundhttp.NewUserController(cfg, usecase)
}

// The reason this helper builds the error through errkit is because the HTTP layer only sees the tagged error the usecase returns.
func errkitInvalidCredentials() error {
	base := errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
	return errkit.AddFuncName(base, "route_test.errkitInvalidCredentials")
}

func newAuthCookieRouteApp(userUsecase *mock.UserUsecaseMock, cfg *config.Config) *fiber.App {
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(cfg),
	})
	route.Setup(app, &dependency_injection.Controllers{
		UserController: newUserControllerForRouteTestWithCfg(userUsecase, cfg),
	}, &dependency_injection.Middlewares{
		AuthMiddleware:           middleware.NewAuth(userUsecase),
		CORSMiddleware:           middleware.NewCORS(cfg),
		OptionalAuthMiddleware:   passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, "", 0)
	return app
}

func expectAuthCookie(t *testing.T, res *http.Response, wantToken string) {
	t.Helper()
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			cookie = c
		}
	}
	require.NotNil(t, cookie, "access_token cookie must be set")
	assert.Equal(t, wantToken, cookie.Value)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, "/", cookie.Path)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Greater(t, cookie.MaxAge, 0)
}

func TestLoginRoute_SetsHttpOnlyCookieAndKeepsBodyToken(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.LoginFunc = func(_ context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		require.Equal(t, "alice", req.Username)
		return dto.UserLoginResponse{ID: 7, Username: "alice", Token: "issued-token"}, nil
	}

	cfg := config.NewConfig()
	cfg.SetAuthJWTExpireSeconds(3600)
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"password1234"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"token":"issued-token"`)
	assert.Equal(t, "http://localhost:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	expectAuthCookie(t, res, "issued-token")

	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			assert.False(t, c.Secure, "cookie must not be Secure in local development")
			assert.Equal(t, 3600, c.MaxAge)
		}
	}
}

func TestLoginRoute_SecureCookieOutsideDevelopment(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.LoginFunc = func(_ context.Context, _ dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{ID: 7, Username: "alice", Token: "issued-token"}, nil
	}

	cfg := config.NewConfig()
	cfg.SetAppEnv("production")
	cfg.SetAuthJWTExpireSeconds(3600)
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"password1234"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Equal(t, http.StatusOK, res.StatusCode)
	expectAuthCookie(t, res, "issued-token")
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			assert.True(t, c.Secure, "cookie must be Secure outside local development")
		}
	}
}

// The reason empty env is tested separately is because IsDevelopment treats empty as dev, which would drop Secure in production.
func TestLoginRoute_SecureCookieWithEmptyAppEnv(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.LoginFunc = func(_ context.Context, _ dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{ID: 7, Username: "alice", Token: "issued-token"}, nil
	}

	cfg := config.NewConfig()
	cfg.SetAppEnv("")
	cfg.SetAuthJWTExpireSeconds(3600)
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"password1234"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Equal(t, http.StatusOK, res.StatusCode)
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			assert.True(t, c.Secure, "cookie must be Secure when app env is empty")
		}
	}
}

func TestRegisterRoute_SetsHttpOnlyCookie(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.CreateFunc = func(_ context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
		require.Equal(t, "alice", req.Username)
		return dto.UserResponse{ID: 7, Username: "alice"}, nil
	}
	usecase.LoginFunc = func(_ context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{ID: 7, Username: req.Username, Token: "register-token"}, nil
	}

	cfg := config.NewConfig()
	cfg.SetAuthJWTExpireSeconds(3600)
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(`{"username":"alice","password":"password1234","name":"Alice","email":"alice@example.com"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"username":"alice"`)
	expectAuthCookie(t, res, "register-token")
}

func TestLogoutRoute_ClearsCookie(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		require.Equal(t, "issued-token", req.Token)
		return dto.UserAuth{ID: 7, Username: "alice"}, nil
	}
	usecase.LogoutFunc = func(_ context.Context, _ dto.LogoutUserRequest) error { return nil }

	cfg := config.NewConfig()
	cfg.SetAuthJWTExpireSeconds(3600)
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_logout", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "issued-token"})
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, string(body))

	found := false
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			found = true
			assert.Empty(t, c.Value)
			assert.True(t, c.MaxAge <= 0, "logout cookie must expire immediately, Max-Age=%d", c.MaxAge)
			assert.True(t, c.HttpOnly)
			assert.Equal(t, "/", c.Path)
		}
	}
	assert.True(t, found, "logout must clear the access_token cookie")
}

func TestLogoutRoute_BearerOnlyRequestAlsoClearsCookie(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		require.Equal(t, "bearer-token", req.Token)
		return dto.UserAuth{ID: 7, Username: "alice"}, nil
	}
	usecase.LogoutFunc = func(_ context.Context, _ dto.LogoutUserRequest) error { return nil }

	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_logout", nil)
	req.Header.Set("Authorization", "Bearer bearer-token")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.Equal(t, http.StatusOK, res.StatusCode)
	found := false
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			found = true
			assert.True(t, c.MaxAge <= 0)
		}
	}
	assert.True(t, found)
}

func TestCurrentRoute_CookieAuthWithoutBearer(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		require.Equal(t, "cookie-token", req.Token)
		return dto.UserAuth{ID: 7, Username: "alice"}, nil
	}
	usecase.CurrentFunc = func(_ context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
		require.Equal(t, int64(7), req.ID)
		return dto.UserResponse{ID: 7, Username: "alice"}, nil
	}

	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, string(body))
	assert.Contains(t, string(body), `"username":"alice"`)
}

func TestCurrentRoute_NoAuth_ReturnsClean401(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}

	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)
	app := newAuthCookieRouteApp(usecase, cfg)

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/users/_current", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, string(body), `"error_message":"unauthorized"`)
	assert.Contains(t, string(body), `"error_detail":""`)
	assert.NotContains(t, string(body), "header auth not found")
	assert.NotContains(t, string(body), "middleware.NewAuth")
	assert.NotContains(t, strings.ToLower(string(body)), "internal server error")
}

func TestLoginRoute_BadCredentials_ReturnsClean401(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.LoginFunc = func(_ context.Context, _ dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{}, errkitInvalidCredentials()
	}

	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)
	app := newAuthCookieRouteApp(usecase, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"wrong-password"}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode, string(body))
	assert.Contains(t, string(body), `"error_message":"invalid credentials"`)
	assert.Contains(t, string(body), `"error_detail":""`)
	assert.NotContains(t, string(body), "user_usecase")
	assert.NotContains(t, strings.ToLower(string(body)), "internal server error")

	var envelope struct {
		Data         json.RawMessage `json:"data"`
		ErrorMessage string          `json:"error_message"`
	}
	require.NoError(t, json.Unmarshal(body, &envelope))
	assert.Equal(t, "invalid credentials", envelope.ErrorMessage)
}

func TestPublicUserRoute_GuestAndCurrentPrecedence(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.GetPublicFunc = func(_ context.Context, req dto.GetUserRequest) (dto.SellerProfile, error) {
		return dto.SellerProfile{ID: req.ID, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png"}, nil
	}
	usecase.GetShopFunc = func(_ context.Context, req dto.GetUserRequest) (dto.ShopResponse, error) {
		return dto.ShopResponse{SellerProfile: dto.SellerProfile{ID: req.ID, Username: "alice"}, FollowerCount: 5}, nil
	}
	usecase.CurrentFunc = func(_ context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: req.ID, Username: "me", IsSeller: true}, nil
	}
	usecase.VerifyFunc = func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		return dto.UserAuth{ID: 7, Username: "me"}, nil
	}

	app := newAuthCookieRouteApp(usecase, config.NewConfig())

	req := httptest.NewRequest(http.MethodGet, "/api/users/129", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"username":"alice"`)
	assert.NotContains(t, string(body), `"email"`)

	req = httptest.NewRequest(http.MethodGet, "/api/users/129/shop", nil)
	res, err = app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err = io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"id":129,"username":"alice"`)
	assert.Contains(t, string(body), `"follower_count":5`)

	req = httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	res, err = app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err = io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"username":"me"`)
}

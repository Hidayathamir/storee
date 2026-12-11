package middleware_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newOptionalAuthApp(usecase *mock.UserUsecaseMock) *fiber.App {
	app := fiber.New()
	app.Get("/", middleware.NewOptionalAuth(usecase), func(ctx *fiber.Ctx) error {
		auth := ctxuserauth.Get(ctx.UserContext())
		if auth == nil {
			return ctx.SendString("guest")
		}
		return ctx.SendString(auth.Username)
	})
	return app
}

func TestOptionalAuth_BadTokenFallsBackToGuest(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		return dto.UserAuth{}, assert.AnError
	}

	app := newOptionalAuthApp(usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	buf := make([]byte, 5)
	n, _ := res.Body.Read(buf)
	assert.Equal(t, fiber.StatusOK, res.StatusCode)
	assert.Equal(t, "guest", string(buf[:n]))
}

func TestOptionalAuth_NoHeaderIsGuest(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		t.Fatal("Verify must not be called without a header")
		return dto.UserAuth{}, nil
	}

	app := newOptionalAuthApp(usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, fiber.StatusOK, res.StatusCode)
}

func TestOptionalAuth_ValidTokenSetsUser(t *testing.T) {
	usecase := &mock.UserUsecaseMock{}
	usecase.VerifyFunc = func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		require.Equal(t, "good-token", req.Token)
		return dto.UserAuth{ID: 7, Username: "alice"}, nil
	}

	app := newOptionalAuthApp(usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	buf := make([]byte, 5)
	n, _ := res.Body.Read(buf)
	assert.Equal(t, fiber.StatusOK, res.StatusCode)
	assert.Equal(t, "alice", string(buf[:n]))
}

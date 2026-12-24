package response_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The reason these tests assert on the wire body is because the client-facing contract is the JSON envelope, and internals leaked there are the bug.
func TestErrorHandler_ProductNotFoundIsClean404(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)

	base := errkit.SetMessage(errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound), "product not found")
	err := errkit.AddFuncName(errkit.AddFuncName(base, "response_test.TestErrorHandler_ProductNotFoundIsClean404"), "response_test.TestErrorHandler_ProductNotFoundIsClean404")

	res, body := doErrorRequest(t, cfg, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
	assert.Contains(t, body, `"error_message":"product not found"`)
	assert.Contains(t, body, `"error_detail":""`)
	assert.NotContains(t, body, "GetByID")
	assert.NotContains(t, body, "record not found")
	assert.NotContains(t, strings.ToLower(body), "internal server error")
}

func TestErrorHandler_UnauthorizedIsClean401(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)

	base := errkit.SetMessage(errkit.SetCode(errors.New("header auth not found"), http.StatusUnauthorized), "unauthorized")
	err := errkit.AddFuncName(base, "response_test.TestErrorHandler_UnauthorizedIsClean401")

	res, body := doErrorRequest(t, cfg, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, body, `"error_message":"unauthorized"`)
	assert.Contains(t, body, `"error_detail":""`)
	assert.NotContains(t, body, "header auth not found")
	assert.NotContains(t, body, "NewAuth")
}

func TestErrorHandler_InvalidCredentialsIsClean401(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)

	base := errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
	err := errkit.AddFuncName(base, "response_test.TestErrorHandler_InvalidCredentialsIsClean401")

	res, body := doErrorRequest(t, cfg, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Contains(t, body, `"error_message":"invalid credentials"`)
	assert.Contains(t, body, `"error_detail":""`)
	assert.NotContains(t, body, "Login")
}

func TestErrorHandler_RateLimitedIs429WithRetryAfter(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)

	base := errkit.SetMessage(errkit.SetCode(errors.New("too many requests"), http.StatusTooManyRequests), "too many requests")
	base = errkit.SetRetryAfter(base, 42)
	err := errkit.AddFuncName(base, "response_test.TestErrorHandler_RateLimitedIs429WithRetryAfter")

	res, body := doErrorRequest(t, cfg, err)
	assert.Equal(t, http.StatusTooManyRequests, res.StatusCode)
	assert.Equal(t, "42", res.Header.Get("Retry-After"))
	assert.Contains(t, body, `"error_message":"too many requests"`)
	assert.Contains(t, body, `"error_detail":""`)
}

func doErrorRequest(t *testing.T, cfg *config.Config, err error) (*http.Response, string) {
	t.Helper()
	app := fiber.New(fiber.Config{ErrorHandler: response.NewErrorHandler(cfg)})
	app.Get("/", func(ctx *fiber.Ctx) error { return err })

	res, reqErr := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, reqErr)
	defer func() { _ = res.Body.Close() }()

	body, readErr := io.ReadAll(res.Body)
	require.NoError(t, readErr)
	return res, string(body)
}

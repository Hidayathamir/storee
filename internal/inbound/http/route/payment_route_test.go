package route_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newPaymentRouteApp(t *testing.T, usecase *mock.PaymentUsecaseMock) *fiber.App {
	t.Helper()

	authMiddleware := func(ctx *fiber.Ctx) error {
		auth := &dto.UserAuth{ID: 1, Username: "alice"}
		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), auth))
		return ctx.Next()
	}
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }

	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
		},
	})

	controllers := &dependency_injection.Controllers{
		PaymentController: http.NewPaymentController(nil, usecase),
	}
	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:           authMiddleware,
		CORSMiddleware:           passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}
	route.Setup(app, controllers, middlewares, "", 0)
	return app
}

func TestPaymentRoutes_PayAndConfirm(t *testing.T) {
	usecase := &mock.PaymentUsecaseMock{}

	usecase.PayFunc = func(ctx context.Context, req dto.CreatePaymentRequest) (dto.PaymentResponse, error) {
		require.Equal(t, int64(99), req.OrderID)
		require.Equal(t, int64(1), req.UserID)
		return dto.PaymentResponse{ID: 77, OrderID: req.OrderID, Status: "pending", Amount: 350000, Token: "tok-1"}, nil
	}
	usecase.ConfirmFunc = func(ctx context.Context, req dto.ConfirmPaymentRequest) (dto.PaymentResponse, error) {
		require.Equal(t, int64(77), req.ID)
		require.Equal(t, "tok-1", req.Token)
		return dto.PaymentResponse{ID: req.ID, OrderID: 99, Status: "paid", Amount: 350000, Token: "tok-1"}, nil
	}

	app := newPaymentRouteApp(t, usecase)

	do := func(method, path, body string) (int, []byte) {
		t.Helper()
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, reader)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res.StatusCode, data
	}

	status, body := do(fiber.MethodPost, "/api/orders/99/pay", `{"method":"mock_card"}`)
	require.Equal(t, fiber.StatusOK, status)
	paid := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(body, paid))
	assert.Equal(t, int64(77), paid.Data.ID)
	assert.Equal(t, "pending", paid.Data.Status)

	status, body = do(fiber.MethodPost, "/api/payments/77/confirm?token=tok-1", "")
	require.Equal(t, fiber.StatusOK, status)
	confirmed := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(body, confirmed))
	assert.Equal(t, "paid", confirmed.Data.Status)

	status, _ = do(fiber.MethodPost, "/api/orders/abc/pay", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodPost, "/api/payments/abc/confirm", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

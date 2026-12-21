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

func newCartRouteApp(t *testing.T, usecase *mock.CartUsecaseMock) *fiber.App {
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
		CartController: http.NewCartController(nil, usecase),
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

func TestCartRoutes_AddGetUpdateDelete(t *testing.T) {
	usecase := &mock.CartUsecaseMock{}

	usecase.AddItemFunc = func(ctx context.Context, req dto.AddCartItemRequest) (dto.CartItemResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, int64(42), req.VariantID)
		return dto.CartItemResponse{ID: 20, VariantID: req.VariantID, Quantity: req.Quantity}, nil
	}
	usecase.GetCartFunc = func(ctx context.Context, req dto.GetCartRequest) (dto.CartResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.CartResponse{ID: 10, UserID: req.UserID, Items: []dto.CartItemResponse{{ID: 20, Quantity: 3, Subtotal: 450000}}, Total: 450000}, nil
	}
	usecase.UpdateItemFunc = func(ctx context.Context, req dto.UpdateCartItemRequest) (dto.CartItemResponse, error) {
		require.Equal(t, int64(20), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.CartItemResponse{ID: req.ID, Quantity: req.Quantity}, nil
	}
	usecase.DeleteItemFunc = func(ctx context.Context, req dto.DeleteCartItemRequest) error {
		require.Equal(t, int64(20), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return nil
	}

	app := newCartRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/cart/items", `{"variant_id":42,"quantity":2}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(20), created.Data.ID)

	status, body = do(fiber.MethodGet, "/api/cart", "")
	require.Equal(t, fiber.StatusOK, status)
	cart := &response.WebResponse[dto.CartResponse]{}
	require.NoError(t, json.Unmarshal(body, cart))
	assert.Equal(t, int64(450000), cart.Data.Total)
	require.Len(t, cart.Data.Items, 1)

	status, body = do(fiber.MethodPut, "/api/cart/items/20", `{"quantity":5}`)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, int64(5), updated.Data.Quantity)

	status, _ = do(fiber.MethodDelete, "/api/cart/items/20", "")
	require.Equal(t, fiber.StatusOK, status)

	status, _ = do(fiber.MethodPut, "/api/cart/items/abc", `{"quantity":5}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodDelete, "/api/cart/items/xyz", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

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

func newShipmentRouteApp(t *testing.T, usecase *mock.ShipmentUsecaseMock) *fiber.App {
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
		ShipmentController: http.NewShipmentController(nil, usecase),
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

func TestShipmentRoutes_CreateCompleteGetByOrderID(t *testing.T) {
	usecase := &mock.ShipmentUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error) {
		require.Equal(t, int64(99), req.OrderID)
		require.Equal(t, "jne", req.Courier)
		require.Equal(t, "TRK-1", req.TrackingNumber)
		return dto.ShipmentResponse{ID: 55, OrderID: req.OrderID, Courier: req.Courier, TrackingNumber: req.TrackingNumber, Status: "shipped"}, nil
	}
	usecase.CompleteFunc = func(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error) {
		require.Equal(t, int64(99), req.OrderID)
		require.Equal(t, int64(1), req.UserID)
		return dto.ShipmentResponse{ID: 55, OrderID: req.OrderID, Status: "delivered"}, nil
	}
	usecase.GetByOrderIDFunc = func(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
		require.Equal(t, int64(99), req.OrderID)
		require.Equal(t, int64(1), req.UserID)
		return dto.ShipmentResponse{ID: 55, OrderID: req.OrderID, Status: "delivered"}, nil
	}

	app := newShipmentRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/orders/99/shipments", `{"courier":"jne","service":"REG","tracking_number":"TRK-1"}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(55), created.Data.ID)
	assert.Equal(t, "shipped", created.Data.Status)
	assert.Equal(t, "TRK-1", created.Data.TrackingNumber)

	status, body = do(fiber.MethodPost, "/api/orders/99/complete", "")
	require.Equal(t, fiber.StatusOK, status)
	completed := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(body, completed))
	assert.Equal(t, "delivered", completed.Data.Status)

	status, body = do(fiber.MethodGet, "/api/orders/99/shipment", "")
	require.Equal(t, fiber.StatusOK, status)
	got := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(body, got))
	assert.Equal(t, int64(99), got.Data.OrderID)

	status, _ = do(fiber.MethodPost, "/api/orders/abc/shipments", `{"courier":"jne","tracking_number":"TRK-1"}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodPost, "/api/orders/abc/complete", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodGet, "/api/orders/abc/shipment", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

// The reason this test exists is because the frontend polls the plural shipment path for a paid order that has no shipment yet.
func TestShipmentRoutes_GetByOrderID_PluralNoShipmentNot5xx(t *testing.T) {
	usecase := &mock.ShipmentUsecaseMock{}
	usecase.GetByOrderIDFunc = func(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
		return dto.ShipmentResponse{OrderID: req.OrderID}, nil
	}
	app := newShipmentRouteApp(t, usecase)
	for _, path := range []string{"/api/orders/99/shipment", "/api/orders/99/shipments"} {
		req := httptest.NewRequest(fiber.MethodGet, path, nil)
		res, err := app.Test(req)
		require.NoError(t, err)
		require.Less(t, res.StatusCode, 500, path)
		require.Equal(t, fiber.StatusOK, res.StatusCode, path)
		_ = res.Body.Close()
	}
}

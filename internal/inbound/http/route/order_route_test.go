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

func newOrderRouteApp(t *testing.T, usecase *mock.OrderUsecaseMock) *fiber.App {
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
		OrderController: http.NewOrderController(nil, usecase),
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

func TestOrderRoutes_CreateListGetByID(t *testing.T) {
	usecase := &mock.OrderUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateOrderRequest) (dto.CheckoutResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, int64(5), req.AddressID)
		return dto.CheckoutResponse{ID: 99, Total: 350000}, nil
	}
	usecase.ListFunc = func(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.ListOrdersResponse{
			Items: []dto.OrderResponse{{ID: 99, Status: "pending_payment", Total: 350000}},
		}, nil
	}
	usecase.GetByIDFunc = func(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
		require.Equal(t, int64(99), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.OrderResponse{ID: req.ID, Status: "pending_payment", Total: 350000}, nil
	}

	app := newOrderRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/orders", `{"address_id":5}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(99), created.Data.ID)
	assert.Equal(t, int64(350000), created.Data.Total)

	status, body = do(fiber.MethodGet, "/api/orders", "")
	require.Equal(t, fiber.StatusOK, status)
	listed := &response.WebResponse[dto.ListOrdersResponse]{}
	require.NoError(t, json.Unmarshal(body, listed))
	require.Len(t, listed.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/orders/99", "")
	require.Equal(t, fiber.StatusOK, status)
	got := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(body, got))
	assert.Equal(t, int64(99), got.Data.ID)

	status, _ = do(fiber.MethodGet, "/api/orders/abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

func TestOrderRoutes_Cancel(t *testing.T) {
	usecase := &mock.OrderUsecaseMock{}
	usecase.CancelFunc = func(ctx context.Context, req dto.CancelOrderRequest) (dto.OrderResponse, error) {
		require.Equal(t, int64(99), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.OrderResponse{ID: req.ID, UserID: req.UserID, Status: "cancelled"}, nil
	}
	app := newOrderRouteApp(t, usecase)
	req := httptest.NewRequest(fiber.MethodPost, "/api/orders/99/cancel", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, fiber.StatusOK, res.StatusCode)
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	body := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	assert.Equal(t, "cancelled", body.Data.Status)
}

func TestOrderRoutes_Dashboard(t *testing.T) {
	usecase := &mock.OrderUsecaseMock{
		SellerDashboardFunc: func(context.Context, dto.GetSellerDashboardRequest) (dto.SellerDashboardResponse, error) {
			return dto.SellerDashboardResponse{}, nil
		},
	}
	app := newOrderRouteApp(t, usecase)
	for i, tc := range []struct {
		query string
		days  int
	}{{"", 7}, {"?days=30&seller_id=9", 30}} {
		res, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/api/orders/_dashboard"+tc.query, nil))
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, fiber.StatusOK, res.StatusCode)
		require.Equal(t, dto.GetSellerDashboardRequest{SellerID: 1, Days: tc.days}, usecase.SellerDashboardCalls()[i].Req)
	}
}

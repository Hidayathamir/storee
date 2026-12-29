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
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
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

func newProductSearchRouteApp(t *testing.T, searchUsecase *mock.ProductSearchUsecaseMock) *fiber.App {
	t.Helper()

	optionalAuthMiddleware := func(ctx *fiber.Ctx) error {
		if ctx.Get("Authorization") != "" {
			auth := &dto.UserAuth{ID: 1, Username: "alice", IsAdmin: ctx.Get("X-Test-Role") != "seller"}
			ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), auth))
		}
		return ctx.Next()
	}
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }

	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
		},
	})

	controllers := &dependency_injection.Controllers{
		ProductSearchController: http.NewProductSearchController(nil, searchUsecase),
	}
	middlewares := &dependency_injection.Middlewares{
		AdminMiddleware:          middleware.NewAdmin(),
		OptionalAuthMiddleware:   optionalAuthMiddleware,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
		AuthMiddleware:           passThrough,
		CORSMiddleware:           passThrough,
	}
	route.Setup(app, controllers, middlewares, "", 0)
	return app
}

func TestProductSearchRoute_GuestAndOwner(t *testing.T) {
	usecase := &mock.ProductSearchUsecaseMock{}
	usecase.SearchFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResponse, error) {
		require.Equal(t, "phone", req.Query)
		if req.MinPrice != nil {
			require.Equal(t, int64(100), *req.MinPrice)
			require.Equal(t, int64(500), *req.MaxPrice)
			require.InDelta(t, 4.5, *req.MinRating, 0.001)
			require.True(t, req.InStock)
			require.Equal(t, "price_asc", req.Sort)
			require.Equal(t, int64(2), *req.SellerID)
		}
		if req.Query == "phone" && req.CategoryID != nil {
			require.Equal(t, int64(3), *req.CategoryID)
		}
		return dto.SearchProductsResponse{
			Items:  []dto.ProductResponse{{ID: 1, Name: "Phone X"}},
			Total:  1,
			Limit:  req.Limit,
			Offset: req.Offset,
		}, nil
	}
	app := newProductSearchRouteApp(t, usecase)
	do := func(path, auth string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(fiber.MethodGet, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res.StatusCode, data
	}

	status, body := do("/api/products/_search?q=phone&category_id=3&limit=5&offset=0", "")
	require.Equal(t, fiber.StatusOK, status, string(body))
	parsed := &response.WebResponse[dto.SearchProductsResponse]{}
	require.NoError(t, json.Unmarshal(body, parsed))
	assert.Equal(t, int64(1), parsed.Data.Total)
	require.Len(t, parsed.Data.Items, 1)
	assert.Equal(t, "Phone X", parsed.Data.Items[0].Name)

	status, _ = do("/api/products/_search?q=phone", "Bearer x")
	require.Equal(t, fiber.StatusOK, status)

	status, body = do("/api/products/_search?q=phone&min_price=100&max_price=500&min_rating=4.5&in_stock=true&sort=price_asc&seller_id=2", "")
	require.Equal(t, fiber.StatusOK, status, string(body))

	status, _ = do("/api/products/_search?min_price=abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do("/api/products/_search?min_rating=xyz", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do("/api/products/_search?in_stock=banana", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do("/api/products/_search?limit=abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do("/api/products/_search?offset=xyz", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	_ = strings.Contains
}

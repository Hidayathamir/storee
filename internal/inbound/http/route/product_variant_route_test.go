package route_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/require"
)

func newProductVariantRouteApp(t *testing.T, usecase *mock.ProductVariantUsecaseMock) *fiber.App {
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
		ProductVariantController: http.NewProductVariantController(nil, usecase),
	}
	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:           authMiddleware,
		CORSMiddleware:           passThrough,
		OptionalAuthMiddleware:   passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}
	route.Setup(app, controllers, middlewares, "", 0)
	return app
}

func TestProductVariantRoutes_CreateListUpdateDelete(t *testing.T) {
	usecase := &mock.ProductVariantUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateProductVariantRequest) (dto.ProductVariantResponse, error) {
		require.Equal(t, int64(20), req.ProductID)
		require.Equal(t, "PHONE-RED-M", req.SKU)
		return dto.ProductVariantResponse{ID: 30, ProductID: req.ProductID, SKU: req.SKU, Price: req.Price, Stock: req.Stock}, nil
	}
	usecase.ListByProductFunc = func(ctx context.Context, req dto.ListProductVariantsRequest) (dto.ListProductVariantsResponse, error) {
		require.Equal(t, int64(20), req.ProductID)
		return dto.ListProductVariantsResponse{Items: []dto.ProductVariantResponse{{ID: 30, SKU: "PHONE-RED-M"}}}, nil
	}
	usecase.UpdateFunc = func(ctx context.Context, req dto.UpdateProductVariantRequest) (dto.ProductVariantResponse, error) {
		require.Equal(t, int64(30), req.ID)
		return dto.ProductVariantResponse{ID: req.ID, SKU: req.SKU}, nil
	}
	usecase.DeleteFunc = func(ctx context.Context, req dto.DeleteProductVariantRequest) error {
		require.Equal(t, int64(30), req.ID)
		return nil
	}

	app := newProductVariantRouteApp(t, usecase)

	createBody := `{"sku":"PHONE-RED-M","price":150000,"stock":12,"options":[{"name":"color","value":"red"}]}`
	req := httptest.NewRequest("POST", "/api/products/20/variants", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var created struct {
		Data dto.ProductVariantResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.Equal(t, "PHONE-RED-M", created.Data.SKU)

	req = httptest.NewRequest("GET", "/api/products/20/variants", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var listed struct {
		Data dto.ListProductVariantsResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&listed))
	require.Len(t, listed.Data.Items, 1)

	updateBody := `{"sku":"PHONE-BLUE-M","price":140000,"stock":20,"options":[{"name":"color","value":"blue"}]}`
	req = httptest.NewRequest("PUT", "/api/variants/30", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	req = httptest.NewRequest("DELETE", "/api/variants/30", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
}

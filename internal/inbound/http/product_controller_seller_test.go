package http_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	httpinbound "github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newProductControllerApp(t *testing.T, usecase *mock.ProductUsecaseMock, authID int64) *fiber.App {
	t.Helper()
	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(config.NewConfig()),
	})
	app.Use(func(ctx *fiber.Ctx) error {
		if authID != 0 {
			ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), &dto.UserAuth{ID: authID, Username: "seller"}))
		}
		return ctx.Next()
	})
	ctrl := httpinbound.NewProductController(nil, usecase)
	app.Post("/api/products", ctrl.Create)
	app.Get("/api/products", ctrl.List)
	return app
}

// The reason the seller must come from the session is because a body-supplied seller_id would let anyone publish as another seller.
func TestProductController_Create_StampsSellerFromAuthNotBody(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}
	usecase.CreateFunc = func(_ context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error) {
		require.Equal(t, int64(77), req.SellerID)
		sellerID := req.SellerID
		return dto.ProductResponse{ID: 5, SellerID: &sellerID}, nil
	}

	app := newProductControllerApp(t, usecase, 77)
	req := httptest.NewRequest(http.MethodPost, "/api/products", strings.NewReader(`{"name":"Phone","slug":"phone","category_id":3,"status":"draft","seller_id":999}`))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, string(body))
	assert.Contains(t, string(body), `"seller_id":77`)
}

func TestProductController_List_ParsesSellerIDFilter(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}
	usecase.ListFunc = func(_ context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
		require.NotNil(t, req.SellerID)
		require.Equal(t, int64(77), *req.SellerID)
		sellerID := int64(77)
		return dto.ListProductsResponse{Items: []dto.ProductResponse{{ID: 1, SellerID: &sellerID}}}, nil
	}

	app := newProductControllerApp(t, usecase, 0)
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/products?seller_id=77", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, string(body))
	assert.Contains(t, string(body), `"seller_id":77`)
}

func TestProductController_List_InvalidSellerIDIsBadRequest(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}

	app := newProductControllerApp(t, usecase, 0)
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/products?seller_id=abc", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode, string(body))
	assert.Contains(t, string(body), `"error_detail":""`)
	assert.NotContains(t, strings.ToLower(string(body)), "internal server error")
}

package route_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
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

func newProductControllerForRouteTest(usecase *mock.ProductUsecaseMock) *http.ProductController {
	return http.NewProductController(nil, usecase)
}

func newProductRouteApp(t *testing.T, usecase *mock.ProductUsecaseMock) *fiber.App {
	t.Helper()

	authMiddleware := func(ctx *fiber.Ctx) error {
		auth := &dto.UserAuth{ID: 1, Username: "alice"}
		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), auth))
		return ctx.Next()
	}
	optionalAuthMiddleware := func(ctx *fiber.Ctx) error {
		if ctx.Get("Authorization") != "" {
			auth := &dto.UserAuth{ID: 1, Username: "alice"}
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
		ProductController: newProductControllerForRouteTest(usecase),
	}
	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:           authMiddleware,
		CORSMiddleware:           passThrough,
		OptionalAuthMiddleware:   optionalAuthMiddleware,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}
	route.Setup(app, controllers, middlewares, "", 0)
	return app
}

func TestProductRoutes_CreateListGetUpdateDeleteUpload(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 20, Name: req.Name, Slug: req.Slug, CategoryID: req.CategoryID, Status: "draft"}, nil
	}
	usecase.ListFunc = func(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
		require.True(t, req.IsOwner)
		require.Equal(t, int64(1), *req.SellerID)
		require.Equal(t, "draft", req.Status)
		require.Equal(t, int64(3), *req.CategoryID)
		require.Equal(t, 2, req.Limit)
		return dto.ListProductsResponse{
			Items:      []dto.ProductResponse{{ID: 20, Name: "Phone X", Status: "draft"}},
			NextCursor: "abc",
			HasMore:    true,
		}, nil
	}
	usecase.GetByIDFunc = func(ctx context.Context, req dto.GetProductRequest) (dto.ProductResponse, error) {
		require.Equal(t, int64(20), req.ID)
		require.Equal(t, dto.Actor{}, req.Actor)
		return dto.ProductResponse{ID: 20, Name: "Phone X"}, nil
	}
	usecase.UpdateFunc = func(ctx context.Context, req dto.UpdateProductRequest) (dto.ProductResponse, error) {
		require.Equal(t, dto.Actor{UserID: 1}, req.Actor)
		require.Equal(t, int64(20), req.ID)
		return dto.ProductResponse{ID: req.ID, Name: req.Name, Slug: req.Slug, Status: "active"}, nil
	}
	usecase.DeleteFunc = func(ctx context.Context, req dto.DeleteProductRequest) error {
		require.Equal(t, dto.Actor{UserID: 1}, req.Actor)
		require.Equal(t, int64(20), req.ID)
		return nil
	}
	usecase.UploadImageFunc = func(ctx context.Context, req dto.UploadProductImageRequest) (dto.ProductResponse, error) {
		require.Equal(t, dto.Actor{UserID: 1}, req.Actor)
		require.Equal(t, int64(20), req.ProductID)
		require.Equal(t, "photo.jpg", req.Filename)
		require.Equal(t, "image/jpeg", req.ContentType)
		require.NotNil(t, req.Body)
		return dto.ProductResponse{ID: 20, Images: []string{"http://cdn/photo.jpg"}}, nil
	}

	app := newProductRouteApp(t, usecase)

	do := func(method, path, body string, auth bool) (int, []byte) {
		t.Helper()
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, reader)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if auth {
			req.Header.Set("Authorization", "Bearer token")
		}
		res, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res.StatusCode, data
	}

	status, body := do(fiber.MethodPost, "/api/products", `{"name":"Phone X","slug":"phone-x","category_id":3}`, true)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(20), created.Data.ID)
	assert.Equal(t, "draft", created.Data.Status)

	status, body = do(fiber.MethodGet, "/api/products?category_id=3&seller_id=1&status=draft&limit=2", "", true)
	require.Equal(t, fiber.StatusOK, status)
	listed := &response.WebResponse[dto.ListProductsResponse]{}
	require.NoError(t, json.Unmarshal(body, listed))
	require.Len(t, listed.Data.Items, 1)
	assert.True(t, listed.Data.HasMore)
	assert.Equal(t, "abc", listed.Data.NextCursor)

	status, body = do(fiber.MethodGet, "/api/products/20", "", false)
	require.Equal(t, fiber.StatusOK, status)
	fetched := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(body, fetched))
	assert.Equal(t, int64(20), fetched.Data.ID)

	status, body = do(fiber.MethodPut, "/api/products/20", `{"name":"Phone X2","slug":"phone-x2","category_id":3,"status":"active"}`, true)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, "active", updated.Data.Status)

	status, _ = do(fiber.MethodDelete, "/api/products/20", "", true)
	require.Equal(t, fiber.StatusOK, status)

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="photo.jpg"`)
	header.Set("Content-Type", "image/jpeg")
	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write([]byte("\xff\xd8\xff\xe0fake-image"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(fiber.MethodPost, "/api/products/20/images", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer token")
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, res.StatusCode, string(data))
	uploaded := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, uploaded))
	assert.Equal(t, []string{"http://cdn/photo.jpg"}, uploaded.Data.Images)
}

func TestProductRoutes_ListGuestPassesIsOwnerFalse(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}
	usecase.ListFunc = func(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
		require.False(t, req.IsOwner)
		return dto.ListProductsResponse{Items: []dto.ProductResponse{}}, nil
	}

	app := newProductRouteApp(t, usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/api/products", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, fiber.StatusOK, res.StatusCode)
}

func TestProductRoutes_GuestListContainsSeller(t *testing.T) {
	usecase := &mock.ProductUsecaseMock{}
	usecase.ListFunc = func(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
		require.False(t, req.IsOwner)
		return dto.ListProductsResponse{Items: []dto.ProductResponse{{
			ID: 20, Name: "Phone X",
			Seller: &dto.SellerProfile{ID: 9, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png"},
		}}}, nil
	}
	app := newProductRouteApp(t, usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/api/products", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"name":"Alice Store"`)
	assert.Contains(t, string(body), `"username":"alice"`)
}

func TestProductRoutes_ListShowsDraftsOnlyForTheOwnShop(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/products":             false,
		"/api/products?seller_id=1": true,
		"/api/products?seller_id=2": false,
	} {
		usecase := &mock.ProductUsecaseMock{}
		usecase.ListFunc = func(_ context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
			require.Equal(t, want, req.IsOwner, path)
			return dto.ListProductsResponse{}, nil
		}
		req := httptest.NewRequest(fiber.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer token")
		res, err := newProductRouteApp(t, usecase).Test(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, fiber.StatusOK, res.StatusCode)
	}
}

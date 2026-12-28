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

func newCategoryControllerForRouteTest(usecase *mock.CategoryUsecaseMock) *http.CategoryController {
	return http.NewCategoryController(nil, usecase)
}

func newCategoryRouteApp(t *testing.T, usecase *mock.CategoryUsecaseMock) *fiber.App {
	t.Helper()

	authMiddleware := func(ctx *fiber.Ctx) error {
		auth := &dto.UserAuth{ID: 1, Username: "alice", IsAdmin: ctx.Get("X-Test-Role") != "seller"}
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
		CategoryController: newCategoryControllerForRouteTest(usecase),
	}
	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:           authMiddleware,
		AdminMiddleware:          middleware.NewAdmin(),
		OptionalAuthMiddleware:   passThrough,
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

func TestCategoryRoutes_CreateTreeUpdateDelete(t *testing.T) {
	usecase := &mock.CategoryUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
		return dto.CategoryResponse{ID: 10, Name: req.Name, Slug: req.Slug, ParentID: req.ParentID}, nil
	}
	usecase.TreeFunc = func(ctx context.Context) ([]dto.CategoryResponse, error) {
		parentID := int64(10)
		return []dto.CategoryResponse{
			{
				ID:   10,
				Name: "Electronics",
				Slug: "electronics",
				Children: []dto.CategoryResponse{
					{ID: 11, Name: "Phones", Slug: "phones", ParentID: &parentID},
				},
			},
		}, nil
	}
	usecase.UpdateFunc = func(ctx context.Context, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
		require.Equal(t, int64(11), req.ID)
		return dto.CategoryResponse{ID: req.ID, Name: req.Name, Slug: req.Slug}, nil
	}
	usecase.DeleteFunc = func(ctx context.Context, req dto.DeleteCategoryRequest) error {
		require.Equal(t, int64(11), req.ID)
		return nil
	}

	app := newCategoryRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/categories", `{"name":"Electronics","slug":"electronics"}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(10), created.Data.ID)
	assert.Equal(t, "Electronics", created.Data.Name)
	assert.Nil(t, created.Data.ParentID)

	status, body = do(fiber.MethodPost, "/api/categories", `{"name":"Phones","slug":"phones","parent_id":10}`)
	require.Equal(t, fiber.StatusOK, status)
	child := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(body, child))
	require.NotNil(t, child.Data.ParentID)
	assert.Equal(t, int64(10), *child.Data.ParentID)

	status, body = do(fiber.MethodGet, "/api/categories", "")
	require.Equal(t, fiber.StatusOK, status)
	tree := &response.WebResponse[[]dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(body, tree))
	require.Len(t, tree.Data, 1)
	require.Len(t, tree.Data[0].Children, 1)
	assert.Equal(t, int64(11), tree.Data[0].Children[0].ID)

	status, body = do(fiber.MethodPut, "/api/categories/11", `{"name":"Mobile Phones","slug":"mobile-phones"}`)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, "Mobile Phones", updated.Data.Name)

	status, _ = do(fiber.MethodDelete, "/api/categories/11", "")
	require.Equal(t, fiber.StatusOK, status)

	status, _ = do(fiber.MethodPut, "/api/categories/abc", `{"name":"X","slug":"x"}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodDelete, "/api/categories/xyz", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

func TestCategoryRoutes_GuestTree200(t *testing.T) {
	usecase := &mock.CategoryUsecaseMock{}
	usecase.TreeFunc = func(ctx context.Context) ([]dto.CategoryResponse, error) {
		return []dto.CategoryResponse{{ID: 10, Name: "Electronics", Slug: "electronics"}}, nil
	}
	app := newCategoryRouteApp(t, usecase)

	req := httptest.NewRequest(fiber.MethodGet, "/api/categories", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, fiber.StatusOK, res.StatusCode)
}

func TestCategoryRoutes_WritesNeedAnAdmin(t *testing.T) {
	app := newCategoryRouteApp(t, &mock.CategoryUsecaseMock{})
	for method, path := range map[string]string{
		fiber.MethodPost:   "/api/categories",
		fiber.MethodPut:    "/api/categories/1",
		fiber.MethodDelete: "/api/categories/1",
	} {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("X-Test-Role", "seller")
		res, err := app.Test(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, fiber.StatusForbidden, res.StatusCode, method)
	}
}

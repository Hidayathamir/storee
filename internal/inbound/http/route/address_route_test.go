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

func newAddressControllerForRouteTest(usecase *mock.AddressUsecaseMock) *http.AddressController {
	return http.NewAddressController(nil, usecase)
}

func newAddressRouteApp(t *testing.T, usecase *mock.AddressUsecaseMock) *fiber.App {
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
		AddressController: newAddressControllerForRouteTest(usecase),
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

func TestAddressRoutes_CreateListUpdateSetDefaultDelete(t *testing.T) {
	usecase := &mock.AddressUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateAddressRequest) (dto.AddressResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.AddressResponse{ID: 10, UserID: req.UserID, RecipientName: req.RecipientName, Label: req.Label}, nil
	}
	usecase.ListFunc = func(ctx context.Context, req dto.ListAddressesRequest) ([]dto.AddressResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return []dto.AddressResponse{{ID: 10, Label: "home"}, {ID: 11, Label: "office", IsDefault: true}}, nil
	}
	usecase.UpdateFunc = func(ctx context.Context, req dto.UpdateAddressRequest) (dto.AddressResponse, error) {
		require.Equal(t, int64(11), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.AddressResponse{ID: req.ID, RecipientName: req.RecipientName}, nil
	}
	usecase.SetDefaultFunc = func(ctx context.Context, req dto.SetDefaultAddressRequest) (dto.AddressResponse, error) {
		require.Equal(t, int64(10), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.AddressResponse{ID: req.ID, IsDefault: true}, nil
	}
	usecase.DeleteFunc = func(ctx context.Context, req dto.DeleteAddressRequest) error {
		require.Equal(t, int64(11), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return nil
	}

	app := newAddressRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/addresses", `{"recipient_name":"Alice","phone":"081234567890","label":"home","province":"DKI Jakarta","city":"Jakarta Selatan","district":"Kebayoran Baru","postal_code":"12180","detail":"Jl. Sudirman No. 1"}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(10), created.Data.ID)
	assert.Equal(t, "Alice", created.Data.RecipientName)

	status, body = do(fiber.MethodGet, "/api/addresses", "")
	require.Equal(t, fiber.StatusOK, status)
	listed := &response.WebResponse[[]dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(body, listed))
	require.Len(t, listed.Data, 2)
	assert.True(t, listed.Data[1].IsDefault)

	status, body = do(fiber.MethodPut, "/api/addresses/11", `{"recipient_name":"Alice Kantor","phone":"081334567890","label":"office","province":"Jawa Barat","city":"Bandung","district":"Coblong","postal_code":"40132","detail":"Jl. Dago No. 2"}`)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, "Alice Kantor", updated.Data.RecipientName)

	status, body = do(fiber.MethodPut, "/api/addresses/10/default", "")
	require.Equal(t, fiber.StatusOK, status)
	def := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(body, def))
	assert.True(t, def.Data.IsDefault)

	status, _ = do(fiber.MethodDelete, "/api/addresses/11", "")
	require.Equal(t, fiber.StatusOK, status)

	status, _ = do(fiber.MethodPut, "/api/addresses/abc", `{"recipient_name":"Alice","phone":"081234567890","province":"P","city":"C","district":"D","postal_code":"1","detail":"X"}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodDelete, "/api/addresses/xyz", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

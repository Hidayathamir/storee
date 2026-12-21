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

func newVoucherFlashRouteApp(t *testing.T, voucherUC *mock.VoucherUsecaseMock, flashUC *mock.FlashSaleUsecaseMock, cartUC *mock.CartUsecaseMock) *fiber.App {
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
		VoucherController:   http.NewVoucherController(nil, voucherUC),
		FlashSaleController: http.NewFlashSaleController(nil, flashUC),
		CartController:      http.NewCartController(nil, cartUC),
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

func TestVoucherFlashSaleRoutes(t *testing.T) {
	voucherUC := &mock.VoucherUsecaseMock{}
	flashUC := &mock.FlashSaleUsecaseMock{}
	cartUC := &mock.CartUsecaseMock{}

	voucherUC.CreateFunc = func(ctx context.Context, req dto.CreateVoucherRequest) (dto.VoucherResponse, error) {
		require.Equal(t, "SAVE10", req.Code)
		return dto.VoucherResponse{ID: 11, Code: req.Code, DiscountType: req.DiscountType, DiscountValue: req.DiscountValue}, nil
	}
	voucherUC.ListFunc = func(ctx context.Context, req dto.ListVouchersRequest) (dto.ListVouchersResponse, error) {
		return dto.ListVouchersResponse{Items: []dto.VoucherResponse{{ID: 11, Code: "SAVE10"}}}, nil
	}
	voucherUC.GetByIDFunc = func(ctx context.Context, req dto.GetVoucherRequest) (dto.VoucherResponse, error) {
		require.Equal(t, int64(11), req.ID)
		return dto.VoucherResponse{ID: 11, Code: "SAVE10"}, nil
	}
	voucherUC.UpdateFunc = func(ctx context.Context, req dto.UpdateVoucherRequest) (dto.VoucherResponse, error) {
		require.Equal(t, int64(11), req.ID)
		return dto.VoucherResponse{ID: 11, Code: req.Code}, nil
	}
	voucherUC.DeleteFunc = func(ctx context.Context, req dto.DeleteVoucherRequest) error {
		require.Equal(t, int64(11), req.ID)
		return nil
	}

	flashUC.CreateFunc = func(ctx context.Context, req dto.CreateFlashSaleRequest) (dto.FlashSaleResponse, error) {
		require.Len(t, req.Variants, 1)
		return dto.FlashSaleResponse{ID: 3, Name: req.Name, Variants: []dto.FlashSaleVariantResponse{{ID: 9, VariantID: 42, FlashPrice: 100000}}}, nil
	}
	flashUC.ListFunc = func(ctx context.Context, req dto.ListFlashSalesRequest) (dto.ListFlashSalesResponse, error) {
		return dto.ListFlashSalesResponse{Items: []dto.FlashSaleResponse{{ID: 3, Name: "Midnight Sale"}}}, nil
	}
	flashUC.GetByIDFunc = func(ctx context.Context, req dto.GetFlashSaleRequest) (dto.FlashSaleResponse, error) {
		require.Equal(t, int64(3), req.ID)
		return dto.FlashSaleResponse{ID: 3, Name: "Midnight Sale"}, nil
	}
	flashUC.UpdateFunc = func(ctx context.Context, req dto.UpdateFlashSaleRequest) (dto.FlashSaleResponse, error) {
		require.Equal(t, int64(3), req.ID)
		return dto.FlashSaleResponse{ID: 3, Name: req.Name}, nil
	}
	flashUC.DeleteFunc = func(ctx context.Context, req dto.DeleteFlashSaleRequest) error {
		require.Equal(t, int64(3), req.ID)
		return nil
	}

	cartUC.PreviewFunc = func(ctx context.Context, req dto.CartPreviewRequest) (dto.CartPreviewResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, "SAVE10", req.VoucherCode)
		return dto.CartPreviewResponse{Subtotal: 350000, DiscountAmount: 50000, Total: 300000}, nil
	}

	app := newVoucherFlashRouteApp(t, voucherUC, flashUC, cartUC)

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

	status, body := do(fiber.MethodPost, "/api/vouchers", `{"code":"SAVE10","discount_type":"amount","discount_value":50000,"min_spend":100000,"usage_limit":100,"expires_at":"2027-01-12T00:00:00Z"}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.VoucherResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(11), created.Data.ID)
	assert.Equal(t, "SAVE10", created.Data.Code)

	status, body = do(fiber.MethodGet, "/api/vouchers", "")
	require.Equal(t, fiber.StatusOK, status)
	listed := &response.WebResponse[dto.ListVouchersResponse]{}
	require.NoError(t, json.Unmarshal(body, listed))
	assert.Len(t, listed.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/vouchers/11", "")
	require.Equal(t, fiber.StatusOK, status)
	got := &response.WebResponse[dto.VoucherResponse]{}
	require.NoError(t, json.Unmarshal(body, got))
	assert.Equal(t, "SAVE10", got.Data.Code)

	status, body = do(fiber.MethodPut, "/api/vouchers/11", `{"code":"SAVE20","discount_type":"amount","discount_value":20000,"expires_at":"2027-01-12T00:00:00Z"}`)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.VoucherResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, "SAVE20", updated.Data.Code)

	status, body = do(fiber.MethodDelete, "/api/vouchers/11", "")
	require.Equal(t, fiber.StatusOK, status)
	assert.Contains(t, string(body), "ok")

	status, body = do(fiber.MethodPost, "/api/flash-sales", `{"name":"Midnight Sale","starts_at":"2026-12-12T00:00:00Z","ends_at":"2026-12-12T06:00:00Z","variants":[{"variant_id":42,"flash_price":100000,"flash_stock":10}]}`)
	require.Equal(t, fiber.StatusOK, status)
	saleBody := &response.WebResponse[dto.FlashSaleResponse]{}
	require.NoError(t, json.Unmarshal(body, saleBody))
	assert.Equal(t, int64(3), saleBody.Data.ID)
	assert.Len(t, saleBody.Data.Variants, 1)

	status, body = do(fiber.MethodGet, "/api/flash-sales", "")
	require.Equal(t, fiber.StatusOK, status)
	saleList := &response.WebResponse[dto.ListFlashSalesResponse]{}
	require.NoError(t, json.Unmarshal(body, saleList))
	assert.Len(t, saleList.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/flash-sales/3", "")
	require.Equal(t, fiber.StatusOK, status)
	gotSale := &response.WebResponse[dto.FlashSaleResponse]{}
	require.NoError(t, json.Unmarshal(body, gotSale))
	assert.Equal(t, "Midnight Sale", gotSale.Data.Name)

	status, body = do(fiber.MethodPut, "/api/flash-sales/3", `{"name":"Morning Sale","starts_at":"2026-12-12T00:00:00Z","ends_at":"2026-12-12T06:00:00Z"}`)
	require.Equal(t, fiber.StatusOK, status)
	updSale := &response.WebResponse[dto.FlashSaleResponse]{}
	require.NoError(t, json.Unmarshal(body, updSale))
	assert.Equal(t, "Morning Sale", updSale.Data.Name)

	status, body = do(fiber.MethodDelete, "/api/flash-sales/3", "")
	require.Equal(t, fiber.StatusOK, status)
	assert.Contains(t, string(body), "ok")

	status, body = do(fiber.MethodPost, "/api/cart/preview", `{"voucher_code":"SAVE10"}`)
	require.Equal(t, fiber.StatusOK, status)
	preview := &response.WebResponse[dto.CartPreviewResponse]{}
	require.NoError(t, json.Unmarshal(body, preview))
	assert.Equal(t, int64(350000), preview.Data.Subtotal)
	assert.Equal(t, int64(50000), preview.Data.DiscountAmount)
	assert.Equal(t, int64(300000), preview.Data.Total)

	status, _ = do(fiber.MethodGet, "/api/vouchers/abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodGet, "/api/flash-sales/abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

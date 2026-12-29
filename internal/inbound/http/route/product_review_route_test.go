package route_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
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

func newProductReviewRouteApp(t *testing.T, usecase *mock.ProductReviewUsecaseMock) *fiber.App {
	t.Helper()

	authMiddleware := func(ctx *fiber.Ctx) error {
		auth := &dto.UserAuth{ID: 1, Username: "alice"}
		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), auth))
		return ctx.Next()
	}
	optionalAuthMiddleware := func(ctx *fiber.Ctx) error { return ctx.Next() }
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }

	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
		},
	})

	controllers := &dependency_injection.Controllers{
		ProductReviewController: http.NewProductReviewController(nil, usecase),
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

func TestProductReviewRoutes_CreateUpdateDeleteListSummary(t *testing.T) {
	usecase := &mock.ProductReviewUsecaseMock{}

	usecase.CreateFunc = func(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
		require.Equal(t, int64(99), req.ProductID)
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, 5, req.Rating)
		require.Equal(t, "great", req.ReviewText)
		return dto.ProductReviewResponse{ID: 42, ProductID: req.ProductID, UserID: req.UserID, Rating: req.Rating, ReviewText: req.ReviewText}, nil
	}
	usecase.UpdateFunc = func(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error) {
		require.Equal(t, int64(42), req.ID)
		require.Equal(t, int64(99), req.ProductID)
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, 4, req.Rating)
		return dto.ProductReviewResponse{ID: req.ID, ProductID: req.ProductID, UserID: req.UserID, Rating: req.Rating, ReviewText: req.ReviewText}, nil
	}
	usecase.DeleteFunc = func(ctx context.Context, req dto.DeleteProductReviewRequest) error {
		require.Equal(t, int64(42), req.ID)
		require.Equal(t, int64(99), req.ProductID)
		require.Equal(t, int64(1), req.Actor.UserID)
		return nil
	}
	usecase.ListByProductFunc = func(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error) {
		require.Equal(t, int64(99), req.ProductID)
		return dto.ListProductReviewsResponse{Items: []dto.ProductReviewResponse{{ID: 42, ProductID: 99, Rating: 5}}}, nil
	}
	usecase.GetSummaryFunc = func(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error) {
		require.Equal(t, int64(99), req.ProductID)
		return dto.ProductReviewSummaryResponse{ProductID: 99, AverageRating: 4.5, ReviewCount: 2}, nil
	}

	app := newProductReviewRouteApp(t, usecase)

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

	status, body := do(fiber.MethodPost, "/api/products/99/reviews", `{"rating":5,"review_text":"great"}`)
	require.Equal(t, fiber.StatusOK, status)
	created := &response.WebResponse[dto.ProductReviewResponse]{}
	require.NoError(t, json.Unmarshal(body, created))
	assert.Equal(t, int64(42), created.Data.ID)
	assert.Equal(t, 5, created.Data.Rating)
	assert.Equal(t, "great", created.Data.ReviewText)

	status, body = do(fiber.MethodPut, "/api/products/99/reviews/42", `{"rating":4,"review_text":"good"}`)
	require.Equal(t, fiber.StatusOK, status)
	updated := &response.WebResponse[dto.ProductReviewResponse]{}
	require.NoError(t, json.Unmarshal(body, updated))
	assert.Equal(t, 4, updated.Data.Rating)

	status, _ = do(fiber.MethodDelete, "/api/products/99/reviews/42", "")
	require.Equal(t, fiber.StatusOK, status)

	status, body = do(fiber.MethodGet, "/api/products/99/reviews", "")
	require.Equal(t, fiber.StatusOK, status)
	list := &response.WebResponse[dto.ListProductReviewsResponse]{}
	require.NoError(t, json.Unmarshal(body, list))
	assert.Len(t, list.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/products/99/reviews/summary", "")
	require.Equal(t, fiber.StatusOK, status)
	summary := &response.WebResponse[dto.ProductReviewSummaryResponse]{}
	require.NoError(t, json.Unmarshal(body, summary))
	assert.Equal(t, int64(99), summary.Data.ProductID)
	assert.InDelta(t, 4.5, summary.Data.AverageRating, 0.001)
	assert.Equal(t, int64(2), summary.Data.ReviewCount)

	status, _ = do(fiber.MethodPost, "/api/products/abc/reviews", `{"rating":5}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodPut, "/api/products/99/reviews/abc", `{"rating":4}`)
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodDelete, "/api/products/99/reviews/abc", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodGet, "/api/products/abc/reviews", "")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodGet, "/api/products/abc/reviews/summary", "")
	require.Equal(t, fiber.StatusBadRequest, status)
}

func TestProductReviewRoutes_PhotoReplyAndShopList(t *testing.T) {
	usecase := &mock.ProductReviewUsecaseMock{
		AddPhotoFunc: func(_ context.Context, req dto.AddReviewPhotoRequest) (dto.ProductReviewResponse, error) {
			require.Equal(t, dto.AddReviewPhotoRequest{ReviewID: 42, ProductID: 99, UserID: 1, Data: []byte("photo")}, req)
			return dto.ProductReviewResponse{}, nil
		},
		DeletePhotoFunc: func(_ context.Context, req dto.DeleteReviewPhotoRequest) (dto.ProductReviewResponse, error) {
			require.Equal(t, dto.DeleteReviewPhotoRequest{ID: 3, ReviewID: 42, ProductID: 99, UserID: 1}, req)
			return dto.ProductReviewResponse{}, nil
		},
		ReplyFunc: func(_ context.Context, req dto.ReplyToReviewRequest) (dto.ProductReviewResponse, error) {
			require.Equal(t, dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 99, UserID: 1, Text: "Thanks"}, req)
			return dto.ProductReviewResponse{}, nil
		},
		ListBySellerFunc: func(_ context.Context, req dto.ListSellerReviewsRequest) (dto.ListProductReviewsResponse, error) {
			require.Equal(t, dto.ListSellerReviewsRequest{SellerID: 1, Unanswered: true, Cursor: "abc", Limit: 5}, req)
			return dto.ListProductReviewsResponse{}, nil
		},
	}
	usecase.GetMineFunc = func(_ context.Context, req dto.GetMyReviewRequest) (dto.MyReviewResponse, error) {
		require.Equal(t, dto.GetMyReviewRequest{ProductID: 99, UserID: 1}, req)
		return dto.MyReviewResponse{}, nil
	}
	app := newProductReviewRouteApp(t, usecase)
	do := func(method, path, contentType string, body io.Reader) int {
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", contentType)
		res, err := app.Test(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return res.StatusCode
	}
	form := &bytes.Buffer{}
	writer := multipart.NewWriter(form)
	file, err := writer.CreateFormFile("file", "p.png")
	require.NoError(t, err)
	_, err = file.Write([]byte("photo"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	const review = "/api/products/99/reviews/42"
	require.Equal(t, fiber.StatusOK, do(fiber.MethodPost, review+"/photos", writer.FormDataContentType(), form))
	require.Equal(t, fiber.StatusBadRequest, do(fiber.MethodPost, review+"/photos", fiber.MIMEApplicationJSON, nil))
	require.Equal(t, fiber.StatusOK, do(fiber.MethodDelete, review+"/photos/3", "", nil))
	require.Equal(t, fiber.StatusBadRequest, do(fiber.MethodDelete, review+"/photos/x", "", nil))
	require.Equal(t, fiber.StatusOK, do(fiber.MethodPut, review+"/reply", fiber.MIMEApplicationJSON, strings.NewReader(`{"text":"Thanks"}`)))
	require.Equal(t, fiber.StatusOK, do(fiber.MethodGet, "/api/products/_reviews?unanswered=true&cursor=abc&limit=5", "", nil))
	require.Len(t, usecase.ListBySellerCalls(), 1)
	require.Equal(t, fiber.StatusOK, do(fiber.MethodGet, "/api/products/99/reviews/_mine", "", nil))
	require.Len(t, usecase.GetMineCalls(), 1)
}

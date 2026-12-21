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

func newWishlistSellerFollowRouteApp(t *testing.T, wishlist *mock.WishlistUsecaseMock, follow *mock.SellerFollowUsecaseMock) *fiber.App {
	t.Helper()

	authMiddleware := func(ctx *fiber.Ctx) error {
		auth := &dto.UserAuth{ID: 1, Username: "alice"}
		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), auth))
		return ctx.Next()
	}
	optionalAuthMiddleware := func(ctx *fiber.Ctx) error {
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
		WishlistController:     http.NewWishlistController(nil, wishlist),
		SellerFollowController: http.NewSellerFollowController(nil, follow),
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

func TestWishlistSellerFollowRoutes(t *testing.T) {
	wishlist := &mock.WishlistUsecaseMock{}
	follow := &mock.SellerFollowUsecaseMock{}

	wishlist.AddFunc = func(ctx context.Context, req dto.AddWishlistItemRequest) (dto.WishlistItemResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, int64(99), req.ProductID)
		return dto.WishlistItemResponse{ID: 42, UserID: req.UserID, ProductID: req.ProductID}, nil
	}
	wishlist.RemoveFunc = func(ctx context.Context, req dto.RemoveWishlistItemRequest) error {
		require.Equal(t, int64(1), req.UserID)
		require.Equal(t, int64(99), req.ProductID)
		return nil
	}
	wishlist.ListFunc = func(ctx context.Context, req dto.ListWishlistRequest) (dto.ListWishlistResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.ListWishlistResponse{Items: []dto.WishlistItemResponse{{ID: 42, ProductID: 99}}}, nil
	}
	wishlist.GetStatusFunc = func(ctx context.Context, req dto.GetWishlistStatusRequest) (dto.WishlistStatusResponse, error) {
		require.Equal(t, int64(99), req.ProductID)
		return dto.WishlistStatusResponse{Wishlisted: true, ProductID: req.ProductID}, nil
	}
	follow.FollowFunc = func(ctx context.Context, req dto.FollowSellerRequest) (dto.SellerFollowResponse, error) {
		require.Equal(t, int64(1), req.FollowerID)
		require.Equal(t, int64(77), req.FollowingID)
		return dto.SellerFollowResponse{ID: 5, FollowerID: req.FollowerID, FollowingID: req.FollowingID}, nil
	}
	follow.UnfollowFunc = func(ctx context.Context, req dto.UnfollowSellerRequest) error {
		require.Equal(t, int64(77), req.FollowingID)
		return nil
	}
	follow.ListFollowersFunc = func(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowersResponse, error) {
		require.Equal(t, int64(77), req.UserID)
		return dto.ListSellerFollowersResponse{Items: []dto.SellerPublicUserResponse{{ID: 1, Username: "alice"}}}, nil
	}
	follow.ListFollowingFunc = func(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowingResponse, error) {
		require.Equal(t, int64(77), req.UserID)
		return dto.ListSellerFollowingResponse{Items: []dto.SellerPublicUserResponse{{ID: 9, Username: "seller"}}}, nil
	}
	follow.GetStatusFunc = func(ctx context.Context, req dto.GetSellerFollowStatusRequest) (dto.SellerFollowStatusResponse, error) {
		require.Equal(t, int64(77), req.FollowingID)
		return dto.SellerFollowStatusResponse{Following: true, FollowerID: req.FollowerID, FollowingID: req.FollowingID}, nil
	}

	app := newWishlistSellerFollowRouteApp(t, wishlist, follow)

	do := func(method, path string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(""))
		res, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res.StatusCode, data
	}

	status, body := do(fiber.MethodPost, "/api/products/99/wishlist")
	require.Equal(t, fiber.StatusOK, status)
	added := &response.WebResponse[dto.WishlistItemResponse]{}
	require.NoError(t, json.Unmarshal(body, added))
	assert.Equal(t, int64(42), added.Data.ID)

	status, _ = do(fiber.MethodDelete, "/api/products/99/wishlist")
	require.Equal(t, fiber.StatusOK, status)

	status, body = do(fiber.MethodGet, "/api/wishlist")
	require.Equal(t, fiber.StatusOK, status)
	list := &response.WebResponse[dto.ListWishlistResponse]{}
	require.NoError(t, json.Unmarshal(body, list))
	assert.Len(t, list.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/products/99/wishlist/status")
	require.Equal(t, fiber.StatusOK, status)
	wstatus := &response.WebResponse[dto.WishlistStatusResponse]{}
	require.NoError(t, json.Unmarshal(body, wstatus))
	assert.True(t, wstatus.Data.Wishlisted)

	status, body = do(fiber.MethodPost, "/api/users/77/follow")
	require.Equal(t, fiber.StatusOK, status)
	followed := &response.WebResponse[dto.SellerFollowResponse]{}
	require.NoError(t, json.Unmarshal(body, followed))
	assert.Equal(t, int64(77), followed.Data.FollowingID)

	status, _ = do(fiber.MethodDelete, "/api/users/77/follow")
	require.Equal(t, fiber.StatusOK, status)

	status, body = do(fiber.MethodGet, "/api/users/77/followers")
	require.Equal(t, fiber.StatusOK, status)
	followers := &response.WebResponse[dto.ListSellerFollowersResponse]{}
	require.NoError(t, json.Unmarshal(body, followers))
	assert.Len(t, followers.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/users/77/following")
	require.Equal(t, fiber.StatusOK, status)
	following := &response.WebResponse[dto.ListSellerFollowingResponse]{}
	require.NoError(t, json.Unmarshal(body, following))
	assert.Len(t, following.Data.Items, 1)

	status, body = do(fiber.MethodGet, "/api/users/77/follow/status")
	require.Equal(t, fiber.StatusOK, status)
	fstatus := &response.WebResponse[dto.SellerFollowStatusResponse]{}
	require.NoError(t, json.Unmarshal(body, fstatus))
	assert.True(t, fstatus.Data.Following)

	status, _ = do(fiber.MethodPost, "/api/products/abc/wishlist")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodPost, "/api/users/abc/follow")
	require.Equal(t, fiber.StatusBadRequest, status)

	status, _ = do(fiber.MethodGet, "/api/users/abc/followers")
	require.Equal(t, fiber.StatusBadRequest, status)
}

package route_test

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestUserBanRoutes(t *testing.T) {
	cfg := config.NewConfig()
	usecase := &mock.UserUsecaseMock{
		VerifyFunc: func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
			return dto.UserAuth{ID: 1, IsAdmin: req.Token == "admin"}, nil
		},
		BanFunc: func(ctx context.Context, req dto.BanUserRequest) error {
			require.Equal(t, dto.BanUserRequest{AdminID: 1, UserID: 9, Reason: "fraud"}, req)
			return nil
		},
		UnbanFunc: func(ctx context.Context, req dto.UnbanUserRequest) error {
			require.Equal(t, dto.UnbanUserRequest{UserID: 9}, req)
			return nil
		},
		ListBannedFunc: func(ctx context.Context, req dto.ListBannedUsersRequest) (dto.ListBannedUsersResponse, error) {
			require.Equal(t, dto.ListBannedUsersRequest{BeforeID: 8, Limit: 2}, req)
			return dto.ListBannedUsersResponse{Items: []dto.BannedUserResponse{{ID: 7}}}, nil
		},
	}
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New(fiber.Config{ErrorHandler: response.NewErrorHandler(cfg)})
	route.Setup(app, &dependency_injection.Controllers{UserController: newUserControllerForRouteTestWithCfg(usecase, cfg)}, &dependency_injection.Middlewares{
		AuthMiddleware: middleware.NewAuth(usecase), AdminMiddleware: middleware.NewAdmin(),
		CORSMiddleware: passThrough, OptionalAuthMiddleware: passThrough, TraceIDMiddleware: passThrough, OtelFiberMiddleware: passThrough,
		RecoverMiddleware: passThrough, RateLimitGuestMiddleware: passThrough, LoginRateLimitMiddleware: passThrough,
	}, "", 0)

	for _, tt := range []struct {
		method, path, body string
		want               int
		contains           string
	}{
		{"GET", "/api/users/_banned?before_id=8&limit=2", "", 200, `"id":7`},
		{"PUT", "/api/users/9/ban", `{"reason":"fraud"}`, 200, "true"},
		{"PUT", "/api/users/9/ban", `{`, 400, ""},
		{"PUT", "/api/users/abc/ban", `{"reason":"fraud"}`, 400, ""},
		{"DELETE", "/api/users/9/ban", "", 200, "true"},
		{"DELETE", "/api/users/abc/ban", "", 400, ""},
	} {
		for token, want := range map[string]int{"": 401, "user": 403, "admin": tt.want} {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			res, err := app.Test(req)
			require.NoError(t, err)
			body, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())
			require.Equal(t, want, res.StatusCode, "%s %s as %q: %s", tt.method, tt.path, token, body)
			if token == "admin" {
				require.Contains(t, string(body), tt.contains)
			}
		}
	}
}

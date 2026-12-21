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
	"github.com/Hidayathamir/storee/internal/entity"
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

func newNotificationRouteApp(t *testing.T, notification *mock.NotificationUsecaseMock) *fiber.App {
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
		NotificationController: http.NewNotificationController(nil, notification),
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

func TestNotificationRoutes(t *testing.T) {
	notification := &mock.NotificationUsecaseMock{}

	notification.ListFunc = func(ctx context.Context, req dto.ListNotificationsRequest) (dto.ListNotificationsResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.ListNotificationsResponse{
			Items:       []dto.NotificationResponse{{ID: 42, UserID: 1, OrderID: 99, Type: entity.NotificationTypeOrderPaid}},
			UnreadCount: 1,
		}, nil
	}
	notification.UnreadCountFunc = func(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
		require.Equal(t, int64(1), req.UserID)
		return dto.UnreadCountResponse{UnreadCount: 3}, nil
	}
	notification.MarkReadFunc = func(ctx context.Context, req dto.MarkNotificationReadRequest) (dto.NotificationResponse, error) {
		require.Equal(t, int64(42), req.ID)
		require.Equal(t, int64(1), req.UserID)
		return dto.NotificationResponse{ID: req.ID, UserID: req.UserID, OrderID: 99}, nil
	}
	notification.MarkAllReadFunc = func(ctx context.Context, req dto.MarkAllNotificationsReadRequest) error {
		require.Equal(t, int64(1), req.UserID)
		return nil
	}

	app := newNotificationRouteApp(t, notification)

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

	status, body := do(fiber.MethodGet, "/api/notifications")
	require.Equal(t, fiber.StatusOK, status)
	list := &response.WebResponse[dto.ListNotificationsResponse]{}
	require.NoError(t, json.Unmarshal(body, list))
	assert.Len(t, list.Data.Items, 1)
	assert.Equal(t, int64(1), list.Data.UnreadCount)

	status, body = do(fiber.MethodGet, "/api/notifications/unread-count")
	require.Equal(t, fiber.StatusOK, status)
	count := &response.WebResponse[dto.UnreadCountResponse]{}
	require.NoError(t, json.Unmarshal(body, count))
	assert.Equal(t, int64(3), count.Data.UnreadCount)

	status, body = do(fiber.MethodPut, "/api/notifications/42/read")
	require.Equal(t, fiber.StatusOK, status)
	marked := &response.WebResponse[dto.NotificationResponse]{}
	require.NoError(t, json.Unmarshal(body, marked))
	assert.Equal(t, int64(42), marked.Data.ID)

	status, _ = do(fiber.MethodPut, "/api/notifications/read-all")
	require.Equal(t, fiber.StatusOK, status)

	status, _ = do(fiber.MethodPut, "/api/notifications/abc/read")
	require.Equal(t, fiber.StatusBadRequest, status)
}

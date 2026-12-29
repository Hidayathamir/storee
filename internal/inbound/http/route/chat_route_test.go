package route_test

import (
	"context"
	"io"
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
	"github.com/stretchr/testify/require"
)

func TestChatRoutes(t *testing.T) {
	chat := &mock.ChatUsecaseMock{
		SendFunc: func(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error) {
			require.Equal(t, dto.SendChatRequest{UserID: 1, RecipientID: 9, Content: "hi", ClientMessageID: "a"}, req)
			return dto.ChatResponse{ID: 5}, nil
		},
		SendPhotoFunc: func(ctx context.Context, req dto.SendChatPhotoRequest) (dto.ChatResponse, error) {
			require.Equal(t, dto.SendChatPhotoRequest{UserID: 1, RecipientID: 9, ClientMessageID: "a", Data: []byte("photo")}, req)
			return dto.ChatResponse{ID: 6, HasPhoto: true}, nil
		},
		GetPhotoFunc: func(ctx context.Context, req dto.GetChatPhotoRequest) (dto.ChatPhotoResponse, error) {
			require.Equal(t, dto.GetChatPhotoRequest{UserID: 1, ID: 6}, req)
			return dto.ChatPhotoResponse{Data: []byte("photo"), ContentType: "image/png"}, nil
		},
		ListConversationsFunc: func(ctx context.Context, req dto.ListConversationsRequest) (dto.ListConversationsResponse, error) {
			require.Equal(t, dto.ListConversationsRequest{UserID: 1, BeforeID: 8, Limit: 2}, req)
			return dto.ListConversationsResponse{}, nil
		},
		GetThreadFunc: func(ctx context.Context, req dto.GetThreadRequest) (dto.ThreadResponse, error) {
			require.Equal(t, dto.GetThreadRequest{UserID: 1, PeerID: 9, BeforeID: 8, Limit: 2}, req)
			return dto.ThreadResponse{}, nil
		},
		MarkReadFunc: func(ctx context.Context, req dto.MarkChatReadRequest) error {
			require.Equal(t, dto.MarkChatReadRequest{UserID: 1, PeerID: 9, UpToID: 30}, req)
			return nil
		},
		UnreadCountFunc: func(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
			return dto.UnreadCountResponse{UnreadCount: 3}, nil
		},
	}
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New(fiber.Config{ErrorHandler: func(ctx *fiber.Ctx, err error) error {
		return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
	}})
	route.Setup(app, &dependency_injection.Controllers{ChatController: http.NewChatController(nil, chat)}, &dependency_injection.Middlewares{
		AuthMiddleware: func(ctx *fiber.Ctx) error {
			if ctx.Get("Authorization") == "" {
				return ctx.SendStatus(fiber.StatusUnauthorized)
			}
			ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), &dto.UserAuth{ID: 1}))
			return ctx.Next()
		},
		CORSMiddleware: passThrough, OptionalAuthMiddleware: passThrough, TraceIDMiddleware: passThrough, OtelFiberMiddleware: passThrough,
		RecoverMiddleware: passThrough, RateLimitGuestMiddleware: passThrough, LoginRateLimitMiddleware: passThrough,
	}, "", 0)

	form := strings.ReplaceAll("--x\nContent-Disposition: form-data; name=\"client_message_id\"\n\na\n--x\nContent-Disposition: form-data; name=\"file\"; filename=\"a.png\"\n\nphoto\n--x--\n", "\n", "\r\n")
	tests := []struct {
		method, path, body string
		want               int
		contains           string
	}{
		{"POST", "/api/chats", `{"recipient_id":9,"content":"hi","client_message_id":"a","user_id":99}`, 200, `"id":5`},
		{"POST", "/api/chats", `{`, 400, ""},
		{"GET", "/api/chats?before_id=8&limit=2", "", 200, ""},
		{"GET", "/api/chats/unread-count", "", 200, `"unread_count":3`},
		{"GET", "/api/chats/9?before_id=8&limit=2", "", 200, ""},
		{"GET", "/api/chats/abc", "", 400, ""},
		{"POST", "/api/chats/9/photos", form, 200, `"has_photo":true`},
		{"POST", "/api/chats/9/photos", "--x--", 400, ""},
		{"POST", "/api/chats/abc/photos", form, 400, ""},
		{"GET", "/api/chats/photos/6", "", 200, "photo"},
		{"GET", "/api/chats/photos/abc", "", 400, ""},
		{"PUT", "/api/chats/9/read", `{"up_to_id":30}`, 200, ""},
		{"PUT", "/api/chats/abc/read", `{"up_to_id":30}`, 400, ""},
		{"PUT", "/api/chats/9/read", `{`, 400, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path+" "+tt.body, func(t *testing.T) {
			for _, token := range []string{"", "token"} {
				req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
				if strings.HasSuffix(tt.path, "/photos") {
					req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
				}
				want := fiber.StatusUnauthorized
				if token != "" {
					req.Header.Set("Authorization", token)
					want = tt.want
				}
				res, err := app.Test(req)
				require.NoError(t, err)
				body, err := io.ReadAll(res.Body)
				require.NoError(t, err)
				require.NoError(t, res.Body.Close())
				require.Equal(t, want, res.StatusCode, string(body))
				if token != "" {
					require.Contains(t, string(body), tt.contains)
				}
				if tt.contains == "photo" && token != "" {
					require.Equal(t, "image/png", res.Header.Get("Content-Type"))
					require.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))
					require.Equal(t, "private, no-store", res.Header.Get("Cache-Control"))
				}
			}
		})
	}
}

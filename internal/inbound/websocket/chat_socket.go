package websocket

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/constant/cachekey"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

const writeWait = 10 * time.Second

// ChatSocket tells an open page that the chats or the notifications of its user changed.
// It never sends the content: the page loads it from the API, which checks what the user
// can see.
// CheckEvery is the time between two checks of the login and of the connection.
type ChatSocket struct {
	Config      *config.Config
	RedisClient *redis.Client
	Usecase     userusecase.UserUsecase
	Hub         *Hub
	CheckEvery  time.Duration
}

func NewChatSocket(cfg *config.Config, redisClient *redis.Client, usecase userusecase.UserUsecase) *ChatSocket {
	return &ChatSocket{Config: cfg, RedisClient: redisClient, Usecase: usecase, Hub: NewHub(), CheckEvery: 30 * time.Second}
}

// Run passes the changes from Redis to the connections until ctx ends. Then it ends
// the connections.
func (s *ChatSocket) Run(ctx context.Context) {
	kinds := map[string]Kind{cachekey.ChatChanged: KindChat, cachekey.NotificationCreated: KindNotification}
	pubsub := s.RedisClient.Subscribe(ctx, cachekey.ChatChanged, cachekey.NotificationCreated)
	defer func() {
		// The reason the pages come first is because a hanging Redis must not stop them from getting the close message.
		s.Hub.Close(2 * time.Second)
		logkit.LogIfErr(pubsub.Close())
	}()
	messages := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-messages:
			if !ok {
				return
			}
			userID, err := strconv.ParseInt(message.Payload, 10, 64)
			if err != nil {
				logkit.Logger.WithContext(ctx).WithError(err).Error("invalid change")
				continue
			}
			s.Hub.Notify(userID, kinds[message.Channel])
		}
	}
}

// Handle godoc
//
//	@Summary		Wait for chat changes and notifications
//	@Description	WebSocket. It sends {"type":"chat"} when a chat of the current user changed, and {"type":"notification"} when there is a new notification; the client then loads them again. It sends {"type":"alive"} every 30 seconds. The Origin must be an allowed web origin.
//	@Tags			chats
//	@Security		SimpleApiKeyAuth
//	@Success		101
//	@Router			/api/chats/_ws [get]
func (s *ChatSocket) Handle(ctx *fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(ctx) {
		return fiber.NewError(http.StatusUpgradeRequired, "this address needs a websocket")
	}
	userID := ctxuserauth.Get(ctx.UserContext()).ID
	token, _ := middleware.AccessToken(ctx)
	// The reason the token is copied is because fiber uses the memory of the request again after this handler.
	token = strings.Clone(token)
	return websocket.New(func(conn *websocket.Conn) {
		s.serve(conn, userID, token)
	}, websocket.Config{Origins: s.origins(ctx)})(ctx)
}

// origins returns the origin of the request when it can connect: an origin of the CORS
// list, compared in the same way, or this server itself.
func (s *ChatSocket) origins(ctx *fiber.Ctx) []string {
	origin := strings.Clone(ctx.Get(fiber.HeaderOrigin))
	allowed := append(strings.Split(s.Config.GetWebCORSAllowedOrigins(), ","), "https://"+ctx.Hostname(), "http://"+ctx.Hostname())
	if origin != "" && slices.ContainsFunc(allowed, func(pattern string) bool { return matchesOrigin(pattern, origin) }) {
		return []string{origin}
	}
	// The reason a refused request gets an origin that cannot exist is because an empty list lets every site in.
	return []string{"https://invalid.invalid"}
}

func matchesOrigin(pattern string, origin string) bool {
	pattern = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(pattern)), "/")
	origin = strings.ToLower(origin)
	// The reason a lone wildcard matches nothing is because the login cookie would then work from any site.
	scheme, domain, isWildcard := strings.Cut(pattern, "://*.")
	if !isWildcard {
		return pattern == origin
	}
	prefix, suffix := scheme+"://", "."+domain
	return len(origin) > len(prefix)+len(suffix) && strings.HasPrefix(origin, prefix) && strings.HasSuffix(origin, suffix)
}

func (s *ChatSocket) serve(conn *websocket.Conn, userID int64, token string) {
	send := func(message string) error {
		_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
		return conn.WriteMessage(websocket.TextMessage, []byte(message))
	}
	end := func(code int, reason string) {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(writeWait))
	}
	client, ok := s.Hub.Register(userID)
	if !ok {
		end(websocket.CloseTryAgainLater, "too many connections")
		return
	}
	defer s.Hub.Unregister(userID, client)

	lastPong := atomic.Int64{}
	lastPong.Store(time.Now().UnixNano())
	conn.SetPongHandler(func(string) error {
		lastPong.Store(time.Now().UnixNano())
		return nil
	})
	conn.SetReadLimit(512)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	defer func() {
		// The reason the reader is stopped and awaited is because another connection uses this object after the handler returns.
		_ = conn.SetReadDeadline(time.Now())
		<-readerDone
	}()

	check := time.NewTicker(s.CheckEvery)
	defer check.Stop()
	for {
		select {
		case <-readerDone:
			return
		case <-s.Hub.Closed:
			end(websocket.CloseGoingAway, "server stops")
			return
		case <-client.Changed[KindChat]:
			if err := send(`{"type":"chat"}`); err != nil {
				return
			}
		case <-client.Changed[KindNotification]:
			if err := send(`{"type":"notification"}`); err != nil {
				return
			}
		case <-check.C:
			if time.Since(time.Unix(0, lastPong.Load())) > 3*s.CheckEvery {
				return
			}
			if !s.isLoggedIn(token, userID) {
				end(websocket.ClosePolicyViolation, "login ended")
				return
			}
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
			// The reason a message follows the ping is because a page cannot see pings, and must notice a dead connection too.
			if err := send(`{"type":"alive"}`); err != nil {
				return
			}
		}
	}
}

func (s *ChatSocket) isLoggedIn(token string, userID int64) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user, err := s.Usecase.Verify(ctx, dto.VerifyUserRequest{Token: token})
	return err == nil && user.ID == userID
}

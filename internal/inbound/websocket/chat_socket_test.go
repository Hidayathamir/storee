package websocket_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/websocket"
	"github.com/Hidayathamir/storee/internal/mock"
	client "github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

const webOrigin = "http://shop.example"

func startSocket(t *testing.T, checkEvery time.Duration) (socket *websocket.ChatSocket, url string, banned *atomic.Bool) {
	t.Helper()
	banned = &atomic.Bool{}
	users := &mock.UserUsecaseMock{VerifyFunc: func(_ context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		if req.Token != "good" || banned.Load() {
			return dto.UserAuth{}, errors.New("unauthorized")
		}
		return dto.UserAuth{ID: 7}, nil
	}}
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://Shop.example/, *, https://*.shops.example")
	socket = websocket.NewChatSocket(cfg, nil, users)
	socket.CheckEvery = checkEvery
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/ws", middleware.NewAuth(users), socket.Handle)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		require.True(t, socket.Hub.Close(5*time.Second), "every connection ends when the server stops")
		require.NoError(t, app.ShutdownWithTimeout(5*time.Second))
	})
	return socket, "ws://" + listener.Addr().String() + "/ws", banned
}

func dial(url, origin, cookie string) (*client.Conn, int) {
	conn, res, err := client.DefaultDialer.Dial(url, http.Header{"Origin": {origin}, "Cookie": {"access_token=" + cookie}})
	if err != nil {
		if res == nil {
			return nil, 0
		}
		return nil, res.StatusCode
	}
	return conn, res.StatusCode
}

// endOf reads until the connection ends and returns the close code.
func endOf(t *testing.T, conn *client.Conn) int {
	t.Helper()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			closed := &client.CloseError{}
			require.ErrorAs(t, err, &closed)
			return closed.Code
		}
	}
}

func TestChatSocket_SendsOnlyASignal(t *testing.T) {
	socket, url, _ := startSocket(t, 50*time.Millisecond)
	conn, status := dial(url, webOrigin, "good")
	require.Equal(t, http.StatusSwitchingProtocols, status)
	start := time.Now()
	time.AfterFunc(400*time.Millisecond, func() {
		socket.Hub.Notify(8, websocket.KindChat)
		socket.Hub.Notify(7, websocket.KindChat)
	})
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	alive := 0
	for {
		_, data, err := conn.ReadMessage()
		require.NoError(t, err)
		if string(data) != `{"type":"alive"}` {
			require.JSONEq(t, `{"type":"chat"}`, string(data))
			break
		}
		alive++
	}
	require.Positive(t, alive)
	require.Greater(t, time.Since(start), 300*time.Millisecond, "a quiet page stays connected")
	require.True(t, socket.Hub.Close(5*time.Second))
	require.Equal(t, client.CloseGoingAway, endOf(t, conn))
}

func TestChatSocket_Refuses(t *testing.T) {
	_, url, _ := startSocket(t, time.Minute)
	for name, tc := range map[string]struct {
		origin, cookie string
		want           int
	}{
		"other site":    {"http://evil.example", "good", http.StatusUpgradeRequired},
		"no subdomain":  {"https://.shops.example", "good", http.StatusUpgradeRequired},
		"similar site":  {"https://evilshops.example", "good", http.StatusUpgradeRequired},
		"no origin":     {"", "good", http.StatusUpgradeRequired},
		"no login":      {webOrigin, "", http.StatusInternalServerError},
		"expired login": {webOrigin, "old", http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			conn, status := dial(url, tc.origin, tc.cookie)
			require.Nil(t, conn)
			require.Equal(t, tc.want, status)
		})
	}
	conn, _ := dial(url, "https://a.shops.example", "good")
	require.NotNil(t, conn, "a subdomain of a wildcard is allowed, as in CORS")
	res, err := http.Get("http" + url[2:])
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.NotEqual(t, http.StatusOK, res.StatusCode)
}

func TestChatSocket_EndsWithTheLogin(t *testing.T) {
	socket, url, banned := startSocket(t, 50*time.Millisecond)
	conn, _ := dial(url, "http"+url[2:len(url)-3], "good")
	require.NotNil(t, conn, "the server itself is an allowed origin")
	banned.Store(true)
	require.Equal(t, client.ClosePolicyViolation, endOf(t, conn))
	require.Eventually(t, func() bool {
		for range 20 {
			page, ok := socket.Hub.Register(7)
			if !ok {
				return false
			}
			defer socket.Hub.Unregister(7, page)
		}
		return true
	}, time.Second, 10*time.Millisecond, "the connection leaves the hub")
}

func TestChatSocket_ForgetsAClosedPage(t *testing.T) {
	_, url, _ := startSocket(t, time.Minute)
	for range 25 {
		conn, _ := dial(url, webOrigin, "good")
		require.NotNil(t, conn)
		require.NoError(t, conn.WriteControl(client.CloseMessage, client.FormatCloseMessage(client.CloseNormalClosure, ""), time.Now().Add(time.Second)))
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		_, _, err := conn.ReadMessage()
		require.Error(t, err)
		require.NoError(t, conn.Close())
	}
}

func TestChatSocket_DropsAPageThatDoesNotAnswer(t *testing.T) {
	_, url, _ := startSocket(t, 50*time.Millisecond)
	conn, _ := dial(url, webOrigin, "good")
	require.NotNil(t, conn)
	conn.SetPingHandler(func(string) error { return nil })
	require.Equal(t, client.CloseAbnormalClosure, endOf(t, conn))
}

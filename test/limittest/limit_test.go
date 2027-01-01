package limittest

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	baseURL     = "http://127.0.0.1:13001"
	loginWindow = 300
	loginMax    = 10
	guestMax    = 30
)

func login(t *testing.T, username string, clientIP string) (*http.Response, string) {
	t.Helper()
	body := strings.NewReader(fmt.Sprintf(`{"username":%q,"password":"wrong-password"}`, username))
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/users/_login", body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Real-IP", clientIP)
	req.Header.Set("X-Forwarded-For", clientIP)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	return res, string(data)
}

// TestRequestLimits needs a server with the default limits. scripts/dev/e2e.sh starts it.
func TestRequestLimits(t *testing.T) {
	// The reason the test can wait is because the count of the logins starts again at each full window.
	if left := loginWindow - time.Now().Unix()%loginWindow; left < 30 {
		time.Sleep(time.Duration(left+1) * time.Second)
	}
	for i := range loginMax {
		res, body := login(t, "victim", fmt.Sprintf("203.0.113.%d", i))
		require.Equal(t, http.StatusUnauthorized, res.StatusCode, body)
	}
	res, body := login(t, "victim", "203.0.113.200")
	require.Equal(t, http.StatusTooManyRequests, res.StatusCode, "a client cannot choose its address")
	require.Contains(t, body, "too many login attempts, try again later")
	wait, err := strconv.Atoi(res.Header.Get("Retry-After"))
	require.NoError(t, err)
	require.LessOrEqual(t, wait, loginWindow)
	require.Positive(t, wait)

	for i := range guestMax - loginMax - 1 {
		res, body = login(t, fmt.Sprintf("other%d", i), "")
		require.Equal(t, http.StatusUnauthorized, res.StatusCode, body)
	}
	res, body = login(t, "one-more", "")
	require.Equal(t, http.StatusTooManyRequests, res.StatusCode)
	require.Contains(t, body, "too many requests")

	res, err = http.Get(baseURL + "/api/products")
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, http.StatusOK, res.StatusCode, "the shop stays open")
}

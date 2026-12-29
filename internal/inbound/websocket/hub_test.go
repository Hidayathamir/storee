package websocket_test

import (
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/inbound/websocket"
	"github.com/stretchr/testify/require"
)

func TestHub(t *testing.T) {
	hub := websocket.NewHub()
	first, ok := hub.Register(1)
	require.True(t, ok)
	second, _ := hub.Register(1)
	other, _ := hub.Register(2)

	hub.Notify(1, websocket.KindChat)
	hub.Notify(1, websocket.KindChat)
	hub.Notify(9, websocket.KindChat)
	require.Len(t, first.Changed[websocket.KindChat], 1, "several signals become one, and the sender never waits")
	require.Len(t, second.Changed[websocket.KindChat], 1)
	require.Empty(t, other.Changed[websocket.KindChat])
	require.Empty(t, first.Changed[websocket.KindNotification])
	hub.Notify(1, websocket.KindNotification)
	require.Len(t, first.Changed[websocket.KindNotification], 1, "a waiting chat signal does not hide the other kind")

	hub.Unregister(1, second)
	<-second.Changed[websocket.KindChat]
	hub.Notify(1, websocket.KindChat)
	require.Empty(t, second.Changed[websocket.KindChat])

	for range 19 {
		_, ok = hub.Register(1)
		require.True(t, ok)
	}
	_, ok = hub.Register(1)
	require.False(t, ok, "one user cannot open connections without end")
	hub.Unregister(1, first)
	_, ok = hub.Register(1)
	require.True(t, ok)

	require.False(t, hub.Close(20*time.Millisecond), "pages are still connected")
	<-hub.Closed
	empty := websocket.NewHub()
	require.True(t, empty.Close(time.Second))
	_, ok = hub.Register(3)
	require.False(t, ok)
}

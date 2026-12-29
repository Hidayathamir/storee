package websocket_test

import (
	"testing"

	"github.com/Hidayathamir/storee/internal/inbound/websocket"
	"github.com/stretchr/testify/require"
)

func TestHub(t *testing.T) {
	hub := websocket.NewHub()
	first, ok := hub.Register(1)
	require.True(t, ok)
	second, _ := hub.Register(1)
	other, _ := hub.Register(2)

	hub.Notify(1)
	hub.Notify(1)
	hub.Notify(9)
	require.Len(t, first.Changed, 1, "several signals become one, and the sender never waits")
	require.Len(t, second.Changed, 1)
	require.Empty(t, other.Changed)

	hub.Unregister(1, second)
	<-second.Changed
	hub.Notify(1)
	require.Empty(t, second.Changed)

	for range 19 {
		_, ok = hub.Register(1)
		require.True(t, ok)
	}
	_, ok = hub.Register(1)
	require.False(t, ok, "one user cannot open connections without end")
	hub.Unregister(1, first)
	_, ok = hub.Register(1)
	require.True(t, ok)

	hub.Close()
	hub.Close()
	<-hub.Closed
	_, ok = hub.Register(3)
	require.False(t, ok)
}

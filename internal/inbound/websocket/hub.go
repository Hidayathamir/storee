package websocket

import (
	"sync"
	"time"
)

// maxClients is the number of pages that one user can keep connected.
const maxClients = 20

// Client is one connection. Changed holds at most one signal, because a signal has no
// content and one is enough to load everything again.
type Client struct {
	Changed chan struct{}
}

// Hub finds the connections of a user.
type Hub struct {
	Closed chan struct{}

	mu       sync.Mutex
	isClosed bool
	clients  map[int64]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{Closed: make(chan struct{}), clients: map[int64]map[*Client]struct{}{}}
}

// Register returns false when the user has too many connections or the server stops.
func (h *Hub) Register(userID int64) (*Client, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.isClosed || len(h.clients[userID]) >= maxClients {
		return nil, false
	}
	if h.clients[userID] == nil {
		h.clients[userID] = map[*Client]struct{}{}
	}
	client := &Client{Changed: make(chan struct{}, 1)}
	h.clients[userID][client] = struct{}{}
	return client, true
}

func (h *Hub) Unregister(userID int64, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients[userID], client)
	if len(h.clients[userID]) == 0 {
		delete(h.clients, userID)
	}
}

// Notify signals every connection of the user and never waits.
func (h *Hub) Notify(userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients[userID] {
		select {
		case client.Changed <- struct{}{}:
		default:
		}
	}
}

// Close ends every connection and waits up to budget until they are gone.
func (h *Hub) Close(budget time.Duration) bool {
	h.mu.Lock()
	if !h.isClosed {
		h.isClosed = true
		close(h.Closed)
	}
	h.mu.Unlock()
	deadline := time.Now().Add(budget)
	for h.isUsed() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func (h *Hub) isUsed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients) > 0
}

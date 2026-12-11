package realtime

import (
	"sync"

	"vehicleassist/src/domain"
)

// outboundBuffer holds events for one client until they are written.
const outboundBuffer = 16

// Hub keeps the open WebSocket connections and fans events out to the
// clients that may see a request: its customer, shop owners, and admins.
type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

type client struct {
	actor  domain.Actor
	shopID string
	send   chan domain.ServiceRequestRealtimeEvent
}

// NewHub builds an empty hub.
func NewHub() *Hub {
	return &Hub{clients: map[*client]struct{}{}}
}

// Register adds one connection and returns its unregister function.
// shopID is the shop the logged-in owner belongs to ("" for customers).
func (h *Hub) Register(actor domain.Actor, shopID string) (<-chan domain.ServiceRequestRealtimeEvent, func()) {
	c := &client{actor: actor, shopID: shopID, send: make(chan domain.ServiceRequestRealtimeEvent, outboundBuffer)}

	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	remove := func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.clients, c)
			h.mu.Unlock()
			close(c.send)
		})
	}
	return c.send, remove
}

// Publish sends the event to every client that may see the request.
// A slow client that misses its buffer loses the event and reloads on the
// next REST refresh instead of blocking the writer.
func (h *Hub) Publish(event domain.ServiceRequestRealtimeEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		if !canSee(c.actor, c.shopID, event) {
			continue
		}
		select {
		case c.send <- event:
		default:
			// Buffer full: drop this event for this client only.
		}
	}
}

// ClientCount reports how many connections are open. Used by tests.
func (h *Hub) ClientCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// canSee decides whether an actor may receive this event.
func canSee(actor domain.Actor, shopID string, event domain.ServiceRequestRealtimeEvent) bool {
	if actor.IsAdmin() {
		return true
	}
	if actor.UserID == event.CustomerID {
		return true
	}
	if actor.Role != domain.RoleShopOwner {
		return false
	}
	if event.Status == domain.RequestPending {
		// Pending requests are shown to every shop owner.
		return true
	}
	// Once a shop took the job, only that shop (and its owner) sees it.
	return shopID != "" && shopID == event.ShopID
}

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/realtime"
)

// ServiceRequestWSHandler serves the WebSocket stream of request changes.
type ServiceRequestWSHandler struct {
	hub     *realtime.Hub
	tokens  tokenVerifier
	users   userShopLookup
	origins []string
}

// tokenVerifier checks a login token. It matches security.TokenManager.
type tokenVerifier interface {
	Parse(raw string) (userID string, role string, err error)
}

// userShopLookup resolves the shop a user belongs to.
type userShopLookup interface {
	FindByID(ctx context.Context, userID string) (*domain.User, error)
}

// NewServiceRequestWSHandler builds the handler. origins are the
// allowed browser origins (the same list as CORS_ORIGINS): the library
// matches each entry as a host pattern, so plain origins work as hosts.
func NewServiceRequestWSHandler(hub *realtime.Hub, tokens tokenVerifier, users userShopLookup, origins ...string) *ServiceRequestWSHandler {
	return &ServiceRequestWSHandler{hub: hub, tokens: tokens, users: users, origins: originHosts(origins)}
}

// originHosts turns full origins (http://host:port) into the host
// patterns the library matches against.
func originHosts(origins []string) []string {
	hosts := make([]string, 0, len(origins))
	for _, origin := range origins {
		value := strings.TrimSpace(origin)
		if value == "" {
			continue
		}
		if parsed, err := url.Parse(value); err == nil && parsed.Host != "" {
			value = parsed.Host
		}
		hosts = append(hosts, value)
	}
	return hosts
}

type serviceRequestEventMessage struct {
	Type      string    `json:"type"`
	RequestID string    `json:"requestId"`
	Status    string    `json:"status"`
	At        time.Time `json:"at"`
}

// acceptOptions picks the library settings for this endpoint. Origin
// checks stay on (same-host browser origins pass, and the request host
// is always allowed), matching how the endpoint is served in practice.
func (h *ServiceRequestWSHandler) acceptOptions() *websocket.AcceptOptions {
	opts := &websocket.AcceptOptions{}
	if len(h.origins) > 0 {
		opts.OriginPatterns = h.origins
	}
	return opts
}

// Events upgrades the connection and streams change events until the
// client goes away. Browsers cannot send an Authorization header on a
// WebSocket, and the app uses one code path on every platform, so the
// client sends its token as the first text message ({"token": "..."}).
// The handler checks that token here instead of trusting the upgrade.
func (h *ServiceRequestWSHandler) Events(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, h.acceptOptions())
	if err != nil {
		slog.Debug("websocket_accept_failed", "error", err)
		return
	}
	defer conn.CloseNow()

	// Small first message only; the full stream deadline is set below.
	conn.SetReadLimit(8 << 10)

	actor, err := h.readActorFromFirstMessage(r.Context(), conn)
	if err != nil {
		writeWS(ctxWrite(r.Context()), conn, `{"type":"auth.failed"}`)
		return
	}

	events, remove := h.hub.Register(actor, h.shopIDForActor(r.Context(), actor))
	defer remove()

	if err := writeWS(r.Context(), conn, `{"type":"connected"}`); err != nil {
		return
	}

	// The client sends nothing after the token. CloseRead watches for the
	// peer going away so a dead connection does not block here forever.
	ctx := conn.CloseRead(r.Context())

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			if err := writeWS(ctx, conn, "ping"); err != nil {
				return
			}
		case event, open := <-events:
			if !open {
				return
			}
			payload, err := json.Marshal(serviceRequestEventMessage{
				Type:      string(event.Type),
				RequestID: event.RequestID,
				Status:    string(event.Status),
				At:        event.At,
			})
			if err != nil {
				continue
			}
			if err := writeWS(ctx, conn, string(payload)); err != nil {
				return
			}
		}
	}
}

// writeWS sends one text message with a short deadline so a stuck client
// cannot block the handler goroutine.
func writeWS(ctx context.Context, conn *websocket.Conn, text string) error {
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return conn.Write(writeCtx, websocket.MessageText, []byte(text))
}

func ctxWrite(ctx context.Context) context.Context { return ctx }

// readActorFromFirstMessage reads the login token the client sends as
// its first text frame, checks it, and returns the matching actor.
func (h *ServiceRequestWSHandler) readActorFromFirstMessage(ctx context.Context, conn *websocket.Conn) (domain.Actor, error) {
	readCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, payload, err := conn.Read(readCtx)
	if err != nil {
		return domain.Actor{}, err
	}
	var message struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(payload, &message); err != nil {
		return domain.Actor{}, err
	}
	token := strings.TrimSpace(message.Token)
	if token == "" || h.tokens == nil {
		return domain.Actor{}, errors.New("missing token")
	}
	userID, role, err := h.tokens.Parse(token)
	if err != nil {
		return domain.Actor{}, err
	}
	if !domain.IsValidRole(domain.Role(role)) {
		return domain.Actor{}, errors.New("invalid role")
	}
	_ = conn.CloseRead(ctx)
	return domain.Actor{UserID: userID, Role: domain.Role(role)}, nil
}

// shopIDForActor returns the shop of a shop owner, or "" for others.
// A lookup failure must not block the stream: events for pending
// requests still reach the owner, and taken jobs arrive after the
// next reconnect with a fresh lookup.
func (h *ServiceRequestWSHandler) shopIDForActor(ctx context.Context, actor domain.Actor) string {
	if h.users == nil || actor.Role != domain.RoleShopOwner {
		return ""
	}
	user, err := h.users.FindByID(ctx, actor.UserID)
	if err != nil || user == nil {
		return ""
	}
	return user.ShopID
}

var _ domain.EventPublisher = (*realtime.Hub)(nil)

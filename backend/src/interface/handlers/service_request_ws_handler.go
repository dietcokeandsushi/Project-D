package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/realtime"
)

// ServiceRequestWSHandler serves the WebSocket stream of request changes.
type ServiceRequestWSHandler struct {
	hub    *realtime.Hub
	tokens tokenVerifier
	users  userShopLookup
}

// tokenVerifier checks a login token. It matches security.TokenManager.
type tokenVerifier interface {
	Parse(raw string) (userID string, role string, err error)
}

// userShopLookup resolves the shop a user belongs to.
type userShopLookup interface {
	FindByID(ctx context.Context, userID string) (*domain.User, error)
}

// NewServiceRequestWSHandler builds the handler.
func NewServiceRequestWSHandler(hub *realtime.Hub, tokens tokenVerifier, users userShopLookup) *ServiceRequestWSHandler {
	return &ServiceRequestWSHandler{hub: hub, tokens: tokens, users: users}
}

type serviceRequestEventMessage struct {
	Type      string    `json:"type"`
	RequestID string    `json:"requestId"`
	Status    string    `json:"status"`
	At        time.Time `json:"at"`
}

// Events upgrades the connection and streams change events until the
// client goes away. Browsers cannot send an Authorization header on a
// WebSocket, and the app uses one code path on every platform, so the
// client sends its token as the first text message ({\"token\": \"...\"}).
// The handler checks that token here instead of trusting the upgrade.
func (h *ServiceRequestWSHandler) Events(w http.ResponseWriter, r *http.Request) {
	conn, err := upgradeWebSocket(w, r)
	if err != nil {
		slog.Debug("websocket_upgrade_failed", "error", err)
		return
	}
	defer conn.Close()

	actor, err := h.readActorFromFirstMessage(conn)
	if err != nil {
		_ = conn.WriteText(`{"type":"auth.failed"}`)
		return
	}

	events, remove := h.hub.Register(actor, h.shopIDForActor(r.Context(), actor))
	defer remove()

	_ = conn.WriteText(`{"type":"connected"}`)

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			if err := conn.WriteText("ping"); err != nil {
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
			if err := conn.WriteText(string(payload)); err != nil {
				return
			}
		}
	}
}

// readActorFromFirstMessage reads the login token the client sends as
// its first text frame, checks it, and returns the matching actor.
func (h *ServiceRequestWSHandler) readActorFromFirstMessage(conn *wsConn) (domain.Actor, error) {
	_ = conn.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, payload, err := conn.ReadFrame()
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

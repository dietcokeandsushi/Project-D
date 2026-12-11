package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/realtime"
)

// fakeTokens maps fixed raw tokens to users. Unknown tokens fail.
type fakeTokens struct{}

func (fakeTokens) Parse(raw string) (string, string, error) {
	switch raw {
	case "customer-token":
		return "cust1", string(domain.RoleCustomer), nil
	case "shop-token":
		return "shop1", string(domain.RoleShopOwner), nil
	default:
		return "", "", errors.New("bad token")
	}
}

// fakeUsers returns one shop for the shop owner user.
type fakeUsers struct{}

func (fakeUsers) FindByID(_ context.Context, id string) (*domain.User, error) {
	if id == "shop1" {
		return &domain.User{ID: id, ShopID: "shopA"}, nil
	}
	return &domain.User{ID: id}, nil
}

// dialEvents opens a test websocket to the handler and sends the token
// as the first message, the same way the app does. If origin is not
// empty it is sent as the browser Origin header of the handshake.
func dialEvents(t *testing.T, srvURL, token, origin string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	url := "ws" + strings.TrimPrefix(srvURL, "http") + "/events"
	opts := &websocket.DialOptions{}
	if origin != "" {
		opts.HTTPHeader = http.Header{"Origin": []string{origin}}
	}
	conn, _, err := websocket.Dial(ctx, url, opts)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	payload, _ := json.Marshal(map[string]string{"token": token})
	if err := conn.Write(ctx, websocket.MessageText, payload); err != nil {
		t.Fatalf("write token: %v", err)
	}
	return conn
}

func readText(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(data)
}

func TestEventsSendsConnectedThenChangeToCustomer(t *testing.T) {
	hub := realtime.NewHub()
	handler := NewServiceRequestWSHandler(hub, fakeTokens{}, fakeUsers{})
	srv := httptest.NewServer(http.HandlerFunc(handler.Events))
	defer srv.Close()

	conn := dialEvents(t, srv.URL, "customer-token", "")
	if got := readText(t, conn); got != `{"type":"connected"}` {
		t.Fatalf("first message = %q, want connected", got)
	}

	hub.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  "r1",
		Status:     domain.RequestAccepted,
		CustomerID: "cust1",
		ShopID:     "shopA",
	})
	got := readText(t, conn)
	var msg serviceRequestEventMessage
	if err := json.Unmarshal([]byte(got), &msg); err != nil {
		t.Fatalf("decode %q: %v", got, err)
	}
	if msg.Type != string(domain.RequestEventChanged) || msg.RequestID != "r1" || msg.Status != string(domain.RequestAccepted) {
		t.Fatalf("event = %+v, want r1 accepted", msg)
	}
}

func TestEventsRejectsBadToken(t *testing.T) {
	hub := realtime.NewHub()
	handler := NewServiceRequestWSHandler(hub, fakeTokens{}, fakeUsers{})
	srv := httptest.NewServer(http.HandlerFunc(handler.Events))
	defer srv.Close()

	conn := dialEvents(t, srv.URL, "wrong-token", "")
	got := readText(t, conn)
	if got != `{"type":"auth.failed"}` {
		t.Fatalf("message = %q, want auth.failed", got)
	}
}

func TestEventsShopOwnerSeesPendingThenOwnAccepted(t *testing.T) {
	hub := realtime.NewHub()
	handler := NewServiceRequestWSHandler(hub, fakeTokens{}, fakeUsers{})
	srv := httptest.NewServer(http.HandlerFunc(handler.Events))
	defer srv.Close()

	conn := dialEvents(t, srv.URL, "shop-token", "")
	if got := readText(t, conn); got != `{"type":"connected"}` {
		t.Fatalf("first message = %q, want connected", got)
	}

	// Another shop takes a job: this owner must not see it.
	hub.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  "rX",
		Status:     domain.RequestAccepted,
		CustomerID: "cust9",
		ShopID:     "shopB",
	})
	// Own shop takes the pending job: this owner sees the accepted event.
	hub.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  "r2",
		Status:     domain.RequestAccepted,
		CustomerID: "cust9",
		ShopID:     "shopA",
	})

	got := readText(t, conn)
	if !strings.Contains(got, `"requestId":"r2"`) {
		t.Fatalf("message = %q, want r2 (own shop accepted)", got)
	}
}
func TestEventsAllowsConfiguredBrowserOrigin(t *testing.T) {
	hub := realtime.NewHub()
	// The preview page runs on another port than the API, so its Origin
	// host differs from the request Host. The handler must allow it
	// because it is in the configured origins list.
	handler := NewServiceRequestWSHandler(hub, fakeTokens{}, fakeUsers{}, "http://127.0.0.1:8091")
	srv := httptest.NewServer(http.HandlerFunc(handler.Events))
	defer srv.Close()

	conn := dialEvents(t, srv.URL, "customer-token", "http://127.0.0.1:8091")
	if got := readText(t, conn); got != `{"type":"connected"}` {
		t.Fatalf("first message = %q, want connected", got)
	}
}

func TestEventsRejectsUnlistedBrowserOrigin(t *testing.T) {
	hub := realtime.NewHub()
	handler := NewServiceRequestWSHandler(hub, fakeTokens{}, fakeUsers{}, "http://127.0.0.1:8091")
	srv := httptest.NewServer(http.HandlerFunc(handler.Events))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/events"
	_, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://evil.example:9999"}},
	})
	if err == nil {
		t.Fatal("dial with unlisted origin succeeded, want rejection")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %v, want 403", resp)
	}
}

func TestOriginHosts(t *testing.T) {
	got := originHosts([]string{" http://127.0.0.1:8091 ", "", "example.com:8080"})
	want := []string{"127.0.0.1:8091", "example.com:8080"}
	if len(got) != len(want) {
		t.Fatalf("originHosts = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("originHosts[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

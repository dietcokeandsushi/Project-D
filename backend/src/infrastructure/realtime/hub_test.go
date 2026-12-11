package realtime

import (
	"testing"
	"time"

	"vehicleassist/src/domain"
)

func mustEvent(ch <-chan domain.ServiceRequestRealtimeEvent, wantID string) domain.ServiceRequestRealtimeEvent {
	select {
	case event := <-ch:
		return event
	case <-time.After(2 * time.Second):
		return domain.ServiceRequestRealtimeEvent{}
	}
}

func TestHubFansOutOnlyToClientsThatMaySee(t *testing.T) {
	hub := NewHub()
	customerCh, removeCustomer := hub.Register(domain.Actor{UserID: "cust1", Role: domain.RoleCustomer}, "")
	otherCustomerCh, removeOther := hub.Register(domain.Actor{UserID: "cust2", Role: domain.RoleCustomer}, "")
	shopCh, removeShop := hub.Register(domain.Actor{UserID: "shop1", Role: domain.RoleShopOwner}, "shopA")
	adminCh, removeAdmin := hub.Register(domain.Actor{UserID: "admin1", Role: domain.RoleAdmin}, "")
	defer removeCustomer()
	defer removeOther()
	defer removeShop()
	defer removeAdmin()

	// A new pending request: customer, every shop owner, and admin see it.
	hub.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  "r1",
		Status:     domain.RequestPending,
		CustomerID: "cust1",
		ShopID:     "",
	})
	if got := mustEvent(customerCh, "r1"); got.RequestID != "r1" {
		t.Fatalf("customer got %q, want r1", got.RequestID)
	}
	if got := mustEvent(shopCh, "r1"); got.RequestID != "r1" {
		t.Fatalf("shop got %q, want r1", got.RequestID)
	}
	if got := mustEvent(adminCh, "r1"); got.RequestID != "r1" {
		t.Fatalf("admin got %q, want r1", got.RequestID)
	}
	select {
	case event := <-otherCustomerCh:
		t.Fatalf("other customer got %q, want nothing", event.RequestID)
	case <-time.After(100 * time.Millisecond):
	}

	// An accepted request: the other shop owners must not see it.
	hub.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  "r1",
		Status:     domain.RequestAccepted,
		CustomerID: "cust1",
		ShopID:     "shopA",
	})
	if got := mustEvent(customerCh, "r1"); got.RequestID != "r1" {
		t.Fatalf("customer got %q, want r1", got.RequestID)
	}
	if got := mustEvent(shopCh, "r1"); got.RequestID != "r1" {
		t.Fatalf("taking shop got %q, want r1", got.RequestID)
	}
	select {
	case event := <-shopCh:
		t.Fatalf("taking shop got duplicate %q, want nothing extra", event.RequestID)
	case <-time.After(150 * time.Millisecond):
	}
	if hub.ClientCount() != 4 {
		t.Fatalf("clients = %d, want 4", hub.ClientCount())
	}
}

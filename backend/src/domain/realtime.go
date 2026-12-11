package domain

import "time"

// ServiceRequestEventType names what changed on a service request.
type ServiceRequestEventType string

const (
	// RequestEventChanged means a request was created or its status changed.
	RequestEventChanged ServiceRequestEventType = "service_request.changed"
)

// ServiceRequestRealtimeEvent is sent over WebSocket when a request changes.
// It carries only ids and the new status, so a client can reload its list
// from the REST API without trusting extra data from the socket.
type ServiceRequestRealtimeEvent struct {
	Type       ServiceRequestEventType
	RequestID  string
	Status     ServiceRequestStatus
	CustomerID string
	ShopID     string
	At         time.Time
}

// EventPublisher sends realtime events to connected clients.
type EventPublisher interface {
	Publish(event ServiceRequestRealtimeEvent)
}

// NullPublisher drops every event. It is the default when no hub is set.
type NullPublisher struct{}

// Publish drops the event.
func (NullPublisher) Publish(event ServiceRequestRealtimeEvent) {}

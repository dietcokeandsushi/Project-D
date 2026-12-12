package domain

import "time"

// ServiceRequestStatus is where a roadside service request stands.
type ServiceRequestStatus string

const (
	// RequestPending waits for a shop to accept it.
	RequestPending ServiceRequestStatus = "pending"
	// RequestAccepted means a shop took the job.
	RequestAccepted ServiceRequestStatus = "accepted"
	// RequestOnTheWay means the technician is driving to the customer.
	RequestOnTheWay ServiceRequestStatus = "onTheWay"
	// RequestArrived means the technician reached the customer.
	RequestArrived ServiceRequestStatus = "arrived"
	// RequestCompleted means the job is finished.
	RequestCompleted ServiceRequestStatus = "completed"
	// RequestCancelled means the request will not be served.
	RequestCancelled ServiceRequestStatus = "cancelled"
)

// IsValidServiceRequestStatus checks a status value from the client.
func IsValidServiceRequestStatus(status ServiceRequestStatus) bool {
	switch status {
	case RequestPending, RequestAccepted, RequestOnTheWay, RequestArrived, RequestCompleted, RequestCancelled:
		return true
	}
	return false
}

// IsFinalServiceRequestStatus reports whether the request cannot move again.
func IsFinalServiceRequestStatus(status ServiceRequestStatus) bool {
	return status == RequestCompleted || status == RequestCancelled
}

// ServiceRequestEvent is one entry of the status history.
type ServiceRequestEvent struct {
	Status  ServiceRequestStatus
	Note    string
	ActorID string
	At      time.Time
}

// ServiceRequest is a call for a mobile technician or a tow truck.
type ServiceRequest struct {
	ID               string
	CustomerID       string
	VehicleID        string
	VehicleType      VehicleType
	ContactPhone     string
	Province         string
	AddressLine      string
	Location         GeoPoint
	HasLocation      bool
	IssueDescription string
	SymptomIDs       []string
	ServiceCodes     []string
	Status           ServiceRequestStatus
	ShopID           string
	CancelReason     string
	History          []ServiceRequestEvent
	Images           []ServiceRequestImage
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

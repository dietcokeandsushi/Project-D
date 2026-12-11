package domain

// Actor is the logged-in user that asks for an action.
type Actor struct {
	UserID string
	Role   Role
}

// Role is the type of account in the system.
type Role string

const (
	RoleCustomer  Role = "customer"
	RoleShopOwner Role = "shopOwner"
	RoleAdmin     Role = "admin"
)

// IsValidRole checks that the role is one of the three known roles.
func IsValidRole(role Role) bool {
	if role == RoleCustomer || role == RoleShopOwner || role == RoleAdmin {
		return true
	}
	return false
}

// IsAdmin reports whether the actor has the admin role.
func (a Actor) IsAdmin() bool {
	return a.Role == RoleAdmin
}

// QueueStatus tells the customer how busy a shop is.
type QueueStatus string

const (
	QueueAvailable QueueStatus = "available"
	QueueBusy      QueueStatus = "busy"
	QueueFull      QueueStatus = "full"
)

// IsValidQueueStatus checks a queue status value.
func IsValidQueueStatus(status QueueStatus) bool {
	if status == QueueAvailable || status == QueueBusy || status == QueueFull {
		return true
	}
	return false
}

// VehicleType separates cars from motorcycles.
type VehicleType string

const (
	VehicleCar        VehicleType = "car"
	VehicleMotorcycle VehicleType = "motorcycle"
)

// IsValidVehicleType checks a vehicle type value.
func IsValidVehicleType(vehicleType VehicleType) bool {
	if vehicleType == VehicleCar || vehicleType == VehicleMotorcycle {
		return true
	}
	return false
}

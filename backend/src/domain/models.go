package domain

import "time"

// The API works with string IDs and time.Time values.
// Repositories convert them to and from database types.
type (
	// User is an account in the system.
	User struct {
		ID           string
		Email        string
		PasswordHash string
		FullName     string
		Phone        string
		Role         Role
		ShopID       string
		CreatedAt    time.Time
		UpdatedAt    time.Time
	}

	// Vehicle is a car or a motorcycle that belongs to a customer.
	Vehicle struct {
		ID             string
		OwnerID        string
		VehicleType    VehicleType
		Brand          string
		Model          string
		Year           int
		PlateNumber    string
		CurrentMileage int
		CreatedAt      time.Time
		UpdatedAt      time.Time
	}

	// GeoPoint is a GPS location. Coordinates are [longitude, latitude].
	GeoPoint struct {
		Longitude float64
		Latitude  float64
	}

	// Shop is a repair shop. A shop owner account owns it.
	Shop struct {
		ID            string
		OwnerID       string
		Name          string
		Description   string
		Phone         string
		AddressLine   string
		SubDistrict   string
		District      string
		Province      string
		Location      GeoPoint
		Services      []string
		IsOpen        bool
		QueueStatus   QueueStatus
		RatingAverage float64
		RatingCount   int
		IsVerified    bool
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
)

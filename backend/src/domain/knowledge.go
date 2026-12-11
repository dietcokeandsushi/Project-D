package domain

import "time"

// Severity tells how urgent a possible cause is.
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// IsValidSeverity checks a severity value.
func IsValidSeverity(severity Severity) bool {
	if severity == SeverityLow || severity == SeverityMedium || severity == SeverityHigh || severity == SeverityCritical {
		return true
	}
	return false
}

// Symptom is a problem the customer can pick, for example "สตาร์ทไม่ติด".
type Symptom struct {
	ID           string
	Code         string
	Title        string
	Description  string
	Category     string
	VehicleTypes []VehicleType
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Cause is one possible reason for a group of symptoms.
type Cause struct {
	ID           string
	SymptomIDs   []string
	Title        string
	Description  string
	Severity     Severity
	ServiceCodes []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Service is an item in the repair price catalog.
type Service struct {
	ID              string
	Code            string
	Name            string
	Description     string
	Category        string
	VehicleTypes    []VehicleType
	PriceMin        int
	PriceMax        int
	DurationMinutes int
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

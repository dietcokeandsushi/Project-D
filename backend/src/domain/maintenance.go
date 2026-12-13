package domain

// MaintenanceRule is one scheduled service that a vehicle needs again after
// some months. The history of finished jobs is the start of the schedule.
type MaintenanceRule struct {
	Code   string
	Title  string
	Months int
}

// MaintenanceRules is the schedule used to remind customers in this phase.
var MaintenanceRules = []MaintenanceRule{
	{Code: "OIL_CHANGE", Title: "เปลี่ยนถ่ายน้ำมันเครื่องและตรวจเช็คระยะ", Months: 6},
	{Code: "ANNUAL_CHECK", Title: "ตรวจสภาพรถประจำปี", Months: 12},
}

// MaintenanceStatus says how urgent a reminder is.
type MaintenanceStatus string

const (
	// MaintenanceOverdue means the due date has passed.
	MaintenanceOverdue MaintenanceStatus = "overdue"
	// MaintenanceDueSoon means the due date is within two weeks.
	MaintenanceDueSoon MaintenanceStatus = "dueSoon"
	// MaintenanceUpcoming means the due date is later than two weeks.
	MaintenanceUpcoming MaintenanceStatus = "upcoming"
	// MaintenanceNoHistory means the vehicle has no finished job yet.
	MaintenanceNoHistory MaintenanceStatus = "noHistory"
)

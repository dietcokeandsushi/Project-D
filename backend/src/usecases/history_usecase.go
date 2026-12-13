package usecases

import (
	"context"
	"time"

	"vehicleassist/src/domain"
)

// dueSoonDays is how many days before the due date a reminder becomes urgent.
const dueSoonDays = 14

// ShopReader reads the shop of a finished job. *domain.ShopRepository fits.
type ShopReader interface {
	FindByID(ctx context.Context, id string) (*domain.Shop, error)
}

// RepairHistoryItem is one finished job shown in the history of a customer.
type RepairHistoryItem struct {
	RequestID        string
	VehicleID        string
	VehicleType      domain.VehicleType
	ShopID           string
	ShopName         string
	Province         string
	IssueDescription string
	ServiceCodes     []string
	CompletedAt      time.Time
	Total            int
	HasTotal         bool
	Rating           int
	ReviewComment    string
}

// MaintenanceReminder tells a customer when a vehicle needs a service again.
type MaintenanceReminder struct {
	VehicleID    string
	VehicleLabel string
	Code         string
	Title        string
	LastDoneAt   *time.Time
	DueAt        *time.Time
	Status       domain.MaintenanceStatus
	DaysLeft     int
}

// HistoryUsecase builds the repair history and the maintenance reminders.
type HistoryUsecase struct {
	requests domain.ServiceRequestRepository
	vehicles domain.VehicleRepository
	shops    ShopReader
	quotes   domain.QuoteRepository
	reviews  domain.ReviewRepository
	now      func() time.Time
}

// NewHistoryUsecase builds the usecase.
func NewHistoryUsecase(
	requests domain.ServiceRequestRepository,
	vehicles domain.VehicleRepository,
	shops ShopReader,
	quotes domain.QuoteRepository,
	reviews domain.ReviewRepository,
) *HistoryUsecase {
	return &HistoryUsecase{
		requests: requests,
		vehicles: vehicles,
		shops:    shops,
		quotes:   quotes,
		reviews:  reviews,
		now:      time.Now,
	}
}

// List returns the finished jobs of the logged-in customer, newest first.
// vehicleID is optional and narrows the list to one vehicle.
func (u *HistoryUsecase) List(ctx context.Context, actor domain.Actor, vehicleID string, page int64, pageSize int64) ([]RepairHistoryItem, int64, error) {
	if actor.Role != domain.RoleCustomer && !actor.IsAdmin() {
		return nil, 0, domain.ErrForbidden
	}

	requests, total, err := u.requests.List(ctx, domain.ServiceRequestFilter{
		CustomerID: actor.UserID,
		VehicleID:  vehicleID,
		Status:     string(domain.RequestCompleted),
	}, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]RepairHistoryItem, 0, len(requests))
	for i := range requests {
		request := requests[i]
		item := RepairHistoryItem{
			RequestID:        request.ID,
			VehicleID:        request.VehicleID,
			VehicleType:      request.VehicleType,
			ShopID:           request.ShopID,
			Province:         request.Province,
			IssueDescription: request.IssueDescription,
			ServiceCodes:     request.ServiceCodes,
			CompletedAt:      completedAt(request),
		}
		if item.ServiceCodes == nil {
			item.ServiceCodes = []string{}
		}

		// The name, the price and the review come from other collections.
		// A missing one must not hide the finished job itself.
		if request.ShopID != "" {
			if shop, err := u.shops.FindByID(ctx, request.ShopID); err == nil {
				item.ShopName = shop.Name
			}
		}
		if quotes, err := u.quotes.ListByRequest(ctx, request.ID); err == nil {
			for _, quote := range quotes {
				if quote.Status == domain.QuoteAccepted {
					item.Total = quote.Total
					item.HasTotal = true
					break
				}
			}
		}
		if review, err := u.reviews.FindByRequest(ctx, request.ID); err == nil {
			item.Rating = review.Rating
			item.ReviewComment = review.Comment
		}

		items = append(items, item)
	}
	return items, total, nil
}

// Reminders lists the next maintenance jobs of every vehicle of the customer.
// The start of each schedule is the last finished job of that vehicle.
func (u *HistoryUsecase) Reminders(ctx context.Context, actor domain.Actor) ([]MaintenanceReminder, error) {
	if actor.Role != domain.RoleCustomer && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	vehicles, _, err := u.vehicles.ListByOwner(ctx, actor.UserID, 1, 100)
	if err != nil {
		return nil, err
	}

	requests, _, err := u.requests.List(ctx, domain.ServiceRequestFilter{
		CustomerID: actor.UserID,
		Status:     string(domain.RequestCompleted),
	}, 1, 200)
	if err != nil {
		return nil, err
	}

	lastDone := map[string]time.Time{}
	for _, request := range requests {
		if request.VehicleID == "" {
			continue
		}
		at := completedAt(request)
		if at.IsZero() {
			continue
		}
		if current, ok := lastDone[request.VehicleID]; !ok || at.After(current) {
			lastDone[request.VehicleID] = at
		}
	}

	now := u.now().UTC()
	reminders := make([]MaintenanceReminder, 0, len(vehicles))
	for i := range vehicles {
		vehicle := vehicles[i]
		label := vehicleLabel(&vehicle)

		last, ok := lastDone[vehicle.ID]
		if !ok {
			reminders = append(reminders, MaintenanceReminder{
				VehicleID:    vehicle.ID,
				VehicleLabel: label,
				Code:         "CHECK_UP",
				Title:        "ยังไม่มีประวัติซ่อม แนะนำให้ตรวจสภาพรถ",
				Status:       domain.MaintenanceNoHistory,
			})
			continue
		}

		for _, rule := range domain.MaintenanceRules {
			due := last.AddDate(0, rule.Months, 0)
			daysLeft := int(due.Sub(now).Hours() / 24)
			status := domain.MaintenanceUpcoming
			if due.Before(now) {
				status = domain.MaintenanceOverdue
			} else if daysLeft <= dueSoonDays {
				status = domain.MaintenanceDueSoon
			}

			lastCopy, dueCopy := last, due
			reminders = append(reminders, MaintenanceReminder{
				VehicleID:    vehicle.ID,
				VehicleLabel: label,
				Code:         rule.Code,
				Title:        rule.Title,
				LastDoneAt:   &lastCopy,
				DueAt:        &dueCopy,
				Status:       status,
				DaysLeft:     daysLeft,
			})
		}
	}
	return reminders, nil
}

// completedAt returns the time the job reached the completed status.
func completedAt(request domain.ServiceRequest) time.Time {
	for i := len(request.History) - 1; i >= 0; i-- {
		if request.History[i].Status == domain.RequestCompleted {
			return request.History[i].At
		}
	}
	return request.UpdatedAt
}

// vehicleLabel is what the customer sees on a reminder.
func vehicleLabel(vehicle *domain.Vehicle) string {
	label := vehicle.Brand
	if vehicle.Model != "" {
		if label != "" {
			label += " "
		}
		label += vehicle.Model
	}
	if vehicle.PlateNumber != "" {
		if label != "" {
			label += " · "
		}
		label += vehicle.PlateNumber
	}
	if label == "" {
		return "รถของฉัน"
	}
	return label
}

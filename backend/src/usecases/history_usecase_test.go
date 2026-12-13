package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"vehicleassist/src/domain"
)

// fakeVehicles keeps the vehicles of one owner.
type fakeVehicles struct {
	byID map[string]*domain.Vehicle
}

func (f *fakeVehicles) Create(context.Context, *domain.Vehicle) error { return nil }
func (f *fakeVehicles) FindByID(_ context.Context, id string) (*domain.Vehicle, error) {
	vehicle, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return vehicle, nil
}
func (f *fakeVehicles) ListByOwner(_ context.Context, ownerID string, _, _ int64) ([]domain.Vehicle, int64, error) {
	items := []domain.Vehicle{}
	for _, vehicle := range f.byID {
		if vehicle.OwnerID == ownerID {
			items = append(items, *vehicle)
		}
	}
	return items, int64(len(items)), nil
}
func (f *fakeVehicles) Update(context.Context, *domain.Vehicle) error { return nil }
func (f *fakeVehicles) Delete(context.Context, string) error          { return nil }

// fakeShops returns one fixed shop.
type fakeShops struct {
	shop *domain.Shop
}

func (f fakeShops) FindByID(context.Context, string) (*domain.Shop, error) {
	if f.shop == nil {
		return nil, domain.ErrNotFound
	}
	return f.shop, nil
}

func finishedRequest(id string, vehicleID string, at time.Time) *domain.ServiceRequest {
	return &domain.ServiceRequest{
		ID: id, CustomerID: "customer-1", VehicleID: vehicleID, VehicleType: domain.VehicleCar,
		ShopID: "shop-1", Status: domain.RequestCompleted, IssueDescription: "ซ่อมเบรก",
		ServiceCodes: []string{"BRAKE_PAD_REPLACE"},
		History: []domain.ServiceRequestEvent{
			{Status: domain.RequestAccepted, At: at.Add(-2 * time.Hour)},
			{Status: domain.RequestCompleted, At: at},
		},
	}
}

func newHistoryTestUsecase(requests domain.ServiceRequestRepository, vehicles domain.VehicleRepository, quotes domain.QuoteRepository, reviews domain.ReviewRepository, now time.Time) *HistoryUsecase {
	uc := NewHistoryUsecase(requests, vehicles, fakeShops{shop: &domain.Shop{ID: "shop-1", Name: "อู่ช่างสมชาย การาจ"}}, quotes, reviews)
	uc.now = func() time.Time { return now }
	return uc
}

func TestHistory_ListsFinishedJobsWithPriceAndReview(t *testing.T) {
	doneAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{
		"req-1": finishedRequest("req-1", "vehicle-1", doneAt),
		"req-2": {ID: "req-2", CustomerID: "customer-1", Status: domain.RequestPending},
	}}
	quotes := &fakeQuotes{byID: map[string]*domain.ServiceQuote{
		"quote-1": {ID: "quote-1", RequestID: "req-1", Status: domain.QuoteAccepted, Total: 1800},
		"quote-2": {ID: "quote-2", RequestID: "req-1", Status: domain.QuoteRejected, Total: 900},
	}}
	reviews := &fakeReviews{byID: map[string]*domain.ShopReview{
		"review-1": {ID: "review-1", RequestID: "req-1", ShopID: "shop-1", Rating: 4, Comment: "ดี"},
	}}
	uc := newHistoryTestUsecase(requests, &fakeVehicles{}, quotes, reviews, doneAt)

	items, total, err := uc.List(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "", 1, 20)
	if err != nil {
		t.Fatalf("list history: %v", err)
	}
	// The pending request must not appear in the history.
	if total != 1 || len(items) != 1 {
		t.Fatalf("total = %d, items = %d, want 1", total, len(items))
	}
	item := items[0]
	if item.ShopName != "อู่ช่างสมชาย การาจ" || !item.HasTotal || item.Total != 1800 {
		t.Fatalf("item = %+v", item)
	}
	if item.Rating != 4 || item.ReviewComment != "ดี" {
		t.Fatalf("review = %d / %q", item.Rating, item.ReviewComment)
	}
	if !item.CompletedAt.Equal(doneAt) {
		t.Fatalf("completedAt = %v, want %v", item.CompletedAt, doneAt)
	}
}

func TestHistory_ShopOwnerCannotSeeHistory(t *testing.T) {
	uc := newHistoryTestUsecase(&fakeServiceRequests{}, &fakeVehicles{}, &fakeQuotes{}, &fakeReviews{}, time.Now())

	_, _, err := uc.List(context.Background(), domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}, "", 1, 20)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want ErrForbidden", err)
	}
	if _, err := uc.Reminders(context.Background(), domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("reminders err = %v, want ErrForbidden", err)
	}
}

func TestReminders_FollowsLastFinishedJob(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	// 7 months ago: the 6 month job is overdue, the 12 month job is upcoming.
	oldJob := now.AddDate(0, -7, 0)
	// 10 days ago: both jobs are still upcoming.
	recentJob := now.AddDate(0, 0, -10)

	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{
		"req-1": finishedRequest("req-1", "vehicle-old", oldJob),
		"req-2": finishedRequest("req-2", "vehicle-new", recentJob),
	}}
	vehicles := &fakeVehicles{byID: map[string]*domain.Vehicle{
		"vehicle-old":  {ID: "vehicle-old", OwnerID: "customer-1", Brand: "Toyota", Model: "Yaris", PlateNumber: "กข 1234"},
		"vehicle-new":  {ID: "vehicle-new", OwnerID: "customer-1", Brand: "Honda", Model: "Wave"},
		"vehicle-none": {ID: "vehicle-none", OwnerID: "customer-1", Brand: "Isuzu", Model: "D-Max"},
	}}
	uc := newHistoryTestUsecase(requests, vehicles, &fakeQuotes{}, &fakeReviews{}, now)

	reminders, err := uc.Reminders(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("reminders: %v", err)
	}

	byKey := map[string]MaintenanceReminder{}
	for _, reminder := range reminders {
		byKey[reminder.VehicleID+"/"+reminder.Code] = reminder
	}

	if got := byKey["vehicle-old/OIL_CHANGE"]; got.Status != domain.MaintenanceOverdue || got.DaysLeft >= 0 {
		t.Fatalf("old vehicle oil change = %+v, want overdue", got)
	}
	if got := byKey["vehicle-old/ANNUAL_CHECK"]; got.Status != domain.MaintenanceUpcoming {
		t.Fatalf("old vehicle annual = %+v, want upcoming", got)
	}
	if got := byKey["vehicle-new/OIL_CHANGE"]; got.Status != domain.MaintenanceUpcoming || got.DaysLeft <= 0 {
		t.Fatalf("new vehicle oil change = %+v, want upcoming", got)
	}
	if got := byKey["vehicle-none/CHECK_UP"]; got.Status != domain.MaintenanceNoHistory {
		t.Fatalf("vehicle without history = %+v, want noHistory", got)
	}
	if label := byKey["vehicle-old/OIL_CHANGE"].VehicleLabel; label != "Toyota Yaris · กข 1234" {
		t.Fatalf("label = %q", label)
	}
}

func TestReminders_DueSoonWithinTwoWeeks(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	// The 6 month job is due in 5 days from now.
	job := now.AddDate(0, -6, 0).AddDate(0, 0, 5)
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{
		"req-1": finishedRequest("req-1", "vehicle-1", job),
	}}
	vehicles := &fakeVehicles{byID: map[string]*domain.Vehicle{
		"vehicle-1": {ID: "vehicle-1", OwnerID: "customer-1", Brand: "Toyota"},
	}}
	uc := newHistoryTestUsecase(requests, vehicles, &fakeQuotes{}, &fakeReviews{}, now)

	reminders, err := uc.Reminders(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("reminders: %v", err)
	}

	found := false
	for _, reminder := range reminders {
		if reminder.Code != "OIL_CHANGE" {
			continue
		}
		found = true
		if reminder.Status != domain.MaintenanceDueSoon {
			t.Fatalf("status = %q, want dueSoon (%+v)", reminder.Status, reminder)
		}
	}
	if !found {
		t.Fatal("no OIL_CHANGE reminder")
	}
}

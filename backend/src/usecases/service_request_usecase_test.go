package usecases

import (
	"context"
	"errors"
	"testing"

	"vehicleassist/src/domain"
)

// fakeServiceRequests mimics the MongoDB rule: Accept only wins while pending.
type fakeServiceRequests struct {
	byID      map[string]*domain.ServiceRequest
	acceptErr error
}

func (f *fakeServiceRequests) Create(_ context.Context, request *domain.ServiceRequest) error {
	if f.byID == nil {
		f.byID = map[string]*domain.ServiceRequest{}
	}
	f.byID[request.ID] = request
	return nil
}

func (f *fakeServiceRequests) FindByID(_ context.Context, id string) (*domain.ServiceRequest, error) {
	request, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return request, nil
}

func (f *fakeServiceRequests) Update(_ context.Context, request *domain.ServiceRequest) error {
	f.byID[request.ID] = request
	return nil
}

func (f *fakeServiceRequests) Accept(_ context.Context, id string, shopID string, event domain.ServiceRequestEvent) (*domain.ServiceRequest, error) {
	if f.acceptErr != nil {
		return nil, f.acceptErr
	}
	request, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if request.Status != domain.RequestPending {
		return nil, domain.ErrAlreadyTaken
	}
	request.Status = domain.RequestAccepted
	request.ShopID = shopID
	request.History = append(request.History, event)
	return request, nil
}

func (f *fakeServiceRequests) List(_ context.Context, filter domain.ServiceRequestFilter, _, _ int64) ([]domain.ServiceRequest, int64, error) {
	var items []domain.ServiceRequest
	for _, request := range f.byID {
		if filter.CustomerID != "" && request.CustomerID != filter.CustomerID {
			continue
		}
		if filter.ShopID != "" && request.ShopID != filter.ShopID {
			continue
		}
		if filter.Status != "" && string(request.Status) != filter.Status {
			continue
		}
		if filter.VehicleID != "" && request.VehicleID != filter.VehicleID {
			continue
		}
		if filter.Province != "" && request.Province != filter.Province {
			continue
		}
		items = append(items, *request)
	}
	return items, int64(len(items)), nil
}

// fakeUsers returns one fixed user for shopIDForActor.
type fakeUsers struct {
	user *domain.User
	err  error
}

func (f fakeUsers) Create(context.Context, *domain.User) error { return nil }
func (f fakeUsers) FindByID(context.Context, string) (*domain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.user, nil
}
func (f fakeUsers) FindByEmail(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (f fakeUsers) Update(context.Context, *domain.User) error { return nil }

func newTestUsecase(requests domain.ServiceRequestRepository, users domain.UserRepository) *ServiceRequestUsecase {
	return NewServiceRequestUsecase(requests, users, nil, nil)
}

func pendingRequest(id, shopID string) *domain.ServiceRequest {
	return &domain.ServiceRequest{
		ID: id, CustomerID: "customer-1", Status: domain.RequestPending, ShopID: shopID,
	}
}

func TestAccept_WinsOnceThenValidationError(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": pendingRequest("req-1", "")}}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})
	owner := domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}
	ctx := context.Background()

	got, err := uc.Accept(ctx, owner, "req-1", "")
	if err != nil {
		t.Fatalf("first accept: %v", err)
	}
	if got.Status != domain.RequestAccepted || got.ShopID != "shop-1" {
		t.Fatalf("first accept result = %+v", got)
	}

	_, err = uc.Accept(ctx, owner, "req-1", "")
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("second accept err = %v, want ValidationError", err)
	}
	if msgs := validation.Fields["status"]; len(msgs) != 1 || msgs[0] != "งานนี้มีอู่รับไปแล้ว" {
		t.Fatalf("second accept fields = %v", validation.Fields)
	}
}

func TestAccept_RepositoryAlreadyTakenMapsToValidation(t *testing.T) {
	repo := &fakeServiceRequests{
		byID:      map[string]*domain.ServiceRequest{"req-1": pendingRequest("req-1", "")},
		acceptErr: domain.ErrAlreadyTaken,
	}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})

	_, err := uc.Accept(context.Background(), domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}, "req-1", "")
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || validation.Fields["status"] == nil {
		t.Fatalf("err = %v, want status validation", err)
	}
}

func TestAccept_CustomerForbiddenAndMissingRequestNotFound(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": pendingRequest("req-1", "")}}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})
	ctx := context.Background()

	if _, err := uc.Accept(ctx, domain.Actor{UserID: "c-1", Role: domain.RoleCustomer}, "req-1", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("customer accept err = %v, want ErrForbidden", err)
	}
	owner := domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}
	if _, err := uc.Accept(ctx, owner, "missing", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing accept err = %v, want ErrNotFound", err)
	}
}

func TestShopJobs_ListsOnlyOwnShopJobs(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{
		"a": {ID: "a", ShopID: "shop-1", Status: domain.RequestAccepted},
		"b": {ID: "b", ShopID: "shop-1", Status: domain.RequestOnTheWay},
		"c": {ID: "c", ShopID: "shop-2", Status: domain.RequestAccepted},
		"d": {ID: "d", ShopID: "", Status: domain.RequestPending},
	}}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})
	ctx := context.Background()
	owner := domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}

	items, total, err := uc.ShopJobs(ctx, owner, "", 1, 20)
	if err != nil {
		t.Fatalf("ShopJobs: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("ShopJobs = %d/%d, want 2 own jobs", len(items), total)
	}

	items, total, err = uc.ShopJobs(ctx, owner, "onTheWay", 1, 20)
	if err != nil || total != 1 || items[0].ID != "b" {
		t.Fatalf("ShopJobs status filter = %v (%d) err=%v", items, total, err)
	}

	if _, _, err := uc.ShopJobs(ctx, domain.Actor{UserID: "c-1", Role: domain.RoleCustomer}, "", 1, 20); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("customer ShopJobs err = %v, want ErrForbidden", err)
	}

	var validation *domain.ValidationError
	if _, _, err := uc.ShopJobs(ctx, owner, "bogus", 1, 20); !errors.As(err, &validation) {
		t.Fatalf("bad status err = %v, want ValidationError", err)
	}
}

func TestShopJobs_AdminWithoutShopGetsEmptyList(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{}}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "admin-1", Role: domain.RoleAdmin}})

	items, total, err := uc.ShopJobs(context.Background(), domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}, "", 1, 20)
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("admin ShopJobs = %v (%d) err=%v, want empty", items, total, err)
	}
}

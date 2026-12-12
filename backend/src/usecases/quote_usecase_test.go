package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"vehicleassist/src/domain"
)

// fakeQuotes keeps quotes in memory and copies the atomic rules of MongoDB.
type fakeQuotes struct {
	byID  map[string]*domain.ServiceQuote
	seq   int
	calls int
}

func (f *fakeQuotes) Create(_ context.Context, quote *domain.ServiceQuote) error {
	if f.byID == nil {
		f.byID = map[string]*domain.ServiceQuote{}
	}
	f.seq++
	quote.ID = "quote-" + string(rune('0'+f.seq))
	f.byID[quote.ID] = quote
	return nil
}

func (f *fakeQuotes) FindByID(_ context.Context, id string) (*domain.ServiceQuote, error) {
	quote, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return quote, nil
}

func (f *fakeQuotes) ListByRequest(_ context.Context, requestID string) ([]domain.ServiceQuote, error) {
	items := []domain.ServiceQuote{}
	for _, quote := range f.byID {
		if quote.RequestID == requestID {
			items = append(items, *quote)
		}
	}
	return items, nil
}

func (f *fakeQuotes) Decide(_ context.Context, id string, status domain.QuoteStatus, at time.Time) error {
	quote, ok := f.byID[id]
	if !ok || quote.Status != domain.QuotePending {
		return domain.ErrNotFound
	}
	quote.Status = status
	quote.UpdatedAt = at
	return nil
}

func (f *fakeQuotes) RejectPending(_ context.Context, requestID string, keepID string, at time.Time) error {
	for id, quote := range f.byID {
		if quote.RequestID != requestID || quote.Status != domain.QuotePending || id == keepID {
			continue
		}
		quote.Status = domain.QuoteRejected
		quote.UpdatedAt = at
	}
	return nil
}

// fakeImageStore records the saved photos.
type fakeImageStore struct {
	saved []string
}

func (f *fakeImageStore) Save(data []byte, extension string) (string, error) {
	name := "saved." + extension
	f.saved = append(f.saved, name)
	return name, nil
}

func newQuoteTestUsecase(quotes domain.QuoteRepository, requests domain.ServiceRequestRepository) *QuoteUsecase {
	return NewQuoteUsecase(quotes, requests, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})
}

func acceptedRequest(id string) *domain.ServiceRequest {
	return &domain.ServiceRequest{
		ID: id, CustomerID: "customer-1", Status: domain.RequestAccepted, ShopID: "shop-1",
		History: []domain.ServiceRequestEvent{}, Images: []domain.ServiceRequestImage{},
	}
}

func TestQuote_CreateThenApproveRejectsOtherQuotes(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": acceptedRequest("req-1")}}
	quotes := &fakeQuotes{}
	uc := newQuoteTestUsecase(quotes, repo)
	ctx := context.Background()
	owner := domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}

	created, err := uc.Create(ctx, owner, "req-1", QuoteInput{
		Items: []QuoteItemInput{{Name: "เปลี่ยนแบตเตอรี่", Price: 1500}, {Name: "ค่าบริการ", Price: 300}},
	})
	if err != nil {
		t.Fatalf("create quote: %v", err)
	}
	if created.Status != domain.QuotePending || created.Total != 1800 || created.ShopID != "shop-1" {
		t.Fatalf("created quote = %+v", created)
	}

	// A second quote must wait until the customer decides on the first one.
	var validation *domain.ValidationError
	if _, err := uc.Create(ctx, owner, "req-1", QuoteInput{Items: []QuoteItemInput{{Name: "x", Price: 100}}}); !errors.As(err, &validation) {
		t.Fatalf("second quote err = %v, want validation", err)
	}

	// An older pending quote of the same request is closed on approval.
	quotes.byID["quote-old"] = &domain.ServiceQuote{
		ID: "quote-old", RequestID: "req-1", ShopID: "shop-1", CustomerID: "customer-1", Status: domain.QuotePending,
	}

	customer := domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}
	if _, err := uc.Approve(ctx, owner, "req-1", created.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("shop approve err = %v, want ErrForbidden", err)
	}

	approved, err := uc.Approve(ctx, customer, "req-1", created.ID)
	if err != nil {
		t.Fatalf("customer approve: %v", err)
	}
	if approved.Status != domain.QuoteAccepted {
		t.Fatalf("approved status = %q", approved.Status)
	}
	if quotes.byID["quote-old"].Status != domain.QuoteRejected {
		t.Fatalf("old quote status = %q, want rejected", quotes.byID["quote-old"].Status)
	}

	if _, err := uc.Approve(ctx, customer, "req-1", created.ID); !errors.As(err, &validation) {
		t.Fatalf("approve twice err = %v, want validation", err)
	}
}

func TestQuote_CreateNeedsTakenRequest(t *testing.T) {
	request := acceptedRequest("req-1")
	request.Status = domain.RequestPending
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": request}}
	uc := newQuoteTestUsecase(&fakeQuotes{}, repo)

	_, err := uc.Create(context.Background(), domain.Actor{UserID: "owner-1", Role: domain.RoleShopOwner}, "req-1",
		QuoteInput{Items: []QuoteItemInput{{Name: "ตรวจระบบไฟ", Price: 500}}})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || validation.Fields["status"] == nil {
		t.Fatalf("err = %v, want status validation", err)
	}
}

func TestQuote_CustomerCannotCreate(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": acceptedRequest("req-1")}}
	uc := newQuoteTestUsecase(&fakeQuotes{}, repo)

	_, err := uc.Create(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1",
		QuoteInput{Items: []QuoteItemInput{{Name: "x", Price: 100}}})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("customer create err = %v, want ErrForbidden", err)
	}
}

func TestAttachImage_SavesFileAndAddsItToRequest(t *testing.T) {
	repo := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": acceptedRequest("req-1")}}
	uc := newTestUsecase(repo, fakeUsers{user: &domain.User{ID: "owner-1", ShopID: "shop-1"}})
	store := &fakeImageStore{}
	uc.SetImageStore(store)

	updated, err := uc.AttachImage(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1", []byte("photo"), "jpg")
	if err != nil {
		t.Fatalf("attach image: %v", err)
	}
	if len(store.saved) != 1 || len(updated.Images) != 1 || updated.Images[0].FileName != "saved.jpg" {
		t.Fatalf("saved = %v, images = %+v", store.saved, updated.Images)
	}

	var validation *domain.ValidationError
	if _, err := uc.AttachImage(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1", []byte("doc"), "pdf"); !errors.As(err, &validation) {
		t.Fatalf("bad extension err = %v, want validation", err)
	}
}

package usecases

import (
	"context"
	"errors"
	"testing"

	"vehicleassist/src/domain"
)

// fakeReviews keeps reviews in memory and copies the one-per-request rule.
type fakeReviews struct {
	byID map[string]*domain.ShopReview
	seq  int
}

func (f *fakeReviews) Create(_ context.Context, review *domain.ShopReview) error {
	if f.byID == nil {
		f.byID = map[string]*domain.ShopReview{}
	}
	for _, existing := range f.byID {
		if existing.RequestID == review.RequestID {
			return domain.ErrReviewTaken
		}
	}
	f.seq++
	review.ID = "review-" + string(rune('0'+f.seq))
	f.byID[review.ID] = review
	return nil
}

func (f *fakeReviews) FindByRequest(_ context.Context, requestID string) (*domain.ShopReview, error) {
	for _, review := range f.byID {
		if review.RequestID == requestID {
			return review, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeReviews) ListByShop(_ context.Context, shopID string, page int64, pageSize int64) ([]domain.ShopReview, int64, error) {
	items := []domain.ShopReview{}
	for _, review := range f.byID {
		if review.ShopID == shopID {
			items = append(items, *review)
		}
	}
	return items, int64(len(items)), nil
}

func (f *fakeReviews) Summary(_ context.Context, shopID string) (float64, int, error) {
	total, count := 0, 0
	for _, review := range f.byID {
		if review.ShopID == shopID {
			total += review.Rating
			count++
		}
	}
	if count == 0 {
		return 0, 0, nil
	}
	return float64(total) / float64(count), count, nil
}

// fakeRatingStore records the rating summary written by the usecase.
type fakeRatingStore struct {
	average float64
	count   int
	calls   int
}

func (f *fakeRatingStore) SetRating(_ context.Context, shopID string, average float64, count int) error {
	f.average = average
	f.count = count
	f.calls++
	return nil
}

func completedRequest(id string) *domain.ServiceRequest {
	return &domain.ServiceRequest{
		ID: id, CustomerID: "customer-1", Status: domain.RequestCompleted, ShopID: "shop-1",
	}
}

func newReviewTestUsecase(reviews domain.ReviewRepository, requests domain.ServiceRequestRepository) (*ReviewUsecase, *fakeRatingStore) {
	ratings := &fakeRatingStore{}
	users := fakeUsers{user: &domain.User{ID: "customer-1", FullName: "สมชาย ลูกค้า"}}
	return NewReviewUsecase(reviews, requests, users, ratings), ratings
}

func TestReview_CreateUpdatesShopRating(t *testing.T) {
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": completedRequest("req-1")}}
	reviews := &fakeReviews{}
	uc, ratings := newReviewTestUsecase(reviews, requests)
	ctx := context.Background()
	customer := domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}

	created, err := uc.Create(ctx, customer, "req-1", ReviewInput{Rating: 5, Comment: "  งานเร็ว  "})
	if err != nil {
		t.Fatalf("create review: %v", err)
	}
	if created.ShopID != "shop-1" || created.Rating != 5 || created.Comment != "งานเร็ว" {
		t.Fatalf("created review = %+v", created)
	}
	if created.CustomerName != "สมชาย ลูกค้า" {
		t.Fatalf("customer name = %q", created.CustomerName)
	}
	if ratings.calls != 1 || ratings.average != 5 || ratings.count != 1 {
		t.Fatalf("rating store = %+v", ratings)
	}

	// A second review of the same request is refused.
	var validation *domain.ValidationError
	if _, err := uc.Create(ctx, customer, "req-1", ReviewInput{Rating: 4}); !errors.As(err, &validation) {
		t.Fatalf("second review err = %v, want validation", err)
	}
}

func TestReview_AverageOfManyReviews(t *testing.T) {
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{
		"req-1": completedRequest("req-1"),
		"req-2": {ID: "req-2", CustomerID: "customer-2", Status: domain.RequestCompleted, ShopID: "shop-1"},
	}}
	reviews := &fakeReviews{}
	uc, ratings := newReviewTestUsecase(reviews, requests)
	ctx := context.Background()

	if _, err := uc.Create(ctx, domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1", ReviewInput{Rating: 5}); err != nil {
		t.Fatalf("first review: %v", err)
	}
	if _, err := uc.Create(ctx, domain.Actor{UserID: "customer-2", Role: domain.RoleCustomer}, "req-2", ReviewInput{Rating: 4}); err != nil {
		t.Fatalf("second review: %v", err)
	}
	if ratings.average != 4.5 || ratings.count != 2 {
		t.Fatalf("rating store = %+v, want 4.5 / 2", ratings)
	}
}

func TestReview_OnlyFinishedRequestOwnerCanReview(t *testing.T) {
	request := completedRequest("req-1")
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": request}}
	uc, _ := newReviewTestUsecase(&fakeReviews{}, requests)
	ctx := context.Background()

	_, err := uc.Create(ctx, domain.Actor{UserID: "customer-9", Role: domain.RoleCustomer}, "req-1", ReviewInput{Rating: 5})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("other customer err = %v, want ErrForbidden", err)
	}

	request.Status = domain.RequestArrived
	_, err = uc.Create(ctx, domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1", ReviewInput{Rating: 5})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || validation.Fields["requestId"] == nil {
		t.Fatalf("unfinished request err = %v, want requestId validation", err)
	}
}

func TestReview_RatingMustBeOneToFive(t *testing.T) {
	requests := &fakeServiceRequests{byID: map[string]*domain.ServiceRequest{"req-1": completedRequest("req-1")}}
	uc, _ := newReviewTestUsecase(&fakeReviews{}, requests)

	_, err := uc.Create(context.Background(), domain.Actor{UserID: "customer-1", Role: domain.RoleCustomer}, "req-1", ReviewInput{Rating: 6})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || validation.Fields["rating"] == nil {
		t.Fatalf("err = %v, want rating validation", err)
	}
}

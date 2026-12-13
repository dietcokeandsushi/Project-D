package usecases

import (
	"context"
	"errors"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

const (
	// maxReviewComment is the longest comment a customer may write.
	maxReviewComment = 500
)

// ReviewInput is what a customer sends after a finished job.
type ReviewInput struct {
	Rating  int
	Comment string
}

// ReviewUsecase handles the shop reviews of finished requests.
type ReviewUsecase struct {
	reviews  domain.ReviewRepository
	requests domain.ServiceRequestRepository
	users    domain.UserRepository
	shops    domain.ShopRatingStore
}

// NewReviewUsecase builds the usecase.
func NewReviewUsecase(reviews domain.ReviewRepository, requests domain.ServiceRequestRepository, users domain.UserRepository, shops domain.ShopRatingStore) *ReviewUsecase {
	return &ReviewUsecase{reviews: reviews, requests: requests, users: users, shops: shops}
}

// Create stores the review of one finished request and refreshes the shop rating.
// Only the customer who made the request may review it, and only once.
func (u *ReviewUsecase) Create(ctx context.Context, actor domain.Actor, requestID string, in ReviewInput) (*domain.ShopReview, error) {
	request, err := u.requests.FindByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if request.CustomerID != actor.UserID {
		return nil, domain.ErrForbidden
	}

	validation := domain.NewValidationError()
	if request.Status != domain.RequestCompleted {
		validation.Add("requestId", "รีวิวได้หลังงานซ่อมเสร็จแล้วเท่านั้น")
		return nil, validation
	}
	if strings.TrimSpace(request.ShopID) == "" {
		validation.Add("requestId", "คำขอนี้ยังไม่ได้ผูกกับอู่")
		return nil, validation
	}
	if !domain.IsValidRating(in.Rating) {
		validation.Add("rating", "กรุณาให้คะแนน 1 ถึง 5 ดาว")
	}
	comment := strings.TrimSpace(in.Comment)
	if len([]rune(comment)) > maxReviewComment {
		validation.Add("comment", "ความคิดเห็นยาวได้ไม่เกิน 500 ตัวอักษร")
	}
	if validation.Any() {
		return nil, validation
	}

	if _, err := u.reviews.FindByRequest(ctx, request.ID); err == nil {
		validation.Add("requestId", "คุณรีวิวงานนี้แล้ว")
		return nil, validation
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	customerName := ""
	if user, err := u.users.FindByID(ctx, actor.UserID); err == nil {
		customerName = user.FullName
	}

	now := time.Now().UTC()
	review := &domain.ShopReview{
		ShopID:       request.ShopID,
		RequestID:    request.ID,
		CustomerID:   request.CustomerID,
		CustomerName: customerName,
		Rating:       in.Rating,
		Comment:      comment,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := u.reviews.Create(ctx, review); err != nil {
		return nil, err
	}
	if err := u.refreshShopRating(ctx, review.ShopID); err != nil {
		return nil, err
	}
	return review, nil
}

// ListByShop returns the reviews of one shop, newest first.
func (u *ReviewUsecase) ListByShop(ctx context.Context, shopID string, page int64, pageSize int64) ([]domain.ShopReview, int64, error) {
	return u.reviews.ListByShop(ctx, shopID, page, pageSize)
}

// GetByRequest returns the review of one request.
// The customer of the request, the shop that did the job and an admin may read it.
func (u *ReviewUsecase) GetByRequest(ctx context.Context, actor domain.Actor, requestID string) (*domain.ShopReview, error) {
	request, err := u.requests.FindByID(ctx, requestID)
	if err != nil {
		return nil, err
	}

	if request.CustomerID != actor.UserID && !actor.IsAdmin() {
		if actor.Role != domain.RoleShopOwner {
			return nil, domain.ErrForbidden
		}
		user, err := u.users.FindByID(ctx, actor.UserID)
		if err != nil || request.ShopID == "" || user.ShopID != request.ShopID {
			return nil, domain.ErrForbidden
		}
	}
	return u.reviews.FindByRequest(ctx, request.ID)
}

// refreshShopRating writes the average and count that come from the reviews.
func (u *ReviewUsecase) refreshShopRating(ctx context.Context, shopID string) error {
	average, count, err := u.reviews.Summary(ctx, shopID)
	if err != nil {
		return err
	}
	return u.shops.SetRating(ctx, shopID, average, count)
}

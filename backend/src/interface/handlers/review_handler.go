package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// ReviewHandler serves the shop reviews of finished requests.
type ReviewHandler struct {
	reviews  *usecases.ReviewUsecase
	defaults PaginationDefaults
}

// NewReviewHandler builds the handler.
func NewReviewHandler(reviews *usecases.ReviewUsecase, defaults PaginationDefaults) *ReviewHandler {
	return &ReviewHandler{reviews: reviews, defaults: defaults}
}

type reviewCreateRequest struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

type reviewResponse struct {
	ID           string    `json:"id"`
	ShopID       string    `json:"shopId"`
	RequestID    string    `json:"requestId"`
	CustomerID   string    `json:"customerId"`
	CustomerName string    `json:"customerName"`
	Rating       int       `json:"rating"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Create adds the review of one finished request.
func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request reviewCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	review, err := h.reviews.Create(r.Context(), actor, r.PathValue("id"), usecases.ReviewInput{
		Rating:  request.Rating,
		Comment: request.Comment,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReviewResponse(review))
}

// GetByRequest returns the review of one request, or 404 when it has none.
func (h *ReviewHandler) GetByRequest(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	review, err := h.reviews.GetByRequest(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toReviewResponse(review))
}

// ListByShop returns the reviews of one shop. Anyone may read them.
func (h *ReviewHandler) ListByShop(w http.ResponseWriter, r *http.Request) {
	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)

	reviews, total, err := h.reviews.ListByShop(r.Context(), r.PathValue("id"), page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]reviewResponse, 0, len(reviews))
	for i := range reviews {
		items = append(items, toReviewResponse(&reviews[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[reviewResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

func toReviewResponse(review *domain.ShopReview) reviewResponse {
	return reviewResponse{
		ID:           review.ID,
		ShopID:       review.ShopID,
		RequestID:    review.RequestID,
		CustomerID:   review.CustomerID,
		CustomerName: review.CustomerName,
		Rating:       review.Rating,
		Comment:      review.Comment,
		CreatedAt:    review.CreatedAt,
	}
}

package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// QuoteHandler serves the repair quotes of the service requests.
type QuoteHandler struct {
	quotes *usecases.QuoteUsecase
}

// NewQuoteHandler builds the handler.
func NewQuoteHandler(quotes *usecases.QuoteUsecase) *QuoteHandler {
	return &QuoteHandler{quotes: quotes}
}

type quoteItemRequest struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type quoteCreateRequest struct {
	Items []quoteItemRequest `json:"items"`
	Note  string             `json:"note"`
}

type quoteItemResponse struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type quoteResponse struct {
	ID         string              `json:"id"`
	RequestID  string              `json:"requestId"`
	ShopID     string              `json:"shopId"`
	CustomerID string              `json:"customerId"`
	Items      []quoteItemResponse `json:"items"`
	Total      int                 `json:"total"`
	Note       string              `json:"note"`
	Status     string              `json:"status"`
	CreatedAt  time.Time           `json:"createdAt"`
	UpdatedAt  time.Time           `json:"updatedAt"`
}

// Create adds a quote for a request the shop has taken.
func (h *QuoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request quoteCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	input := usecases.QuoteInput{Note: request.Note}
	for _, item := range request.Items {
		input.Items = append(input.Items, usecases.QuoteItemInput{Name: item.Name, Price: item.Price})
	}

	created, err := h.quotes.Create(r.Context(), actor, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toQuoteResponse(created))
}

// List returns the quotes of one request.
func (h *QuoteHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	quotes, err := h.quotes.List(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]quoteResponse, 0, len(quotes))
	for i := range quotes {
		items = append(items, toQuoteResponse(&quotes[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[quoteResponse]{
		Items:      items,
		TotalCount: int64(len(items)),
		Page:       1,
		PageSize:   int64(len(items)),
	})
}

// Approve lets the customer accept a quote.
func (h *QuoteHandler) Approve(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, true)
}

// Reject lets the customer refuse a quote.
func (h *QuoteHandler) Reject(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, false)
}

func (h *QuoteHandler) decide(w http.ResponseWriter, r *http.Request, approve bool) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	requestID := r.PathValue("id")
	quoteID := r.PathValue("quoteId")

	var (
		quote *domain.ServiceQuote
		err   error
	)
	if approve {
		quote, err = h.quotes.Approve(r.Context(), actor, requestID, quoteID)
	} else {
		quote, err = h.quotes.Reject(r.Context(), actor, requestID, quoteID)
	}
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toQuoteResponse(quote))
}

func toQuoteResponse(quote *domain.ServiceQuote) quoteResponse {
	items := make([]quoteItemResponse, 0, len(quote.Items))
	for _, item := range quote.Items {
		items = append(items, quoteItemResponse{Name: item.Name, Price: item.Price})
	}

	return quoteResponse{
		ID:         quote.ID,
		RequestID:  quote.RequestID,
		ShopID:     quote.ShopID,
		CustomerID: quote.CustomerID,
		Items:      items,
		Total:      quote.Total,
		Note:       quote.Note,
		Status:     string(quote.Status),
		CreatedAt:  quote.CreatedAt,
		UpdatedAt:  quote.UpdatedAt,
	}
}

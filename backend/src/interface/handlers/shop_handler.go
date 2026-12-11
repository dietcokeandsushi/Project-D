package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// ShopHandler serves the shop endpoints.
type ShopHandler struct {
	shops    *usecases.ShopUsecase
	defaults PaginationDefaults
}

// NewShopHandler builds the handler.
func NewShopHandler(shops *usecases.ShopUsecase, defaults PaginationDefaults) *ShopHandler {
	return &ShopHandler{shops: shops, defaults: defaults}
}

type shopLocationRequest struct {
	Longitude *float64 `json:"longitude"`
	Latitude  *float64 `json:"latitude"`
}

type shopRequest struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Phone       string               `json:"phone"`
	AddressLine string               `json:"addressLine"`
	SubDistrict string               `json:"subDistrict"`
	District    string               `json:"district"`
	Province    string               `json:"province"`
	Location    *shopLocationRequest `json:"location"`
	Services    []string             `json:"services"`
	IsOpen      bool                 `json:"isOpen"`
	QueueStatus string               `json:"queueStatus"`
}

type shopLocationResponse struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

type shopResponse struct {
	ID            string               `json:"id"`
	OwnerID       string               `json:"ownerId"`
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Phone         string               `json:"phone"`
	AddressLine   string               `json:"addressLine"`
	SubDistrict   string               `json:"subDistrict"`
	District      string               `json:"district"`
	Province      string               `json:"province"`
	Location      shopLocationResponse `json:"location"`
	Services      []string             `json:"services"`
	IsOpen        bool                 `json:"isOpen"`
	QueueStatus   string               `json:"queueStatus"`
	RatingAverage float64              `json:"ratingAverage"`
	RatingCount   int                  `json:"ratingCount"`
	IsVerified    bool                 `json:"isVerified"`
	CreatedAt     time.Time            `json:"createdAt"`
	UpdatedAt     time.Time            `json:"updatedAt"`
}

// List returns shops for everybody.
func (h *ShopHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := domain.ShopFilter{
		Query:       query.Get("q"),
		Province:    query.Get("province"),
		QueueStatus: query.Get("queueStatus"),
	}
	if raw := query.Get("isOpen"); raw == "true" || raw == "false" {
		isOpen := raw == "true"
		filter.IsOpen = &isOpen
	}
	if filter.QueueStatus != "" && !domain.IsValidQueueStatus(domain.QueueStatus(filter.QueueStatus)) {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "queueStatus ต้องเป็น available, busy หรือ full", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	shops, total, err := h.shops.List(r.Context(), filter, page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]shopResponse, 0, len(shops))
	for i := range shops {
		items = append(items, toShopResponse(&shops[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[shopResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// Provinces returns the provinces that have shops, for the app filter.
func (h *ShopHandler) Provinces(w http.ResponseWriter, r *http.Request) {
	provinces, err := h.shops.Provinces(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, struct {
		Items []string `json:"items"`
	}{Items: provinces})
}

// Get returns one shop.
func (h *ShopHandler) Get(w http.ResponseWriter, r *http.Request) {
	shop, err := h.shops.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toShopResponse(shop))
}

// MyShop returns the shop of the logged-in owner. Returns 404 when the owner has no shop yet.
func (h *ShopHandler) MyShop(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	shop, err := h.shops.MyShop(r.Context(), actor)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toShopResponse(shop))
}

// Create adds a shop for the logged-in shop owner.
func (h *ShopHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request shopRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	shop, err := h.shops.Create(r.Context(), actor, toShopInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toShopResponse(shop))
}

// Update changes one shop (admin route).
func (h *ShopHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request shopRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	shop, err := h.shops.Update(r.Context(), actor, r.PathValue("id"), toShopInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toShopResponse(shop))
}

// UpdateMine changes the shop of the logged-in owner.
func (h *ShopHandler) UpdateMine(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request shopRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	shop, err := h.shops.UpdateMine(r.Context(), actor, toShopInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toShopResponse(shop))
}

func toShopInput(request shopRequest) usecases.ShopInput {
	input := usecases.ShopInput{
		Name:        request.Name,
		Description: request.Description,
		Phone:       request.Phone,
		AddressLine: request.AddressLine,
		SubDistrict: request.SubDistrict,
		District:    request.District,
		Province:    request.Province,
		Services:    request.Services,
		IsOpen:      request.IsOpen,
		QueueStatus: request.QueueStatus,
	}

	if request.Location != nil && request.Location.Longitude != nil && request.Location.Latitude != nil {
		input.HasLocation = true
		input.Longitude = *request.Location.Longitude
		input.Latitude = *request.Location.Latitude
	}
	return input
}

func toShopResponse(shop *domain.Shop) shopResponse {
	services := shop.Services
	if services == nil {
		services = []string{}
	}

	return shopResponse{
		ID:          shop.ID,
		OwnerID:     shop.OwnerID,
		Name:        shop.Name,
		Description: shop.Description,
		Phone:       shop.Phone,
		AddressLine: shop.AddressLine,
		SubDistrict: shop.SubDistrict,
		District:    shop.District,
		Province:    shop.Province,
		Location: shopLocationResponse{
			Longitude: shop.Location.Longitude,
			Latitude:  shop.Location.Latitude,
		},
		Services:      services,
		IsOpen:        shop.IsOpen,
		QueueStatus:   string(shop.QueueStatus),
		RatingAverage: shop.RatingAverage,
		RatingCount:   shop.RatingCount,
		IsVerified:    shop.IsVerified,
		CreatedAt:     shop.CreatedAt,
		UpdatedAt:     shop.UpdatedAt,
	}
}

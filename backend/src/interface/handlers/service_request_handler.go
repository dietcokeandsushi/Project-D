package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// ServiceRequestHandler serves the calls for a mobile technician.
type ServiceRequestHandler struct {
	requests *usecases.ServiceRequestUsecase
	defaults PaginationDefaults
}

// NewServiceRequestHandler builds the handler.
func NewServiceRequestHandler(requests *usecases.ServiceRequestUsecase, defaults PaginationDefaults) *ServiceRequestHandler {
	return &ServiceRequestHandler{requests: requests, defaults: defaults}
}

type serviceRequestLocation struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

type serviceRequestCreateRequest struct {
	VehicleID        string                  `json:"vehicleId"`
	VehicleType      string                  `json:"vehicleType"`
	ContactPhone     string                  `json:"contactPhone"`
	Province         string                  `json:"province"`
	AddressLine      string                  `json:"addressLine"`
	Location         *serviceRequestLocation `json:"location"`
	IssueDescription string                  `json:"issueDescription"`
	SymptomIDs       []string                `json:"symptomIds"`
	ServiceCodes     []string                `json:"serviceCodes"`
}

type serviceRequestAcceptRequest struct {
	ShopID string `json:"shopId"`
}

type serviceRequestStatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

type serviceRequestCancelRequest struct {
	Reason string `json:"reason"`
}

type serviceRequestHistoryResponse struct {
	Status  string    `json:"status"`
	Note    string    `json:"note"`
	ActorID string    `json:"actorId"`
	At      time.Time `json:"at"`
}

type serviceRequestResponse struct {
	ID               string                          `json:"id"`
	CustomerID       string                          `json:"customerId"`
	VehicleID        string                          `json:"vehicleId"`
	VehicleType      string                          `json:"vehicleType"`
	ContactPhone     string                          `json:"contactPhone"`
	Province         string                          `json:"province"`
	AddressLine      string                          `json:"addressLine"`
	Location         serviceRequestLocation          `json:"location"`
	HasLocation      bool                            `json:"hasLocation"`
	IssueDescription string                          `json:"issueDescription"`
	SymptomIDs       []string                        `json:"symptomIds"`
	ServiceCodes     []string                        `json:"serviceCodes"`
	Status           string                          `json:"status"`
	ShopID           string                          `json:"shopId"`
	CancelReason     string                          `json:"cancelReason"`
	History          []serviceRequestHistoryResponse `json:"history"`
	CreatedAt        time.Time                       `json:"createdAt"`
	UpdatedAt        time.Time                       `json:"updatedAt"`
}

// Create adds a new request for the logged-in customer.
func (h *ServiceRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequestCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	input := usecases.ServiceRequestInput{
		VehicleID:        request.VehicleID,
		VehicleType:      request.VehicleType,
		ContactPhone:     request.ContactPhone,
		Province:         request.Province,
		AddressLine:      request.AddressLine,
		IssueDescription: request.IssueDescription,
		SymptomIDs:       request.SymptomIDs,
		ServiceCodes:     request.ServiceCodes,
	}
	if request.Location != nil {
		input.HasLocation = true
		input.Longitude = request.Location.Longitude
		input.Latitude = request.Location.Latitude
	}

	created, err := h.requests.Create(r.Context(), actor, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toServiceRequestResponse(created))
}

// Mine returns the requests of the logged-in customer.
func (h *ServiceRequestHandler) Mine(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	requests, total, err := h.requests.Mine(r.Context(), actor, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]serviceRequestResponse, 0, len(requests))
	for i := range requests {
		items = append(items, toServiceRequestResponse(&requests[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[serviceRequestResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// Available returns the pending requests a shop can accept.
func (h *ServiceRequestHandler) Available(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	requests, total, err := h.requests.Available(r.Context(), actor, r.URL.Query().Get("province"), page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]serviceRequestResponse, 0, len(requests))
	for i := range requests {
		items = append(items, toServiceRequestResponse(&requests[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[serviceRequestResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// ShopJobs returns the jobs the shop of the logged-in owner has taken.
func (h *ServiceRequestHandler) ShopJobs(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	requests, total, err := h.requests.ShopJobs(r.Context(), actor, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]serviceRequestResponse, 0, len(requests))
	for i := range requests {
		items = append(items, toServiceRequestResponse(&requests[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[serviceRequestResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// Get returns one request.
func (h *ServiceRequestHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	request, err := h.requests.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceRequestResponse(request))
}

// Accept lets a shop take a pending request.
func (h *ServiceRequestHandler) Accept(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequestAcceptRequest
	if err := decodeJSONOptional(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	accepted, err := h.requests.Accept(r.Context(), actor, r.PathValue("id"), request.ShopID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceRequestResponse(accepted))
}

// ChangeStatus moves a request along the shop workflow.
func (h *ServiceRequestHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequestStatusRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	updated, err := h.requests.ChangeStatus(r.Context(), actor, r.PathValue("id"), request.Status, request.Note)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceRequestResponse(updated))
}

// Cancel lets the customer cancel a request.
func (h *ServiceRequestHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequestCancelRequest
	if err := decodeJSONOptional(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	cancelled, err := h.requests.Cancel(r.Context(), actor, r.PathValue("id"), request.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceRequestResponse(cancelled))
}

func toServiceRequestResponse(request *domain.ServiceRequest) serviceRequestResponse {
	symptomIDs := request.SymptomIDs
	if symptomIDs == nil {
		symptomIDs = []string{}
	}
	serviceCodes := request.ServiceCodes
	if serviceCodes == nil {
		serviceCodes = []string{}
	}
	history := make([]serviceRequestHistoryResponse, 0, len(request.History))
	for _, event := range request.History {
		history = append(history, serviceRequestHistoryResponse{
			Status:  string(event.Status),
			Note:    event.Note,
			ActorID: event.ActorID,
			At:      event.At,
		})
	}

	return serviceRequestResponse{
		ID:               request.ID,
		CustomerID:       request.CustomerID,
		VehicleID:        request.VehicleID,
		VehicleType:      string(request.VehicleType),
		ContactPhone:     request.ContactPhone,
		Province:         request.Province,
		AddressLine:      request.AddressLine,
		Location:         serviceRequestLocation{Longitude: request.Location.Longitude, Latitude: request.Location.Latitude},
		HasLocation:      request.HasLocation,
		IssueDescription: request.IssueDescription,
		SymptomIDs:       symptomIDs,
		ServiceCodes:     serviceCodes,
		Status:           string(request.Status),
		ShopID:           request.ShopID,
		CancelReason:     request.CancelReason,
		History:          history,
		CreatedAt:        request.CreatedAt,
		UpdatedAt:        request.UpdatedAt,
	}
}

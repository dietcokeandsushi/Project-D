package handlers

import (
	"io"
	"net/http"
	"strings"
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

type serviceRequestImageResponse struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	UploadedBy string    `json:"uploadedBy"`
	At         time.Time `json:"at"`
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
	Images           []serviceRequestImageResponse   `json:"images"`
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

// maxImageBytes is the largest photo the API accepts.
const maxImageBytes = 5 << 20 // 5 MB

// UploadImage adds one photo to a request.
func (h *ServiceRequestHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	// Leave room for the multipart headers around the photo.
	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+(1<<20))
	if err := r.ParseMultipartForm(maxImageBytes); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "อ่านไฟล์แนบไม่ได้ หรือไฟล์ใหญ่เกิน 5 MB", nil)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "ไม่พบไฟล์แนบในฟิลด์ file", nil)
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "อ่านไฟล์แนบไม่ได้", nil)
		return
	}
	if len(data) > maxImageBytes {
		writeProblem(w, r, http.StatusUnprocessableEntity, "Validation Failed", "รูปใหญ่เกิน 5 MB", map[string][]string{"file": {"รูปใหญ่เกิน 5 MB"}})
		return
	}

	extension := imageExtension(data)
	if extension == "" {
		writeProblem(w, r, http.StatusUnprocessableEntity, "Validation Failed", "รองรับเฉพาะรูป jpg, png หรือ webp", map[string][]string{"file": {"รองรับเฉพาะรูป jpg, png หรือ webp"}})
		return
	}

	updated, err := h.requests.AttachImage(r.Context(), actor, r.PathValue("id"), data, extension)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceRequestResponse(updated))
}

// imageExtension reads the real file type from the bytes, not from the name.
func imageExtension(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	switch strings.ToLower(strings.Split(http.DetectContentType(data), ";")[0]) {
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/webp":
		return "webp"
	}
	return ""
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
	images := make([]serviceRequestImageResponse, 0, len(request.Images))
	for _, image := range request.Images {
		images = append(images, serviceRequestImageResponse{
			ID:         image.ID,
			URL:        "/uploads/" + image.FileName,
			UploadedBy: image.UploadedBy,
			At:         image.At,
		})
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
		Images:           images,
		CreatedAt:        request.CreatedAt,
		UpdatedAt:        request.UpdatedAt,
	}
}

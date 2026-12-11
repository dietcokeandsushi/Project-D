package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// KnowledgeHandler serves symptoms, causes and the price catalog.
type KnowledgeHandler struct {
	knowledge *usecases.KnowledgeUsecase
	defaults  PaginationDefaults
}

// NewKnowledgeHandler builds the handler.
func NewKnowledgeHandler(knowledge *usecases.KnowledgeUsecase, defaults PaginationDefaults) *KnowledgeHandler {
	return &KnowledgeHandler{knowledge: knowledge, defaults: defaults}
}

type symptomRequest struct {
	Code         string   `json:"code"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Category     string   `json:"category"`
	VehicleTypes []string `json:"vehicleTypes"`
	IsActive     *bool    `json:"isActive"`
}

type symptomResponse struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Category     string    `json:"category"`
	VehicleTypes []string  `json:"vehicleTypes"`
	IsActive     bool      `json:"isActive"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type serviceRequest struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Category        string   `json:"category"`
	VehicleTypes    []string `json:"vehicleTypes"`
	PriceMin        int      `json:"priceMin"`
	PriceMax        int      `json:"priceMax"`
	DurationMinutes int      `json:"durationMinutes"`
	IsActive        *bool    `json:"isActive"`
}

type serviceResponse struct {
	ID              string    `json:"id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Category        string    `json:"category"`
	VehicleTypes    []string  `json:"vehicleTypes"`
	PriceMin        int       `json:"priceMin"`
	PriceMax        int       `json:"priceMax"`
	DurationMinutes int       `json:"durationMinutes"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type causeRequest struct {
	SymptomIDs   []string `json:"symptomIds"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Severity     string   `json:"severity"`
	ServiceCodes []string `json:"serviceCodes"`
}

type causeResponse struct {
	ID           string    `json:"id"`
	SymptomIDs   []string  `json:"symptomIds"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Severity     string    `json:"severity"`
	ServiceCodes []string  `json:"serviceCodes"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// optionalActor returns the logged-in actor when a token was sent.
func optionalActor(r *http.Request) *domain.Actor {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		return nil
	}
	return &actor
}

// ListSymptoms returns the symptom list.
func (h *KnowledgeHandler) ListSymptoms(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	vehicleType := query.Get("vehicleType")
	if vehicleType != "" && !domain.IsValidVehicleType(domain.VehicleType(vehicleType)) {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "vehicleType ต้องเป็น car หรือ motorcycle", nil)
		return
	}

	filter := domain.SymptomFilter{
		VehicleType:     vehicleType,
		Category:        query.Get("category"),
		Query:           query.Get("q"),
		IncludeInactive: query.Get("includeInactive") == "true",
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	symptoms, total, err := h.knowledge.ListSymptoms(r.Context(), optionalActor(r), filter, page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]symptomResponse, 0, len(symptoms))
	for i := range symptoms {
		items = append(items, toSymptomResponse(&symptoms[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[symptomResponse]{Items: items, TotalCount: total, Page: page, PageSize: pageSize})
}

// GetSymptom returns one symptom.
func (h *KnowledgeHandler) GetSymptom(w http.ResponseWriter, r *http.Request) {
	symptom, err := h.knowledge.GetSymptom(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toSymptomResponse(symptom))
}

// CreateSymptom adds a symptom. Admin only.
func (h *KnowledgeHandler) CreateSymptom(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request symptomRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	symptom, err := h.knowledge.CreateSymptom(r.Context(), actor, toSymptomInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSymptomResponse(symptom))
}

// UpdateSymptom changes a symptom. Admin only.
func (h *KnowledgeHandler) UpdateSymptom(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request symptomRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	symptom, err := h.knowledge.UpdateSymptom(r.Context(), actor, r.PathValue("id"), toSymptomInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toSymptomResponse(symptom))
}

// ListServices returns the price catalog.
func (h *KnowledgeHandler) ListServices(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	vehicleType := query.Get("vehicleType")
	if vehicleType != "" && !domain.IsValidVehicleType(domain.VehicleType(vehicleType)) {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", "vehicleType ต้องเป็น car หรือ motorcycle", nil)
		return
	}

	filter := domain.ServiceFilter{
		VehicleType:     vehicleType,
		Category:        query.Get("category"),
		Query:           query.Get("q"),
		IncludeInactive: query.Get("includeInactive") == "true",
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	services, total, err := h.knowledge.ListServices(r.Context(), optionalActor(r), filter, page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]serviceResponse, 0, len(services))
	for i := range services {
		items = append(items, toServiceResponse(&services[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[serviceResponse]{Items: items, TotalCount: total, Page: page, PageSize: pageSize})
}

// GetService returns one catalog item.
func (h *KnowledgeHandler) GetService(w http.ResponseWriter, r *http.Request) {
	service, err := h.knowledge.GetService(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceResponse(service))
}

// CreateService adds a catalog item. Admin only.
func (h *KnowledgeHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	service, err := h.knowledge.CreateService(r.Context(), actor, toServiceInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toServiceResponse(service))
}

// UpdateService changes a catalog item. Admin only.
func (h *KnowledgeHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request serviceRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	service, err := h.knowledge.UpdateService(r.Context(), actor, r.PathValue("id"), toServiceInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toServiceResponse(service))
}

// CreateCause adds a possible cause. Admin only.
func (h *KnowledgeHandler) CreateCause(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request causeRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	cause, err := h.knowledge.CreateCause(r.Context(), actor, toCauseInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toCauseResponse(cause))
}

// UpdateCause changes a possible cause. Admin only.
func (h *KnowledgeHandler) UpdateCause(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request causeRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	cause, err := h.knowledge.UpdateCause(r.Context(), actor, r.PathValue("id"), toCauseInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toCauseResponse(cause))
}

func toSymptomInput(request symptomRequest) usecases.SymptomInput {
	return usecases.SymptomInput{
		Code:         request.Code,
		Title:        request.Title,
		Description:  request.Description,
		Category:     request.Category,
		VehicleTypes: request.VehicleTypes,
		IsActive:     request.IsActive,
	}
}

func toServiceInput(request serviceRequest) usecases.ServiceInput {
	return usecases.ServiceInput{
		Code:            request.Code,
		Name:            request.Name,
		Description:     request.Description,
		Category:        request.Category,
		VehicleTypes:    request.VehicleTypes,
		PriceMin:        request.PriceMin,
		PriceMax:        request.PriceMax,
		DurationMinutes: request.DurationMinutes,
		IsActive:        request.IsActive,
	}
}

func toCauseInput(request causeRequest) usecases.CauseInput {
	return usecases.CauseInput{
		SymptomIDs:   request.SymptomIDs,
		Title:        request.Title,
		Description:  request.Description,
		Severity:     request.Severity,
		ServiceCodes: request.ServiceCodes,
	}
}

func toSymptomResponse(symptom *domain.Symptom) symptomResponse {
	vehicleTypes := []string{}
	for _, vehicleType := range symptom.VehicleTypes {
		vehicleTypes = append(vehicleTypes, string(vehicleType))
	}

	return symptomResponse{
		ID:           symptom.ID,
		Code:         symptom.Code,
		Title:        symptom.Title,
		Description:  symptom.Description,
		Category:     symptom.Category,
		VehicleTypes: vehicleTypes,
		IsActive:     symptom.IsActive,
		CreatedAt:    symptom.CreatedAt,
		UpdatedAt:    symptom.UpdatedAt,
	}
}

func toServiceResponse(service *domain.Service) serviceResponse {
	vehicleTypes := []string{}
	for _, vehicleType := range service.VehicleTypes {
		vehicleTypes = append(vehicleTypes, string(vehicleType))
	}

	return serviceResponse{
		ID:              service.ID,
		Code:            service.Code,
		Name:            service.Name,
		Description:     service.Description,
		Category:        service.Category,
		VehicleTypes:    vehicleTypes,
		PriceMin:        service.PriceMin,
		PriceMax:        service.PriceMax,
		DurationMinutes: service.DurationMinutes,
		IsActive:        service.IsActive,
		CreatedAt:       service.CreatedAt,
		UpdatedAt:       service.UpdatedAt,
	}
}

func toCauseResponse(cause *domain.Cause) causeResponse {
	symptomIDs := cause.SymptomIDs
	if symptomIDs == nil {
		symptomIDs = []string{}
	}
	serviceCodes := cause.ServiceCodes
	if serviceCodes == nil {
		serviceCodes = []string{}
	}

	return causeResponse{
		ID:           cause.ID,
		SymptomIDs:   symptomIDs,
		Title:        cause.Title,
		Description:  cause.Description,
		Severity:     string(cause.Severity),
		ServiceCodes: serviceCodes,
		CreatedAt:    cause.CreatedAt,
		UpdatedAt:    cause.UpdatedAt,
	}
}

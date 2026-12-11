package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// VehicleHandler serves the vehicle endpoints.
type VehicleHandler struct {
	vehicles *usecases.VehicleUsecase
	defaults PaginationDefaults
}

// PaginationDefaults carries the page size settings.
type PaginationDefaults struct {
	PageSize int64
	MaxSize  int64
}

// NewVehicleHandler builds the handler.
func NewVehicleHandler(vehicles *usecases.VehicleUsecase, defaults PaginationDefaults) *VehicleHandler {
	return &VehicleHandler{vehicles: vehicles, defaults: defaults}
}

type vehicleRequest struct {
	VehicleType    string `json:"vehicleType"`
	Brand          string `json:"brand"`
	Model          string `json:"model"`
	Year           int    `json:"year"`
	PlateNumber    string `json:"plateNumber"`
	CurrentMileage int    `json:"currentMileage"`
}

type vehicleResponse struct {
	ID             string    `json:"id"`
	OwnerID        string    `json:"ownerId"`
	VehicleType    string    `json:"vehicleType"`
	Brand          string    `json:"brand"`
	Model          string    `json:"model"`
	Year           int       `json:"year"`
	PlateNumber    string    `json:"plateNumber"`
	CurrentMileage int       `json:"currentMileage"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// List returns the vehicles of the logged-in user.
func (h *VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	vehicles, total, err := h.vehicles.List(r.Context(), actor, page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]vehicleResponse, 0, len(vehicles))
	for i := range vehicles {
		items = append(items, toVehicleResponse(&vehicles[i]))
	}
	writeJSON(w, http.StatusOK, PagedResult[vehicleResponse]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// Get returns one vehicle.
func (h *VehicleHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	vehicle, err := h.vehicles.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toVehicleResponse(vehicle))
}

// Create adds a vehicle.
func (h *VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request vehicleRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	vehicle, err := h.vehicles.Create(r.Context(), actor, toVehicleInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toVehicleResponse(vehicle))
}

// Update changes one vehicle.
func (h *VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	var request vehicleRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	vehicle, err := h.vehicles.Update(r.Context(), actor, r.PathValue("id"), toVehicleInput(request))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toVehicleResponse(vehicle))
}

// Delete removes one vehicle.
func (h *VehicleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	if err := h.vehicles.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toVehicleInput(request vehicleRequest) usecases.VehicleInput {
	return usecases.VehicleInput{
		VehicleType:    request.VehicleType,
		Brand:          request.Brand,
		Model:          request.Model,
		Year:           request.Year,
		PlateNumber:    request.PlateNumber,
		CurrentMileage: request.CurrentMileage,
	}
}

func toVehicleResponse(vehicle *domain.Vehicle) vehicleResponse {
	return vehicleResponse{
		ID:             vehicle.ID,
		OwnerID:        vehicle.OwnerID,
		VehicleType:    string(vehicle.VehicleType),
		Brand:          vehicle.Brand,
		Model:          vehicle.Model,
		Year:           vehicle.Year,
		PlateNumber:    vehicle.PlateNumber,
		CurrentMileage: vehicle.CurrentMileage,
		CreatedAt:      vehicle.CreatedAt,
		UpdatedAt:      vehicle.UpdatedAt,
	}
}

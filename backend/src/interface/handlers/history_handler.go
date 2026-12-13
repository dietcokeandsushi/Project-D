package handlers

import (
	"net/http"
	"time"

	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/usecases"
)

// HistoryHandler serves the repair history and the maintenance reminders.
type HistoryHandler struct {
	history  *usecases.HistoryUsecase
	defaults PaginationDefaults
}

// NewHistoryHandler builds the handler.
func NewHistoryHandler(history *usecases.HistoryUsecase, defaults PaginationDefaults) *HistoryHandler {
	return &HistoryHandler{history: history, defaults: defaults}
}

type repairHistoryResponse struct {
	RequestID        string    `json:"requestId"`
	VehicleID        string    `json:"vehicleId"`
	VehicleType      string    `json:"vehicleType"`
	ShopID           string    `json:"shopId"`
	ShopName         string    `json:"shopName"`
	Province         string    `json:"province"`
	IssueDescription string    `json:"issueDescription"`
	ServiceCodes     []string  `json:"serviceCodes"`
	CompletedAt      time.Time `json:"completedAt"`
	Total            int       `json:"total"`
	HasTotal         bool      `json:"hasTotal"`
	Rating           int       `json:"rating"`
	ReviewComment    string    `json:"reviewComment"`
}

type maintenanceReminderResponse struct {
	VehicleID    string     `json:"vehicleId"`
	VehicleLabel string     `json:"vehicleLabel"`
	Code         string     `json:"code"`
	Title        string     `json:"title"`
	LastDoneAt   *time.Time `json:"lastDoneAt"`
	DueAt        *time.Time `json:"dueAt"`
	Status       string     `json:"status"`
	DaysLeft     int        `json:"daysLeft"`
}

type reminderListResponse struct {
	Items      []maintenanceReminderResponse `json:"items"`
	TotalCount int64                         `json:"totalCount"`
}

// List returns the finished jobs of the logged-in customer.
func (h *HistoryHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	page, pageSize := pagination(r, h.defaults.PageSize, h.defaults.MaxSize)
	vehicleID := r.URL.Query().Get("vehicleId")

	items, total, err := h.history.List(r.Context(), actor, vehicleID, page, pageSize)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	response := make([]repairHistoryResponse, 0, len(items))
	for _, item := range items {
		response = append(response, repairHistoryResponse{
			RequestID:        item.RequestID,
			VehicleID:        item.VehicleID,
			VehicleType:      string(item.VehicleType),
			ShopID:           item.ShopID,
			ShopName:         item.ShopName,
			Province:         item.Province,
			IssueDescription: item.IssueDescription,
			ServiceCodes:     item.ServiceCodes,
			CompletedAt:      item.CompletedAt,
			Total:            item.Total,
			HasTotal:         item.HasTotal,
			Rating:           item.Rating,
			ReviewComment:    item.ReviewComment,
		})
	}

	writeJSON(w, http.StatusOK, PagedResult[repairHistoryResponse]{
		Items:      response,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	})
}

// Reminders returns the next maintenance jobs of the customer vehicles.
func (h *HistoryHandler) Reminders(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFrom(r.Context())
	if !ok {
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "ต้องเข้าสู่ระบบก่อน", nil)
		return
	}

	reminders, err := h.history.Reminders(r.Context(), actor)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]maintenanceReminderResponse, 0, len(reminders))
	for _, reminder := range reminders {
		items = append(items, maintenanceReminderResponse{
			VehicleID:    reminder.VehicleID,
			VehicleLabel: reminder.VehicleLabel,
			Code:         reminder.Code,
			Title:        reminder.Title,
			LastDoneAt:   reminder.LastDoneAt,
			DueAt:        reminder.DueAt,
			Status:       string(reminder.Status),
			DaysLeft:     reminder.DaysLeft,
		})
	}

	writeJSON(w, http.StatusOK, reminderListResponse{
		Items:      items,
		TotalCount: int64(len(items)),
	})
}

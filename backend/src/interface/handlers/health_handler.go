package handlers

import (
	"context"
	"net/http"
	"time"
)

// HealthChecker reports whether the database answers.
type HealthChecker interface {
	Ping(ctx context.Context) error
}

// HealthHandler serves the health check.
type HealthHandler struct {
	database HealthChecker
}

// NewHealthHandler builds the handler.
func NewHealthHandler(database HealthChecker) *HealthHandler {
	return &HealthHandler{database: database}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Health checks the API and the database.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.database.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "degraded", Database: "down"})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Database: "up"})
}

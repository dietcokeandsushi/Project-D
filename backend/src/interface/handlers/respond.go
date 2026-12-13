package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
)

const maxBodyBytes = 1 << 20 // 1 MB

// ProblemDetails is the RFC 7807 error body.
type ProblemDetails struct {
	Type          string              `json:"type"`
	Title         string              `json:"title"`
	Status        int                 `json:"status"`
	Detail        string              `json:"detail"`
	CorrelationID string              `json:"correlationId"`
	Errors        map[string][]string `json:"errors,omitempty"`
}

// PagedResult is the standard list response.
type PagedResult[T any] struct {
	Items      []T   `json:"items"`
	TotalCount int64 `json:"totalCount"`
	Page       int64 `json:"page"`
	PageSize   int64 `json:"pageSize"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("json_encode_failed", "error", err)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("ข้อมูลที่ส่งมาไม่ถูกต้อง")
	}
	return nil
}

// decodeJSONOptional is like decodeJSON, but an empty body is allowed.
func decodeJSONOptional(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return errors.New("ข้อมูลที่ส่งมาไม่ถูกต้อง")
	}
	return nil
}

// writeProblem sends an RFC 7807 error body.
func writeProblem(w http.ResponseWriter, r *http.Request, status int, title string, detail string, fields map[string][]string) {
	payload := ProblemDetails{
		Type:          "https://httpstatuses.com/" + strconv.Itoa(status),
		Title:         title,
		Status:        status,
		Detail:        detail,
		CorrelationID: middleware.CorrelationIDFrom(r.Context()),
		Errors:        fields,
	}

	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeDomainError maps a usecase error to the right HTTP answer.
func writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *domain.ValidationError
	if errors.As(err, &validation) {
		writeProblem(w, r, http.StatusUnprocessableEntity, "Validation Failed", "ข้อมูลไม่ถูกต้อง กรุณาตรวจสอบอีกครั้ง", validation.Fields)
		return
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeProblem(w, r, http.StatusNotFound, "Not Found", "ไม่พบข้อมูลที่ต้องการ", nil)
	case errors.Is(err, domain.ErrEmailTaken):
		writeProblem(w, r, http.StatusConflict, "Conflict", "อีเมลนี้ถูกใช้งานแล้ว", map[string][]string{"email": {"อีเมลนี้ถูกใช้งานแล้ว"}})
	case errors.Is(err, domain.ErrCodeTaken):
		writeProblem(w, r, http.StatusConflict, "Conflict", "รหัสนี้ถูกใช้งานแล้ว", map[string][]string{"code": {"รหัสนี้ถูกใช้งานแล้ว"}})
	case errors.Is(err, domain.ErrReviewTaken):
		writeProblem(w, r, http.StatusConflict, "Conflict", "คุณรีวิวงานนี้แล้ว", map[string][]string{"requestId": {"คุณรีวิวงานนี้แล้ว"}})
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeProblem(w, r, http.StatusUnauthorized, "Unauthorized", "อีเมลหรือรหัสผ่านไม่ถูกต้อง", nil)
	case errors.Is(err, domain.ErrShopMissing):
		writeProblem(w, r, http.StatusNotFound, "Not Found", "ยังไม่มีร้านของบัญชีนี้ กรุณาสร้างร้านก่อน", nil)
	case errors.Is(err, domain.ErrForbidden):
		writeProblem(w, r, http.StatusForbidden, "Forbidden", "คุณไม่มีสิทธิ์ทำรายการนี้", nil)
	default:
		slog.Error("usecase_failed", "error", err, "correlationId", middleware.CorrelationIDFrom(r.Context()))
		writeProblem(w, r, http.StatusInternalServerError, "Internal Server Error", "ระบบขัดข้อง กรุณาลองใหม่อีกครั้ง", nil)
	}
}

// pagination reads page and pageSize from the query string.
func pagination(r *http.Request, defaultSize int64, maxSize int64) (int64, int64) {
	page := parseIntQuery(r, "page", 1)
	if page < 1 {
		page = 1
	}

	pageSize := parseIntQuery(r, "pageSize", defaultSize)
	if pageSize < 1 {
		pageSize = defaultSize
	}
	if pageSize > maxSize {
		pageSize = maxSize
	}
	return page, pageSize
}

func parseIntQuery(r *http.Request, key string, fallback int64) int64 {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fallback
	}
	return value
}

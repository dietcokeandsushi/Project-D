package usecases

import (
	"context"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

// KnowledgeUsecase reads and edits the symptom knowledge base and the price catalog.
type KnowledgeUsecase struct {
	symptoms domain.SymptomRepository
	causes   domain.CauseRepository
	services domain.ServiceRepository
}

// NewKnowledgeUsecase builds the usecase.
func NewKnowledgeUsecase(symptoms domain.SymptomRepository, causes domain.CauseRepository, services domain.ServiceRepository) *KnowledgeUsecase {
	return &KnowledgeUsecase{symptoms: symptoms, causes: causes, services: services}
}

// SymptomInput is the editable data of a symptom.
type SymptomInput struct {
	Code         string
	Title        string
	Description  string
	Category     string
	VehicleTypes []string
	IsActive     *bool
}

// ServiceInput is the editable data of a price catalog item.
type ServiceInput struct {
	Code            string
	Name            string
	Description     string
	Category        string
	VehicleTypes    []string
	PriceMin        int
	PriceMax        int
	DurationMinutes int
	IsActive        *bool
}

// CauseInput is the editable data of a possible cause.
type CauseInput struct {
	SymptomIDs   []string
	Title        string
	Description  string
	Severity     string
	ServiceCodes []string
}

// ListSymptoms returns the symptom list. Only admins see inactive items.
func (u *KnowledgeUsecase) ListSymptoms(ctx context.Context, actor *domain.Actor, filter domain.SymptomFilter, page int64, pageSize int64) ([]domain.Symptom, int64, error) {
	if actor == nil || !actor.IsAdmin() {
		filter.IncludeInactive = false
	}
	return u.symptoms.List(ctx, filter, page, pageSize)
}

// GetSymptom returns one active symptom.
func (u *KnowledgeUsecase) GetSymptom(ctx context.Context, id string) (*domain.Symptom, error) {
	symptom, err := u.symptoms.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !symptom.IsActive {
		return nil, domain.ErrNotFound
	}
	return symptom, nil
}

// ListServices returns the price catalog. Only admins see inactive items.
func (u *KnowledgeUsecase) ListServices(ctx context.Context, actor *domain.Actor, filter domain.ServiceFilter, page int64, pageSize int64) ([]domain.Service, int64, error) {
	if actor == nil || !actor.IsAdmin() {
		filter.IncludeInactive = false
	}
	return u.services.List(ctx, filter, page, pageSize)
}

// GetService returns one active catalog item.
func (u *KnowledgeUsecase) GetService(ctx context.Context, id string) (*domain.Service, error) {
	service, err := u.services.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !service.IsActive {
		return nil, domain.ErrNotFound
	}
	return service, nil
}

// CreateSymptom adds a symptom. Admin only.
func (u *KnowledgeUsecase) CreateSymptom(ctx context.Context, actor domain.Actor, in SymptomInput) (*domain.Symptom, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	if validation := validateSymptom(in); validation.Any() {
		return nil, validation
	}

	now := time.Now().UTC()
	symptom := &domain.Symptom{
		Code:         strings.ToUpper(strings.TrimSpace(in.Code)),
		Title:        strings.TrimSpace(in.Title),
		Description:  strings.TrimSpace(in.Description),
		Category:     strings.TrimSpace(in.Category),
		VehicleTypes: toVehicleTypes(in.VehicleTypes),
		IsActive:     boolOr(in.IsActive, true),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := u.symptoms.Create(ctx, symptom); err != nil {
		return nil, err
	}
	return symptom, nil
}

// UpdateSymptom changes a symptom. Admin only.
func (u *KnowledgeUsecase) UpdateSymptom(ctx context.Context, actor domain.Actor, id string, in SymptomInput) (*domain.Symptom, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	if validation := validateSymptom(in); validation.Any() {
		return nil, validation
	}

	symptom, err := u.symptoms.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	symptom.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	symptom.Title = strings.TrimSpace(in.Title)
	symptom.Description = strings.TrimSpace(in.Description)
	symptom.Category = strings.TrimSpace(in.Category)
	symptom.VehicleTypes = toVehicleTypes(in.VehicleTypes)
	symptom.IsActive = boolOr(in.IsActive, symptom.IsActive)
	symptom.UpdatedAt = time.Now().UTC()

	if err := u.symptoms.Update(ctx, symptom); err != nil {
		return nil, err
	}
	return symptom, nil
}

// CreateService adds a price catalog item. Admin only.
func (u *KnowledgeUsecase) CreateService(ctx context.Context, actor domain.Actor, in ServiceInput) (*domain.Service, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	if validation := validateService(in); validation.Any() {
		return nil, validation
	}

	now := time.Now().UTC()
	service := &domain.Service{
		Code:            strings.ToUpper(strings.TrimSpace(in.Code)),
		Name:            strings.TrimSpace(in.Name),
		Description:     strings.TrimSpace(in.Description),
		Category:        strings.TrimSpace(in.Category),
		VehicleTypes:    toVehicleTypes(in.VehicleTypes),
		PriceMin:        in.PriceMin,
		PriceMax:        in.PriceMax,
		DurationMinutes: in.DurationMinutes,
		IsActive:        boolOr(in.IsActive, true),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := u.services.Create(ctx, service); err != nil {
		return nil, err
	}
	return service, nil
}

// UpdateService changes a price catalog item. Admin only.
func (u *KnowledgeUsecase) UpdateService(ctx context.Context, actor domain.Actor, id string, in ServiceInput) (*domain.Service, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	if validation := validateService(in); validation.Any() {
		return nil, validation
	}

	service, err := u.services.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	service.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	service.Name = strings.TrimSpace(in.Name)
	service.Description = strings.TrimSpace(in.Description)
	service.Category = strings.TrimSpace(in.Category)
	service.VehicleTypes = toVehicleTypes(in.VehicleTypes)
	service.PriceMin = in.PriceMin
	service.PriceMax = in.PriceMax
	service.DurationMinutes = in.DurationMinutes
	service.IsActive = boolOr(in.IsActive, service.IsActive)
	service.UpdatedAt = time.Now().UTC()

	if err := u.services.Update(ctx, service); err != nil {
		return nil, err
	}
	return service, nil
}

// CreateCause adds a possible cause. Admin only.
func (u *KnowledgeUsecase) CreateCause(ctx context.Context, actor domain.Actor, in CauseInput) (*domain.Cause, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	north, err := u.validateCause(ctx, in)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	cause := &domain.Cause{
		SymptomIDs:   north,
		Title:        strings.TrimSpace(in.Title),
		Description:  strings.TrimSpace(in.Description),
		Severity:     domain.Severity(strings.TrimSpace(in.Severity)),
		ServiceCodes: cleanList(in.ServiceCodes),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := u.causes.Create(ctx, cause); err != nil {
		return nil, err
	}
	return cause, nil
}

// UpdateCause changes a possible cause. Admin only.
func (u *KnowledgeUsecase) UpdateCause(ctx context.Context, actor domain.Actor, id string, in CauseInput) (*domain.Cause, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	symptomIDs, err := u.validateCause(ctx, in)
	if err != nil {
		return nil, err
	}

	target, err := u.causes.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	target.SymptomIDs = symptomIDs
	target.Title = strings.TrimSpace(in.Title)
	target.Description = strings.TrimSpace(in.Description)
	target.Severity = domain.Severity(strings.TrimSpace(in.Severity))
	target.ServiceCodes = cleanList(in.ServiceCodes)
	target.UpdatedAt = time.Now().UTC()

	if err := u.causes.Update(ctx, target); err != nil {
		return nil, err
	}
	return target, nil
}

// validateCause checks the cause fields and returns the symptom IDs in the right format.
func (u *KnowledgeUsecase) validateCause(ctx context.Context, in CauseInput) ([]string, error) {
	validation := domain.NewValidationError()

	if strings.TrimSpace(in.Title) == "" {
		validation.Add("title", "กรุณากรอกชื่อสาเหตุที่เป็นไปได้")
	}
	if !domain.IsValidSeverity(domain.Severity(strings.TrimSpace(in.Severity))) {
		validation.Add("severity", "severity ต้องเป็น low, medium, high หรือ critical")
	}
	if len(cleanList(in.SymptomIDs)) == 0 {
		validation.Add("symptomIds", "ต้องเลือกอาการอย่างน้อย 1 อย่าง")
	}
	if validation.Any() {
		return nil, validation
	}

	symptomIDs := cleanList(in.SymptomIDs)
	symptoms, err := u.symptoms.FindByIDs(ctx, symptomIDs)
	if err != nil {
		return nil, err
	}
	if len(symptoms) != len(symptomIDs) {
		validation.Add("symptomIds", "ไม่พบอาการที่เลือก")
		return nil, validation
	}

	codes := cleanList(in.ServiceCodes)
	if len(codes) > 0 {
		services, err := u.services.FindByCodes(ctx, codes)
		if err != nil {
			return nil, err
		}
		if len(services) != len(codes) {
			validation.Add("serviceCodes", "ไม่พบบริการที่เลือก")
			return nil, validation
		}
	}
	return symptomIDs, nil
}

func validateSymptom(in SymptomInput) *domain.ValidationError {
	validation := domain.NewValidationError()

	if strings.TrimSpace(in.Code) == "" {
		validation.Add("code", "กรุณากรอกรหัสอาการ")
	}
	if strings.TrimSpace(in.Title) == "" {
		validation.Add("title", "กรุณากรอกชื่ออาการ")
	}
	if strings.TrimSpace(in.Category) == "" {
		validation.Add("category", "กรุณาระบุหมวดของอาการ")
	}
	if len(toVehicleTypes(in.VehicleTypes)) == 0 {
		validation.Add("vehicleTypes", "ต้องเลือกอย่างน้อย 1 ประเภท (car, motorcycle)")
	}
	if !areValidVehicleTypes(in.VehicleTypes) {
		validation.Add("vehicleTypes", "vehicleTypes ต้องเป็น car หรือ motorcycle")
	}
	return validation
}

func validateService(in ServiceInput) *domain.ValidationError {
	validation := domain.NewValidationError()

	if strings.TrimSpace(in.Code) == "" {
		validation.Add("code", "กรุณากรอกรหัสบริการ")
	}
	if strings.TrimSpace(in.Name) == "" {
		validation.Add("name", "กรุณากรอกชื่อบริการ")
	}
	if strings.TrimSpace(in.Category) == "" {
		validation.Add("category", "กรุณาระบุหมวดของบริการ")
	}
	if !areValidVehicleTypes(in.VehicleTypes) {
		validation.Add("vehicleTypes", "vehicleTypes ต้องเป็น car หรือ motorcycle")
	}
	if in.PriceMin < 0 || in.PriceMax < 0 {
		validation.Add("priceMin", "ราคาต้องไม่ติดลบ")
	}
	if in.PriceMax < in.PriceMin {
		validation.Add("priceMax", "ราคาสูงสุดต้องไม่น้อยกว่าราคาต่ำสุด")
	}
	if in.DurationMinutes < 0 {
		validation.Add("durationMinutes", "ระยะเวลาต้องไม่ติดลบ")
	}
	return validation
}

func areValidVehicleTypes(values []string) bool {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if !domain.IsValidVehicleType(domain.VehicleType(trimmed)) {
			return false
		}
	}
	return true
}

func toVehicleTypes(values []string) []domain.VehicleType {
	result := []domain.VehicleType{}
	for _, value := range cleanList(values) {
		result = append(result, domain.VehicleType(strings.TrimSpace(value)))
	}
	return result
}

func boolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

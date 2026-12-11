package usecases

import (
	"context"
	"strings"

	"vehicleassist/src/domain"
)

// maxEstimateServices is the number of services one estimate can include.
const maxEstimateServices = 15

// EstimateDisclaimer is shown with every estimate.
const EstimateDisclaimer = "ราคานี้เป็นราคากลางประเมินจากฐานข้อมูลของระบบ ราคาจริงอาจต่างกันตามอู่และสภาพรถ"

// EstimateUsecase calculates a price range for selected repair services.
type EstimateUsecase struct {
	services domain.ServiceRepository
}

// NewEstimateUsecase builds the usecase.
func NewEstimateUsecase(services domain.ServiceRepository) *EstimateUsecase {
	return &EstimateUsecase{services: services}
}

// EstimateInput is the request of the price estimate.
type EstimateInput struct {
	VehicleType  string
	ServiceCodes []string
}

// EstimatedItem is one service with its price range.
type EstimatedItem struct {
	ID              string
	Code            string
	Name            string
	PriceMin        int
	PriceMax        int
	DurationMinutes int
}

// EstimateResult is the answer of the price estimate.
type EstimateResult struct {
	VehicleType string
	Items       []EstimatedItem
	TotalMin    int
	TotalMax    int
	Currency    string
	Disclaimer  string
}

// Estimate returns the price range of the selected services.
func (u *EstimateUsecase) Estimate(ctx context.Context, in EstimateInput) (*EstimateResult, error) {
	validation := domain.NewValidationError()

	vehicleType := strings.TrimSpace(in.VehicleType)
	codes := uniqueStrings(in.ServiceCodes)

	if !domain.IsValidVehicleType(domain.VehicleType(vehicleType)) {
		validation.Add("vehicleType", "vehicleType ต้องเป็น car หรือ motorcycle")
	}
	if len(codes) == 0 {
		validation.Add("serviceCodes", "เลือกบริการอย่างน้อย 1 รายการ")
	}
	if len(codes) > maxEstimateServices {
		validation.Add("serviceCodes", "เลือกบริการได้ไม่เกิน 15 รายการ")
	}
	if validation.Any() {
		return nil, validation
	}

	services, err := u.services.FindByCodes(ctx, codes)
	if err != nil {
		return nil, err
	}

	byCode := map[string]domain.Service{}
	for _, service := range services {
		byCode[service.Code] = service
	}

	items := []EstimatedItem{}
	totalMin := 0
	totalMax := 0
	missing := []string{}
	notSupported := []string{}

	for _, code := range codes {
		service, ok := byCode[code]
		if !ok || !service.IsActive {
			missing = append(missing, code)
			continue
		}
		if !supportsVehicleType(service.VehicleTypes, vehicleType) {
			notSupported = append(notSupported, code)
			continue
		}

		items = append(items, EstimatedItem{
			ID:              service.ID,
			Code:            service.Code,
			Name:            service.Name,
			PriceMin:        service.PriceMin,
			PriceMax:        service.PriceMax,
			DurationMinutes: service.DurationMinutes,
		})
		totalMin += service.PriceMin
		totalMax += service.PriceMax
	}

	if len(missing) > 0 {
		validation.Add("serviceCodes", "ไม่พบบริการ: "+strings.Join(missing, ", "))
	}
	if len(notSupported) > 0 {
		validation.Add("serviceCodes", "บริการนี้ไม่รองรับรถประเภทที่เลือก: "+strings.Join(notSupported, ", "))
	}
	if validation.Any() {
		return nil, validation
	}

	return &EstimateResult{
		VehicleType: vehicleType,
		Items:       items,
		TotalMin:    totalMin,
		TotalMax:    totalMax,
		Currency:    "THB",
		Disclaimer:  EstimateDisclaimer,
	}, nil
}

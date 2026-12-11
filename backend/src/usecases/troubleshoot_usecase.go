package usecases

import (
	"context"
	"sort"
	"strings"

	"vehicleassist/src/domain"
)

// DiagnoseDisclaimer is shown with every result.
const DiagnoseDisclaimer = "ผลนี้เป็นการประเมินเบื้องต้นจากอาการที่เลือก ไม่ใช่การวินิจฉัยโดยช่าง หากอาการรุนแรงหรือไม่แน่ใจ ควรให้ช่างตรวจสอบก่อนขับรถ"

// maxDiagnoseSymptoms is the number of symptoms one request can send.
const maxDiagnoseSymptoms = 5

// maxRecommendedShops is the number of shops returned with a result.
const maxRecommendedShops = 5

// TroubleshootUsecase turns selected symptoms into possible causes and shops.
type TroubleshootUsecase struct {
	symptoms domain.SymptomRepository
	causes   domain.CauseRepository
	services domain.ServiceRepository
	shops    domain.ShopRepository
}

// NewTroubleshootUsecase builds the usecase.
func NewTroubleshootUsecase(symptoms domain.SymptomRepository, causes domain.CauseRepository, services domain.ServiceRepository, shops domain.ShopRepository) *TroubleshootUsecase {
	return &TroubleshootUsecase{symptoms: symptoms, causes: causes, services: services, shops: shops}
}

// DiagnoseInput is the request of the symptom analysis.
type DiagnoseInput struct {
	SymptomIDs  []string
	VehicleType string
	Province    string
}

// CauseService is a repair service with its price range.
type CauseService struct {
	Code     string
	Name     string
	PriceMin int
	PriceMax int
}

// DiagnosedCause is one possible cause with the services that fix it.
type DiagnosedCause struct {
	ID          string
	Title       string
	Description string
	Severity    string
	Services    []CauseService
}

// DiagnoseResult is the answer of the symptom analysis.
type DiagnoseResult struct {
	Symptoms   []domain.Symptom
	Causes     []DiagnosedCause
	Shops      []domain.Shop
	Disclaimer string
}

// Diagnose finds possible causes and shops for the selected symptoms.
func (u *TroubleshootUsecase) Diagnose(ctx context.Context, in DiagnoseInput) (*DiagnoseResult, error) {
	validation := domain.NewValidationError()

	symptomIDs := cleanList(in.SymptomIDs)
	vehicleType := strings.TrimSpace(in.VehicleType)

	if len(symptomIDs) == 0 {
		validation.Add("symptomIds", "เลือกอาการอย่างน้อย 1 อย่าง")
	}
	if len(symptomIDs) > maxDiagnoseSymptoms {
		validation.Add("symptomIds", "เลือกอาการได้ไม่เกิน 5 อย่าง")
	}
	if !domain.IsValidVehicleType(domain.VehicleType(vehicleType)) {
		validation.Add("vehicleType", "vehicleType ต้องเป็น car หรือ motorcycle")
	}
	if validation.Any() {
		return nil, validation
	}

	symptoms, err := u.symptoms.FindByIDs(ctx, symptomIDs)
	if err != nil {
		return nil, err
	}

	activeSymptoms := []domain.Symptom{}
	for _, symptom := range symptoms {
		if !symptom.IsActive {
			continue
		}
		if !supportsVehicleType(symptom.VehicleTypes, vehicleType) {
			continue
		}
		activeSymptoms = append(activeSymptoms, symptom)
	}
	if len(activeSymptoms) == 0 {
		validation.Add("symptomIds", "ไม่พบอาการที่เลือก หรืออาการนี้ไม่ตรงกับประเภทรถ")
		return nil, validation
	}

	causes, err := u.causes.FindBySymptomIDs(ctx, symptomIDs)
	if err != nil {
		return nil, err
	}

	serviceCodes := []string{}
	for _, cause := range causes {
		serviceCodes = append(serviceCodes, cause.ServiceCodes...)
	}
	serviceCodes = uniqueStrings(serviceCodes)

	services, err := u.services.FindByCodes(ctx, serviceCodes)
	if err != nil {
		return nil, err
	}

	priceByCode := map[string]domain.Service{}
	for _, service := range services {
		if !service.IsActive {
			continue
		}
		if !supportsVehicleType(service.VehicleTypes, vehicleType) {
			continue
		}
		priceByCode[service.Code] = service
	}

	diagnosedCauses := []DiagnosedCause{}
	serviceNames := []string{}
	for _, cause := range causes {
		items := []CauseService{}
		for _, code := range cause.ServiceCodes {
			service, ok := priceByCode[code]
			if !ok {
				continue
			}
			items = append(items, CauseService{
				Code:     service.Code,
				Name:     service.Name,
				PriceMin: service.PriceMin,
				PriceMax: service.PriceMax,
			})
			serviceNames = append(serviceNames, service.Name)
		}

		diagnosedCauses = append(diagnosedCauses, DiagnosedCause{
			ID:          cause.ID,
			Title:       cause.Title,
			Description: cause.Description,
			Severity:    string(cause.Severity),
			Services:    items,
		})
	}

	shops, err := u.recommendShops(ctx, strings.TrimSpace(in.Province), uniqueStrings(serviceNames))
	if err != nil {
		return nil, err
	}

	return &DiagnoseResult{
		Symptoms:   activeSymptoms,
		Causes:     diagnosedCauses,
		Shops:      shops,
		Disclaimer: DiagnoseDisclaimer,
	}, nil
}

// recommendShops picks open shops that offer the needed services first.
func (u *TroubleshootUsecase) recommendShops(ctx context.Context, province string, serviceNames []string) ([]domain.Shop, error) {
	isOpen := true
	filter := domain.ShopFilter{IsOpen: &isOpen, Province: province}

	shops, _, err := u.shops.List(ctx, filter, 1, 50)
	if err != nil {
		return nil, err
	}

	type scoredShop struct {
		shop  domain.Shop
		score int
	}

	scored := []scoredShop{}
	for _, shop := range shops {
		score := countMatches(shop.Services, serviceNames)
		scored = append(scored, scoredShop{shop: shop, score: score})
	}

	sort.SliceStable(scored, func(i int, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return scored[i].shop.RatingAverage > scored[j].shop.RatingAverage
	})

	result := []domain.Shop{}
	for _, item := range scored {
		if len(result) == maxRecommendedShops {
			break
		}
		result = append(result, item.shop)
	}
	return result, nil
}

// countMatches counts how many shop services match a needed service name.
func countMatches(shopServices []string, needed []string) int {
	score := 0
	for _, shopService := range shopServices {
		shopLower := strings.ToLower(strings.TrimSpace(shopService))
		for _, neededService := range needed {
			neededLower := strings.ToLower(strings.TrimSpace(neededService))
			if shopLower == neededLower || strings.Contains(shopLower, neededLower) || strings.Contains(neededLower, shopLower) {
				score++
				break
			}
		}
	}
	return score
}

func supportsVehicleType(vehicleTypes []domain.VehicleType, vehicleType string) bool {
	if len(vehicleTypes) == 0 {
		return true
	}
	for _, item := range vehicleTypes {
		if string(item) == vehicleType {
			return true
		}
	}
	return false
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		result = append(result, trimmed)
	}
	return result
}

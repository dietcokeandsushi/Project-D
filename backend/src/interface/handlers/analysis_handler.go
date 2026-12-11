package handlers

import (
	"net/http"

	"vehicleassist/src/usecases"
)

// AnalysisHandler serves the symptom analysis and the price estimate.
type AnalysisHandler struct {
	troubleshoot *usecases.TroubleshootUsecase
	estimate     *usecases.EstimateUsecase
}

// NewAnalysisHandler builds the handler.
func NewAnalysisHandler(troubleshoot *usecases.TroubleshootUsecase, estimate *usecases.EstimateUsecase) *AnalysisHandler {
	return &AnalysisHandler{troubleshoot: troubleshoot, estimate: estimate}
}

type diagnoseRequest struct {
	SymptomIDs  []string `json:"symptomIds"`
	VehicleType string   `json:"vehicleType"`
	Province    string   `json:"province"`
}

type causeServiceResponse struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	PriceMin int    `json:"priceMin"`
	PriceMax int    `json:"priceMax"`
}

type diagnosedCauseResponse struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Severity    string                 `json:"severity"`
	Services    []causeServiceResponse `json:"services"`
}

type diagnoseResponse struct {
	Symptoms   []symptomResponse        `json:"symptoms"`
	Causes     []diagnosedCauseResponse `json:"causes"`
	Shops      []shopResponse           `json:"shops"`
	Disclaimer string                   `json:"disclaimer"`
}

type estimateRequest struct {
	VehicleType  string   `json:"vehicleType"`
	ServiceCodes []string `json:"serviceCodes"`
}

type estimatedItemResponse struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	PriceMin        int    `json:"priceMin"`
	PriceMax        int    `json:"priceMax"`
	DurationMinutes int    `json:"durationMinutes"`
}

type estimateResponse struct {
	VehicleType string                  `json:"vehicleType"`
	Items       []estimatedItemResponse `json:"items"`
	TotalMin    int                     `json:"totalMin"`
	TotalMax    int                     `json:"totalMax"`
	Currency    string                  `json:"currency"`
	Disclaimer  string                  `json:"disclaimer"`
}

// Diagnose turns selected symptoms into possible causes and shops.
func (h *AnalysisHandler) Diagnose(w http.ResponseWriter, r *http.Request) {
	var request diagnoseRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	result, err := h.troubleshoot.Diagnose(r.Context(), usecases.DiagnoseInput{
		SymptomIDs:  request.SymptomIDs,
		VehicleType: request.VehicleType,
		Province:    request.Province,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	symptoms := make([]symptomResponse, 0, len(result.Symptoms))
	for i := range result.Symptoms {
		symptoms = append(symptoms, toSymptomResponse(&result.Symptoms[i]))
	}

	causes := make([]diagnosedCauseResponse, 0, len(result.Causes))
	for _, cause := range result.Causes {
		services := make([]causeServiceResponse, 0, len(cause.Services))
		for _, service := range cause.Services {
			services = append(services, causeServiceResponse{
				Code:     service.Code,
				Name:     service.Name,
				PriceMin: service.PriceMin,
				PriceMax: service.PriceMax,
			})
		}
		causes = append(causes, diagnosedCauseResponse{
			ID:          cause.ID,
			Title:       cause.Title,
			Description: cause.Description,
			Severity:    cause.Severity,
			Services:    services,
		})
	}

	shops := make([]shopResponse, 0, len(result.Shops))
	for i := range result.Shops {
		shops = append(shops, toShopResponse(&result.Shops[i]))
	}

	writeJSON(w, http.StatusOK, diagnoseResponse{
		Symptoms:   symptoms,
		Causes:     causes,
		Shops:      shops,
		Disclaimer: result.Disclaimer,
	})
}

// Estimate returns the price range of the selected services.
func (h *AnalysisHandler) Estimate(w http.ResponseWriter, r *http.Request) {
	var request estimateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error(), nil)
		return
	}

	result, err := h.estimate.Estimate(r.Context(), usecases.EstimateInput{
		VehicleType:  request.VehicleType,
		ServiceCodes: request.ServiceCodes,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	items := make([]estimatedItemResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, estimatedItemResponse{
			ID:              item.ID,
			Code:            item.Code,
			Name:            item.Name,
			PriceMin:        item.PriceMin,
			PriceMax:        item.PriceMax,
			DurationMinutes: item.DurationMinutes,
		})
	}

	writeJSON(w, http.StatusOK, estimateResponse{
		VehicleType: result.VehicleType,
		Items:       items,
		TotalMin:    result.TotalMin,
		TotalMax:    result.TotalMax,
		Currency:    result.Currency,
		Disclaimer:  result.Disclaimer,
	})
}

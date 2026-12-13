package httpserver

import (
	"net/http"

	"vehicleassist/src/config"
	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/httpserver/middleware"
	"vehicleassist/src/infrastructure/security"
	"vehicleassist/src/interface/handlers"
)

// Dependencies holds everything the router needs.
type Dependencies struct {
	Config               *config.Config
	Tokens               *security.TokenManager
	Auth                 *handlers.AuthHandler
	Vehicles             *handlers.VehicleHandler
	Shops                *handlers.ShopHandler
	Health               *handlers.HealthHandler
	Knowledge            *handlers.KnowledgeHandler
	Analysis             *handlers.AnalysisHandler
	ServiceRequests      *handlers.ServiceRequestHandler
	ServiceRequestEvents *handlers.ServiceRequestWSHandler
	Quotes               *handlers.QuoteHandler
	Reviews              *handlers.ReviewHandler
	History              *handlers.HistoryHandler
	// Uploads serves the stored request photos. Nil turns the route off.
	Uploads http.Handler
}

// NewRouter builds the API routes and the middleware chain.
func NewRouter(deps Dependencies) http.Handler {
	api := deps.Config.APIPrefix
	requireLogin := middleware.Auth(deps.Tokens)
	optionalLogin := middleware.OptionalAuth(deps.Tokens)
	requireShopOwner := middleware.RequireRole(domain.RoleShopOwner, domain.RoleAdmin)
	requireAdmin := middleware.RequireRole(domain.RoleAdmin)

	mux := http.NewServeMux()

	mux.HandleFunc("GET "+api+"/health", deps.Health.Health)

	mux.HandleFunc("POST "+api+"/auth/register", deps.Auth.Register)
	mux.HandleFunc("POST "+api+"/auth/login", deps.Auth.Login)
	mux.Handle("GET "+api+"/auth/me", requireLogin(http.HandlerFunc(deps.Auth.Me)))

	mux.Handle("GET "+api+"/vehicles", requireLogin(http.HandlerFunc(deps.Vehicles.List)))
	mux.Handle("POST "+api+"/vehicles", requireLogin(http.HandlerFunc(deps.Vehicles.Create)))
	mux.Handle("GET "+api+"/vehicles/{id}", requireLogin(http.HandlerFunc(deps.Vehicles.Get)))
	mux.Handle("PUT "+api+"/vehicles/{id}", requireLogin(http.HandlerFunc(deps.Vehicles.Update)))
	mux.Handle("DELETE "+api+"/vehicles/{id}", requireLogin(http.HandlerFunc(deps.Vehicles.Delete)))

	mux.HandleFunc("GET "+api+"/shops", deps.Shops.List)
	mux.HandleFunc("GET "+api+"/shops/provinces", deps.Shops.Provinces)
	mux.Handle("GET "+api+"/shops/mine", requireLogin(http.HandlerFunc(deps.Shops.MyShop)))
	mux.HandleFunc("GET "+api+"/shops/{id}", deps.Shops.Get)
	mux.Handle("POST "+api+"/shops", requireLogin(requireShopOwner(http.HandlerFunc(deps.Shops.Create))))
	mux.Handle("PUT "+api+"/shops/mine", requireLogin(requireShopOwner(http.HandlerFunc(deps.Shops.UpdateMine))))
	mux.Handle("PUT "+api+"/shops/{id}", requireLogin(http.HandlerFunc(deps.Shops.Update)))

	mux.Handle("GET "+api+"/symptoms", optionalLogin(http.HandlerFunc(deps.Knowledge.ListSymptoms)))
	mux.Handle("GET "+api+"/symptoms/{id}", optionalLogin(http.HandlerFunc(deps.Knowledge.GetSymptom)))

	mux.Handle("GET "+api+"/services", optionalLogin(http.HandlerFunc(deps.Knowledge.ListServices)))
	mux.Handle("GET "+api+"/services/{id}", optionalLogin(http.HandlerFunc(deps.Knowledge.GetService)))

	mux.Handle("POST "+api+"/service-requests", requireLogin(http.HandlerFunc(deps.ServiceRequests.Create)))
	mux.Handle("GET "+api+"/service-requests/mine", requireLogin(http.HandlerFunc(deps.ServiceRequests.Mine)))
	mux.Handle("GET "+api+"/service-requests/shop-jobs", requireLogin(requireShopOwner(http.HandlerFunc(deps.ServiceRequests.ShopJobs))))
	mux.Handle("GET "+api+"/service-requests/available", requireLogin(requireShopOwner(http.HandlerFunc(deps.ServiceRequests.Available))))
	mux.Handle("GET "+api+"/service-requests/{id}", requireLogin(http.HandlerFunc(deps.ServiceRequests.Get)))
	mux.Handle("POST "+api+"/service-requests/{id}/accept", requireLogin(requireShopOwner(http.HandlerFunc(deps.ServiceRequests.Accept))))
	mux.Handle("PUT "+api+"/service-requests/{id}/status", requireLogin(requireShopOwner(http.HandlerFunc(deps.ServiceRequests.ChangeStatus))))
	mux.Handle("POST "+api+"/service-requests/{id}/cancel", requireLogin(http.HandlerFunc(deps.ServiceRequests.Cancel)))
	mux.Handle("POST "+api+"/service-requests/{id}/images", requireLogin(http.HandlerFunc(deps.ServiceRequests.UploadImage)))

	mux.Handle("GET "+api+"/service-requests/{id}/quotes", requireLogin(http.HandlerFunc(deps.Quotes.List)))
	mux.Handle("POST "+api+"/service-requests/{id}/quotes", requireLogin(requireShopOwner(http.HandlerFunc(deps.Quotes.Create))))
	mux.Handle("POST "+api+"/service-requests/{id}/quotes/{quoteId}/approve", requireLogin(http.HandlerFunc(deps.Quotes.Approve)))
	mux.Handle("POST "+api+"/service-requests/{id}/quotes/{quoteId}/reject", requireLogin(http.HandlerFunc(deps.Quotes.Reject)))

	mux.HandleFunc("GET "+api+"/shops/{id}/reviews", deps.Reviews.ListByShop)

	mux.Handle("GET "+api+"/repair-history", requireLogin(http.HandlerFunc(deps.History.List)))
	mux.Handle("GET "+api+"/maintenance-reminders", requireLogin(http.HandlerFunc(deps.History.Reminders)))
	mux.Handle("GET "+api+"/service-requests/{id}/review", requireLogin(http.HandlerFunc(deps.Reviews.GetByRequest)))
	mux.Handle("POST "+api+"/service-requests/{id}/review", requireLogin(http.HandlerFunc(deps.Reviews.Create)))
	if deps.Uploads != nil {
		mux.Handle("GET "+api+"/uploads/", http.StripPrefix(api+"/uploads/", deps.Uploads))
	}
	if deps.ServiceRequestEvents != nil {
		mux.HandleFunc("GET "+api+"/service-requests/events", deps.ServiceRequestEvents.Events)
	}

	mux.HandleFunc("POST "+api+"/troubleshoot", deps.Analysis.Diagnose)
	mux.HandleFunc("POST "+api+"/price-estimate", deps.Analysis.Estimate)

	mux.Handle("POST "+api+"/admin/symptoms", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.CreateSymptom))))
	mux.Handle("PUT "+api+"/admin/symptoms/{id}", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.UpdateSymptom))))
	mux.Handle("POST "+api+"/admin/services", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.CreateService))))
	mux.Handle("PUT "+api+"/admin/services/{id}", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.UpdateService))))
	mux.Handle("POST "+api+"/admin/causes", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.CreateCause))))
	mux.Handle("PUT "+api+"/admin/causes/{id}", requireLogin(requireAdmin(http.HandlerFunc(deps.Knowledge.UpdateCause))))

	return middleware.Recovery(
		middleware.Logger(
			middleware.CorrelationID(
				middleware.CORS(deps.Config.CORSOrigins)(mux),
			),
		),
	)
}

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vehicleassist/src/config"
	"vehicleassist/src/infrastructure/database"
	"vehicleassist/src/infrastructure/httpserver"
	"vehicleassist/src/infrastructure/realtime"
	"vehicleassist/src/infrastructure/security"
	"vehicleassist/src/infrastructure/storage"
	"vehicleassist/src/interface/handlers"
	repomongo "vehicleassist/src/interface/repositories/mongo"
	"vehicleassist/src/usecases"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config_invalid", "error", err)
		os.Exit(1)
	}

	startupContext, cancelStartup := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelStartup()

	db, err := database.Connect(startupContext, cfg.MongoURI, cfg.MongoDBName)
	if err != nil {
		slog.Error("database_connect_failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		closeContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.Close(closeContext)
	}()

	if err := db.EnsureIndexes(startupContext); err != nil {
		slog.Error("database_index_failed", "error", err)
		os.Exit(1)
	}

	userRepository := repomongo.NewUserRepository(db.Database)
	vehicleRepository := repomongo.NewVehicleRepository(db.Database)
	shopRepository := repomongo.NewShopRepository(db.Database)
	symptomRepository := repomongo.NewSymptomRepository(db.Database)
	causeRepository := repomongo.NewCauseRepository(db.Database)
	serviceRepository := repomongo.NewServiceRepository(db.Database)
	serviceRequestRepository := repomongo.NewServiceRequestRepository(db.Database)
	quoteRepository := repomongo.NewQuoteRepository(db.Database)
	reviewRepository := repomongo.NewReviewRepository(db.Database)
	shopRatingStore := repomongo.NewShopRatingStore(db.Database)

	hasher := security.NewBcryptHasher(cfg.BcryptCost)
	tokens := security.NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)

	authUsecase := usecases.NewAuthUsecase(userRepository, hasher, tokens)
	vehicleUsecase := usecases.NewVehicleUsecase(vehicleRepository)
	shopUsecase := usecases.NewShopUsecase(shopRepository, userRepository)
	knowledgeUsecase := usecases.NewKnowledgeUsecase(symptomRepository, causeRepository, serviceRepository)
	troubleshootUsecase := usecases.NewTroubleshootUsecase(symptomRepository, causeRepository, serviceRepository, shopRepository)
	estimateUsecase := usecases.NewEstimateUsecase(serviceRepository)
	eventHub := realtime.NewHub()
	serviceRequestUsecase := usecases.NewServiceRequestUsecase(serviceRequestRepository, userRepository, vehicleRepository, serviceRepository)
	serviceRequestUsecase.SetPublisher(eventHub)

	imageStore, err := storage.NewLocalImageStore(cfg.UploadDir)
	if err != nil {
		slog.Error("image_store_failed", "error", err)
		os.Exit(1)
	}
	serviceRequestUsecase.SetImageStore(imageStore)

	quoteUsecase := usecases.NewQuoteUsecase(quoteRepository, serviceRequestRepository, userRepository)
	quoteUsecase.SetPublisher(eventHub)

	reviewUsecase := usecases.NewReviewUsecase(reviewRepository, serviceRequestRepository, userRepository, shopRatingStore)

	historyUsecase := usecases.NewHistoryUsecase(serviceRequestRepository, vehicleRepository, shopRepository, quoteRepository, reviewRepository)

	paginationDefaults := handlers.PaginationDefaults{
		PageSize: int64(cfg.DefaultPageSize),
		MaxSize:  int64(cfg.MaxPageSize),
	}

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:               cfg,
		Tokens:               tokens,
		Auth:                 handlers.NewAuthHandler(authUsecase),
		Vehicles:             handlers.NewVehicleHandler(vehicleUsecase, paginationDefaults),
		Shops:                handlers.NewShopHandler(shopUsecase, paginationDefaults),
		Health:               handlers.NewHealthHandler(db),
		Knowledge:            handlers.NewKnowledgeHandler(knowledgeUsecase, paginationDefaults),
		Analysis:             handlers.NewAnalysisHandler(troubleshootUsecase, estimateUsecase),
		ServiceRequests:      handlers.NewServiceRequestHandler(serviceRequestUsecase, paginationDefaults),
		ServiceRequestEvents: handlers.NewServiceRequestWSHandler(eventHub, tokens, userRepository, cfg.CORSOrigins...),
		Quotes:               handlers.NewQuoteHandler(quoteUsecase),
		Reviews:              handlers.NewReviewHandler(reviewUsecase, paginationDefaults),
		History:              handlers.NewHistoryHandler(historyUsecase, paginationDefaults),
		Uploads:              handlers.NewUploadHandler(imageStore.Dir()),
	})

	server := &http.Server{
		Addr:              cfg.Host + ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("api_started", "addr", server.Addr, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("api_stopped_unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	<-shutdownSignal
	slog.Info("api_shutting_down")

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownContext); err != nil {
		slog.Error("api_shutdown_failed", "error", err)
	}
}

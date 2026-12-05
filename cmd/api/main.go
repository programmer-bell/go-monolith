package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/programmer-bell/go-monolith/internal/config"
	"github.com/programmer-bell/go-monolith/internal/db"
	"github.com/programmer-bell/go-monolith/internal/handlers"
	"github.com/programmer-bell/go-monolith/internal/listing"
	"github.com/programmer-bell/go-monolith/internal/middleware"
)

func main() {

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect:%v", err)
	}

	loghandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})
	logger := slog.New(loghandler)
	slog.SetDefault(logger)

	fmt.Println("Database connected.")
	fmt.Println("Starting olx server...")

	listingRepository := listing.NewPostgresRepository(db)
	listingService := listing.NewService(listingRepository)
	listingHandler := listing.NewHandler(listingService, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.HealthzHandler)
	mux.HandleFunc("POST /api/v1/listings", listingHandler.Create)
	mux.HandleFunc("GET /api/v1/listings", listingHandler.List)
	mux.HandleFunc("GET /api/v1/listings/{id}", listingHandler.Get)
	mux.HandleFunc("PATCH /api/v1/listings/{id}", listingHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/listings/{id}", listingHandler.Delete)

	handler := middleware.RequestId(mux)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is listenning %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

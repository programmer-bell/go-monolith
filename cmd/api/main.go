package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/programmer-bell/go-monolith/internal/auth"
	"github.com/programmer-bell/go-monolith/internal/chat"
	"github.com/programmer-bell/go-monolith/internal/config"
	"github.com/programmer-bell/go-monolith/internal/db"
	"github.com/programmer-bell/go-monolith/internal/favorite"
	"github.com/programmer-bell/go-monolith/internal/handlers"
	imagehandler "github.com/programmer-bell/go-monolith/internal/image"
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
	authRepository := auth.NewPostgresRepository(db)
	authService := auth.NewService(authRepository)
	authHandler := auth.NewHandler(authService, authRepository, logger)
	categoryHandler := listing.NewCategoryHandler(db)
	favoriteHandler := favorite.NewHandler(db)
	chatHandler := chat.NewHandler(db)
	imageStorageRoot := os.Getenv("IMAGE_STORAGE_DIR")
	if imageStorageRoot == "" {
		imageStorageRoot = "./uploads"
	}
	imageHandler := imagehandler.NewHandler(db, imagehandler.NewLocalStorage(imageStorageRoot))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.HealthzHandler)
	mux.HandleFunc("GET /readyz", handlers.ReadyzHandler(db))
	mux.HandleFunc("GET /api/v1/categories", categoryHandler.List)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/verify-email", authHandler.VerifyEmail)
	mux.Handle("POST /api/v1/auth/logout", auth.Middleware(authRepository, http.HandlerFunc(authHandler.Logout)))
	mux.Handle("GET /api/v1/me", auth.Middleware(authRepository, http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/v1/listings", auth.Middleware(authRepository, http.HandlerFunc(listingHandler.Create)))
	mux.HandleFunc("GET /api/v1/listings", listingHandler.List)
	mux.HandleFunc("GET /api/v1/listings/{id}", listingHandler.Get)
	mux.Handle("PATCH /api/v1/listings/{id}", auth.Middleware(authRepository, http.HandlerFunc(listingHandler.Patch)))
	mux.Handle("DELETE /api/v1/listings/{id}", auth.Middleware(authRepository, http.HandlerFunc(listingHandler.Delete)))
	mux.Handle("POST /api/v1/listings/{id}/status", auth.Middleware(authRepository, http.HandlerFunc(listingHandler.ChangeStatus)))
	mux.Handle("GET /api/v1/me/listings", auth.Middleware(authRepository, http.HandlerFunc(listingHandler.MyListings)))
	mux.Handle("PUT /api/v1/listings/{id}/favorite", auth.Middleware(authRepository, http.HandlerFunc(favoriteHandler.Put)))
	mux.Handle("DELETE /api/v1/listings/{id}/favorite", auth.Middleware(authRepository, http.HandlerFunc(favoriteHandler.Delete)))
	mux.Handle("GET /api/v1/me/favorites", auth.Middleware(authRepository, http.HandlerFunc(favoriteHandler.List)))
	mux.Handle("POST /api/v1/listings/{id}/conversations", auth.Middleware(authRepository, http.HandlerFunc(chatHandler.CreateConversation)))
	mux.Handle("GET /api/v1/conversations", auth.Middleware(authRepository, http.HandlerFunc(chatHandler.List)))
	mux.Handle("GET /api/v1/conversations/{id}/messages", auth.Middleware(authRepository, http.HandlerFunc(chatHandler.Messages)))
	mux.Handle("POST /api/v1/conversations/{id}/messages", auth.Middleware(authRepository, http.HandlerFunc(chatHandler.SendMessage)))
	mux.Handle("POST /api/v1/listings/{id}/images", auth.Middleware(authRepository, http.HandlerFunc(imageHandler.Upload)))
	mux.Handle("DELETE /api/v1/listings/{id}/images/{imageID}", auth.Middleware(authRepository, http.HandlerFunc(imageHandler.Delete)))

	handler := middleware.RequestId(middleware.Duration(middleware.Recover(mux)))
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Server is listening %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
}

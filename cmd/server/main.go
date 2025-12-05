package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"seat-catalog/internal/config"
	"seat-catalog/internal/repository"
	"seat-catalog/internal/router"
	"seat-catalog/internal/usecase"
	"seat-catalog/pkg/database"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database connection
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.CloseConnection(db)

	log.Printf("Connected to database: %s", cfg.Database.Database)

	// Initialize repositories
	aircraftRepo := repository.NewAircraftModelRepository(db)
	seatGroupRepo := repository.NewSeatGroupRepository(db)
	seatAttributeRepo := repository.NewSeatAttributeRepository(db)
	seatClassificationRepo := repository.NewSeatClassificationRepository(db)

	// Initialize use cases
	aircraftUsecase := usecase.NewAircraftModelUsecase(aircraftRepo)
	seatGroupUsecase := usecase.NewSeatGroupUsecase(seatGroupRepo, aircraftRepo)
	seatAttributeUsecase := usecase.NewSeatAttributeUsecase(seatAttributeRepo, aircraftRepo)
	seatClassificationUsecase := usecase.NewSeatClassificationUsecase(seatClassificationRepo, aircraftRepo, seatGroupRepo)

	// Initialize router
	r := router.NewRouter(
		aircraftUsecase,
		seatGroupUsecase,
		seatAttributeUsecase,
		seatClassificationUsecase,
	)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s (Environment: %s)", addr, cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

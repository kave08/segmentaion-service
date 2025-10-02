package commands

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kave08/segmentation-service/config"
	"github.com/kave08/segmentation-service/internal/api"
	"github.com/kave08/segmentation-service/internal/service"
	"github.com/kave08/segmentation-service/internal/storage/memory"
	"github.com/kave08/segmentation-service/pkg/logger"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Estimation Service HTTP server",
	Run: func(cmd *cobra.Command, args []string) {
		serve()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

func serve() {
	// Initialize logger
	log, err := logger.NewDevelopment()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := log.Sync(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to sync logger: %v\n", err)
		}
	}()

	s := config.LoadConfig(configPath)

	// Initialize storage
	storage := memory.NewMemoryStorage()
	defer storage.Close()
	log.Info(" In-memory storage initialized")

	// Initialize estimator service
	estimator := service.NewEstimator(storage)
	log.Info("Estimator service initialized")

	// Initialize and start cleanup service
	cleanupService := service.NewCleanupService(storage, s.Cleanup.Interval, log)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cleanupService.Start(ctx)
	defer cleanupService.Stop()
	log.Info(" Cleanup service started",
		zap.Duration("interval", s.Cleanup.Interval),
	)

	// Create router with all handlers
	router := api.NewRouter(estimator, log)

	// Configure server
	serverAddr := s.Server.Host + ":" + s.Server.Port
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("✓ Server stopped gracefully")
}

package api

import (
	"net/http"

	"github.com/kave08/segmentation-service/internal/api/handler"
	"github.com/kave08/segmentation-service/internal/api/middleware"
	"github.com/kave08/segmentation-service/internal/service"
	"github.com/kave08/segmentation-service/pkg/logger"
)

// NewRouter creates and configures the HTTP router
func NewRouter(estimator *service.Estimator, log *logger.Logger) http.Handler {
	mux := http.NewServeMux()

	// Create handlers
	ingestionHandler := handler.NewIngestionHandler(estimator)
	estimationHandler := handler.NewEstimationHandler(estimator)

	// Register routes
	mux.HandleFunc("/ingest", ingestionHandler.Handle)
	mux.HandleFunc("/estimate", estimationHandler.Handle)
	mux.HandleFunc("/estimate/get", estimationHandler.HandleGet)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Apply middleware
	return middleware.Logging(log)(mux)
}

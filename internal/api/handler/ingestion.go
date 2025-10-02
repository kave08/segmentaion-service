package handler

import (
	"encoding/json"
	"net/http"

	"github.com/kave08/segmentation-service/internal/service"
)

// IngestionHandler handles requests to ingest user-segment pairs
type IngestionHandler struct {
	estimator *service.Estimator
}

// NewIngestionHandler creates a new ingestion handler
func NewIngestionHandler(estimator *service.Estimator) *IngestionHandler {
	return &IngestionHandler{
		estimator: estimator,
	}
}

// IngestRequest represents the request body for ingesting a user-segment pair
type IngestRequest struct {
	UserID  string `json:"user_id"`
	Segment string `json:"segment"`
}

// IngestResponse represents the response for a successful ingestion
type IngestResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// Handle processes the ingestion request
func (h *IngestionHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req IngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Ingest the user-segment pair
	err := h.estimator.IngestUserSegment(r.Context(), req.UserID, req.Segment)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondSuccess(w, IngestResponse{
		Success: true,
		Message: "User-segment pair ingested successfully",
	})
}

// respondSuccess sends a successful JSON response
func respondSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error JSON response
func respondError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

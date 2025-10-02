package handler

import (
	"encoding/json"
	"net/http"

	"github.com/kave08/segmentation-service/internal/service"
)

// EstimationHandler handles requests to estimate user counts
type EstimationHandler struct {
	estimator *service.Estimator
}

// NewEstimationHandler creates a new estimation handler
func NewEstimationHandler(estimator *service.Estimator) *EstimationHandler {
	return &EstimationHandler{
		estimator: estimator,
	}
}

// EstimateRequest represents the request for estimating user count
type EstimateRequest struct {
	Segment string `json:"segment"`
}

// EstimateResponse represents the estimation response
type EstimateResponse struct {
	Segment string `json:"segment"`
	Count   int    `json:"count"`
}

// Handle processes the estimation request
func (h *EstimationHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EstimateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get the count for the segment
	count, err := h.estimator.Estimate(r.Context(), req.Segment)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondSuccess(w, EstimateResponse{
		Segment: req.Segment,
		Count:   count,
	})
}

// HandleGet processes GET request with segment as query parameter
func (h *EstimationHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	segment := r.URL.Query().Get("segment")
	if segment == "" {
		respondError(w, "segment query parameter is required", http.StatusBadRequest)
		return
	}

	// Get the count for the segment
	count, err := h.estimator.Estimate(r.Context(), segment)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondSuccess(w, EstimateResponse{
		Segment: segment,
		Count:   count,
	})
}

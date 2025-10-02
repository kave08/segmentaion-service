package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kave08/segmentation-service/internal/service"
	"github.com/kave08/segmentation-service/internal/storage/memory"
)

func TestIngestionHandler_Handle(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := service.NewEstimator(storage)
	handler := NewIngestionHandler(estimator)

	tests := []struct {
		name           string
		method         string
		body           interface{}
		expectedStatus int
	}{
		{
			name:   "Valid ingestion",
			method: http.MethodPost,
			body: IngestRequest{
				UserID:  "u123",
				Segment: "sports",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid method",
			method:         http.MethodGet,
			body:           IngestRequest{},
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "Empty user ID",
			method: http.MethodPost,
			body: IngestRequest{
				UserID:  "",
				Segment: "sports",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Empty segment",
			method: http.MethodPost,
			body: IngestRequest{
				UserID:  "u123",
				Segment: "",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(tt.method, "/ingest", bytes.NewReader(bodyBytes))
			w := httptest.NewRecorder()

			handler.Handle(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Handle() status = %v, want %v", w.Code, tt.expectedStatus)
			}
		})
	}
}

func TestEstimationHandler_Handle(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := service.NewEstimator(storage)
	handler := NewEstimationHandler(estimator)

	// Pre-populate with data
	estimator.IngestUserSegment(context.Background(), "u1", "sports")
	estimator.IngestUserSegment(context.Background(), "u2", "sports")

	tests := []struct {
		name           string
		method         string
		body           interface{}
		expectedStatus int
		expectedCount  int
	}{
		{
			name:   "Valid estimation",
			method: http.MethodPost,
			body: EstimateRequest{
				Segment: "sports",
			},
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Invalid method",
			method:         http.MethodGet,
			body:           EstimateRequest{},
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "Non-existent segment",
			method: http.MethodPost,
			body: EstimateRequest{
				Segment: "nonexistent",
			},
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
		{
			name:   "Empty segment",
			method: http.MethodPost,
			body: EstimateRequest{
				Segment: "",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(tt.method, "/estimate", bytes.NewReader(bodyBytes))
			w := httptest.NewRecorder()

			handler.Handle(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Handle() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var resp EstimateResponse
				json.NewDecoder(w.Body).Decode(&resp)
				if resp.Count != tt.expectedCount {
					t.Errorf("Handle() count = %v, want %v", resp.Count, tt.expectedCount)
				}
			}
		})
	}
}

func TestEstimationHandler_HandleGet(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := service.NewEstimator(storage)
	handler := NewEstimationHandler(estimator)

	// Pre-populate with data
	estimator.IngestUserSegment(context.Background(), "u1", "sports")
	estimator.IngestUserSegment(context.Background(), "u2", "sports")

	tests := []struct {
		name           string
		segment        string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Valid GET estimation",
			segment:        "sports",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Missing segment parameter",
			segment:        "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Non-existent segment",
			segment:        "nonexistent",
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/estimate"
			if tt.segment != "" {
				url += "?segment=" + tt.segment
			}

			req := httptest.NewRequest(http.MethodGet, url, nil)
			w := httptest.NewRecorder()

			handler.HandleGet(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("HandleGet() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var resp EstimateResponse
				json.NewDecoder(w.Body).Decode(&resp)
				if resp.Count != tt.expectedCount {
					t.Errorf("HandleGet() count = %v, want %v", resp.Count, tt.expectedCount)
				}
			}
		})
	}
}

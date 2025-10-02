package service

import (
	"context"
	"testing"

	"github.com/kave08/segmentation-service/internal/storage/memory"
)

func TestEstimator_IngestUserSegment(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := NewEstimator(storage)
	ctx := context.Background()

	tests := []struct {
		name      string
		userID    string
		segment   string
		wantError bool
	}{
		{
			name:      "Valid user-segment pair",
			userID:    "u12345",
			segment:   "sports",
			wantError: false,
		},
		{
			name:      "Empty user ID",
			userID:    "",
			segment:   "sports",
			wantError: true,
		},
		{
			name:      "Empty segment",
			userID:    "u12345",
			segment:   "",
			wantError: true,
		},
		{
			name:      "User ID too long",
			userID:    string(make([]byte, 101)),
			segment:   "sports",
			wantError: true,
		},
		{
			name:      "Segment too long",
			userID:    "u12345",
			segment:   string(make([]byte, 51)),
			wantError: true,
		},
		{
			name:      "Segment with whitespace",
			userID:    "u12345",
			segment:   " sports ",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := estimator.IngestUserSegment(ctx, tt.userID, tt.segment)
			if (err != nil) != tt.wantError {
				t.Errorf("IngestUserSegment() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestEstimator_Estimate(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := NewEstimator(storage)
	ctx := context.Background()

	// Ingest some data
	estimator.IngestUserSegment(ctx, "u1", "sports")
	estimator.IngestUserSegment(ctx, "u2", "sports")
	estimator.IngestUserSegment(ctx, "u3", "news")

	tests := []struct {
		name      string
		segment   string
		wantCount int
		wantError bool
	}{
		{
			name:      "Count sports segment",
			segment:   "sports",
			wantCount: 2,
			wantError: false,
		},
		{
			name:      "Count news segment",
			segment:   "news",
			wantCount: 1,
			wantError: false,
		},
		{
			name:      "Count non-existent segment",
			segment:   "technology",
			wantCount: 0,
			wantError: false,
		},
		{
			name:      "Empty segment name",
			segment:   "",
			wantCount: 0,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count, err := estimator.Estimate(ctx, tt.segment)
			if (err != nil) != tt.wantError {
				t.Errorf("Estimate() error = %v, wantError %v", err, tt.wantError)
				return
			}
			if !tt.wantError && count != tt.wantCount {
				t.Errorf("Estimate() count = %v, want %v", count, tt.wantCount)
			}
		})
	}
}

func TestEstimator_Estimate_DuplicateHandling(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := NewEstimator(storage)
	ctx := context.Background()

	// Ingest same user-segment pair multiple times
	estimator.IngestUserSegment(ctx, "u1", "sports")
	estimator.IngestUserSegment(ctx, "u1", "sports")
	estimator.IngestUserSegment(ctx, "u1", "sports")

	count, err := estimator.Estimate(ctx, "sports")
	if err != nil {
		t.Fatalf("Estimate() error = %v", err)
	}

	if count != 1 {
		t.Errorf("Estimate() count = %v, want 1 (duplicates should not inflate count)", count)
	}
}

func TestEstimator_GetAllSegments(t *testing.T) {
	storage := memory.NewMemoryStorage()
	estimator := NewEstimator(storage)
	ctx := context.Background()

	// Ingest data for multiple segments
	estimator.IngestUserSegment(ctx, "u1", "sports")
	estimator.IngestUserSegment(ctx, "u2", "news")
	estimator.IngestUserSegment(ctx, "u3", "technology")

	segments, err := estimator.GetAllSegments(ctx)
	if err != nil {
		t.Fatalf("GetAllSegments() error = %v", err)
	}

	if len(segments) != 3 {
		t.Errorf("GetAllSegments() returned %v segments, want 3", len(segments))
	}
}

func TestValidateUserID(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		wantError bool
	}{
		{"Valid short ID", "u1", false},
		{"Valid long ID", "user_12345_abcde", false},
		{"Valid 100 chars", string(make([]byte, 100)), false},
		{"Empty", "", true},
		{"Too long", string(make([]byte, 101)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateUserID(tt.userID)
			if (err != nil) != tt.wantError {
				t.Errorf("validateUserID() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidateSegment(t *testing.T) {
	tests := []struct {
		name      string
		segment   string
		wantError bool
	}{
		{"Valid segment", "sports", false},
		{"Valid with dash", "real-estate", false},
		{"Valid 50 chars", string(make([]byte, 50)), false},
		{"Empty", "", true},
		{"Too long", string(make([]byte, 51)), true},
		{"Leading space", " sports", true},
		{"Trailing space", "sports ", true},
		{"Both spaces", " sports ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSegment(tt.segment)
			if (err != nil) != tt.wantError {
				t.Errorf("validateSegment() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

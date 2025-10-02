package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/kave08/segmentation-service/internal/storage"
)

// Estimator provides business logic for user segment estimation
type Estimator struct {
	storage storage.Storage
}

// NewEstimator creates a new Estimator instance
func NewEstimator(storage storage.Storage) *Estimator {
	return &Estimator{
		storage: storage,
	}
}

// IngestUserSegment receives and stores a user-segment pair from USS
func (e *Estimator) IngestUserSegment(ctx context.Context, userID, segment string) error {
	// Validate input
	if err := validateUserID(userID); err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	if err := validateSegment(segment); err != nil {
		return fmt.Errorf("invalid segment: %w", err)
	}

	// Store the user-segment pair
	return e.storage.Store(ctx, userID, segment)
}

// Estimate returns the number of active users in a specific segment
// This is the core estimation function
func (e *Estimator) Estimate(ctx context.Context, segment string) (int, error) {
	if err := validateSegment(segment); err != nil {
		return 0, fmt.Errorf("invalid segment: %w", err)
	}

	return e.storage.Count(ctx, segment)
}

// GetAllSegments returns all active segments
func (e *Estimator) GetAllSegments(ctx context.Context) ([]string, error) {
	return e.storage.GetAllSegments(ctx)
}

// validateUserID validates the user ID format
func validateUserID(userID string) error {
	if userID == "" {
		return fmt.Errorf("user_id cannot be empty")
	}

	if len(userID) > 100 {
		return fmt.Errorf("user_id too long (max 100 characters)")
	}

	// Optional: Add more validation rules as needed
	// For example, check for valid characters, format, etc.

	return nil
}

// validateSegment validates the segment name
func validateSegment(segment string) error {
	if segment == "" {
		return fmt.Errorf("segment cannot be empty")
	}

	if len(segment) > 50 {
		return fmt.Errorf("segment name too long (max 50 characters)")
	}

	// Ensure no leading/trailing whitespace
	if strings.TrimSpace(segment) != segment {
		return fmt.Errorf("segment cannot have leading or trailing whitespace")
	}

	return nil
}

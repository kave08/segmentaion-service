package storage

import (
	"context"
)

// Storage defines the interface for storing and retrieving user-segment data
type Storage interface {
	// Store adds or updates a user-segment pair with current timestamp
	Store(ctx context.Context, userID, segment string) error

	// Count returns the number of active (non-expired) users in a segment
	Count(ctx context.Context, segment string) (int, error)

	// GetAllSegments returns all active segments
	GetAllSegments(ctx context.Context) ([]string, error)

	// CleanupExpired removes all expired user-segment pairs
	// Returns the number of entries cleaned up
	CleanupExpired(ctx context.Context) (int, error)

	// Close closes any open connections
	Close() error
}

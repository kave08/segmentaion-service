package memory

import (
	"context"
	"sync"
	"time"
)

// MemoryStorage implements the Storage interface using in-memory maps
// Data structure: map[segment]map[userID]timestamp
type MemoryStorage struct {
	mu   sync.RWMutex
	data map[string]map[string]time.Time // segment -> userID -> timestamp
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]map[string]time.Time),
	}
}

// Store adds or updates a user-segment pair with current timestamp
func (m *MemoryStorage) Store(ctx context.Context, userID, segment string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Initialize segment map if it doesn't exist
	if m.data[segment] == nil {
		m.data[segment] = make(map[string]time.Time)
	}

	// Store/update with current timestamp
	m.data[segment][userID] = time.Now()
	return nil
}

// Count returns the number of active (non-expired) users in a segment
func (m *MemoryStorage) Count(ctx context.Context, segment string) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	users, exists := m.data[segment]
	if !exists {
		return 0, nil
	}

	count := 0
	expirationThreshold := time.Now().Add(-14 * 24 * time.Hour) // 2 weeks ago

	for _, timestamp := range users {
		if timestamp.After(expirationThreshold) {
			count++
		}
	}

	return count, nil
}

// GetAllSegments returns all active segments
func (m *MemoryStorage) GetAllSegments(ctx context.Context) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	segments := make([]string, 0, len(m.data))
	for segment := range m.data {
		segments = append(segments, segment)
	}

	return segments, nil
}

// CleanupExpired removes all expired user-segment pairs
// Returns the number of entries cleaned up
func (m *MemoryStorage) CleanupExpired(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cleanedCount := 0
	expirationThreshold := time.Now().Add(-14 * 24 * time.Hour) // 2 weeks ago

	for segment, users := range m.data {
		for userID, timestamp := range users {
			if timestamp.Before(expirationThreshold) || timestamp.Equal(expirationThreshold) {
				delete(users, userID)
				cleanedCount++
			}
		}

		// Remove empty segment maps
		if len(users) == 0 {
			delete(m.data, segment)
		}
	}

	return cleanedCount, nil
}

// Close closes any open connections (no-op for in-memory storage)
func (m *MemoryStorage) Close() error {
	return nil
}

// GetStats returns statistics about the storage (for debugging/monitoring)
func (m *MemoryStorage) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	totalUsers := 0
	for _, users := range m.data {
		totalUsers += len(users)
	}

	return map[string]interface{}{
		"total_segments": len(m.data),
		"total_entries":  totalUsers,
	}
}

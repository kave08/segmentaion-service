package memory

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStorage_Store(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	err := storage.Store(ctx, "u123", "sports")
	if err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	// Verify the data was stored
	if storage.data["sports"] == nil {
		t.Fatal("Expected sports segment to exist")
	}
	if _, exists := storage.data["sports"]["u123"]; !exists {
		t.Fatal("Expected user u123 to exist in sports segment")
	}
}

func TestMemoryStorage_Store_UpdatesTimestamp(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Store first time
	storage.Store(ctx, "u123", "sports")
	firstTimestamp := storage.data["sports"]["u123"]

	// Wait a bit
	time.Sleep(10 * time.Millisecond)

	// Store again (should update timestamp)
	storage.Store(ctx, "u123", "sports")
	secondTimestamp := storage.data["sports"]["u123"]

	if !secondTimestamp.After(firstTimestamp) {
		t.Error("Expected timestamp to be updated")
	}
}

func TestMemoryStorage_Count(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Add some users
	storage.Store(ctx, "u1", "sports")
	storage.Store(ctx, "u2", "sports")
	storage.Store(ctx, "u3", "news")

	count, err := storage.Count(ctx, "sports")
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 2 {
		t.Errorf("Count() = %v, want 2", count)
	}

	count, err = storage.Count(ctx, "news")
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 1 {
		t.Errorf("Count() = %v, want 1", count)
	}
}

func TestMemoryStorage_Count_NonExistentSegment(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	count, err := storage.Count(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 0 {
		t.Errorf("Count() = %v, want 0", count)
	}
}

func TestMemoryStorage_Count_ExcludesExpired(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Add a fresh user
	storage.Store(ctx, "u1", "sports")

	// Manually add an expired user (15 days ago)
	storage.mu.Lock()
	storage.data["sports"]["u2"] = time.Now().Add(-15 * 24 * time.Hour)
	storage.mu.Unlock()

	count, err := storage.Count(ctx, "sports")
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 1 {
		t.Errorf("Count() = %v, want 1 (expired user should not be counted)", count)
	}
}

func TestMemoryStorage_CleanupExpired(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Add fresh users
	storage.Store(ctx, "u1", "sports")
	storage.Store(ctx, "u2", "news")

	// Add expired users manually
	storage.mu.Lock()
	storage.data["sports"]["u3"] = time.Now().Add(-15 * 24 * time.Hour)
	storage.data["sports"]["u4"] = time.Now().Add(-20 * 24 * time.Hour)
	storage.data["news"]["u5"] = time.Now().Add(-16 * 24 * time.Hour)
	storage.mu.Unlock()

	cleaned, err := storage.CleanupExpired(ctx)
	if err != nil {
		t.Fatalf("CleanupExpired() error = %v", err)
	}
	if cleaned != 3 {
		t.Errorf("CleanupExpired() = %v, want 3", cleaned)
	}

	// Verify fresh users remain
	count, _ := storage.Count(ctx, "sports")
	if count != 1 {
		t.Errorf("After cleanup, sports count = %v, want 1", count)
	}

	count, _ = storage.Count(ctx, "news")
	if count != 1 {
		t.Errorf("After cleanup, news count = %v, want 1", count)
	}
}

func TestMemoryStorage_CleanupExpired_RemovesEmptySegments(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Add only expired users to a segment
	storage.mu.Lock()
	storage.data["sports"] = map[string]time.Time{
		"u1": time.Now().Add(-15 * 24 * time.Hour),
		"u2": time.Now().Add(-20 * 24 * time.Hour),
	}
	storage.mu.Unlock()

	storage.CleanupExpired(ctx)

	// Verify segment was removed
	if _, exists := storage.data["sports"]; exists {
		t.Error("Expected empty segment to be removed")
	}
}

func TestMemoryStorage_GetAllSegments(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	storage.Store(ctx, "u1", "sports")
	storage.Store(ctx, "u2", "news")
	storage.Store(ctx, "u3", "sports")

	segments, err := storage.GetAllSegments(ctx)
	if err != nil {
		t.Fatalf("GetAllSegments() error = %v", err)
	}
	if len(segments) != 2 {
		t.Errorf("GetAllSegments() returned %v segments, want 2", len(segments))
	}
}

func TestMemoryStorage_Concurrent(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 100; i++ {
		go func(id int) {
			storage.Store(ctx, string(rune('u'+id)), "sports")
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}

	// Verify no race conditions occurred
	count, err := storage.Count(ctx, "sports")
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 100 {
		t.Errorf("Count() = %v, want 100", count)
	}
}

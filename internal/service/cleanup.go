package service

import (
	"context"
	"time"

	"github.com/kave08/segmentation-service/internal/storage"
	"github.com/kave08/segmentation-service/pkg/logger"
	"go.uber.org/zap"
)

// CleanupService handles periodic cleanup of expired user-segment pairs
type CleanupService struct {
	storage  storage.Storage
	interval time.Duration
	stopCh   chan struct{}
	logger   *logger.Logger
}

// NewCleanupService creates a new cleanup service
func NewCleanupService(storage storage.Storage, interval time.Duration, log *logger.Logger) *CleanupService {
	return &CleanupService{
		storage:  storage,
		interval: interval,
		stopCh:   make(chan struct{}),
		logger:   log.Named("cleanup"),
	}
}

// Start begins the periodic cleanup process in a background goroutine
func (c *CleanupService) Start(ctx context.Context) {
	go c.run(ctx)
	c.logger.Info("Cleanup service started",
		zap.Duration("interval", c.interval),
	)
}

// Stop gracefully stops the cleanup service
func (c *CleanupService) Stop() {
	close(c.stopCh)
	c.logger.Info("Cleanup service stopped")
}

// run executes the cleanup loop
func (c *CleanupService) run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// Run cleanup immediately on start
	c.performCleanup(ctx)

	for {
		select {
		case <-ticker.C:
			c.performCleanup(ctx)
		case <-c.stopCh:
			return
		case <-ctx.Done():
			c.logger.Info("Cleanup service context cancelled")
			return
		}
	}
}

// performCleanup executes a single cleanup operation
func (c *CleanupService) performCleanup(ctx context.Context) {
	start := time.Now()

	cleaned, err := c.storage.CleanupExpired(ctx)
	if err != nil {
		c.logger.Error("Cleanup failed",
			zap.Error(err),
		)
		return
	}

	duration := time.Since(start)
	c.logger.Info("Cleanup completed",
		zap.Int("removed_entries", cleaned),
		zap.Duration("duration", duration),
	)
}

// RunOnce performs a single cleanup operation (useful for testing or manual cleanup)
func (c *CleanupService) RunOnce(ctx context.Context) (int, error) {
	return c.storage.CleanupExpired(ctx)
}

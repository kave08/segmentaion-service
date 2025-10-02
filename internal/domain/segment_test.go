package domain

import (
	"testing"
	"time"
)

func TestUserSegment_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		timestamp time.Time
		want      bool
	}{
		{
			name:      "Fresh segment - just added",
			timestamp: time.Now(),
			want:      false,
		},
		{
			name:      "1 week old - not expired",
			timestamp: time.Now().Add(-7 * 24 * time.Hour),
			want:      false,
		},
		{
			name:      "13 days old - not expired",
			timestamp: time.Now().Add(-13 * 24 * time.Hour),
			want:      false,
		},
		{
			name:      "Exactly 2 weeks old - expired (boundary)",
			timestamp: time.Now().Add(-14 * 24 * time.Hour),
			want:      true,
		},
		{
			name:      "15 days old - expired",
			timestamp: time.Now().Add(-15 * 24 * time.Hour),
			want:      true,
		},
		{
			name:      "1 month old - expired",
			timestamp: time.Now().Add(-30 * 24 * time.Hour),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			us := &UserSegment{
				UserID:    "u123",
				Segment:   "sports",
				Timestamp: tt.timestamp,
			}
			if got := us.IsExpired(); got != tt.want {
				t.Errorf("UserSegment.IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

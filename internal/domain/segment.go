package domain

import (
	"time"
)

// UserSegment represents a user's membership in a segment with expiration
type UserSegment struct {
	UserID    string    `json:"user_id"`
	Segment   string    `json:"segment"`
	Timestamp time.Time `json:"timestamp"`
}

// IsExpired checks if the user-segment pair has exceeded the 2-week TTL
func (us *UserSegment) IsExpired() bool {
	expirationTime := us.Timestamp.Add(14 * 24 * time.Hour) // 2 weeks
	return time.Now().After(expirationTime) || time.Now().Equal(expirationTime)
}

// SegmentCount represents the count of users in a segment
type SegmentCount struct {
	Segment string `json:"segment"`
	Count   int    `json:"count"`
}

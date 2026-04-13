package security

import (
	"sync"
	"time"
)

// RateLimiter implements a per-user token bucket rate limiter.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[int64]*bucket
	maxRate  int           // max tokens (commands) per window
	window   time.Duration // time window
}

type bucket struct {
	tokens    int
	lastReset time.Time
}

// NewRateLimiter creates a rate limiter allowing maxPerMinute commands per user per minute.
func NewRateLimiter(maxPerMinute int) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[int64]*bucket),
		maxRate: maxPerMinute,
		window:  time.Minute,
	}
}

// Allow returns true if the user has not exceeded their rate limit.
// It consumes one token if allowed.
func (r *RateLimiter) Allow(userID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, exists := r.buckets[userID]
	now := time.Now()

	if !exists {
		r.buckets[userID] = &bucket{
			tokens:    r.maxRate - 1,
			lastReset: now,
		}
		return true
	}

	// Reset bucket if window has elapsed.
	if now.Sub(b.lastReset) >= r.window {
		b.tokens = r.maxRate - 1
		b.lastReset = now
		return true
	}

	if b.tokens <= 0 {
		return false
	}

	b.tokens--
	return true
}

// Remaining returns how many commands a user has left in the current window.
func (r *RateLimiter) Remaining(userID int64) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, exists := r.buckets[userID]
	if !exists {
		return r.maxRate
	}

	if time.Since(b.lastReset) >= r.window {
		return r.maxRate
	}

	return b.tokens
}

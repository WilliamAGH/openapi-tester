package utils

import (
	"sync"
	"time"
)

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	tokens         float64
	capacity       float64
	refillRate     float64 // tokens per second
	lastRefillTime time.Time
	mutex          sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	capacity := float64(requestsPerMinute)
	refillRate := capacity / 60.0 // tokens per second

	return &RateLimiter{
		tokens:         capacity,
		capacity:       capacity,
		refillRate:     refillRate,
		lastRefillTime: time.Now(),
	}
}

// Allow checks if a request is allowed and consumes a token
func (rl *RateLimiter) Allow() bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	rl.refill()

	if rl.tokens >= 1.0 {
		rl.tokens--
		return true
	}

	return false
}

// Wait blocks until a token is available
func (rl *RateLimiter) Wait() {
	for !rl.Allow() {
		time.Sleep(100 * time.Millisecond)
	}
}

// refill adds tokens based on elapsed time
func (rl *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(rl.lastRefillTime).Seconds()

	tokensToAdd := elapsed * rl.refillRate
	rl.tokens += tokensToAdd

	if rl.tokens > rl.capacity {
		rl.tokens = rl.capacity
	}

	rl.lastRefillTime = now
}

// GetRemainingTokens returns the number of remaining tokens
func (rl *RateLimiter) GetRemainingTokens() float64 {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	rl.refill()
	return rl.tokens
}

// DomainRateLimiter manages rate limiting per domain
type DomainRateLimiter struct {
	limiters      map[string]*RateLimiter
	mutex         sync.RWMutex
	globalLimiter *RateLimiter
}

// NewDomainRateLimiter creates a new domain-based rate limiter
func NewDomainRateLimiter(requestsPerMinute int) *DomainRateLimiter {
	return &DomainRateLimiter{
		limiters:      make(map[string]*RateLimiter),
		globalLimiter: NewRateLimiter(requestsPerMinute),
	}
}

// Allow checks if a request is allowed for the given domain
func (drl *DomainRateLimiter) Allow(domain string) bool {
	// Always check global limiter first
	if !drl.globalLimiter.Allow() {
		return false
	}

	drl.mutex.Lock()
	defer drl.mutex.Unlock()

	// Get or create domain-specific limiter
	limiter, exists := drl.limiters[domain]
	if !exists {
		// Use same rate as global limiter for domain-specific
		limiter = NewRateLimiter(int(drl.globalLimiter.capacity))
		drl.limiters[domain] = limiter
	}

	return limiter.Allow()
}

// Wait blocks until a token is available for the given domain
func (drl *DomainRateLimiter) Wait(domain string) {
	for !drl.Allow(domain) {
		time.Sleep(100 * time.Millisecond)
	}
}

// GetRemainingTokens returns remaining tokens for a domain
func (drl *DomainRateLimiter) GetRemainingTokens(domain string) float64 {
	drl.mutex.RLock()
	defer drl.mutex.RUnlock()

	if limiter, exists := drl.limiters[domain]; exists {
		return limiter.GetRemainingTokens()
	}

	return drl.globalLimiter.GetRemainingTokens()
}

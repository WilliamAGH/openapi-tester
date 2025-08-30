package utils

import (
	"fmt"
	"math"
	"net/http"
	"time"
)

// RetryConfig holds retry configuration
type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   time.Second,
		MaxDelay:    30 * time.Second,
	}
}

// RetryFunc represents a function that can be retried
type RetryFunc func() (*http.Response, error)

// ShouldRetry determines if a request should be retried based on the response
func ShouldRetry(resp *http.Response, err error) bool {
	// Retry on network errors
	if err != nil {
		return true
	}

	// Retry on specific HTTP status codes
	if resp != nil {
		switch resp.StatusCode {
		case http.StatusRequestTimeout,
			http.StatusTooManyRequests,
			http.StatusInternalServerError,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
			return true
		}
	}

	return false
}

// CalculateBackoffDelay calculates the delay for exponential backoff
func CalculateBackoffDelay(attempt int, config RetryConfig) time.Duration {
	// Exponential backoff: baseDelay * 2^(attempt-1)
	delay := float64(config.BaseDelay) * math.Pow(2, float64(attempt-1))

	// Cap at max delay
	if delay > float64(config.MaxDelay) {
		delay = float64(config.MaxDelay)
	}

	return time.Duration(delay)
}

// RetryWithBackoff executes a function with retry logic and exponential backoff
func RetryWithBackoff(fn RetryFunc, config RetryConfig) (*http.Response, error) {
	var lastResp *http.Response
	var lastErr error

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		resp, err := fn()

		// If successful or shouldn't retry, return immediately
		if !ShouldRetry(resp, err) {
			return resp, err
		}

		lastResp = resp
		lastErr = err

		// Don't delay on the last attempt
		if attempt < config.MaxAttempts {
			delay := CalculateBackoffDelay(attempt, config)
			time.Sleep(delay)
		}
	}

	// All attempts failed
	if lastErr != nil {
		return lastResp, fmt.Errorf("failed after %d attempts: %w", config.MaxAttempts, lastErr)
	}
	return lastResp, fmt.Errorf("failed after %d attempts with status %s", config.MaxAttempts, lastResp.Status)
}

package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"openapi-tester/internal/utils"
)

// Client represents an HTTP client with custom configuration
type Client struct {
	httpClient  *http.Client
	baseURL     string
	timeout     time.Duration
	retryConfig utils.RetryConfig
	rateLimiter *utils.DomainRateLimiter
	authConfig  *AuthConfig
}

// NewClient creates a new HTTP client
func NewClient(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout:     timeout,
		retryConfig: utils.DefaultRetryConfig(),
		rateLimiter: utils.NewDomainRateLimiter(120), // 120 requests per minute default
		authConfig:  NewAuthConfig(),
	}
}

// SetRetryConfig sets the retry configuration
func (c *Client) SetRetryConfig(config utils.RetryConfig) {
	c.retryConfig = config
}

// SetRateLimit sets the rate limit (requests per minute)
func (c *Client) SetRateLimit(requestsPerMinute int) {
	c.rateLimiter = utils.NewDomainRateLimiter(requestsPerMinute)
}

// SetAuthConfig sets the authentication configuration
func (c *Client) SetAuthConfig(config *AuthConfig) {
	c.authConfig = config
}

// FetchOpenAPISpec fetches the OpenAPI specification from the given URL
func (c *Client) FetchOpenAPISpec(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set common headers
	req.Header.Set("User-Agent", "OpenAPI-Tester/1.0")
	req.Header.Set("Accept", "application/json, application/yaml, */*")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch OpenAPI spec: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// MakeRequest makes an HTTP request with the specified method, URL, and body
func (c *Client) MakeRequest(method, url string, body []byte, headers map[string]string) (*http.Response, error) {
	// Extract domain for rate limiting
	domain := extractDomain(url)

	// Apply rate limiting
	c.rateLimiter.Wait(domain)

	// Create the request function for retry logic
	requestFunc := func() (*http.Response, error) {
		var bodyReader io.Reader
		if body != nil {
			bodyReader = bytes.NewReader(body)
		}

		req, err := http.NewRequest(method, url, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set headers
		for key, value := range headers {
			req.Header.Set(key, value)
		}

		// Set default headers if not provided
		if _, exists := headers["User-Agent"]; !exists {
			req.Header.Set("User-Agent", "OpenAPI-Tester/1.0")
		}
		if _, exists := headers["Accept"]; !exists {
			req.Header.Set("Accept", "application/json, */*")
		}
		if body != nil && req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}

		// Apply authentication
		if c.authConfig != nil {
			if err := c.authConfig.ApplyAuth(req); err != nil {
				return nil, fmt.Errorf("failed to apply authentication: %w", err)
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make request: %w", err)
		}

		return resp, nil
	}

	// Execute with retry logic
	resp, err := utils.RetryWithBackoff(requestFunc, c.retryConfig)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// extractDomain extracts the domain from a URL for rate limiting
func extractDomain(url string) string {
	// Simple domain extraction - in a real implementation, you'd use url.Parse
	// For now, just return a default domain
	return "default"
}

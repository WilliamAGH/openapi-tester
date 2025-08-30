package core

import (
	"fmt"
	"sync"
	"time"

	"openapi-tester/internal/api"
	"openapi-tester/internal/utils"
)

// TestResult represents the result of a single endpoint test
type TestResult struct {
	Endpoint     api.Endpoint
	StatusCode   int
	ResponseTime time.Duration
	Error        error
	IsCached     bool
	Timestamp    time.Time
}

// DomainResult represents the aggregated results for a domain
type DomainResult struct {
	Name      string
	Endpoints []api.Endpoint
	Results   []TestResult
	Completed int
	Total     int
	Status    string // "pending", "running", "completed", "failed"
	StartTime time.Time
	EndTime   time.Time
}

// Tester handles the API testing logic
type Tester struct {
	config    *Config
	client    *api.Client
	spec      *api.OpenAPISpec
	domains   map[string][]api.Endpoint
	results   map[string]*DomainResult
	mutex     sync.RWMutex
	isRunning bool
}

// NewTester creates a new tester instance
func NewTester() *Tester {
	return &Tester{
		client:  api.NewClient(30 * time.Second), // Default timeout, will be overridden by config
		domains: make(map[string][]api.Endpoint),
		results: make(map[string]*DomainResult),
	}
}

// SetConfig sets the configuration for the tester
func (t *Tester) SetConfig(config *Config) {
	t.config = config

	// Update client configuration
	t.client.SetRateLimit(config.RateLimiting.RequestsPerMinute)
	t.client.SetRetryConfig(utils.RetryConfig{
		MaxAttempts: config.OpenAPI.RetryAttempts,
		BaseDelay:   time.Duration(config.RateLimiting.BackoffBaseDelay) * time.Second,
		MaxDelay:    time.Duration(config.RateLimiting.BackoffMaxDelay) * time.Second,
	})

	// Update client timeout
	t.client = api.NewClient(time.Duration(config.OpenAPI.Timeout) * time.Second)

	// Set authentication
	authConfig := api.NewAuthConfig()
	switch config.Authentication.Method {
	case "bearer":
		authConfig.SetBearerToken(config.Authentication.Token)
	case "api_key":
		authConfig.SetAPIKey(config.Authentication.APIKeyHeader, config.Authentication.APIKeyValue)
	case "basic":
		authConfig.SetBasicAuth(config.Authentication.Token, config.Authentication.APIKeyValue) // Using token as username for now
	}
	t.client.SetAuthConfig(authConfig)
}

// LoadOpenAPISpec loads and parses the OpenAPI specification
func (t *Tester) LoadOpenAPISpec(url string) error {
	// Fetch the spec
	data, err := t.client.FetchOpenAPISpec(url)
	if err != nil {
		return fmt.Errorf("failed to fetch OpenAPI spec: %w", err)
	}

	// Parse the spec
	spec, err := api.ParseOpenAPISpec(data)
	if err != nil {
		return fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}

	t.spec = spec
	t.domains = spec.GroupEndpointsByTags()

	// Initialize domain results
	t.mutex.Lock()
	for domain, endpoints := range t.domains {
		t.results[domain] = &DomainResult{
			Name:      domain,
			Endpoints: endpoints,
			Total:     len(endpoints),
			Status:    "pending",
		}
	}
	t.mutex.Unlock()

	return nil
}

// StartTesting starts the testing process
func (t *Tester) StartTesting() error {
	if t.spec == nil {
		return fmt.Errorf("OpenAPI spec not loaded")
	}

	t.isRunning = true

	// Start testing domains concurrently or sequentially based on config
	if t.config.Testing.DomainsParallel {
		return t.startConcurrentTesting()
	}
	return t.startSequentialTesting()
}

// startConcurrentTesting starts testing all domains concurrently
func (t *Tester) startConcurrentTesting() error {
	var wg sync.WaitGroup

	for domain := range t.domains {
		wg.Add(1)
		go func(d string) {
			defer wg.Done()
			t.testDomain(d)
		}(domain)
	}

	wg.Wait()
	t.isRunning = false
	return nil
}

// startSequentialTesting starts testing domains one by one
func (t *Tester) startSequentialTesting() error {
	for domain := range t.domains {
		if !t.isRunning {
			break
		}
		t.testDomain(domain)
	}
	t.isRunning = false
	return nil
}

// testDomain tests all endpoints in a specific domain
func (t *Tester) testDomain(domain string) {
	t.mutex.Lock()
	domainResult := t.results[domain]
	domainResult.Status = "running"
	domainResult.StartTime = time.Now()
	t.mutex.Unlock()

	endpoints := t.domains[domain]

	for _, endpoint := range endpoints {
		if !t.isRunning {
			break
		}

		result := t.testEndpoint(endpoint)
		domainResult.Results = append(domainResult.Results, result)
		domainResult.Completed++

		// Small delay between requests to be respectful
		time.Sleep(100 * time.Millisecond)
	}

	t.mutex.Lock()
	domainResult.EndTime = time.Now()
	if domainResult.Completed == domainResult.Total {
		domainResult.Status = "completed"
	} else {
		domainResult.Status = "failed"
	}
	t.mutex.Unlock()
}

// testEndpoint tests a single endpoint
func (t *Tester) testEndpoint(endpoint api.Endpoint) TestResult {
	startTime := time.Now()

	// For now, just construct a basic URL - in a real implementation,
	// you'd need to handle path parameters, query parameters, etc.
	url := "http://example.com" + endpoint.Path // Placeholder

	resp, err := t.client.MakeRequest(endpoint.Method, url, nil, nil)

	responseTime := time.Since(startTime)

	result := TestResult{
		Endpoint:     endpoint,
		ResponseTime: responseTime,
		Error:        err,
		Timestamp:    time.Now(),
		IsCached:     false, // Would need cache detection logic
	}

	if resp != nil {
		result.StatusCode = resp.StatusCode
		resp.Body.Close()
	}

	return result
}

// StopTesting stops the testing process
func (t *Tester) StopTesting() {
	t.isRunning = false
}

// GetResults returns the current test results
func (t *Tester) GetResults() map[string]*DomainResult {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	// Return a copy to avoid race conditions
	results := make(map[string]*DomainResult)
	for k, v := range t.results {
		results[k] = v
	}
	return results
}

// GetConfig returns the current configuration
func (t *Tester) GetConfig() *Config {
	return t.config
}

// IsRunning returns whether testing is currently running
func (t *Tester) IsRunning() bool {
	return t.isRunning
}

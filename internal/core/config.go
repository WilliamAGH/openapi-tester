package core

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration
type Config struct {
	OpenAPI struct {
		URL           string `yaml:"url"`
		Timeout       int    `yaml:"timeout"`
		RetryAttempts int    `yaml:"retry_attempts"`
	} `yaml:"openapi"`

	Authentication struct {
		Method       string `yaml:"method"`
		Token        string `yaml:"token"`
		APIKeyHeader string `yaml:"api_key_header"`
		APIKeyValue  string `yaml:"api_key_value"`
	} `yaml:"authentication"`

	RateLimiting struct {
		RequestsPerMinute int    `yaml:"requests_per_minute"`
		BackoffBaseDelay  int    `yaml:"backoff_base_delay"`
		BackoffMaxDelay   int    `yaml:"backoff_max_delay"`
		BypassSecret      string `yaml:"bypass_secret"`
	} `yaml:"rate_limiting"`

	UI struct {
		Theme  string `yaml:"theme"`
		Colors struct {
			Success string `yaml:"success"`
			Error   string `yaml:"error"`
			Warning string `yaml:"warning"`
			Info    string `yaml:"info"`
		} `yaml:"colors"`
	} `yaml:"ui"`

	Testing struct {
		Concurrency          int  `yaml:"concurrency"`
		DomainsParallel      bool `yaml:"domains_parallel"`
		IncludeAuthEndpoints bool `yaml:"include_auth_endpoints"`
		CacheDetection       bool `yaml:"cache_detection"`
		ResponseValidation   bool `yaml:"response_validation"`
	} `yaml:"testing"`
}

// NewConfig creates a new configuration with default values
func NewConfig() *Config {
	config := &Config{}

	// Set defaults
	config.OpenAPI.Timeout = 10
	config.OpenAPI.RetryAttempts = 3

	config.Authentication.Method = "none"

	config.RateLimiting.RequestsPerMinute = 120
	config.RateLimiting.BackoffBaseDelay = 1
	config.RateLimiting.BackoffMaxDelay = 30

	config.UI.Theme = "dark"
	config.UI.Colors.Success = "green"
	config.UI.Colors.Error = "red"
	config.UI.Colors.Warning = "yellow"
	config.UI.Colors.Info = "blue"

	config.Testing.Concurrency = 5
	config.Testing.DomainsParallel = false
	config.Testing.IncludeAuthEndpoints = false
	config.Testing.CacheDetection = true
	config.Testing.ResponseValidation = true

	return config
}

// LoadFromFile loads configuration from a YAML file
func (c *Config) LoadFromFile(filename string) error {
	// Check if file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return err
	}

	// Read file
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	// Parse YAML
	return yaml.Unmarshal(data, c)
}

// SaveToFile saves configuration to a YAML file
func (c *Config) SaveToFile(filename string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Marshal to YAML
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	// Write file
	return os.WriteFile(filename, data, 0644)
}

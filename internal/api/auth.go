package api

import (
	"fmt"
	"net/http"
)

// AuthMethod represents different authentication methods
type AuthMethod string

const (
	AuthNone   AuthMethod = "none"
	AuthBearer AuthMethod = "bearer"
	AuthAPIKey AuthMethod = "api_key"
	AuthBasic  AuthMethod = "basic"
	AuthCustom AuthMethod = "custom"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	Method        AuthMethod
	Token         string
	APIKeyHeader  string
	APIKeyValue   string
	Username      string
	Password      string
	CustomHeaders map[string]string
}

// NewAuthConfig creates a new authentication configuration
func NewAuthConfig() *AuthConfig {
	return &AuthConfig{
		Method:        AuthNone,
		CustomHeaders: make(map[string]string),
	}
}

// ApplyAuth applies authentication to an HTTP request
func (auth *AuthConfig) ApplyAuth(req *http.Request) error {
	switch auth.Method {
	case AuthBearer:
		if auth.Token == "" {
			return fmt.Errorf("bearer token is required")
		}
		req.Header.Set("Authorization", "Bearer "+auth.Token)

	case AuthAPIKey:
		if auth.APIKeyHeader == "" || auth.APIKeyValue == "" {
			return fmt.Errorf("API key header and value are required")
		}
		req.Header.Set(auth.APIKeyHeader, auth.APIKeyValue)

	case AuthBasic:
		if auth.Username == "" || auth.Password == "" {
			return fmt.Errorf("username and password are required for basic auth")
		}
		req.SetBasicAuth(auth.Username, auth.Password)

	case AuthCustom:
		for key, value := range auth.CustomHeaders {
			req.Header.Set(key, value)
		}

	case AuthNone:
		// No authentication
		return nil

	default:
		return fmt.Errorf("unsupported authentication method: %s", auth.Method)
	}

	return nil
}

// SetBearerToken sets bearer token authentication
func (auth *AuthConfig) SetBearerToken(token string) {
	auth.Method = AuthBearer
	auth.Token = token
}

// SetAPIKey sets API key authentication
func (auth *AuthConfig) SetAPIKey(header, value string) {
	auth.Method = AuthAPIKey
	auth.APIKeyHeader = header
	auth.APIKeyValue = value
}

// SetBasicAuth sets basic authentication
func (auth *AuthConfig) SetBasicAuth(username, password string) {
	auth.Method = AuthBasic
	auth.Username = username
	auth.Password = password
}

// AddCustomHeader adds a custom header for authentication
func (auth *AuthConfig) AddCustomHeader(key, value string) {
	if auth.Method != AuthCustom {
		auth.Method = AuthCustom
	}
	auth.CustomHeaders[key] = value
}

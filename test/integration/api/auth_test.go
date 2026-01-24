package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// AuthToken represents an API authentication token
type AuthToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	UserID    string    `json:"user_id"`
	Scope     []string  `json:"scope"`
}

// AuthRequest represents an authentication request
type AuthRequest struct {
	APIKey    string `json:"api_key"`
	APISecret string `json:"api_secret"`
}

// AuthResponse represents an authentication response
type AuthResponse struct {
	Success bool       `json:"success"`
	Token   *AuthToken `json:"token,omitempty"`
	Error   string     `json:"error,omitempty"`
}

// MockAuthService provides authentication testing functionality
type MockAuthService struct {
	mu           sync.RWMutex
	validKeys    map[string]string // api_key -> api_secret
	tokens       map[string]*AuthToken
	revokedKeys  map[string]bool
	callStats    map[string]int
	failureMode  bool
	customErrors map[string]error
}

// NewMockAuthService creates a new mock authentication service
func NewMockAuthService() *MockAuthService {
	return &MockAuthService{
		validKeys:    make(map[string]string),
		tokens:       make(map[string]*AuthToken),
		revokedKeys:  make(map[string]bool),
		callStats:    make(map[string]int),
		customErrors: make(map[string]error),
	}
}

// RegisterAPIKey registers a valid API key pair
func (m *MockAuthService) RegisterAPIKey(apiKey, apiSecret string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.validKeys[apiKey] = apiSecret
}

// RevokeAPIKey marks an API key as revoked
func (m *MockAuthService) RevokeAPIKey(apiKey string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.revokedKeys[apiKey] = true
}

// SetFailureMode enables/disables failure mode for testing
func (m *MockAuthService) SetFailureMode(enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failureMode = enabled
}

// SetCustomError sets a custom error for a specific operation
func (m *MockAuthService) SetCustomError(operation string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.customErrors[operation] = err
}

// Authenticate validates credentials and returns a token
func (m *MockAuthService) Authenticate(ctx context.Context, apiKey, apiSecret string) (*AuthToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.callStats["Authenticate"]++

	if m.failureMode {
		return nil, errors.New("authentication service unavailable")
	}

	if err, ok := m.customErrors["Authenticate"]; ok {
		return nil, err
	}

	if m.revokedKeys[apiKey] {
		return nil, errors.New("API key has been revoked")
	}

	expectedSecret, ok := m.validKeys[apiKey]
	if !ok {
		return nil, errors.New("invalid API key")
	}

	if expectedSecret != apiSecret {
		return nil, errors.New("invalid API secret")
	}

	token := &AuthToken{
		Token:     "tok_" + apiKey + "_" + time.Now().Format("20060102150405"),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		UserID:    "user_" + apiKey,
		Scope:     []string{"read", "write", "trade"},
	}

	m.tokens[token.Token] = token
	return token, nil
}

// ValidateToken checks if a token is valid
func (m *MockAuthService) ValidateToken(ctx context.Context, tokenStr string) (*AuthToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	m.callStats["ValidateToken"]++

	if m.failureMode {
		return nil, errors.New("token validation service unavailable")
	}

	token, ok := m.tokens[tokenStr]
	if !ok {
		return nil, errors.New("invalid token")
	}

	if time.Now().After(token.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	return token, nil
}

// RefreshToken generates a new token from an existing valid token
func (m *MockAuthService) RefreshToken(ctx context.Context, oldToken string) (*AuthToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.callStats["RefreshToken"]++

	token, ok := m.tokens[oldToken]
	if !ok {
		return nil, errors.New("invalid token")
	}

	// Create new token with extended expiry
	newToken := &AuthToken{
		Token:     "tok_refreshed_" + time.Now().Format("20060102150405"),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		UserID:    token.UserID,
		Scope:     token.Scope,
	}

	// Invalidate old token
	delete(m.tokens, oldToken)
	m.tokens[newToken.Token] = newToken

	return newToken, nil
}

// RevokeToken invalidates a token
func (m *MockAuthService) RevokeToken(ctx context.Context, tokenStr string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.callStats["RevokeToken"]++

	if _, ok := m.tokens[tokenStr]; !ok {
		return errors.New("token not found")
	}

	delete(m.tokens, tokenStr)
	return nil
}

// GetCallStats returns the call statistics
func (m *MockAuthService) GetCallStats() map[string]int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	stats := make(map[string]int)
	for k, v := range m.callStats {
		stats[k] = v
	}
	return stats
}

// createAuthHandler creates an HTTP handler for authentication endpoints
func createAuthHandler(authService *MockAuthService) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/auth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req AuthRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, "invalid request body", http.StatusBadRequest)
			return
		}

		token, err := authService.Authenticate(r.Context(), req.APIKey, req.APISecret)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusUnauthorized)
			return
		}

		writeJSON(w, AuthResponse{Success: true, Token: token}, http.StatusOK)
	})

	mux.HandleFunc("/auth/validate", func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			writeJSONError(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		token, err := authService.ValidateToken(r.Context(), tokenStr)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusUnauthorized)
			return
		}

		writeJSON(w, AuthResponse{Success: true, Token: token}, http.StatusOK)
	})

	mux.HandleFunc("/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			writeJSONError(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		newToken, err := authService.RefreshToken(r.Context(), tokenStr)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusUnauthorized)
			return
		}

		writeJSON(w, AuthResponse{Success: true, Token: newToken}, http.StatusOK)
	})

	mux.HandleFunc("/auth/revoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			writeJSONError(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		if err := authService.RevokeToken(r.Context(), tokenStr); err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeJSON(w, map[string]bool{"success": true}, http.StatusOK)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(AuthResponse{Success: false, Error: message})
}

// TestAuthenticationSuccess tests successful authentication flow
func TestAuthenticationSuccess(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Test authentication
	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !authResp.Success {
		t.Errorf("expected success to be true")
	}

	if authResp.Token == nil {
		t.Fatalf("expected token to be present")
	}

	if authResp.Token.Token == "" {
		t.Error("expected non-empty token")
	}

	if authResp.Token.UserID == "" {
		t.Error("expected non-empty user ID")
	}

	if len(authResp.Token.Scope) == 0 {
		t.Error("expected non-empty scope")
	}
}

// TestAuthenticationInvalidCredentials tests authentication with invalid credentials
func TestAuthenticationInvalidCredentials(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name      string
		apiKey    string
		apiSecret string
	}{
		{"invalid key", "wrong_key", "test_secret"},
		{"invalid secret", "test_key", "wrong_secret"},
		{"both invalid", "wrong_key", "wrong_secret"},
		{"empty key", "", "test_secret"},
		{"empty secret", "test_key", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			reqBody := `{"api_key": "` + tc.apiKey + `", "api_secret": "` + tc.apiSecret + `"}`
			resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected status 401, got %d", resp.StatusCode)
			}
		})
	}
}

// TestAuthenticationRevokedKey tests authentication with a revoked API key
func TestAuthenticationRevokedKey(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")
	authService.RevokeAPIKey("test_key")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", resp.StatusCode)
	}

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if authResp.Success {
		t.Error("expected success to be false for revoked key")
	}

	if !strings.Contains(authResp.Error, "revoked") {
		t.Errorf("expected error to mention 'revoked', got: %s", authResp.Error)
	}
}

// TestTokenValidation tests token validation flow
func TestTokenValidation(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First authenticate to get a token
	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("failed to authenticate: %v", err)
	}

	var authResp AuthResponse
	json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()

	token := authResp.Token.Token

	// Validate the token
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/auth/validate", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var validateResp AuthResponse
	json.NewDecoder(resp.Body).Decode(&validateResp)

	if !validateResp.Success {
		t.Error("expected token validation to succeed")
	}
}

// TestTokenValidationInvalid tests validation with invalid tokens
func TestTokenValidationInvalid(t *testing.T) {
	authService := NewMockAuthService()
	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name   string
		token  string
		status int
	}{
		{"invalid token", "invalid_token_123", http.StatusUnauthorized},
		{"empty token", "", http.StatusUnauthorized},
		{"malformed token", "not-a-valid-format", http.StatusUnauthorized},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, server.URL+"/auth/validate", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.status {
				t.Errorf("expected status %d, got %d", tc.status, resp.StatusCode)
			}
		})
	}
}

// TestTokenRefresh tests token refresh flow
func TestTokenRefresh(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First authenticate to get a token
	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, _ := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	var authResp AuthResponse
	json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()

	oldToken := authResp.Token.Token

	// Refresh the token
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+oldToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to refresh token: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var refreshResp AuthResponse
	json.NewDecoder(resp.Body).Decode(&refreshResp)

	if !refreshResp.Success {
		t.Error("expected token refresh to succeed")
	}

	if refreshResp.Token.Token == oldToken {
		t.Error("expected new token to be different from old token")
	}

	// Verify old token is now invalid
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/auth/validate", nil)
	req.Header.Set("Authorization", "Bearer "+oldToken)
	resp, _ = client.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Error("expected old token to be invalid after refresh")
	}
}

// TestTokenRevocation tests token revocation flow
func TestTokenRevocation(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First authenticate to get a token
	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, _ := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	var authResp AuthResponse
	json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()

	token := authResp.Token.Token

	// Revoke the token
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/auth/revoke", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to revoke token: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	// Verify token is now invalid
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/auth/validate", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = client.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Error("expected revoked token to be invalid")
	}
}

// TestAuthenticationServiceUnavailable tests behavior when auth service is down
func TestAuthenticationServiceUnavailable(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")
	authService.SetFailureMode(true)

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
	resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401 when service unavailable, got %d", resp.StatusCode)
	}
}

// TestConcurrentAuthentication tests concurrent authentication requests
func TestConcurrentAuthentication(t *testing.T) {
	authService := NewMockAuthService()
	for i := 0; i < 10; i++ {
		authService.RegisterAPIKey("test_key_"+string(rune('0'+i)), "test_secret")
	}

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	var wg sync.WaitGroup
	results := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			reqBody := `{"api_key": "test_key_` + string(rune('0'+idx)) + `", "api_secret": "test_secret"}`
			resp, err := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
			if err != nil {
				results <- false
				return
			}
			defer resp.Body.Close()

			results <- resp.StatusCode == http.StatusOK
		}(i)
	}

	wg.Wait()
	close(results)

	successCount := 0
	for success := range results {
		if success {
			successCount++
		}
	}

	if successCount != 10 {
		t.Errorf("expected all 10 concurrent authentications to succeed, got %d", successCount)
	}
}

// TestAuthenticationCallStats tests that authentication calls are properly tracked
func TestAuthenticationCallStats(t *testing.T) {
	authService := NewMockAuthService()
	authService.RegisterAPIKey("test_key", "test_secret")

	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Make several authentication requests
	for i := 0; i < 5; i++ {
		reqBody := `{"api_key": "test_key", "api_secret": "test_secret"}`
		resp, _ := http.Post(server.URL+"/auth/token", "application/json", strings.NewReader(reqBody))
		resp.Body.Close()
	}

	stats := authService.GetCallStats()
	if stats["Authenticate"] != 5 {
		t.Errorf("expected 5 Authenticate calls, got %d", stats["Authenticate"])
	}
}

// TestMissingAuthorizationHeader tests requests without authorization header
func TestMissingAuthorizationHeader(t *testing.T) {
	authService := NewMockAuthService()
	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	endpoints := []string{"/auth/validate", "/auth/refresh", "/auth/revoke"}

	for _, endpoint := range endpoints {
		t.Run(endpoint, func(t *testing.T) {
			method := http.MethodGet
			if endpoint == "/auth/refresh" || endpoint == "/auth/revoke" {
				method = http.MethodPost
			}

			req, _ := http.NewRequest(method, server.URL+endpoint, nil)
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected status 401 for missing auth header, got %d", resp.StatusCode)
			}
		})
	}
}

// TestAuthenticationMethodNotAllowed tests wrong HTTP methods
func TestAuthenticationMethodNotAllowed(t *testing.T) {
	authService := NewMockAuthService()
	handler := createAuthHandler(authService)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		endpoint string
		method   string
	}{
		{"/auth/token", http.MethodGet},
		{"/auth/token", http.MethodDelete},
		{"/auth/refresh", http.MethodGet},
		{"/auth/revoke", http.MethodGet},
	}

	for _, tc := range testCases {
		t.Run(tc.method+" "+tc.endpoint, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, server.URL+tc.endpoint, nil)
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusMethodNotAllowed {
				t.Errorf("expected status 405, got %d", resp.StatusCode)
			}
		})
	}
}

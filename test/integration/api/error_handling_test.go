package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ErrorCode represents a standardized API error code
type ErrorCode string

const (
	ErrCodeBadRequest          ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized        ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden           ErrorCode = "FORBIDDEN"
	ErrCodeNotFound            ErrorCode = "NOT_FOUND"
	ErrCodeMethodNotAllowed    ErrorCode = "METHOD_NOT_ALLOWED"
	ErrCodeConflict            ErrorCode = "CONFLICT"
	ErrCodeUnprocessableEntity ErrorCode = "UNPROCESSABLE_ENTITY"
	ErrCodeTooManyRequests     ErrorCode = "TOO_MANY_REQUESTS"
	ErrCodeInternalError       ErrorCode = "INTERNAL_ERROR"
	ErrCodeServiceUnavailable  ErrorCode = "SERVICE_UNAVAILABLE"
	ErrCodeTimeout             ErrorCode = "TIMEOUT"
)

// APIError represents a standardized API error response
type APIError struct {
	Code      ErrorCode `json:"code"`
	Message   string    `json:"message"`
	Details   string    `json:"details,omitempty"`
	RequestID string    `json:"request_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// ErrorResponse wraps an API error
type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   *APIError `json:"error"`
}

// MockResourceService simulates a service that can fail in various ways
type MockResourceService struct {
	resources     map[string]interface{}
	failureMode   string
	failureCount  int
	maxFailures   int
}

// NewMockResourceService creates a new mock resource service
func NewMockResourceService() *MockResourceService {
	return &MockResourceService{
		resources: make(map[string]interface{}),
	}
}

// SetFailureMode sets the failure mode for testing
func (m *MockResourceService) SetFailureMode(mode string, maxFailures int) {
	m.failureMode = mode
	m.maxFailures = maxFailures
	m.failureCount = 0
}

// AddResource adds a resource
func (m *MockResourceService) AddResource(id string, resource interface{}) {
	m.resources[id] = resource
}

// GetResource retrieves a resource
func (m *MockResourceService) GetResource(ctx context.Context, id string) (interface{}, error) {
	// Check for failure injection
	if m.failureMode != "" && (m.maxFailures == 0 || m.failureCount < m.maxFailures) {
		m.failureCount++
		switch m.failureMode {
		case "timeout":
			return nil, context.DeadlineExceeded
		case "internal":
			return nil, errors.New("internal server error")
		case "unavailable":
			return nil, errors.New("service unavailable")
		case "intermittent":
			if m.failureCount%2 == 1 {
				return nil, errors.New("intermittent failure")
			}
		}
	}

	resource, ok := m.resources[id]
	if !ok {
		return nil, errors.New("resource not found")
	}
	return resource, nil
}

// DeleteResource deletes a resource
func (m *MockResourceService) DeleteResource(ctx context.Context, id string) error {
	if _, ok := m.resources[id]; !ok {
		return errors.New("resource not found")
	}
	delete(m.resources, id)
	return nil
}

// ErrorHandler provides standardized error handling
type ErrorHandler struct {
	includeDetails bool
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(includeDetails bool) *ErrorHandler {
	return &ErrorHandler{includeDetails: includeDetails}
}

// HandleError writes a standardized error response
func (h *ErrorHandler) HandleError(w http.ResponseWriter, code ErrorCode, message string, status int, details string, requestID string) {
	apiErr := &APIError{
		Code:      code,
		Message:   message,
		RequestID: requestID,
		Timestamp: time.Now(),
	}

	if h.includeDetails && details != "" {
		apiErr.Details = details
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Success: false, Error: apiErr})
}

// createErrorHandlingHandler creates an HTTP handler for error handling tests
func createErrorHandlingHandler(service *MockResourceService, errorHandler *ErrorHandler) http.Handler {
	mux := http.NewServeMux()

	// Generate request ID middleware
	requestIDMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = "req-" + time.Now().Format("20060102150405")
			}
			w.Header().Set("X-Request-ID", requestID)
			r = r.WithContext(context.WithValue(r.Context(), "requestID", requestID))
			next(w, r)
		}
	}

	getRequestID := func(r *http.Request) string {
		if id, ok := r.Context().Value("requestID").(string); ok {
			return id
		}
		return ""
	}

	mux.HandleFunc("/api/resources/", requestIDMiddleware(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/resources/")
		requestID := getRequestID(r)

		switch r.Method {
		case http.MethodGet:
			resource, err := service.GetResource(r.Context(), id)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					errorHandler.HandleError(w, ErrCodeTimeout, "Request timed out", http.StatusGatewayTimeout, err.Error(), requestID)
					return
				}
				if strings.Contains(err.Error(), "not found") {
					errorHandler.HandleError(w, ErrCodeNotFound, "Resource not found", http.StatusNotFound, "", requestID)
					return
				}
				if strings.Contains(err.Error(), "unavailable") {
					errorHandler.HandleError(w, ErrCodeServiceUnavailable, "Service temporarily unavailable", http.StatusServiceUnavailable, err.Error(), requestID)
					return
				}
				errorHandler.HandleError(w, ErrCodeInternalError, "An unexpected error occurred", http.StatusInternalServerError, err.Error(), requestID)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": resource})

		case http.MethodDelete:
			if err := service.DeleteResource(r.Context(), id); err != nil {
				if strings.Contains(err.Error(), "not found") {
					errorHandler.HandleError(w, ErrCodeNotFound, "Resource not found", http.StatusNotFound, "", requestID)
					return
				}
				errorHandler.HandleError(w, ErrCodeInternalError, "Failed to delete resource", http.StatusInternalServerError, err.Error(), requestID)
				return
			}

			w.WriteHeader(http.StatusNoContent)

		default:
			errorHandler.HandleError(w, ErrCodeMethodNotAllowed, "Method not allowed", http.StatusMethodNotAllowed, "", requestID)
		}
	}))

	mux.HandleFunc("/api/protected", requestIDMiddleware(func(w http.ResponseWriter, r *http.Request) {
		requestID := getRequestID(r)
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			errorHandler.HandleError(w, ErrCodeUnauthorized, "Authentication required", http.StatusUnauthorized, "", requestID)
			return
		}

		if authHeader != "Bearer valid-token" {
			errorHandler.HandleError(w, ErrCodeForbidden, "Access denied", http.StatusForbidden, "", requestID)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": "protected content"})
	}))

	mux.HandleFunc("/api/conflict", requestIDMiddleware(func(w http.ResponseWriter, r *http.Request) {
		requestID := getRequestID(r)
		if r.Method == http.MethodPost {
			errorHandler.HandleError(w, ErrCodeConflict, "Resource already exists", http.StatusConflict, "", requestID)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	mux.HandleFunc("/api/unprocessable", requestIDMiddleware(func(w http.ResponseWriter, r *http.Request) {
		requestID := getRequestID(r)
		if r.Method == http.MethodPost {
			errorHandler.HandleError(w, ErrCodeUnprocessableEntity, "Unable to process request", http.StatusUnprocessableEntity, "Business rule violation", requestID)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	return mux
}

// TestNotFoundError tests 404 Not Found responses
func TestNotFoundError(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/nonexistent")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Success {
		t.Error("expected success to be false")
	}

	if errResp.Error.Code != ErrCodeNotFound {
		t.Errorf("expected error code %s, got %s", ErrCodeNotFound, errResp.Error.Code)
	}
}

// TestMethodNotAllowed tests 405 Method Not Allowed responses
func TestMethodNotAllowed(t *testing.T) {
	service := NewMockResourceService()
	service.AddResource("test-id", map[string]string{"name": "test"})

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodPatch, server.URL+"/api/resources/test-id", nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeMethodNotAllowed {
		t.Errorf("expected error code %s, got %s", ErrCodeMethodNotAllowed, errResp.Error.Code)
	}
}

// TestUnauthorizedError tests 401 Unauthorized responses
func TestUnauthorizedError(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	// No auth header
	resp, err := http.Get(server.URL + "/api/protected")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeUnauthorized {
		t.Errorf("expected error code %s, got %s", ErrCodeUnauthorized, errResp.Error.Code)
	}
}

// TestForbiddenError tests 403 Forbidden responses
func TestForbiddenError(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeForbidden {
		t.Errorf("expected error code %s, got %s", ErrCodeForbidden, errResp.Error.Code)
	}
}

// TestConflictError tests 409 Conflict responses
func TestConflictError(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Post(server.URL+"/api/conflict", "application/json", nil)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected status 409, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeConflict {
		t.Errorf("expected error code %s, got %s", ErrCodeConflict, errResp.Error.Code)
	}
}

// TestUnprocessableEntityError tests 422 Unprocessable Entity responses
func TestUnprocessableEntityError(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Post(server.URL+"/api/unprocessable", "application/json", nil)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeUnprocessableEntity {
		t.Errorf("expected error code %s, got %s", ErrCodeUnprocessableEntity, errResp.Error.Code)
	}

	if errResp.Error.Details == "" {
		t.Error("expected error details to be present")
	}
}

// TestInternalServerError tests 500 Internal Server Error responses
func TestInternalServerError(t *testing.T) {
	service := NewMockResourceService()
	service.SetFailureMode("internal", 1)

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/any-id")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeInternalError {
		t.Errorf("expected error code %s, got %s", ErrCodeInternalError, errResp.Error.Code)
	}
}

// TestServiceUnavailableError tests 503 Service Unavailable responses
func TestServiceUnavailableError(t *testing.T) {
	service := NewMockResourceService()
	service.SetFailureMode("unavailable", 1)

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/any-id")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeServiceUnavailable {
		t.Errorf("expected error code %s, got %s", ErrCodeServiceUnavailable, errResp.Error.Code)
	}
}

// TestTimeoutError tests 504 Gateway Timeout responses
func TestTimeoutError(t *testing.T) {
	service := NewMockResourceService()
	service.SetFailureMode("timeout", 1)

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/any-id")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusGatewayTimeout {
		t.Errorf("expected status 504, got %d", resp.StatusCode)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Code != ErrCodeTimeout {
		t.Errorf("expected error code %s, got %s", ErrCodeTimeout, errResp.Error.Code)
	}
}

// TestErrorResponseFormat tests that error responses have consistent format
func TestErrorResponseFormat(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/nonexistent")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	// Verify required fields
	if errResp.Error == nil {
		t.Fatal("expected error object to be present")
	}

	if errResp.Error.Code == "" {
		t.Error("expected error code to be present")
	}

	if errResp.Error.Message == "" {
		t.Error("expected error message to be present")
	}

	if errResp.Error.Timestamp.IsZero() {
		t.Error("expected error timestamp to be present")
	}
}

// TestRequestIDInErrorResponse tests that request ID is included in errors
func TestRequestIDInErrorResponse(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/resources/nonexistent", nil)
	req.Header.Set("X-Request-ID", "test-request-123")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Check request ID in response header
	responseRequestID := resp.Header.Get("X-Request-ID")
	if responseRequestID != "test-request-123" {
		t.Errorf("expected X-Request-ID header to be test-request-123, got %s", responseRequestID)
	}

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.RequestID != "test-request-123" {
		t.Errorf("expected request ID in error response, got %s", errResp.Error.RequestID)
	}
}

// TestErrorDetailsHidden tests that details are hidden when not enabled
func TestErrorDetailsHidden(t *testing.T) {
	service := NewMockResourceService()
	service.SetFailureMode("internal", 1)

	// Create handler with details disabled
	errorHandler := NewErrorHandler(false)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/resources/any-id")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var errResp ErrorResponse
	json.NewDecoder(resp.Body).Decode(&errResp)

	if errResp.Error.Details != "" {
		t.Error("expected error details to be hidden")
	}
}

// TestSuccessfulRequestAfterError tests recovery after error
func TestSuccessfulRequestAfterError(t *testing.T) {
	service := NewMockResourceService()
	service.AddResource("valid-id", map[string]string{"name": "valid resource"})
	service.SetFailureMode("intermittent", 0)

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First request fails
	resp1, _ := http.Get(server.URL + "/api/resources/valid-id")
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected first request to fail with 500, got %d", resp1.StatusCode)
	}

	// Second request succeeds
	resp2, err := http.Get(server.URL + "/api/resources/valid-id")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		t.Errorf("expected second request to succeed with 200, got %d", resp2.StatusCode)
	}
}

// TestDeleteResourceNotFound tests delete on non-existent resource
func TestDeleteResourceNotFound(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/api/resources/nonexistent", nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}
}

// TestSuccessfulDelete tests successful resource deletion
func TestSuccessfulDelete(t *testing.T) {
	service := NewMockResourceService()
	service.AddResource("delete-me", map[string]string{"name": "to be deleted"})

	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/api/resources/delete-me", nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", resp.StatusCode)
	}

	// Verify resource is gone
	resp2, _ := http.Get(server.URL + "/api/resources/delete-me")
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusNotFound {
		t.Error("expected deleted resource to return 404")
	}
}

// TestProtectedResourceSuccess tests successful access to protected resource
func TestProtectedResourceSuccess(t *testing.T) {
	service := NewMockResourceService()
	errorHandler := NewErrorHandler(true)
	handler := createErrorHandlingHandler(service, errorHandler)
	server := httptest.NewServer(handler)
	defer server.Close()

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

// TestAllHTTPErrorCodes tests all standard HTTP error codes
func TestAllHTTPErrorCodes(t *testing.T) {
	testCases := []struct {
		name         string
		setupService func(*MockResourceService)
		endpoint     string
		method       string
		headers      map[string]string
		expectedCode int
		expectedErr  ErrorCode
	}{
		{
			name:         "400 Bad Request not applicable here",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/resources/test",
			method:       http.MethodGet,
			expectedCode: http.StatusNotFound,
			expectedErr:  ErrCodeNotFound,
		},
		{
			name:         "401 Unauthorized",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/protected",
			method:       http.MethodGet,
			expectedCode: http.StatusUnauthorized,
			expectedErr:  ErrCodeUnauthorized,
		},
		{
			name:         "403 Forbidden",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/protected",
			method:       http.MethodGet,
			headers:      map[string]string{"Authorization": "Bearer wrong-token"},
			expectedCode: http.StatusForbidden,
			expectedErr:  ErrCodeForbidden,
		},
		{
			name:         "404 Not Found",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/resources/missing",
			method:       http.MethodGet,
			expectedCode: http.StatusNotFound,
			expectedErr:  ErrCodeNotFound,
		},
		{
			name: "405 Method Not Allowed",
			setupService: func(s *MockResourceService) {
				s.AddResource("test", "data")
			},
			endpoint:     "/api/resources/test",
			method:       http.MethodPut,
			expectedCode: http.StatusMethodNotAllowed,
			expectedErr:  ErrCodeMethodNotAllowed,
		},
		{
			name:         "409 Conflict",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/conflict",
			method:       http.MethodPost,
			expectedCode: http.StatusConflict,
			expectedErr:  ErrCodeConflict,
		},
		{
			name:         "422 Unprocessable Entity",
			setupService: func(s *MockResourceService) {},
			endpoint:     "/api/unprocessable",
			method:       http.MethodPost,
			expectedCode: http.StatusUnprocessableEntity,
			expectedErr:  ErrCodeUnprocessableEntity,
		},
		{
			name: "500 Internal Server Error",
			setupService: func(s *MockResourceService) {
				s.SetFailureMode("internal", 1)
			},
			endpoint:     "/api/resources/test",
			method:       http.MethodGet,
			expectedCode: http.StatusInternalServerError,
			expectedErr:  ErrCodeInternalError,
		},
		{
			name: "503 Service Unavailable",
			setupService: func(s *MockResourceService) {
				s.SetFailureMode("unavailable", 1)
			},
			endpoint:     "/api/resources/test",
			method:       http.MethodGet,
			expectedCode: http.StatusServiceUnavailable,
			expectedErr:  ErrCodeServiceUnavailable,
		},
		{
			name: "504 Gateway Timeout",
			setupService: func(s *MockResourceService) {
				s.SetFailureMode("timeout", 1)
			},
			endpoint:     "/api/resources/test",
			method:       http.MethodGet,
			expectedCode: http.StatusGatewayTimeout,
			expectedErr:  ErrCodeTimeout,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := NewMockResourceService()
			tc.setupService(service)

			errorHandler := NewErrorHandler(true)
			handler := createErrorHandlingHandler(service, errorHandler)
			server := httptest.NewServer(handler)
			defer server.Close()

			req, _ := http.NewRequest(tc.method, server.URL+tc.endpoint, nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.expectedCode {
				t.Errorf("expected status %d, got %d", tc.expectedCode, resp.StatusCode)
			}

			var errResp ErrorResponse
			json.NewDecoder(resp.Body).Decode(&errResp)

			if errResp.Error.Code != tc.expectedErr {
				t.Errorf("expected error code %s, got %s", tc.expectedErr, errResp.Error.Code)
			}
		})
	}
}

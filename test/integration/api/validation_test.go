package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// APIResponse represents a generic API response
type APIResponse struct {
	Success bool              `json:"success"`
	Data    interface{}       `json:"data,omitempty"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

// OrderRequest represents an order creation request
type OrderRequest struct {
	Symbol      string  `json:"symbol"`
	Side        string  `json:"side"`
	Quantity    int     `json:"quantity"`
	OrderType   string  `json:"order_type"`
	LimitPrice  float64 `json:"limit_price,omitempty"`
	StopPrice   float64 `json:"stop_price,omitempty"`
	TimeInForce string  `json:"time_in_force"`
}

// RequestValidator validates incoming requests
type RequestValidator struct{}

// NewRequestValidator creates a new request validator
func NewRequestValidator() *RequestValidator {
	return &RequestValidator{}
}

// ValidateOrderRequest validates an order request
func (v *RequestValidator) ValidateOrderRequest(req *OrderRequest) []ValidationError {
	var errors []ValidationError

	// Symbol validation
	if req.Symbol == "" {
		errors = append(errors, ValidationError{
			Field:   "symbol",
			Message: "symbol is required",
			Code:    "REQUIRED_FIELD",
		})
	} else if len(req.Symbol) > 10 {
		errors = append(errors, ValidationError{
			Field:   "symbol",
			Message: "symbol must be at most 10 characters",
			Code:    "MAX_LENGTH",
		})
	}

	// Side validation
	validSides := map[string]bool{"buy": true, "sell": true}
	if req.Side == "" {
		errors = append(errors, ValidationError{
			Field:   "side",
			Message: "side is required",
			Code:    "REQUIRED_FIELD",
		})
	} else if !validSides[strings.ToLower(req.Side)] {
		errors = append(errors, ValidationError{
			Field:   "side",
			Message: "side must be 'buy' or 'sell'",
			Code:    "INVALID_VALUE",
		})
	}

	// Quantity validation
	if req.Quantity <= 0 {
		errors = append(errors, ValidationError{
			Field:   "quantity",
			Message: "quantity must be positive",
			Code:    "INVALID_VALUE",
		})
	} else if req.Quantity > 10000 {
		errors = append(errors, ValidationError{
			Field:   "quantity",
			Message: "quantity exceeds maximum of 10000",
			Code:    "MAX_VALUE",
		})
	}

	// Order type validation
	validTypes := map[string]bool{"market": true, "limit": true, "stop": true, "stop_limit": true}
	if req.OrderType == "" {
		errors = append(errors, ValidationError{
			Field:   "order_type",
			Message: "order_type is required",
			Code:    "REQUIRED_FIELD",
		})
	} else if !validTypes[strings.ToLower(req.OrderType)] {
		errors = append(errors, ValidationError{
			Field:   "order_type",
			Message: "invalid order type",
			Code:    "INVALID_VALUE",
		})
	}

	// Price validation for limit/stop orders
	if strings.ToLower(req.OrderType) == "limit" || strings.ToLower(req.OrderType) == "stop_limit" {
		if req.LimitPrice <= 0 {
			errors = append(errors, ValidationError{
				Field:   "limit_price",
				Message: "limit_price is required for limit orders",
				Code:    "REQUIRED_FIELD",
			})
		}
	}

	if strings.ToLower(req.OrderType) == "stop" || strings.ToLower(req.OrderType) == "stop_limit" {
		if req.StopPrice <= 0 {
			errors = append(errors, ValidationError{
				Field:   "stop_price",
				Message: "stop_price is required for stop orders",
				Code:    "REQUIRED_FIELD",
			})
		}
	}

	// Time in force validation
	validTIF := map[string]bool{"day": true, "gtc": true, "ioc": true, "fok": true}
	if req.TimeInForce == "" {
		errors = append(errors, ValidationError{
			Field:   "time_in_force",
			Message: "time_in_force is required",
			Code:    "REQUIRED_FIELD",
		})
	} else if !validTIF[strings.ToLower(req.TimeInForce)] {
		errors = append(errors, ValidationError{
			Field:   "time_in_force",
			Message: "invalid time_in_force value",
			Code:    "INVALID_VALUE",
		})
	}

	return errors
}

// createValidationHandler creates an HTTP handler for validation testing
func createValidationHandler(validator *RequestValidator) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		contentType := r.Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "application/json") {
			writeValidationError(w, []ValidationError{{
				Field:   "Content-Type",
				Message: "Content-Type must be application/json",
				Code:    "INVALID_CONTENT_TYPE",
			}}, http.StatusUnsupportedMediaType)
			return
		}

		var req OrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeValidationError(w, []ValidationError{{
				Field:   "body",
				Message: "invalid JSON format",
				Code:    "INVALID_JSON",
			}}, http.StatusBadRequest)
			return
		}

		if errors := validator.ValidateOrderRequest(&req); len(errors) > 0 {
			writeValidationError(w, errors, http.StatusBadRequest)
			return
		}

		writeValidationSuccess(w, map[string]string{
			"order_id": "ORD-" + time.Now().Format("20060102150405"),
			"status":   "accepted",
		}, http.StatusCreated)
	})

	mux.HandleFunc("/api/positions", func(w http.ResponseWriter, r *http.Request) {
		// Support various query parameter validation
		symbol := r.URL.Query().Get("symbol")
		if symbol != "" && len(symbol) > 10 {
			writeValidationError(w, []ValidationError{{
				Field:   "symbol",
				Message: "symbol query parameter must be at most 10 characters",
				Code:    "MAX_LENGTH",
			}}, http.StatusBadRequest)
			return
		}

		limitStr := r.URL.Query().Get("limit")
		if limitStr != "" {
			var limit int
			if err := json.Unmarshal([]byte(limitStr), &limit); err != nil || limit < 1 || limit > 100 {
				writeValidationError(w, []ValidationError{{
					Field:   "limit",
					Message: "limit must be an integer between 1 and 100",
					Code:    "INVALID_VALUE",
				}}, http.StatusBadRequest)
				return
			}
		}

		writeValidationSuccess(w, []map[string]interface{}{}, http.StatusOK)
	})

	return mux
}

func writeValidationError(w http.ResponseWriter, errors []ValidationError, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{Success: false, Errors: errors})
}

func writeValidationSuccess(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{Success: true, Data: data})
}

// TestValidOrderRequest tests a valid order request
func TestValidOrderRequest(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "AAPL",
		Side:        "buy",
		Quantity:    100,
		OrderType:   "market",
		TimeInForce: "day",
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status 201, got %d", resp.StatusCode)
	}

	var apiResp APIResponse
	json.NewDecoder(resp.Body).Decode(&apiResp)

	if !apiResp.Success {
		t.Error("expected success to be true")
	}
}

// TestValidLimitOrder tests a valid limit order request
func TestValidLimitOrder(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "TSLA",
		Side:        "sell",
		Quantity:    50,
		OrderType:   "limit",
		LimitPrice:  250.00,
		TimeInForce: "gtc",
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status 201, got %d", resp.StatusCode)
	}
}

// TestMissingRequiredFields tests validation of missing required fields
func TestMissingRequiredFields(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name          string
		request       OrderRequest
		expectedField string
	}{
		{
			name:          "missing symbol",
			request:       OrderRequest{Side: "buy", Quantity: 100, OrderType: "market", TimeInForce: "day"},
			expectedField: "symbol",
		},
		{
			name:          "missing side",
			request:       OrderRequest{Symbol: "AAPL", Quantity: 100, OrderType: "market", TimeInForce: "day"},
			expectedField: "side",
		},
		{
			name:          "missing order_type",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: 100, TimeInForce: "day"},
			expectedField: "order_type",
		},
		{
			name:          "missing time_in_force",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: 100, OrderType: "market"},
			expectedField: "time_in_force",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.request)
			resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", resp.StatusCode)
			}

			var apiResp APIResponse
			json.NewDecoder(resp.Body).Decode(&apiResp)

			if apiResp.Success {
				t.Error("expected success to be false")
			}

			foundField := false
			for _, err := range apiResp.Errors {
				if err.Field == tc.expectedField {
					foundField = true
					break
				}
			}

			if !foundField {
				t.Errorf("expected error for field %s", tc.expectedField)
			}
		})
	}
}

// TestInvalidFieldValues tests validation of invalid field values
func TestInvalidFieldValues(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name          string
		request       OrderRequest
		expectedField string
		expectedCode  string
	}{
		{
			name:          "invalid side",
			request:       OrderRequest{Symbol: "AAPL", Side: "hold", Quantity: 100, OrderType: "market", TimeInForce: "day"},
			expectedField: "side",
			expectedCode:  "INVALID_VALUE",
		},
		{
			name:          "negative quantity",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: -5, OrderType: "market", TimeInForce: "day"},
			expectedField: "quantity",
			expectedCode:  "INVALID_VALUE",
		},
		{
			name:          "quantity too large",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: 50000, OrderType: "market", TimeInForce: "day"},
			expectedField: "quantity",
			expectedCode:  "MAX_VALUE",
		},
		{
			name:          "invalid order type",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: 100, OrderType: "whatever", TimeInForce: "day"},
			expectedField: "order_type",
			expectedCode:  "INVALID_VALUE",
		},
		{
			name:          "symbol too long",
			request:       OrderRequest{Symbol: "VERYLONGSYMBOL", Side: "buy", Quantity: 100, OrderType: "market", TimeInForce: "day"},
			expectedField: "symbol",
			expectedCode:  "MAX_LENGTH",
		},
		{
			name:          "invalid time in force",
			request:       OrderRequest{Symbol: "AAPL", Side: "buy", Quantity: 100, OrderType: "market", TimeInForce: "forever"},
			expectedField: "time_in_force",
			expectedCode:  "INVALID_VALUE",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.request)
			resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", resp.StatusCode)
			}

			var apiResp APIResponse
			json.NewDecoder(resp.Body).Decode(&apiResp)

			foundError := false
			for _, err := range apiResp.Errors {
				if err.Field == tc.expectedField && err.Code == tc.expectedCode {
					foundError = true
					break
				}
			}

			if !foundError {
				t.Errorf("expected error with field=%s and code=%s", tc.expectedField, tc.expectedCode)
			}
		})
	}
}

// TestLimitOrderMissingPrice tests limit order without price
func TestLimitOrderMissingPrice(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "AAPL",
		Side:        "buy",
		Quantity:    100,
		OrderType:   "limit",
		TimeInForce: "day",
		// Missing LimitPrice
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var apiResp APIResponse
	json.NewDecoder(resp.Body).Decode(&apiResp)

	foundError := false
	for _, err := range apiResp.Errors {
		if err.Field == "limit_price" {
			foundError = true
			break
		}
	}

	if !foundError {
		t.Error("expected error for missing limit_price")
	}
}

// TestStopOrderMissingPrice tests stop order without stop price
func TestStopOrderMissingPrice(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "AAPL",
		Side:        "sell",
		Quantity:    100,
		OrderType:   "stop",
		TimeInForce: "day",
		// Missing StopPrice
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var apiResp APIResponse
	json.NewDecoder(resp.Body).Decode(&apiResp)

	foundError := false
	for _, err := range apiResp.Errors {
		if err.Field == "stop_price" {
			foundError = true
			break
		}
	}

	if !foundError {
		t.Error("expected error for missing stop_price")
	}
}

// TestInvalidContentType tests request with wrong content type
func TestInvalidContentType(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "AAPL",
		Side:        "buy",
		Quantity:    100,
		OrderType:   "market",
		TimeInForce: "day",
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "text/plain", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("expected status 415, got %d", resp.StatusCode)
	}
}

// TestInvalidJSON tests request with malformed JSON
func TestInvalidJSON(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"symbol": "AAPL", "side": }`},
		{"empty body", ``},
		{"not JSON", `not json at all`},
		{"truncated JSON", `{"symbol": "AAPL`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := http.Post(server.URL+"/api/orders", "application/json", strings.NewReader(tc.body))
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", resp.StatusCode)
			}

			var apiResp APIResponse
			json.NewDecoder(resp.Body).Decode(&apiResp)

			foundJSONError := false
			for _, err := range apiResp.Errors {
				if err.Code == "INVALID_JSON" {
					foundJSONError = true
					break
				}
			}

			if !foundJSONError {
				t.Error("expected INVALID_JSON error")
			}
		})
	}
}

// TestQueryParameterValidation tests query parameter validation
func TestQueryParameterValidation(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		name          string
		query         string
		expectedCode  int
		expectedField string
	}{
		{"valid symbol", "?symbol=AAPL", http.StatusOK, ""},
		{"symbol too long", "?symbol=VERYLONGSYMBOL", http.StatusBadRequest, "symbol"},
		{"valid limit", "?limit=50", http.StatusOK, ""},
		{"invalid limit string", "?limit=abc", http.StatusBadRequest, "limit"},
		{"limit too high", "?limit=200", http.StatusBadRequest, "limit"},
		{"limit zero", "?limit=0", http.StatusBadRequest, "limit"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := http.Get(server.URL + "/api/positions" + tc.query)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.expectedCode {
				t.Errorf("expected status %d, got %d", tc.expectedCode, resp.StatusCode)
			}

			if tc.expectedField != "" {
				var apiResp APIResponse
				json.NewDecoder(resp.Body).Decode(&apiResp)

				foundError := false
				for _, err := range apiResp.Errors {
					if err.Field == tc.expectedField {
						foundError = true
						break
					}
				}

				if !foundError {
					t.Errorf("expected error for field %s", tc.expectedField)
				}
			}
		})
	}
}

// TestMultipleValidationErrors tests that multiple errors are returned
func TestMultipleValidationErrors(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Request with multiple errors
	orderReq := OrderRequest{
		Symbol:      "",        // Missing
		Side:        "invalid", // Invalid
		Quantity:    -1,        // Invalid
		OrderType:   "",        // Missing
		TimeInForce: "",        // Missing
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", resp.StatusCode)
	}

	var apiResp APIResponse
	json.NewDecoder(resp.Body).Decode(&apiResp)

	// Should have at least 4 errors (symbol, side, quantity, order_type, time_in_force)
	if len(apiResp.Errors) < 4 {
		t.Errorf("expected at least 4 validation errors, got %d", len(apiResp.Errors))
	}
}

// TestResponseContentType tests that responses have correct content type
func TestResponseContentType(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	orderReq := OrderRequest{
		Symbol:      "AAPL",
		Side:        "buy",
		Quantity:    100,
		OrderType:   "market",
		TimeInForce: "day",
	}

	body, _ := json.Marshal(orderReq)
	resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("expected Content-Type to be application/json, got %s", contentType)
	}
}

// TestValidatorConcurrency tests validator under concurrent requests
func TestValidatorConcurrency(t *testing.T) {
	validator := NewRequestValidator()
	handler := createValidationHandler(validator)
	server := httptest.NewServer(handler)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	results := make(chan int, 100)
	done := make(chan struct{})

	// Spawn 10 goroutines making 10 requests each
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 10; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}

				orderReq := OrderRequest{
					Symbol:      "AAPL",
					Side:        "buy",
					Quantity:    100,
					OrderType:   "market",
					TimeInForce: "day",
				}

				body, _ := json.Marshal(orderReq)
				resp, err := http.Post(server.URL+"/api/orders", "application/json", bytes.NewReader(body))
				if err != nil {
					results <- 0
					continue
				}
				results <- resp.StatusCode
				resp.Body.Close()
			}
		}()
	}

	go func() {
		successCount := 0
		for i := 0; i < 100; i++ {
			status := <-results
			if status == http.StatusCreated {
				successCount++
			}
		}
		if successCount != 100 {
			t.Errorf("expected 100 successful requests, got %d", successCount)
		}
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		t.Error("test timed out")
	}
}

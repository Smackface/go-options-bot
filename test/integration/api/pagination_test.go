package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// PaginationParams represents pagination query parameters
type PaginationParams struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Cursor   string `json:"cursor"`
	SortBy   string `json:"sort_by"`
	SortDir  string `json:"sort_dir"`
}

// PaginationMeta contains pagination metadata in responses
type PaginationMeta struct {
	TotalItems  int    `json:"total_items"`
	TotalPages  int    `json:"total_pages"`
	CurrentPage int    `json:"current_page"`
	PageSize    int    `json:"page_size"`
	HasNext     bool   `json:"has_next"`
	HasPrev     bool   `json:"has_prev"`
	NextCursor  string `json:"next_cursor,omitempty"`
	PrevCursor  string `json:"prev_cursor,omitempty"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool           `json:"success"`
	Data    []interface{}  `json:"data"`
	Meta    PaginationMeta `json:"meta"`
}

// MockDataStore provides paginated data access
type MockDataStore struct {
	items []map[string]interface{}
}

// NewMockDataStore creates a new mock data store with test data
func NewMockDataStore(itemCount int) *MockDataStore {
	store := &MockDataStore{
		items: make([]map[string]interface{}, itemCount),
	}

	for i := 0; i < itemCount; i++ {
		store.items[i] = map[string]interface{}{
			"id":    fmt.Sprintf("item-%d", i+1),
			"name":  fmt.Sprintf("Item %d", i+1),
			"value": i * 10,
			"index": i,
		}
	}

	return store
}

// GetPage retrieves a page of items
func (s *MockDataStore) GetPage(page, pageSize int, sortBy, sortDir string) ([]interface{}, PaginationMeta) {
	totalItems := len(s.items)

	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + pageSize - 1) / pageSize
	}

	if page < 1 {
		page = 1
	}
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start < 0 {
		start = 0
	}
	if end > totalItems {
		end = totalItems
	}
	if start > totalItems {
		start = totalItems
	}

	result := make([]interface{}, 0)
	for i := start; i < end; i++ {
		result = append(result, s.items[i])
	}

	meta := PaginationMeta{
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		CurrentPage: page,
		PageSize:    pageSize,
		HasNext:     page < totalPages,
		HasPrev:     page > 1,
	}

	if meta.HasNext {
		meta.NextCursor = fmt.Sprintf("cursor_%d", page+1)
	}
	if meta.HasPrev {
		meta.PrevCursor = fmt.Sprintf("cursor_%d", page-1)
	}

	return result, meta
}

// GetByCursor retrieves items by cursor
func (s *MockDataStore) GetByCursor(cursor string, pageSize int) ([]interface{}, PaginationMeta) {
	// Parse cursor to get page number
	page := 1
	if cursor != "" {
		fmt.Sscanf(cursor, "cursor_%d", &page)
	}
	return s.GetPage(page, pageSize, "", "")
}

// Filter returns filtered items
func (s *MockDataStore) Filter(field string, value interface{}) *MockDataStore {
	filtered := &MockDataStore{items: make([]map[string]interface{}, 0)}

	for _, item := range s.items {
		if item[field] == value {
			filtered.items = append(filtered.items, item)
		}
	}

	return filtered
}

// createPaginationHandler creates an HTTP handler for pagination tests
func createPaginationHandler(store *MockDataStore) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		// Parse pagination parameters
		page, _ := strconv.Atoi(query.Get("page"))
		if page < 1 {
			page = 1
		}

		pageSize, _ := strconv.Atoi(query.Get("page_size"))
		if pageSize < 1 {
			pageSize = 10
		}
		if pageSize > 100 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   "page_size cannot exceed 100",
			})
			return
		}

		sortBy := query.Get("sort_by")
		sortDir := query.Get("sort_dir")

		data, meta := store.GetPage(page, pageSize, sortBy, sortDir)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Total-Count", strconv.Itoa(meta.TotalItems))
		w.Header().Set("X-Page-Count", strconv.Itoa(meta.TotalPages))

		// Add Link header for pagination
		links := []string{}
		if meta.HasNext {
			links = append(links, fmt.Sprintf(`</api/items?page=%d&page_size=%d>; rel="next"`, page+1, pageSize))
		}
		if meta.HasPrev {
			links = append(links, fmt.Sprintf(`</api/items?page=%d&page_size=%d>; rel="prev"`, page-1, pageSize))
		}
		links = append(links, fmt.Sprintf(`</api/items?page=1&page_size=%d>; rel="first"`, pageSize))
		links = append(links, fmt.Sprintf(`</api/items?page=%d&page_size=%d>; rel="last"`, meta.TotalPages, pageSize))

		if len(links) > 0 {
			w.Header().Set("Link", joinStrings(links, ", "))
		}

		json.NewEncoder(w).Encode(PaginatedResponse{
			Success: true,
			Data:    data,
			Meta:    meta,
		})
	})

	mux.HandleFunc("/api/items/cursor", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		cursor := query.Get("cursor")
		pageSize, _ := strconv.Atoi(query.Get("page_size"))
		if pageSize < 1 {
			pageSize = 10
		}

		data, meta := store.GetByCursor(cursor, pageSize)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(PaginatedResponse{
			Success: true,
			Data:    data,
			Meta:    meta,
		})
	})

	return mux
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// TestBasicPagination tests basic pagination functionality
func TestBasicPagination(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=1&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if !result.Success {
		t.Error("expected success to be true")
	}

	if len(result.Data) != 10 {
		t.Errorf("expected 10 items, got %d", len(result.Data))
	}

	if result.Meta.TotalItems != 50 {
		t.Errorf("expected total items 50, got %d", result.Meta.TotalItems)
	}

	if result.Meta.TotalPages != 5 {
		t.Errorf("expected total pages 5, got %d", result.Meta.TotalPages)
	}

	if result.Meta.CurrentPage != 1 {
		t.Errorf("expected current page 1, got %d", result.Meta.CurrentPage)
	}
}

// TestPaginationSecondPage tests retrieving the second page
func TestPaginationSecondPage(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=2&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Meta.CurrentPage != 2 {
		t.Errorf("expected current page 2, got %d", result.Meta.CurrentPage)
	}

	if !result.Meta.HasPrev {
		t.Error("expected HasPrev to be true for page 2")
	}

	if !result.Meta.HasNext {
		t.Error("expected HasNext to be true for page 2")
	}
}

// TestPaginationLastPage tests retrieving the last page
func TestPaginationLastPage(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=5&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Meta.CurrentPage != 5 {
		t.Errorf("expected current page 5, got %d", result.Meta.CurrentPage)
	}

	if result.Meta.HasNext {
		t.Error("expected HasNext to be false for last page")
	}

	if !result.Meta.HasPrev {
		t.Error("expected HasPrev to be true for last page")
	}
}

// TestPaginationPartialLastPage tests last page with fewer items
func TestPaginationPartialLastPage(t *testing.T) {
	store := NewMockDataStore(55) // 5 full pages + 5 items on last page
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=6&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if len(result.Data) != 5 {
		t.Errorf("expected 5 items on last page, got %d", len(result.Data))
	}

	if result.Meta.TotalPages != 6 {
		t.Errorf("expected 6 total pages, got %d", result.Meta.TotalPages)
	}
}

// TestPaginationHeaders tests pagination headers
func TestPaginationHeaders(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=2&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	totalCount := resp.Header.Get("X-Total-Count")
	if totalCount != "50" {
		t.Errorf("expected X-Total-Count header to be 50, got %s", totalCount)
	}

	pageCount := resp.Header.Get("X-Page-Count")
	if pageCount != "5" {
		t.Errorf("expected X-Page-Count header to be 5, got %s", pageCount)
	}

	linkHeader := resp.Header.Get("Link")
	if linkHeader == "" {
		t.Error("expected Link header to be present")
	}
}

// TestPaginationLinkHeader tests RFC 5988 Link header format
func TestPaginationLinkHeader(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=2&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	linkHeader := resp.Header.Get("Link")

	// Check for required link relations
	expectedRels := []string{`rel="next"`, `rel="prev"`, `rel="first"`, `rel="last"`}
	for _, rel := range expectedRels {
		if !containsString(linkHeader, rel) {
			t.Errorf("expected Link header to contain %s", rel)
		}
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestPaginationDefaultValues tests default pagination values
func TestPaginationDefaultValues(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Request without pagination params
	resp, err := http.Get(server.URL + "/api/items")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Meta.PageSize != 10 {
		t.Errorf("expected default page size 10, got %d", result.Meta.PageSize)
	}

	if result.Meta.CurrentPage != 1 {
		t.Errorf("expected default page 1, got %d", result.Meta.CurrentPage)
	}
}

// TestPaginationPageSizeLimit tests page size limits
func TestPaginationPageSizeLimit(t *testing.T) {
	store := NewMockDataStore(500)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Request with excessive page size
	resp, err := http.Get(server.URL + "/api/items?page_size=200")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 for excessive page size, got %d", resp.StatusCode)
	}
}

// TestPaginationInvalidPage tests invalid page number
func TestPaginationInvalidPage(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	// Request page beyond total pages
	resp, err := http.Get(server.URL + "/api/items?page=100&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	// Should return last page or empty result
	if result.Meta.CurrentPage > result.Meta.TotalPages {
		t.Error("current page should not exceed total pages")
	}
}

// TestPaginationNegativePage tests negative page number
func TestPaginationNegativePage(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=-1&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	// Should default to page 1
	if result.Meta.CurrentPage != 1 {
		t.Errorf("expected negative page to default to 1, got %d", result.Meta.CurrentPage)
	}
}

// TestCursorBasedPagination tests cursor-based pagination
func TestCursorBasedPagination(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	// First request without cursor
	resp, err := http.Get(server.URL + "/api/items/cursor?page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result1 PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result1)

	if len(result1.Data) != 10 {
		t.Errorf("expected 10 items, got %d", len(result1.Data))
	}

	// Use cursor to get next page
	if result1.Meta.NextCursor == "" {
		t.Fatal("expected next cursor to be present")
	}

	resp2, err := http.Get(server.URL + "/api/items/cursor?cursor=" + result1.Meta.NextCursor + "&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp2.Body.Close()

	var result2 PaginatedResponse
	json.NewDecoder(resp2.Body).Decode(&result2)

	if result2.Meta.CurrentPage != 2 {
		t.Errorf("expected cursor to move to page 2, got page %d", result2.Meta.CurrentPage)
	}
}

// TestPaginationEmptyResult tests pagination with no results
func TestPaginationEmptyResult(t *testing.T) {
	store := NewMockDataStore(0)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=1&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if len(result.Data) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Data))
	}

	if result.Meta.TotalItems != 0 {
		t.Errorf("expected total items 0, got %d", result.Meta.TotalItems)
	}

	if result.Meta.HasNext {
		t.Error("expected HasNext to be false for empty result")
	}

	if result.Meta.HasPrev {
		t.Error("expected HasPrev to be false for empty result")
	}
}

// TestPaginationSinglePage tests pagination with items fitting in one page
func TestPaginationSinglePage(t *testing.T) {
	store := NewMockDataStore(5)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=1&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if len(result.Data) != 5 {
		t.Errorf("expected 5 items, got %d", len(result.Data))
	}

	if result.Meta.TotalPages != 1 {
		t.Errorf("expected 1 total page, got %d", result.Meta.TotalPages)
	}

	if result.Meta.HasNext {
		t.Error("expected HasNext to be false for single page")
	}

	if result.Meta.HasPrev {
		t.Error("expected HasPrev to be false for single page")
	}
}

// TestPaginationConsistency tests pagination consistency across pages
func TestPaginationConsistency(t *testing.T) {
	store := NewMockDataStore(50)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	seenIDs := make(map[string]bool)

	// Fetch all pages and ensure no duplicates
	for page := 1; page <= 5; page++ {
		resp, err := http.Get(fmt.Sprintf("%s/api/items?page=%d&page_size=10", server.URL, page))
		if err != nil {
			t.Fatalf("failed to make request: %v", err)
		}

		var result PaginatedResponse
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		for _, item := range result.Data {
			if itemMap, ok := item.(map[string]interface{}); ok {
				id := itemMap["id"].(string)
				if seenIDs[id] {
					t.Errorf("duplicate item found: %s", id)
				}
				seenIDs[id] = true
			}
		}
	}

	if len(seenIDs) != 50 {
		t.Errorf("expected to see 50 unique items, got %d", len(seenIDs))
	}
}

// TestPaginationDifferentPageSizes tests various page sizes
func TestPaginationDifferentPageSizes(t *testing.T) {
	store := NewMockDataStore(100)
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	testCases := []struct {
		pageSize      int
		expectedPages int
	}{
		{10, 10},
		{20, 5},
		{25, 4},
		{50, 2},
		{100, 1},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("page_size_%d", tc.pageSize), func(t *testing.T) {
			resp, err := http.Get(fmt.Sprintf("%s/api/items?page=1&page_size=%d", server.URL, tc.pageSize))
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			var result PaginatedResponse
			json.NewDecoder(resp.Body).Decode(&result)

			if result.Meta.TotalPages != tc.expectedPages {
				t.Errorf("expected %d pages for page_size=%d, got %d", tc.expectedPages, tc.pageSize, result.Meta.TotalPages)
			}
		})
	}
}

// TestPaginationMetaAccuracy tests that pagination metadata is accurate
func TestPaginationMetaAccuracy(t *testing.T) {
	store := NewMockDataStore(47) // Odd number for edge case testing
	handler := createPaginationHandler(store)
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/items?page=1&page_size=10")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	var result PaginatedResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Meta.TotalItems != 47 {
		t.Errorf("expected total items 47, got %d", result.Meta.TotalItems)
	}

	expectedPages := 5 // ceil(47/10)
	if result.Meta.TotalPages != expectedPages {
		t.Errorf("expected %d total pages, got %d", expectedPages, result.Meta.TotalPages)
	}
}

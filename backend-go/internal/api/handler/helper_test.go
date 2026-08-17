package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParsePagination_Defaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	page, pageSize := parsePagination(c)

	if page != 1 {
		t.Errorf("Expected page 1, got %d", page)
	}
	if pageSize != 20 {
		t.Errorf("Expected pageSize 20, got %d", pageSize)
	}
}

func TestParsePagination_CustomValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page=5&page_size=50", nil)

	page, pageSize := parsePagination(c)

	if page != 5 {
		t.Errorf("Expected page 5, got %d", page)
	}
	if pageSize != 50 {
		t.Errorf("Expected pageSize 50, got %d", pageSize)
	}
}

func TestParsePagination_NegativePage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page=-1", nil)

	page, _ := parsePagination(c)

	if page != 1 {
		t.Errorf("Expected page to default to 1, got %d", page)
	}
}

func TestParsePagination_NegativePageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page_size=-10", nil)

	_, pageSize := parsePagination(c)

	if pageSize != 20 {
		t.Errorf("Expected pageSize to default to 20, got %d", pageSize)
	}
}

func TestParsePagination_ExceedsMaxPageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page_size=500", nil)

	page, pageSize := parsePagination(c)

	if pageSize != 200 {
		t.Errorf("Expected pageSize to be capped at 200, got %d", pageSize)
	}
	if page != 1 {
		t.Errorf("Expected page 1, got %d", page)
	}
}

func TestParsePagination_ZeroValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page=0&page_size=0", nil)

	page, pageSize := parsePagination(c)

	if page != 1 {
		t.Errorf("Expected page to default to 1, got %d", page)
	}
	if pageSize != 20 {
		t.Errorf("Expected pageSize to default to 20, got %d", pageSize)
	}
}

func TestParsePagination_ExactlyMaxPageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page_size=200", nil)

	_, pageSize := parsePagination(c)

	if pageSize != 200 {
		t.Errorf("Expected pageSize 200, got %d", pageSize)
	}
}

func TestParsePagination_InvalidValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?page=abc&page_size=xyz", nil)

	page, pageSize := parsePagination(c)

	if page != 1 {
		t.Errorf("Expected page to default to 1 for invalid value, got %d", page)
	}
	if pageSize != 20 {
		t.Errorf("Expected pageSize to default to 20 for invalid value, got %d", pageSize)
	}
}

func TestContentDisposition_ValidFilename(t *testing.T) {
	result := contentDisposition("attachment", "report.pdf")

	if result != `attachment; filename="report.pdf"` {
		t.Errorf("Expected 'attachment; filename=\"report.pdf\"', got %q", result)
	}
}

func TestContentDisposition_WithSpaces(t *testing.T) {
	result := contentDisposition("inline", "my report file.pdf")

	if result != `inline; filename="my report file.pdf"` {
		t.Errorf("Expected spaces to be preserved, got %q", result)
	}
}

func TestContentDisposition_WithQuotes(t *testing.T) {
	result := contentDisposition("attachment", `file"with"quotes.pdf`)

	if result != `attachment; filename="file\"with\"quotes.pdf"` {
		t.Errorf("Expected quotes to be escaped, got %q", result)
	}
}

func TestContentDisposition_WithBackslashes(t *testing.T) {
	result := contentDisposition("attachment", `path\to\file.pdf`)

	if result != `attachment; filename="path\\to\\file.pdf"` {
		t.Errorf("Expected backslashes to be escaped, got %q", result)
	}
}

func TestContentDisposition_WithControlCharacters(t *testing.T) {
	result := contentDisposition("attachment", "file\x00with\x01control.pdf")

	if result != `attachment; filename="filewithcontrol.pdf"` {
		t.Errorf("Expected control characters to be filtered, got %q", result)
	}
}

func TestContentDisposition_WithNewlines(t *testing.T) {
	result := contentDisposition("attachment", "file\nwith\nnewlines.pdf")

	if result != `attachment; filename="filewithnewlines.pdf"` {
		t.Errorf("Expected newlines to be filtered, got %q", result)
	}
}

func TestContentDisposition_WithCarriageReturn(t *testing.T) {
	result := contentDisposition("attachment", "file\rwith\rcarriage.pdf")

	if result != `attachment; filename="filewithcarriage.pdf"` {
		t.Errorf("Expected carriage returns to be filtered, got %q", result)
	}
}

func TestContentDisposition_EmptyFilename(t *testing.T) {
	result := contentDisposition("attachment", "")

	if result != `attachment; filename=""` {
		t.Errorf("Expected 'attachment; filename=\"\"', got %q", result)
	}
}

func TestContentDisposition_Inline(t *testing.T) {
	result := contentDisposition("inline", "preview.html")

	if result != `inline; filename="preview.html"` {
		t.Errorf("Expected 'inline; filename=\"preview.html\"', got %q", result)
	}
}

func TestContentDisposition_Dispositions(t *testing.T) {
	testCases := []string{"attachment", "inline", "form-data"}

	for _, disposition := range testCases {
		result := contentDisposition(disposition, "test.pdf")
		expected := disposition + `; filename="test.pdf"`
		if result != expected {
			t.Errorf("contentDisposition(%q) = %q, want %q", disposition, result, expected)
		}
	}
}

func TestParseModelIDPtr_Nil(t *testing.T) {
	result := parseModelIDPtr(nil)

	if result != nil {
		t.Error("Expected nil for nil input")
	}
}

func TestParseModelIDPtr_EmptyString(t *testing.T) {
	result := parseModelIDPtr("")

	if result != nil {
		t.Error("Expected nil for empty string")
	}
}

func TestParseModelIDPtr_ValidString(t *testing.T) {
	result := parseModelIDPtr("abc123")

	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.String() != "abc123" {
		t.Errorf("Expected 'abc123', got %q", result.String())
	}
}

func TestParseModelIDPtr_NonString(t *testing.T) {
	result := parseModelIDPtr(123)

	if result != nil {
		t.Error("Expected nil for non-string input")
	}
}

func TestParseModelIDPtr_PointerResult(t *testing.T) {
	result := parseModelIDPtr("xyz789")

	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.IsEmpty() {
		t.Error("Expected non-empty ID for valid input")
	}
}

func TestParamModelID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test/123", nil)
	c.Params = []gin.Param{{Key: "id", Value: "123"}}

	id := paramModelID(c)

	if id.String() != "123" {
		t.Errorf("Expected '123', got %q", id.String())
	}
}

func TestParamModelIDNamed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test/456", nil)
	c.Params = []gin.Param{{Key: "custom", Value: "456"}}

	id := paramModelIDNamed(c, "custom")

	if id.String() != "456" {
		t.Errorf("Expected '456', got %q", id.String())
	}
}

func TestModelIDFromUUID(t *testing.T) {
	id := modelIDFromUUID("test-uuid-123")

	if id.String() != "test-uuid-123" {
		t.Errorf("Expected 'test-uuid-123', got %q", id.String())
	}
}

func TestModelIDsFromStrings(t *testing.T) {
	ids := modelIDsFromStrings([]string{"a", "b", "c"})

	if len(ids) != 3 {
		t.Errorf("Expected 3 IDs, got %d", len(ids))
	}
	if ids[0].String() != "a" || ids[1].String() != "b" || ids[2].String() != "c" {
		t.Error("IDs do not match expected values")
	}
}

func TestModelIDsFromStrings_Empty(t *testing.T) {
	ids := modelIDsFromStrings([]string{})

	if len(ids) != 0 {
		t.Errorf("Expected 0 IDs, got %d", len(ids))
	}
}

// Helper for testing URL parsing
func parseURL(rawURL string) *url.URL {
	u, _ := url.Parse(rawURL)
	return u
}

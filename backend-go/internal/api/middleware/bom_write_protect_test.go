package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIsBOMWriteMethod_AllCases(t *testing.T) {
	tests := []struct {
		method string
		want   bool
	}{
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"GET", false},
		{"HEAD", false},
		{"OPTIONS", false},
		{"TRACE", false},
		{"CONNECT", false},
		{"post", true},
		{"put", true},
		{"patch", true},
		{"delete", true},
		{"Post", true},
		{"Put", true},
		{"Patch", true},
		{"Delete", true},
	}

	for _, tc := range tests {
		t.Run(tc.method, func(t *testing.T) {
			got := isBOMWriteMethod(tc.method)
			if got != tc.want {
				t.Errorf("isBOMWriteMethod(%q) = %v, want %v", tc.method, got, tc.want)
			}
		})
	}
}

func TestIsBOMScopePath_VariousPatterns(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-scope/project/123", true},
		{"/bom-scope/batch/456", true},
		{"/bom-scope/product/789", true},
		{"/bom-scope/correlation/abc", true},
		{"/bom-scope/", true},
		{"/bom-scope", true},
		{"/bom-scope/export/excel", false},
		{"/bom-scope/export/pdf", false},
		{"/bom-scope/export/csv", false},
		{"/bom-guard/session", false},
		{"/bom/item", false},
		{"/api/bom-scope/test", false},
		{"/bomscope/project/123", false},
		{"/Bom-Scope/project/123", false},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			got := isBOMScopePath(tc.path)
			if got != tc.want {
				t.Errorf("isBOMScopePath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestIsBOMGuardPath_VariousPatterns(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-guard/session", true},
		{"/bom-guard/commit", true},
		{"/bom-guard/rollback", true},
		{"/bom-guard/approve", true},
		{"/bom-guard/reject", true},
		{"/bom-guard/", true},
		{"/bom-guard", true},
		{"/bom-guard-path/session", false},
		{"/bomguard/session", false},
		{"/Bom-Guard/session", false},
		{"/bom-scope/project/123", false},
		{"/api/users", false},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			got := isBOMGuardPath(tc.path)
			if got != tc.want {
				t.Errorf("isBOMGuardPath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestExtractBOMID_PathParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "bomId", Value: "bom-123"}}

	bomID := extractBOMID(c)
	if bomID != "bom-123" {
		t.Errorf("Expected bom-123, got %q", bomID)
	}
}

func TestExtractBOMID_BodyField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{"bom_id": "bom-456"}`)

	bomID := extractBOMID(c)
	if bomID != "bom-456" {
		t.Errorf("Expected bom-456, got %q", bomID)
	}
}

func TestExtractBOMID_BodyFieldCamelCase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{"bomId": "bom-789"}`)

	bomID := extractBOMID(c)
	if bomID != "bom-789" {
		t.Errorf("Expected bom-789, got %q", bomID)
	}
}

func TestExtractBOMID_PathParamPriority(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "bomId", Value: "bom-path"}}
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{"bom_id": "bom-body"}`)

	bomID := extractBOMID(c)
	if bomID != "bom-path" {
		t.Errorf("Expected path param to take priority: bom-path, got %q", bomID)
	}
}

func TestExtractBOMID_EmptyBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{}`)

	bomID := extractBOMID(c)
	if bomID != "" {
		t.Errorf("Expected empty string, got %q", bomID)
	}
}

func TestExtractBOMID_PUTMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}
	c.Request = httptest.NewRequest(http.MethodPut, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{"bom_id": "bom-put"}`)

	bomID := extractBOMID(c)
	if bomID != "bom-put" {
		t.Errorf("Expected bom-put, got %q", bomID)
	}
}

func TestExtractBOMID_PATCHMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}
	c.Request = httptest.NewRequest(http.MethodPatch, "/test", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Body = newMockBody(`{"bom_id": "bom-patch"}`)

	bomID := extractBOMID(c)
	if bomID != "bom-patch" {
		t.Errorf("Expected bom-patch, got %q", bomID)
	}
}

func TestExtractBOMID_NonJSONContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "bomId", Value: "bom-param"}}
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)
	c.Request.Header.Set("Content-Type", "text/plain")
	c.Request.Body = newMockBody(`{"bom_id": "bom-body"}`)

	bomID := extractBOMID(c)
	// Should still return path param since body is ignored for non-JSON
	if bomID != "bom-param" {
		t.Errorf("Expected path param, got %q", bomID)
	}
}

func TestExtractBOMID_DeleteMethod_NoBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "bomId", Value: "bom-delete"}}
	c.Request = httptest.NewRequest(http.MethodDelete, "/test", nil)

	bomID := extractBOMID(c)
	if bomID != "bom-delete" {
		t.Errorf("Expected bom-delete, got %q", bomID)
	}
}

func TestBomActionFromRequest_Post(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/bom-scope/project/123", "create"},
		{"/bom-scope/batch-update", "batch_update"},
		{"/bom-scope/batch-delete", "batch_delete"},
		{"/bom-scope/rollback", "rollback"},
		{"/bom-scope/undo", "undo"},
		{"/bom-scope/redo", "redo"},
		{"/bom-scope/sync-rules", "sync"},
		{"/bom-scope/import", "import"},
		{"/bom-scope/clone", "clone"},
		{"/bom-scope/save-as-template", "save_template"},
		{"/bom-scope/inherit", "inherit"},
		{"/bom-scope/assemble", "assemble"},
		{"/bom-scope/override", "override"},
		{"/bom-scope/substitutes", "substitute"},
		{"/bom-scope/process-steps", "process_step"},
		{"/bom-scope/3d-editor-state", "3d_editor"},
	}

	for _, tc := range tests {
		got := bomActionFromRequest(http.MethodPost, tc.path)
		if got != tc.want {
			t.Errorf("bomActionFromRequest(POST, %q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestBomActionFromRequest_Put(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/bom-scope/project/123", "update"},
		{"/bom-scope/3d-editor-state", "3d_editor"},
		{"/bom-scope/override", "override"},
		{"/bom-scope/process-steps", "process_step"},
	}

	for _, tc := range tests {
		got := bomActionFromRequest(http.MethodPut, tc.path)
		if got != tc.want {
			t.Errorf("bomActionFromRequest(PUT, %q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestBomActionFromRequest_Patch(t *testing.T) {
	got := bomActionFromRequest(http.MethodPatch, "/bom-scope/project/123")
	if got != "update" {
		t.Errorf("Expected 'update', got %q", got)
	}
}

func TestBomActionFromRequest_Delete(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/bom-scope/project/123", "delete"},
		{"/bom-scope/inherit", "inherit"},
		{"/bom-scope/assemble", "assemble"},
		{"/bom-scope/override", "override"},
		{"/bom-scope/substitutes", "substitute"},
		{"/bom-scope/process-steps", "process_step"},
	}

	for _, tc := range tests {
		got := bomActionFromRequest(http.MethodDelete, tc.path)
		if got != tc.want {
			t.Errorf("bomActionFromRequest(DELETE, %q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestBomActionFromRequest_OtherMethods(t *testing.T) {
	tests := []struct {
		method string
		want   string
	}{
		{http.MethodGet, "get"},
		{http.MethodHead, "head"},
		{http.MethodOptions, "options"},
		{http.MethodTrace, "trace"},
	}

	for _, tc := range tests {
		got := bomActionFromRequest(tc.method, "/bom-scope/project/123")
		if got != tc.want {
			t.Errorf("bomActionFromRequest(%s) = %q, want %q", tc.method, got, tc.want)
		}
	}
}

// Helper to create a mock request body
func newMockBody(content string) *mockReadCloser {
	return &mockReadCloser{data: []byte(content)}
}

type mockReadCloser struct {
	data []byte
	pos  int
}

func (m *mockReadCloser) Read(p []byte) (n int, err error) {
	if m.pos >= len(m.data) {
		return 0, nil
	}
	n = copy(p, m.data[m.pos:])
	m.pos += n
	return n, nil
}

func (m *mockReadCloser) Close() error {
	return nil
}

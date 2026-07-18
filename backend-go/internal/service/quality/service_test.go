package quality

import (
	"encoding/json"
	"testing"
)

// =============================================================================
// validateMeasurements 测试 - 质检模板测量值验证逻辑
// =============================================================================

func TestValidateMeasurements_RequiredFields(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "temperature", Type: "number", Required: true, Min: 0, Max: 100},
			{Key: "pressure", Type: "number", Required: true, Min: 0, Max: 10},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
		wantDefects int
	}{
		{
			name:         "all required fields present and valid",
			measurements: map[string]interface{}{"temperature": 25.5, "pressure": 5.0},
			wantPass:     true,
			wantDefects:  0,
		},
		{
			name:         "missing required field",
			measurements: map[string]interface{}{"temperature": 25.5},
			wantPass:     false,
			wantDefects:  1,
		},
		{
			name:         "all required fields missing",
			measurements: map[string]interface{}{},
			wantPass:     false,
			wantDefects:  2,
		},
		{
			name:         "nil measurements",
			measurements: nil,
			wantPass:     false,
			wantDefects:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, defectCount, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
			if defectCount != tt.wantDefects {
				t.Errorf("defectCount = %d, want %d", defectCount, tt.wantDefects)
			}
		})
	}
}

func TestValidateMeasurements_NumberRange(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "temperature", Type: "number", Required: true, Min: 10, Max: 30},
			{Key: "pressure", Type: "number", Required: false, Min: 0, Max: 10},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
		wantDefects int
	}{
		{
			name:         "value within range",
			measurements: map[string]interface{}{"temperature": 25.0},
			wantPass:     true,
			wantDefects:  0,
		},
		{
			name:         "value below minimum",
			measurements: map[string]interface{}{"temperature": 5.0},
			wantPass:     false,
			wantDefects:  1,
		},
		{
			name:         "value above maximum",
			measurements: map[string]interface{}{"temperature": 35.0},
			wantPass:     false,
			wantDefects:  1,
		},
		{
			name:         "value at minimum boundary",
			measurements: map[string]interface{}{"temperature": 10.0},
			wantPass:     true,
			wantDefects:  0,
		},
		{
			name:         "value at maximum boundary",
			measurements: map[string]interface{}{"temperature": 30.0},
			wantPass:     true,
			wantDefects:  0,
		},
		{
			name:         "optional field out of range - no defect",
			measurements: map[string]interface{}{"temperature": 25.0, "pressure": 15.0},
			wantPass:     false, // temperature passes but pressure fails
			wantDefects:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, defectCount, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
			if defectCount != tt.wantDefects {
				t.Errorf("defectCount = %d, want %d", defectCount, tt.wantDefects)
			}
		})
	}
}

func TestValidateMeasurements_NumberType(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "value", Type: "number", Required: true},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
	}{
		{"float64 value", map[string]interface{}{"value": float64(10.5)}, true},
		{"int value", map[string]interface{}{"value": int(10)}, true},
		{"json.Number value", map[string]interface{}{"value": json.Number("10.5")}, true},
		{"string value - invalid", map[string]interface{}{"value": "not a number"}, false},
		{"bool value - invalid", map[string]interface{}{"value": true}, false},
		{"nil value - missing", map[string]interface{}{"value": nil}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, defectCount, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
			if !tt.wantPass && defectCount == 0 {
				t.Error("expected defect count > 0 for invalid input")
			}
		})
	}
}

func TestValidateMeasurements_BooleanType(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "passed", Type: "boolean", Required: true},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
	}{
		{"true value", map[string]interface{}{"passed": true}, true},
		{"false value", map[string]interface{}{"passed": false}, true},
		{"string value - invalid", map[string]interface{}{"passed": "true"}, false},
		{"int value - invalid", map[string]interface{}{"passed": 1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, _, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
		})
	}
}

func TestValidateMeasurements_SelectType(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "grade", Type: "select", Required: true, Options: []string{"A", "B", "C"}},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
	}{
		{"valid option A", map[string]interface{}{"grade": "A"}, true},
		{"valid option B", map[string]interface{}{"grade": "B"}, true},
		{"valid option C", map[string]interface{}{"grade": "C"}, true},
		{"invalid option", map[string]interface{}{"grade": "D"}, false},
		{"empty option", map[string]interface{}{"grade": ""}, false},
		{"non-string option - invalid", map[string]interface{}{"grade": 1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, _, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
		})
	}
}

func TestValidateMeasurements_TextType(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "notes", Type: "text", Required: false},
			{Key: "comment", Type: "textarea", Required: false},
			{Key: "date", Type: "date", Required: false},
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	tests := []struct {
		name         string
		measurements map[string]interface{}
		wantPass     bool
	}{
		{"empty text - valid", map[string]interface{}{"notes": ""}, true},
		{"with text - valid", map[string]interface{}{"notes": "some notes"}, true},
		{"nil text - valid", map[string]interface{}{"notes": nil}, true},
		{"textarea valid", map[string]interface{}{"comment": "long comment"}, true},
		{"date valid", map[string]interface{}{"date": "2024-01-01"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, _, err := validateMeasurements(schemaBytes, tt.measurements)
			if err != nil {
				t.Fatalf("validateMeasurements error: %v", err)
			}
			if pass != tt.wantPass {
				t.Errorf("pass = %v, want %v", pass, tt.wantPass)
			}
		})
	}
}

func TestValidateMeasurements_SelectWithEmptyOptions(t *testing.T) {
	schema := TemplateSchema{
		Fields: []struct {
			Key      string   `json:"key"`
			Type     string   `json:"type"`
			Label    string   `json:"label"`
			Required bool     `json:"required"`
			Min      float64  `json:"min"`
			Max      float64  `json:"max"`
			Unit     string   `json:"unit"`
			Options  []string `json:"options"`
		}{
			{Key: "status", Type: "select", Required: true, Options: nil}, // no options defined
		},
	}
	schemaBytes, _ := json.Marshal(schema)

	// When options is empty/nil, any string value should pass
	pass, _, err := validateMeasurements(schemaBytes, map[string]interface{}{"status": "any_value"})
	if err != nil {
		t.Fatalf("validateMeasurements error: %v", err)
	}
	if !pass {
		t.Error("expected pass=true for select with empty options")
	}
}

// =============================================================================
// sanitizeHTMLTemplate 测试 - XSS 安全防护
// =============================================================================

func TestSanitizeHTMLTemplate_ScriptTagRemoval(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple script tag",
			input: "<script>alert('xss')</script><p>hello</p>",
			want:  "<p>hello</p>",
		},
		{
			name:  "script with attributes",
			input: "<script src='evil.js'></script><p>hello</p>",
			want:  "<p>hello</p>",
		},
		{
			name:  "inline script",
			input: "<p onclick='alert(1)'>click me</p>",
			want:  "<p>click me</p>",
		},
		{
			name:  "empty script content",
			input: "<script></script><p>hello</p>",
			want:  "<p>hello</p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeHTMLTemplate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_IframeRemoval(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple iframe",
			input: "<iframe src='evil.html'></iframe><p>hello</p>",
			want:  "<p>hello</p>",
		},
		{
			name:  "iframe with srcdoc",
			input: "<iframe srcdoc='<script>alert(1)</script>'></iframe><p>hello</p>",
			want:  "<p>hello</p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeHTMLTemplate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_EventHandlerRemoval(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "onclick handler",
			input: "<div onclick='alert(1)'>click</div>",
			want:  "<div>click</div>",
		},
		{
			name:  "onload handler",
			input: "<img src='x' onload='alert(1)'>",
			want:  "<img src='x'>",
		},
		{
			name:  "onerror handler",
			input: "<img src='x' onerror='alert(1)'>",
			want:  "<img src='x'>",
		},
		{
			name:  "onmouseover handler",
			input: "<span onmouseover='alert(1)'>hover</span>",
			want:  "<span>hover</span>",
		},
		{
			name:  "handler without quotes",
			input: "<div onclick=alert(1)>click</div>",
			want:  "<div>click</div>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeHTMLTemplate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_JavaScriptProtocolRemoval(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "javascript href with quotes",
			input: "<a href=\"javascript:alert(1)\">click</a>",
		},
		{
			name:  "javascript href without quotes",
			input: "<a href=javascript:alert(1)>click</a>",
		},
		{
			name:  "javascript src",
			input: "<img src=\"javascript:alert(1)\">",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			// javascript: protocol should be removed
			if contains(got, "javascript:") {
				t.Errorf("sanitizeHTMLTemplate() still contains javascript: in %q", got)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_DataProtocolRemoval(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "data url in href",
			input: "<a href=\"data:text/html,<script>alert(1)</script>\">click</a>",
		},
		{
			name:  "data url in src",
			input: "<img src=\"data:text/html,<script>alert(1)</script>\">",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			// data: protocol should be removed
			if contains(got, "data:") {
				t.Errorf("sanitizeHTMLTemplate() still contains data: in %q", got)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_SVGSanitize(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "svg with script",
			input: "<svg><script>alert(1)</script></svg><p>hello</p>",
		},
		{
			name:  "svg with onload",
			input: "<svg onload='alert(1)'><p>hello</p></svg>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			// dangerous content should be removed
			if contains(got, "<script") {
				t.Errorf("sanitizeHTMLTemplate() still contains <script in %q", got)
			}
			if contains(got, "onload=") {
				t.Errorf("sanitizeHTMLTemplate() still contains onload= in %q", got)
			}
		})
	}
}

func TestSanitizeHTMLTemplate_CSSExpressionRemoval(t *testing.T) {
	input := "<div style=\"width: expression(alert(1));\">test</div>"
	got := sanitizeHTMLTemplate(input)
	// expression() should be removed
	if contains(got, "expression(") {
		t.Errorf("sanitizeHTMLTemplate() still contains expression( in %q", got)
	}
}

func TestSanitizeHTMLTemplate_ImportRemoval(t *testing.T) {
	input := "<style>@import url('evil.css');</style><p>hello</p>"
	got := sanitizeHTMLTemplate(input)
	// @import should be removed
	if contains(got, "@import") {
		t.Errorf("sanitizeHTMLTemplate() still contains @import in %q", got)
	}
}

func TestSanitizeHTMLTemplate_ConditionalCommentRemoval(t *testing.T) {
	input := "<!--[if IE]><script>alert(1)</script><![endif]--><p>hello</p>"
	want := "<p>hello</p>"
	got := sanitizeHTMLTemplate(input)
	if got != want {
		t.Errorf("sanitizeHTMLTemplate() = %q, want %q", got, want)
	}
}

func TestSanitizeHTMLTemplate_FormTagRemoval(t *testing.T) {
	input := "<form action=\"evil.php\"><input name=\"q\"><button>submit</button></form><p>hello</p>"
	got := sanitizeHTMLTemplate(input)
	// dangerous form content should be removed
	if contains(got, "<form") {
		t.Errorf("sanitizeHTMLTemplate() still contains <form in %q", got)
	}
}

func TestSanitizeHTMLTemplate_SizeLimit(t *testing.T) {
	// Create input larger than 512KB
	largeInput := make([]byte, maxHTMLTemplateSize+1000)
	for i := range largeInput {
		largeInput[i] = 'a'
	}
	largeInput[0] = '<'
	largeInput[1] = 'p'
	largeInput[len(largeInput)-1] = '>'

	got := sanitizeHTMLTemplate(string(largeInput))
	if len(got) > maxHTMLTemplateSize {
		t.Errorf("sanitized output length %d exceeds max %d", len(got), maxHTMLTemplateSize)
	}
}

func TestSanitizeHTMLTemplate_PreserveSafeContent(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"simple paragraph", "<p>hello world</p>"},
		{"div with class", "<div class=\"test\">content</div>"},
		{"anchor tag", "<a href=\"http://example.com\">link</a>"},
		{"ordered list", "<ol><li>item 1</li><li>item 2</li></ol>"},
		{"table", "<table><tr><td>cell</td></tr></table>"},
		{"nested tags", "<div><p><strong>bold</strong> and <em>italic</em></p></div>"},
		{"chinese characters", "<p>中文测试内容</p>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeHTMLTemplate(tt.input)
			// Should preserve the safe content
			if got == "" {
				t.Error("expected non-empty output for safe content")
			}
			// Should not contain any dangerous patterns
			dangerous := []string{"<script", "javascript:", "onerror=", "onclick="}
			for _, d := range dangerous {
				if contains(got, d) {
					t.Errorf("sanitizeHTMLTemplate() still contains dangerous pattern %q in %q", d, got)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// =============================================================================
// validateLayoutConfig 测试 - DoS 防护
// =============================================================================

func TestValidateLayoutConfig_ValidConfig(t *testing.T) {
	config := map[string]interface{}{
		"components": []map[string]interface{}{
			{
				"id":   "comp1",
				"type": "button",
				"children": []map[string]interface{}{
					{"id": "child1", "type": "text"},
				},
			},
		},
	}
	data, _ := json.Marshal(config)

	err := validateLayoutConfig(data)
	if err != nil {
		t.Errorf("validateLayoutConfig() error = %v, want nil", err)
	}
}

func TestValidateLayoutConfig_ExceedsSizeLimit(t *testing.T) {
	// Create config larger than 256KB
	largeData := make([]byte, maxLayoutConfigSize+1)
	data := largeData

	err := validateLayoutConfig(data)
	if err == nil {
		t.Error("expected error for config exceeding size limit")
	}
}

func TestValidateLayoutConfig_InvalidJSON(t *testing.T) {
	invalidJSON := []byte("not valid json{")

	err := validateLayoutConfig(invalidJSON)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestValidateLayoutConfig_ExceedsComponentCount(t *testing.T) {
	// Create config with more than 200 components
	components := make([]map[string]interface{}, 201)
	for i := range components {
		components[i] = map[string]interface{}{"id": i, "type": "button"}
	}
	config := map[string]interface{}{"components": components}
	data, _ := json.Marshal(config)

	err := validateLayoutConfig(data)
	if err == nil {
		t.Error("expected error for component count exceeding limit")
	}
}

func TestValidateLayoutConfig_ExceedsDepthLimit(t *testing.T) {
	// Create deeply nested config (more than 10 levels)
	deepConfig := map[string]interface{}{
		"components": []map[string]interface{}{
			makeDeeplyNestedMap(15),
		},
	}
	data, _ := json.Marshal(deepConfig)

	err := validateLayoutConfig(data)
	if err == nil {
		t.Error("expected error for depth exceeding limit")
	}
}

func makeDeeplyNestedMap(depth int) map[string]interface{} {
	if depth == 0 {
		return map[string]interface{}{"id": "leaf", "type": "text"}
	}
	return map[string]interface{}{
		"id":       "nested",
		"type":      "container",
		"children": []interface{}{makeDeeplyNestedMap(depth - 1)},
	}
}

func TestValidateLayoutConfig_AtBoundary(t *testing.T) {
	// Test at exactly 200 components (should pass)
	components := make([]map[string]interface{}, 200)
	for i := range components {
		components[i] = map[string]interface{}{"id": i, "type": "button"}
	}
	config := map[string]interface{}{"components": components}
	data, _ := json.Marshal(config)

	err := validateLayoutConfig(data)
	if err != nil {
		t.Errorf("validateLayoutConfig() error = %v, want nil at component count boundary", err)
	}

	// Test at exactly 9 levels deep (should pass, since maxDepth=10 means 10 levels)
	// makeDeeplyNestedMap(9) creates structure with maxDepth=10
	config2 := map[string]interface{}{
		"components": []map[string]interface{}{
			makeDeeplyNestedMap(9),
		},
	}
	data2, _ := json.Marshal(config2)

	err = validateLayoutConfig(data2)
	if err != nil {
		t.Errorf("validateLayoutConfig() error = %v, want nil at depth boundary", err)
	}
}

// =============================================================================
// countComponents 测试 - 递归组件统计
// =============================================================================

func TestCountComponents_Basic(t *testing.T) {
	comp := map[string]interface{}{
		"id":   "root",
		"type": "container",
		"children": []interface{}{
			map[string]interface{}{"id": "child1", "type": "button"},
			map[string]interface{}{"id": "child2", "type": "text"},
		},
	}

	count, maxDepth := countComponents(comp, 1)

	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
	if maxDepth != 2 {
		t.Errorf("maxDepth = %d, want 2", maxDepth)
	}
}

func TestCountComponents_NoChildren(t *testing.T) {
	comp := map[string]interface{}{
		"id":   "leaf",
		"type": "button",
	}

	count, maxDepth := countComponents(comp, 1)

	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
	if maxDepth != 1 {
		t.Errorf("maxDepth = %d, want 1", maxDepth)
	}
}

func TestCountComponents_DeepNesting(t *testing.T) {
	comp := makeDeeplyNestedMap(5)

	count, maxDepth := countComponents(comp, 1)

	if count != 6 {
		t.Errorf("count = %d, want 6", count)
	}
	if maxDepth != 6 {
		t.Errorf("maxDepth = %d, want 6", maxDepth)
	}
}

func TestCountComponents_InvalidChildrenType(t *testing.T) {
	// children is not an array - should return count=1, depth=1
	comp := map[string]interface{}{
		"id":       "root",
		"type":     "container",
		"children": "not an array", // invalid type
	}

	count, maxDepth := countComponents(comp, 1)

	if count != 1 {
		t.Errorf("count = %d, want 1 for invalid children", count)
	}
	if maxDepth != 1 {
		t.Errorf("maxDepth = %d, want 1 for invalid children", maxDepth)
	}
}

func TestCountComponents_NestedArrayChildren(t *testing.T) {
	// Child is a nested array structure
	comp := map[string]interface{}{
		"id": "root",
		"children": []interface{}{
			map[string]interface{}{
				"id": "middle",
				"children": []interface{}{
					map[string]interface{}{"id": "leaf1"},
					map[string]interface{}{"id": "leaf2"},
				},
			},
		},
	}

	count, maxDepth := countComponents(comp, 1)

	if count != 4 {
		t.Errorf("count = %d, want 4", count)
	}
	if maxDepth != 3 {
		t.Errorf("maxDepth = %d, want 3", maxDepth)
	}
}

// =============================================================================
// TemplateSchema JSON 解析测试
// =============================================================================

func TestTemplateSchema_JSONParsing(t *testing.T) {
	jsonData := `{
		"fields": [
			{"key": "temp", "type": "number", "label": "Temperature", "required": true, "min": 0, "max": 100, "unit": "C"},
			{"key": "grade", "type": "select", "label": "Grade", "required": false, "options": ["A", "B", "C"]},
			{"key": "notes", "type": "text", "label": "Notes", "required": false}
		]
	}`

	var schema TemplateSchema
	err := json.Unmarshal([]byte(jsonData), &schema)
	if err != nil {
		t.Fatalf("failed to parse schema: %v", err)
	}

	if len(schema.Fields) != 3 {
		t.Errorf("len(fields) = %d, want 3", len(schema.Fields))
	}

	// Check first field
	if schema.Fields[0].Key != "temp" {
		t.Errorf("fields[0].Key = %q, want 'temp'", schema.Fields[0].Key)
	}
	if schema.Fields[0].Type != "number" {
		t.Errorf("fields[0].Type = %q, want 'number'", schema.Fields[0].Type)
	}
	if schema.Fields[0].Min != 0 || schema.Fields[0].Max != 100 {
		t.Errorf("fields[0].Min/Max = %v/%v, want 0/100", schema.Fields[0].Min, schema.Fields[0].Max)
	}

	// Check select field
	if schema.Fields[1].Type != "select" {
		t.Errorf("fields[1].Type = %q, want 'select'", schema.Fields[1].Type)
	}
	if len(schema.Fields[1].Options) != 3 {
		t.Errorf("len(fields[1].Options) = %d, want 3", len(schema.Fields[1].Options))
	}
}

// =============================================================================
// toFloat64 测试
// =============================================================================

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		wantVal float64
		wantOk  bool
	}{
		{"float64", float64(10.5), 10.5, true},
		{"int", int(10), 10.0, true},
		{"json.Number", json.Number("10.5"), 10.5, true},
		{"string", "not a number", 0, false},
		{"nil", nil, 0, false},
		{"bool", true, 0, false},
		{"complex", complex(1, 2), 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVal, gotOk := toFloat64(tt.input)
			if gotVal != tt.wantVal {
				t.Errorf("toFloat64() val = %v, want %v", gotVal, tt.wantVal)
			}
			if gotOk != tt.wantOk {
				t.Errorf("toFloat64() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}

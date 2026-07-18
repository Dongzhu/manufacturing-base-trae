package template

import (
	"context"
	"strings"
	"testing"
)

// =============================================================================
// RenderAdvanced 测试
// =============================================================================

func TestRenderAdvanced_NilOverrides(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-RA1",
		TemplateName: "高级渲染1",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<h1>{{.title}}</h1>",
		IsDefault:    true,
		Status:       StatusActive,
	})

	out, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{
		"title": "测试",
	}, nil)
	if err != nil {
		t.Fatalf("RenderAdvanced error: %v", err)
	}
	if !strings.Contains(out, "<h1>测试</h1>") {
		t.Errorf("output = %q, want to contain <h1>测试</h1>", out)
	}
}

func TestRenderAdvanced_HtmlTemplateOverride(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	out, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{
		"name": "覆盖模板",
	}, map[string]interface{}{
		"html_template": "<p>hello {{.name}}</p>",
	})
	if err != nil {
		t.Fatalf("RenderAdvanced error: %v", err)
	}
	if !strings.Contains(out, "<p>hello 覆盖模板</p>") {
		t.Errorf("output = %q, want to contain override content", out)
	}
}

func TestRenderAdvanced_WithCssJsTheme(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	out, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{}, map[string]interface{}{
		"html_template": "<div>body</div>",
		"css_override":  "body { color: red; } javascript: alert(1); expression( test ); @import url(evil); behavior: url(evil);",
		"js_override":   "console.log('ok');\x00evil",
		"theme_color":   "#3b82f6",
	})
	if err != nil {
		t.Fatalf("RenderAdvanced error: %v", err)
	}
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Errorf("output missing DOCTYPE")
	}
	if !strings.Contains(out, "--primary:#3b82f6") {
		t.Errorf("output missing theme_color injection")
	}
	if !strings.Contains(out, "<style>") {
		t.Errorf("output missing style block")
	}
	if strings.Contains(out, "javascript:") {
		t.Errorf("css_override not sanitized: javascript: still present")
	}
	if strings.Contains(out, "expression(") {
		t.Errorf("css_override not sanitized: expression( still present")
	}
	if strings.Contains(out, "@import") {
		t.Errorf("css_override not sanitized: @import still present")
	}
	if strings.Contains(out, "behavior:") {
		t.Errorf("css_override not sanitized: behavior: still present")
	}
	if !strings.Contains(out, "<script>console.log('ok');") {
		t.Errorf("output missing script block or js_override not properly included")
	}
	if strings.Contains(out, "\x00") {
		t.Errorf("js_override not sanitized: null byte still present")
	}
}

func TestRenderAdvanced_NoDefault(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.RenderAdvanced(ctx, "nonexistent", map[string]interface{}{}, nil)
	if err != ErrNotFound {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestRenderAdvanced_InvalidTemplate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{}, map[string]interface{}{
		"html_template": "{{ .unclosed",
	})
	if err == nil {
		t.Error("expected parse error, got nil")
	}
}

func TestRenderAdvanced_ExecutionError(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{}, map[string]interface{}{
		"html_template": "{{ .deep.field | notafunc }}",
	})
	if err == nil {
		t.Error("expected execution error, got nil")
	}
}

func TestRenderAdvanced_EmptyHtmlTemplate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	svc.Create(ctx, UpsertInput{
		TemplateCode: "TPL-RA2",
		TemplateName: "空覆盖",
		EntityType:   "contract",
		TemplateType: "html",
		Content:      "<p>default</p>",
		IsDefault:    true,
		Status:       StatusActive,
	})

	out, err := svc.RenderAdvanced(ctx, "contract", map[string]interface{}{}, map[string]interface{}{
		"html_template": "",
	})
	if err != nil {
		t.Fatalf("RenderAdvanced error: %v", err)
	}
	if !strings.Contains(out, "<p>default</p>") {
		t.Errorf("output should fall back to default template, got %q", out)
	}
}

// =============================================================================
// RenderContent 测试 (覆盖 FuncMap 各函数)
// =============================================================================

func TestRenderContent_PlainText(t *testing.T) {
	out, err := RenderContent("hello world", nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "hello world" {
		t.Errorf("output = %q, want %q", out, "hello world")
	}
}

func TestRenderContent_Variable(t *testing.T) {
	out, err := RenderContent("{{.name}}", map[string]interface{}{"name": "测试"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "测试" {
		t.Errorf("output = %q, want %q", out, "测试")
	}
}

func TestRenderContent_Now(t *testing.T) {
	out, err := RenderContent(`{{now "2006"}}`, nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if len(out) != 4 {
		t.Errorf("output = %q, want 4-digit year", out)
	}
}

func TestRenderContent_NowDefault(t *testing.T) {
	out, err := RenderContent(`{{now}}`, nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if len(out) < 10 {
		t.Errorf("output = %q, too short for RFC3339", out)
	}
}

func TestRenderContent_ToJson(t *testing.T) {
	out, err := RenderContent(`{{toJson .items}}`, map[string]interface{}{
		"items": []int{1, 2, 3},
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "[1,2,3]" {
		t.Errorf("output = %q, want %q", out, "[1,2,3]")
	}
}

func TestRenderContent_Eq(t *testing.T) {
	out, err := RenderContent(`{{if eq .a .b}}same{{else}}diff{{end}}`, map[string]interface{}{
		"a": "x",
		"b": "x",
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "same" {
		t.Errorf("output = %q, want %q", out, "same")
	}
}

func TestRenderContent_FormatNumber_Float(t *testing.T) {
	out, err := RenderContent(`{{formatNumber 3.14159}}`, nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "3.14" {
		t.Errorf("output = %q, want %q", out, "3.14")
	}
}

func TestRenderContent_FormatNumber_CustomDecimals(t *testing.T) {
	out, err := RenderContent(`{{formatNumber 3.14159 4}}`, nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "3.1416" {
		t.Errorf("output = %q, want %q", out, "3.1416")
	}
}

func TestRenderContent_FormatNumber_Int(t *testing.T) {
	out, err := RenderContent(`{{formatNumber 42}}`, nil)
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "42.00" {
		t.Errorf("output = %q, want %q", out, "42.00")
	}
}

func TestRenderContent_FormatNumber_InvalidType(t *testing.T) {
	out, err := RenderContent(`{{formatNumber .v}}`, map[string]interface{}{
		"v": []string{"nope"},
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out == "" {
		t.Error("output should not be empty for invalid type fallback")
	}
}

func TestRenderContent_Foreach(t *testing.T) {
	out, err := RenderContent(`{{foreach .items "{{item}}"}}`, map[string]interface{}{
		"items": []interface{}{"a", "b", "c"},
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if !strings.Contains(out, "a") || !strings.Contains(out, "b") || !strings.Contains(out, "c") {
		t.Errorf("output = %q, want to contain all items", out)
	}
	if len(out) == 0 {
		t.Error("output should not be empty")
	}
}

func TestRenderContent_Foreach_DotNotation(t *testing.T) {
	out, err := RenderContent(`{{foreach .items "{{.item}}"}}`, map[string]interface{}{
		"items": []interface{}{"x"},
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if !strings.Contains(out, "x") {
		t.Errorf("output = %q, want to contain item", out)
	}
}

func TestRenderContent_Foreach_InvalidType(t *testing.T) {
	out, err := RenderContent(`{{foreach .items "x"}}`, map[string]interface{}{
		"items": "not-an-array",
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "" {
		t.Errorf("output = %q, want empty for invalid type", out)
	}
}

func TestRenderContent_SafeHTML(t *testing.T) {
	out, err := RenderContent(`{{safeHTML .html}}`, map[string]interface{}{
		"html": "<b>bold</b>",
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "<b>bold</b>" {
		t.Errorf("output = %q, want %q", out, "<b>bold</b>")
	}
}

func TestRenderContent_Upper(t *testing.T) {
	out, err := RenderContent(`{{upper .s}}`, map[string]interface{}{"s": "hello"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "HELLO" {
		t.Errorf("output = %q, want %q", out, "HELLO")
	}
}

func TestRenderContent_Lower(t *testing.T) {
	out, err := RenderContent(`{{lower .s}}`, map[string]interface{}{"s": "WORLD"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "world" {
		t.Errorf("output = %q, want %q", out, "world")
	}
}

func TestRenderContent_Truncate(t *testing.T) {
	out, err := RenderContent(`{{truncate .s 3}}`, map[string]interface{}{"s": "abcdef"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "abc..." {
		t.Errorf("output = %q, want %q", out, "abc...")
	}
}

func TestRenderContent_Truncate_NoOp(t *testing.T) {
	out, err := RenderContent(`{{truncate .s 10}}`, map[string]interface{}{"s": "abc"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "abc" {
		t.Errorf("output = %q, want %q", out, "abc")
	}
}

func TestRenderContent_Truncate_ZeroN(t *testing.T) {
	out, err := RenderContent(`{{truncate .s 0}}`, map[string]interface{}{"s": "abc"})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "abc" {
		t.Errorf("output = %q, want %q", out, "abc")
	}
}

func TestRenderContent_ParseError(t *testing.T) {
	_, err := RenderContent(`{{ .unclosed`, nil)
	if err == nil {
		t.Error("expected parse error, got nil")
	}
}

func TestRenderContent_ExecuteError(t *testing.T) {
	_, err := RenderContent(`{{ .field | nofunc }}`, map[string]interface{}{
		"field": 1,
	})
	if err == nil {
		t.Error("expected execute error, got nil")
	}
}

func TestRenderContent_ToJson_Error(t *testing.T) {
	out, err := RenderContent(`{{toJson .v}}`, map[string]interface{}{
		"v": make(chan int),
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if !strings.Contains(out, "error:") {
		t.Errorf("output = %q, want to contain error marker", out)
	}
}

func TestRenderContent_ToFloat_StringNumber(t *testing.T) {
	out, err := RenderContent(`{{formatNumber .v}}`, map[string]interface{}{
		"v": "12.5",
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "12.50" {
		t.Errorf("output = %q, want %q", out, "12.50")
	}
}

func TestRenderContent_ToFloat_InvalidString(t *testing.T) {
	out, err := RenderContent(`{{formatNumber .v}}`, map[string]interface{}{
		"v": "not-a-number",
	})
	if err != nil {
		t.Fatalf("RenderContent error: %v", err)
	}
	if out != "not-a-number" {
		t.Errorf("output = %q, want fallback to original value", out)
	}
}

// =============================================================================
// sanitizeStyleOverride / sanitizeScriptOverride 直接测试
// =============================================================================

func TestSanitizeStyleOverride(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"javascript:alert(1)", "alert(1)"},
		{"expression(evil)", "expr_blocked(evil)"},
		{"@import url(x)", "@blocked url(x)"},
		{"behavior: url(x)", "behavior-blocked: url(x)"},
		{"normal css", "normal css"},
	}
	for _, c := range cases {
		got := sanitizeStyleOverride(c.in)
		if got != c.want {
			t.Errorf("sanitizeStyleOverride(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeScriptOverride(t *testing.T) {
	got := sanitizeScriptOverride("ok\x00evil")
	if got != "okevil" {
		t.Errorf("sanitizeScriptOverride = %q, want %q", got, "okevil")
	}
}

func TestStrconvFormatFloat(t *testing.T) {
	cases := []struct {
		n        float64
		decimals int
		want     string
	}{
		{3.14159, 2, "3.14"},
		{3.14159, 4, "3.1416"},
		{42, 0, "42"},
		{42, -1, "42"},
	}
	for _, c := range cases {
		got := strconvFormatFloat(c.n, c.decimals)
		if got != c.want {
			t.Errorf("strconvFormatFloat(%v, %d) = %q, want %q", c.n, c.decimals, got, c.want)
		}
	}
}

package template

import (
	"testing"
	"time"
)

// ----- helpers: sampleToFloat / sampleToFloatSafe / sampleDefaultStr -----

func TestSampleToFloat(t *testing.T) {
	cases := []struct {
		in   any
		ok   bool
		want float64
	}{
		{float64(3.14), true, 3.14},
		{int(10), true, 10},
		{int64(-7), true, -7},
		{"2.5", true, 2.5},
		{"abc", false, 0},
		{nil, false, 0},
		{true, false, 0},
	}
	for _, c := range cases {
		got, ok := sampleToFloat(c.in)
		if ok != c.ok {
			t.Errorf("sampleToFloat(%v) ok=%v want %v", c.in, ok, c.ok)
		}
		if ok && got != c.want {
			t.Errorf("sampleToFloat(%v)=%v want %v", c.in, got, c.want)
		}
	}
}

func TestSampleToFloatSafe(t *testing.T) {
	if got := sampleToFloatSafe("1.25"); got != 1.25 {
		t.Errorf("safe(1.25)=%v", got)
	}
	if got := sampleToFloatSafe("xx"); got != 0 {
		t.Errorf("safe(xx)=%v", got)
	}
}

func TestSampleDefaultStr(t *testing.T) {
	if sampleDefaultStr("a", "b") != "a" {
		t.Error("default str should return a when a non-empty")
	}
	if sampleDefaultStr("", "b") != "b" {
		t.Error("default str should return b when a empty")
	}
}

// ----- normalizeValue -----

func TestNormalizeValue(t *testing.T) {
	if normalizeValue([]byte("hello")) != "hello" {
		t.Error("bytes should become string")
	}
	now := time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)
	if got := normalizeValue(now); got != "2026-06-21T00:00:00Z" {
		t.Errorf("time normalized=%v", got)
	}
	if normalizeValue(42) != 42 {
		t.Error("ints pass through")
	}
}

// ----- extractPath -----

func TestExtractPath(t *testing.T) {
	raw := map[string]any{
		"a": map[string]any{
			"b": []any{
				map[string]any{"c": 100},
			},
		},
		"top": "ok",
	}
	if v := extractPath(raw, "top"); v != "ok" {
		t.Errorf("top=%v", v)
	}
	if v := extractPath(raw, "a.b.0.c"); v != 100 {
		t.Errorf("nested path=%v", v)
	}
	if v := extractPath(raw, ""); v == nil {
		t.Error("empty path should return raw (raw != nil)")
	}
	if v := extractPath(raw, "missing.x"); v != nil {
		t.Errorf("missing path should be nil, got %v", v)
	}
}

// ----- applyTransform -----

func TestApplyTransform(t *testing.T) {
	if v := applyTransform("toUpper('abc')", nil); v != "ABC" {
		t.Errorf("toUpper=%v", v)
	}
	if v := applyTransform("toLower('XYZ')", nil); v != "xyz" {
		t.Errorf("toLower=%v", v)
	}
	if v := applyTransform("toString(42)", nil); v != "42" {
		t.Errorf("toString=%v", v)
	}
	if v := applyTransform("toFixed(3.14159, 2)", nil); v != "3.14" {
		t.Errorf("toFixed=%v", v)
	}
	if v := applyTransform("toNumber('9.5')", nil); v != 9.5 {
		t.Errorf("toNumber=%v", v)
	}
	if v := applyTransform("", "passthrough"); v != "passthrough" {
		t.Error("empty transform passes through")
	}
	if v := applyTransform("unknown(1)", "x"); v != "x" {
		t.Error("unknown transform passes through")
	}
}

// ----- splitArgs -----

func TestSplitArgs(t *testing.T) {
	args := splitArgs(`1, 2.5, "hello", 'world', foo`)
	if len(args) != 5 {
		t.Fatalf("expected 5 args, got %d (%v)", len(args), args)
	}
	if args[0] != 1.0 {
		t.Errorf("arg0=%v", args[0])
	}
	if args[1] != 2.5 {
		t.Errorf("arg1=%v", args[1])
	}
	if args[2] != "hello" {
		t.Errorf("arg2=%v", args[2])
	}
	if args[3] != "world" {
		t.Errorf("arg3=%v", args[3])
	}
	if args[4] != "foo" {
		t.Errorf("arg4=%v", args[4])
	}
}

// ----- evaluateFormula (uses exprParser) -----

func TestEvaluateFormula(t *testing.T) {
	if got := evaluateFormula("1+2*3", map[string]any{}); got != 7.0 {
		t.Errorf("1+2*3=%v", got)
	}
	if got := evaluateFormula("(1+2)*3", map[string]any{}); got != 9.0 {
		t.Errorf("(1+2)*3=%v", got)
	}
	if got := evaluateFormula("10-3-2", map[string]any{}); got != 5.0 {
		t.Errorf("10-3-2=%v", got)
	}
	if got := evaluateFormula("{{ .a }} + {{ .b }}", map[string]any{"a": 4, "b": 5}); got != 9.0 {
		t.Errorf("template vars a+b=%v", got)
	}
	if got := evaluateFormula("", nil); got != nil {
		t.Errorf("empty expr should be nil, got %v", got)
	}
	if got := evaluateFormula("{{.missing}} + 1", map[string]any{}); got != 1.0 {
		t.Errorf("missing var defaults 0, 0+1=%v", got)
	}
}

// ----- renderHTMLContent -----

func TestRenderHTMLContent(t *testing.T) {
	out, err := renderHTMLContent("Hello {{ .name }}!", map[string]any{"name": "<world>"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Hello &lt;world&gt;!" {
		t.Errorf("html escape=%q", out)
	}
	out, _ = renderHTMLContent("X", map[string]any{}, ".foo { color:red }")
	if !contains(out, ".foo { color:red }") {
		t.Errorf("css not injected: %q", out)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// ----- exprParser edge cases -----

func TestExprParserNegativesAndDivByZero(t *testing.T) {
	if got := evaluateFormula("-5 + 8", nil); got != 3.0 {
		t.Errorf("-5+8=%v", got)
	}
	if got := evaluateFormula("1/0", nil); got != 0.0 {
		t.Errorf("1/0 should clamp to 0, got %v", got)
	}
}

// ----- toMap / toJSONMap / ptrStr / or / defaultInt -----

func TestSmallHelpers(t *testing.T) {
	if or("a", "b") != "a" || or("", "b") != "b" {
		t.Error("or broken")
	}
	if defaultInt(0, 5) != 5 || defaultInt(3, 5) != 3 {
		t.Error("defaultInt broken")
	}
	if ptrStr("") != nil {
		t.Error("ptrStr empty should nil")
	}
	if ptrStr("x") == nil || *ptrStr("x") != "x" {
		t.Error("ptrStr non-empty broken")
	}
	if toMap(map[string]any{"k": 1}) == nil {
		t.Error("toMap should return for map input")
	}
	if toMap("nope") != nil {
		t.Error("toMap should nil for non-map")
	}
	if toJSONMap(nil) != nil {
		t.Error("toJSONMap nil")
	}
	if j := toJSONMap(map[string]any{"k": 1}); j == nil {
		t.Error("toJSONMap empty map should be empty JSONMap")
	}
}

// ----- validSourceType -----

func TestValidSourceType(t *testing.T) {
	for _, ok := range []string{"constant", "db_table", "db_query", "aggregate", "api"} {
		if !validSourceType(ok) {
			t.Errorf("%s should be valid", ok)
		}
	}
	for _, bad := range []string{"", "unknown", "magic", "const"} {
		if validSourceType(bad) {
			t.Errorf("%s should be invalid", bad)
		}
	}
}

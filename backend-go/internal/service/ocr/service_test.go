package ocr

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewService_WithPythonURL(t *testing.T) {
	svc := NewService("http://localhost:8000/")
	if svc.proxy == nil {
		t.Error("proxy should not be nil when URL provided")
	}
	if svc.proxy.baseURL != "http://localhost:8000" {
		t.Errorf("baseURL = %q, want %q", svc.proxy.baseURL, "http://localhost:8000")
	}
}

func TestNewService_WithoutPythonURL(t *testing.T) {
	svc := NewService("")
	if svc.proxy != nil {
		t.Error("proxy should be nil when URL is empty")
	}
}

func TestDetectFormat(t *testing.T) {
	cases := []struct {
		fileName string
		mimeType string
		want     string
	}{
		{"data.json", "application/json", "json"},
		{"data.csv", "text/csv", "csv"},
		{"data.tsv", "text/tsv", "csv"},
		{"doc.pdf", "application/pdf", "pdf"},
		{"doc.doc", "application/msword", "word"},
		{"doc.docx", "application/octet-stream", "word"},
		{"img.png", "image/png", "image"},
		{"img.jpg", "image/jpeg", "image"},
		{"img.jpeg", "image/jpeg", "image"},
		{"img.webp", "image/webp", "image"},
		{"unknown.txt", "text/plain", "text"},
		{"unknown", "application/json", "json"},
		{"unknown", "text/plain", "text"},
		{"unknown.bin", "application/octet-stream", "binary"},
		{"unknown.bin", "image/gif", "binary"},
		{"unknown.bin", "application/pdf", "binary"},
	}
	for _, c := range cases {
		t.Run(c.fileName+"_"+c.mimeType, func(t *testing.T) {
			got := detectFormat(c.fileName, c.mimeType)
			if got != c.want {
				t.Errorf("detectFormat(%q, %q) = %q, want %q", c.fileName, c.mimeType, got, c.want)
			}
		})
	}
}

func TestExtract_JSONContent(t *testing.T) {
	svc := NewService("")
	content := []byte(`{"confidence": 0.9, "raw_text": "test", "dimension": 12.5}`)
	result, err := svc.Extract("data.json", "application/json", content)
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if result.Confidence != 0.9 {
		t.Errorf("Confidence = %v, want 0.9", result.Confidence)
	}
	if result.SourceFormat != "json" {
		t.Errorf("SourceFormat = %q, want 'json'", result.SourceFormat)
	}
	if result.Measurements["dimension"] == nil {
		t.Error("dimension should be in measurements")
	}
}

func TestExtract_JSONWithMeasurements(t *testing.T) {
	svc := NewService("")
	content := []byte(`{"confidence": 0.8, "measurements": {"hardness": 55.2, "weight": 100}}`)
	result, err := svc.Extract("data.json", "application/json", content)
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if result.Measurements["hardness"] == nil {
		t.Error("hardness should be in measurements")
	}
}

func TestExtract_TextContent(t *testing.T) {
	svc := NewService("")
	content := []byte("关键尺寸: 12.5\n硬度: 55.2\n结论: 合格\n")
	result, err := svc.Extract("report.txt", "text/plain", content)
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if result.SourceFormat != "text" {
		t.Errorf("SourceFormat = %q, want 'text'", result.SourceFormat)
	}
	if result.Confidence != 0.85 {
		t.Errorf("Confidence = %v, want 0.85", result.Confidence)
	}
	if result.Measurements["dimension"] != 12.5 {
		t.Errorf("dimension = %v, want 12.5", result.Measurements["dimension"])
	}
	if result.Measurements["hardness"] != 55.2 {
		t.Errorf("hardness = %v, want 55.2", result.Measurements["hardness"])
	}
	if result.Measurements["conclusion"] != "合格" {
		t.Errorf("conclusion = %v, want '合格'", result.Measurements["conclusion"])
	}
}

func TestExtract_TextEmpty(t *testing.T) {
	svc := NewService("")
	result, err := svc.Extract("empty.txt", "text/plain", []byte(""))
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if result.Confidence != 0.75 {
		t.Errorf("Confidence = %v, want 0.75", result.Confidence)
	}
}

func TestExtract_CSVContent(t *testing.T) {
	svc := NewService("")
	content := []byte("name,value\ntest,123\n")
	result, err := svc.Extract("data.csv", "text/csv", content)
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if result.SourceFormat != "csv" {
		t.Errorf("SourceFormat = %q, want 'csv'", result.SourceFormat)
	}
}

func TestExtract_BinaryWithoutProxy(t *testing.T) {
	svc := NewService("")
	_, err := svc.Extract("unknown.bin", "application/octet-stream", []byte{0x00, 0x01, 0x02})
	if err == nil {
		t.Error("Extract should error for binary without proxy")
	}
	if !strings.Contains(err.Error(), "无法解析") {
		t.Errorf("error should mention 无法解析, got: %v", err)
	}
}

func TestExtractReader(t *testing.T) {
	svc := NewService("")
	content := []byte("硬度: 50\n")
	result, err := svc.ExtractReader("report.txt", "text/plain", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("ExtractReader error: %v", err)
	}
	if result.Measurements["hardness"] != 50.0 {
		t.Errorf("hardness = %v, want 50.0", result.Measurements["hardness"])
	}
}

func TestHTMLToPDF_WithoutProxy(t *testing.T) {
	svc := NewService("")
	_, err := svc.HTMLToPDF("<html></html>")
	if err == nil {
		t.Error("HTMLToPDF should error without proxy")
	}
}

func TestNormalizeKey(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"关键尺寸", "dimension"},
		{"尺寸", "dimension"},
		{"外观", "appearance"},
		{"硬度", "hardness"},
		{"重量", "weight"},
		{"结论", "conclusion"},
		{"Hardness Value", "hardness_value"},
		{"Some Key", "some_key"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got := normalizeKey(c.input)
			if got != c.want {
				t.Errorf("normalizeKey(%q) = %q, want %q", c.input, got, c.want)
			}
		})
	}
}

func TestFromJSON_DefaultConfidence(t *testing.T) {
	data := map[string]interface{}{"key": "value"}
	result := fromJSON(data, "json")
	if result.Confidence != 0.95 {
		t.Errorf("default Confidence = %v, want 0.95", result.Confidence)
	}
}

func TestFromJSON_ExplicitConfidence(t *testing.T) {
	data := map[string]interface{}{"confidence": 0.5}
	result := fromJSON(data, "json")
	if result.Confidence != 0.5 {
		t.Errorf("explicit Confidence = %v, want 0.5", result.Confidence)
	}
}

func TestFromText_NumericValues(t *testing.T) {
	result := fromText("value: 42\nnegative: -5.5\ntext: hello\n", "text")
	if result.Measurements["value"] != 42.0 {
		t.Errorf("value = %v, want 42.0", result.Measurements["value"])
	}
	if result.Measurements["negative"] != -5.5 {
		t.Errorf("negative = %v, want -5.5", result.Measurements["negative"])
	}
	if result.Measurements["text"] != "hello" {
		t.Errorf("text = %v, want 'hello'", result.Measurements["text"])
	}
}

func TestFromText_EmptyLines(t *testing.T) {
	result := fromText("\n\n  \nvalue: 1\n", "text")
	if len(result.Measurements) != 1 {
		t.Errorf("measurements = %d, want 1", len(result.Measurements))
	}
}

func TestFromText_LayoutHints(t *testing.T) {
	result := fromText("key1: val1\nkey2: val2\n", "text")
	if len(result.LayoutHints) != 2 {
		t.Errorf("LayoutHints = %d, want 2", len(result.LayoutHints))
	}
	if result.LayoutHints[0].Row != 0 {
		t.Errorf("LayoutHints[0].Row = %d, want 0", result.LayoutHints[0].Row)
	}
	if result.LayoutHints[1].Row != 1 {
		t.Errorf("LayoutHints[1].Row = %d, want 1", result.LayoutHints[1].Row)
	}
}

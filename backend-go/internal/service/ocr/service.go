package ocr

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type Service struct {
	proxy *ProxyClient
}

func NewService(pythonURL string) *Service {
	s := &Service{}
	if pythonURL != "" {
		s.proxy = NewProxyClient(strings.TrimRight(pythonURL, "/"))
	}
	return s
}

type ExtractResult struct {
	Confidence   float64                `json:"confidence"`
	RawText      string                 `json:"raw_text"`
	Measurements map[string]interface{} `json:"measurements"`
	LayoutHints  []LayoutBlock          `json:"layout_hints"`
	SourceFormat string                 `json:"source_format"`
}

type LayoutBlock struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Row   int    `json:"row"`
	Col   int    `json:"col"`
}

func (s *Service) Extract(fileName string, mimeType string, content []byte) (*ExtractResult, error) {
	format := detectFormat(fileName, mimeType)

	// 二进制格式优先走 Python OCR 服务
	if s.proxy != nil && (format == "pdf" || format == "image" || format == "word" || format == "binary") {
		if result, err := s.proxy.Extract(fileName, mimeType, content); err == nil {
			return result, nil
		}
	}

	if strings.HasPrefix(strings.TrimSpace(string(content)), "{") {
		var parsed map[string]interface{}
		if err := json.Unmarshal(content, &parsed); err == nil {
			return fromJSON(parsed, format), nil
		}
	}

	text := string(content)
	if format == "binary" {
		return nil, errors.New("无法解析该文件格式，请启动 Python OCR 服务或上传文本/JSON/CSV")
	}
	return fromText(text, format), nil
}

func (s *Service) ExtractReader(fileName, mimeType string, reader io.Reader) (*ExtractResult, error) {
	buf := &bytes.Buffer{}
	if _, err := io.Copy(buf, reader); err != nil {
		return nil, err
	}
	return s.Extract(fileName, mimeType, buf.Bytes())
}

func (s *Service) HTMLToPDF(html string) ([]byte, error) {
	if s.proxy != nil {
		if pdf, err := s.proxy.HTMLToPDF(html); err == nil && len(pdf) > 0 {
			return pdf, nil
		}
	}
	return nil, errors.New("PDF 服务不可用")
}

func detectFormat(fileName, mimeType string) string {
	lower := strings.ToLower(fileName)
	switch {
	case strings.HasSuffix(lower, ".json"):
		return "json"
	case strings.HasSuffix(lower, ".csv"), strings.HasSuffix(lower, ".tsv"):
		return "csv"
	case strings.HasSuffix(lower, ".pdf"):
		return "pdf"
	case strings.HasSuffix(lower, ".doc"), strings.HasSuffix(lower, ".docx"):
		return "word"
	case strings.HasSuffix(lower, ".png"), strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"), strings.HasSuffix(lower, ".webp"):
		return "image"
	case strings.Contains(mimeType, "json"):
		return "json"
	case strings.Contains(mimeType, "text"):
		return "text"
	default:
		if strings.Contains(mimeType, "image") || strings.Contains(mimeType, "pdf") {
			return "binary"
		}
		return "binary"
	}
}

func fromJSON(data map[string]interface{}, format string) *ExtractResult {
	measurements := map[string]interface{}{}
	if m, ok := data["measurements"].(map[string]interface{}); ok {
		measurements = m
	} else {
		for k, v := range data {
			if k != "confidence" && k != "raw_text" {
				measurements[k] = v
			}
		}
	}
	conf := 0.95
	if c, ok := data["confidence"].(float64); ok {
		conf = c
	}
	return &ExtractResult{Confidence: conf, RawText: string(mustJSON(data)), Measurements: measurements, SourceFormat: format}
}

func fromText(text, format string) *ExtractResult {
	measurements := map[string]interface{}{}
	blocks := []LayoutBlock{}
	row := 0
	lines := strings.Split(text, "\n")
	kvRe := regexp.MustCompile(`^[\s*]*(.+?)[\s:：]+(.+?)[\s*]*$`)
	numRe := regexp.MustCompile(`^-?\d+(\.\d+)?$`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if m := kvRe.FindStringSubmatch(line); len(m) == 3 {
			key := normalizeKey(m[1])
			val := strings.TrimSpace(m[2])
			blocks = append(blocks, LayoutBlock{Label: m[1], Value: val, Row: row, Col: 0})
			if numRe.MatchString(val) {
				if f, err := strconv.ParseFloat(val, 64); err == nil {
					measurements[key] = f
				} else {
					measurements[key] = val
				}
			} else {
				measurements[key] = val
			}
			row++
		}
	}
	conf := 0.75
	if len(measurements) > 0 {
		conf = 0.85
	}
	return &ExtractResult{Confidence: conf, RawText: text, Measurements: measurements, LayoutHints: blocks, SourceFormat: format}
}

func normalizeKey(label string) string {
	label = strings.TrimSpace(label)
	replacements := map[string]string{
		"关键尺寸": "dimension", "尺寸": "dimension", "外观": "appearance",
		"硬度": "hardness", "重量": "weight", "结论": "conclusion",
	}
	for cn, en := range replacements {
		if strings.Contains(label, cn) {
			return en
		}
	}
	return strings.ReplaceAll(strings.ToLower(label), " ", "_")
}

func mustJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

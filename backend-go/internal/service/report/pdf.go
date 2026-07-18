package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// PdfRenderer 统一渲染接口：将 HTML 渲染为指定格式的字节流
type PdfRenderer interface {
	Name() string
	Render(html string, format string) ([]byte, error)
}

// ---------- PythonRenderer：通过 HTTP 调用 Python 服务 ----------

type pythonRenderer struct {
	client  *http.Client
	baseURL string
}

// NewPythonRenderer 创建基于 HTTP 的 Python 渲染器
// 从环境变量 PYTHON_RENDER_URL 读取服务地址，默认 http://127.0.0.1:8001/render
func NewPythonRenderer() PdfRenderer {
	url := os.Getenv("PYTHON_RENDER_URL")
	if url == "" {
		url = "http://127.0.0.1:8001/render"
	}
	return &pythonRenderer{
		baseURL: url,
		client: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (r *pythonRenderer) Name() string { return "python-renderer" }

// Render 通过 HTTP POST 调用外部 Python 服务（weasyprint / docx / xlsx）
// 请求体：{ "html": string, "format": "pdf|docx|xlsx|html" }
// 响应体：直接返回文件二进制字节（Content-Type 由服务端设定）
func (r *pythonRenderer) Render(html, format string) ([]byte, error) {
	if format == "" {
		format = "pdf"
	}
	payload, err := json.Marshal(map[string]string{
		"html":   html,
		"format": format,
	})
	if err != nil {
		return nil, fmt.Errorf("python renderer marshal: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, r.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("python renderer request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("python renderer http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("python renderer status=%d body=%s", resp.StatusCode, string(msg))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("python renderer read: %w", err)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("python renderer empty body")
	}
	return body, nil
}

// ---------- GoFpdfRenderer：纯 Go 兜底 PDF ----------

type goFpdfRenderer struct{}

// NewGoFpdfRenderer 创建基于 gofpdf 的简化 PDF 生成器
// 仅从传入 HTML 中提取可见文本（按 tag 粗略分段），用于离线兜底
func NewGoFpdfRenderer() PdfRenderer { return &goFpdfRenderer{} }

func (r *goFpdfRenderer) Name() string { return "gofpdf-renderer" }

func (r *goFpdfRenderer) Render(html, format string) ([]byte, error) {
	if format != "" && format != "pdf" {
		// gofpdf 仅支持 PDF，其他格式降级为失败，以便外层继续兜底
		return nil, fmt.Errorf("gofpdf renderer: format %q not supported", format)
	}
	return buildFallbackPDFFromHTML(html)
}

// buildFallbackPDFFromHTML 从 HTML 中提取可见文本生成 PDF
func buildFallbackPDFFromHTML(html string) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 14)
	pdf.Cell(0, 10, "Report (Fallback)")
	pdf.Ln(12)
	pdf.SetFont("Helvetica", "", 10)

	// 将 <p><br><h1-6><li><td><div> 等标签视为换行指示，其他标签直接剥离
	text := stripTagsToText(html)
	lines := splitLongLines(text, 120)
	for _, line := range lines {
		if line == "" {
			pdf.Ln(4)
			continue
		}
		pdf.MultiCell(0, 5, line, "", "", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("gofpdf output: %w", err)
	}
	return buf.Bytes(), nil
}

// stripTagsToText 轻量级 HTML→文本剥离（非完整解析，仅兜底显示）
func stripTagsToText(s string) string {
	var out strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '<' {
			inTag = true
			// 识别换行类标签
			next := s[i:]
			// <br />, <br/>, <br>
			if strings.HasPrefix(strings.ToLower(next), "<br") {
				out.WriteString("\n")
			} else if strings.HasPrefix(strings.ToLower(next), "</p>") ||
				strings.HasPrefix(strings.ToLower(next), "</div>") ||
				strings.HasPrefix(strings.ToLower(next), "</h1>") ||
				strings.HasPrefix(strings.ToLower(next), "</h2>") ||
				strings.HasPrefix(strings.ToLower(next), "</h3>") ||
				strings.HasPrefix(strings.ToLower(next), "</li>") ||
				strings.HasPrefix(strings.ToLower(next), "</tr>") {
				out.WriteString("\n")
			}
			continue
		}
		if c == '>' {
			inTag = false
			continue
		}
		if inTag {
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}

func splitLongLines(s string, maxLen int) []string {
	raw := strings.Split(s, "\n")
	var out []string
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			out = append(out, "")
			continue
		}
		for len(line) > maxLen {
			// 尝试在空白处断开
			cut := maxLen
			for j := maxLen; j > maxLen-20 && j > 0; j-- {
				if line[j] == ' ' || line[j] == ',' || line[j] == ';' {
					cut = j
					break
				}
			}
			out = append(out, strings.TrimSpace(line[:cut]))
			line = strings.TrimSpace(line[cut:])
		}
		out = append(out, line)
	}
	return out
}

// ---------- HtmlOnlyRenderer：返回 HTML 原文，前端下载 ----------

type htmlOnlyRenderer struct{}

// NewHtmlOnlyRenderer 回退为 HTML 字节流
func NewHtmlOnlyRenderer() PdfRenderer { return &htmlOnlyRenderer{} }

func (r *htmlOnlyRenderer) Name() string { return "html-only-renderer" }

func (r *htmlOnlyRenderer) Render(html, format string) ([]byte, error) {
	if html == "" {
		return nil, fmt.Errorf("html-only renderer: empty html")
	}
	return []byte(html), nil
}

// ---------- 对外聚合接口 ----------

// BuildReportBytes 统一入口：按 format 渲染报告文件字节
// 策略：优先 PythonRenderer，失败后 GoFpdfRenderer（仅 pdf），最后 HtmlOnlyRenderer
func BuildReportBytes(html, format string) ([]byte, error) {
	if format == "" {
		format = "pdf"
	}
	format = strings.ToLower(format)

	// 1) 优先尝试 PythonRenderer（PDF/DOCX/XLSX 都走同一入口）
	r1 := NewPythonRenderer()
	if data, err := r1.Render(html, format); err == nil && len(data) > 0 {
		return data, nil
	}

	// 2) PDF 格式兜底：GoFpdfRenderer
	if format == "pdf" {
		r2 := NewGoFpdfRenderer()
		if data, err := r2.Render(html, format); err == nil && len(data) > 0 {
			return data, nil
		}
	}

	// 3) 最后兜底：返回 HTML 原文
	r3 := NewHtmlOnlyRenderer()
	return r3.Render(html, format)
}

// BuildQualityPDF 向后兼容：保留旧入口，内部委托给 BuildReportBytes
func BuildQualityPDF(data map[string]interface{}) ([]byte, error) {
	// 如果传入的是结构化数据，则降级为原始 gofpdf 文本报告（向后兼容逻辑）
	if html, ok := data["_html"].(string); ok && html != "" {
		return BuildReportBytes(html, "pdf")
	}
	return BuildGenericPDF(data)
}

// BuildGenericPDF 从键值数据生成简易 PDF（保留为最底层兜底）
func BuildGenericPDF(data map[string]interface{}) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 14)
	pdf.Cell(0, 10, "Manufacturing Report")
	pdf.Ln(10)

	skipKeys := map[string]bool{
		"Measurements": true, "Items": true, "Tracks": true,
		"ExtraFields": true, "ResultCode": true, "StatusCode": true,
		"_html": true,
	}
	for k, v := range data {
		if skipKeys[k] {
			continue
		}
		writePDFLine(pdf, k, fmt.Sprint(v))
	}

	if meas, ok := data["Measurements"].(map[string]interface{}); ok && len(meas) > 0 {
		pdf.Ln(4)
		writePDFTable(pdf, "Measurements", meas)
	}
	if items, ok := data["Items"].([]map[string]interface{}); ok && len(items) > 0 {
		pdf.Ln(4)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.Cell(0, 8, "Line Items")
		pdf.Ln(8)
		pdf.SetFont("Helvetica", "", 9)
		for i, row := range items {
			pdf.MultiCell(0, 5, fmt.Sprintf("%d. %s %s x %s = %s",
				i+1, row["MaterialCode"], row["MaterialName"], row["Quantity"], row["Amount"]), "", "", false)
		}
	}
	if tracks, ok := data["Tracks"].([]map[string]interface{}); ok && len(tracks) > 0 {
		pdf.Ln(4)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.Cell(0, 8, "Tracking")
		pdf.Ln(8)
		pdf.SetFont("Helvetica", "", 9)
		for _, t := range tracks {
			pdf.MultiCell(0, 5, fmt.Sprintf("%s - %s", t["Time"], t["Status"]), "", "", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writePDFLine(pdf *gofpdf.Fpdf, key, val string) {
	if val == "" || val == "<nil>" {
		return
	}
	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(45, 7, key+":")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 7, val, "", "", false)
}

func writePDFTable(pdf *gofpdf.Fpdf, title string, rows map[string]interface{}) {
	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 8, title)
	pdf.Ln(8)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(60, 7, "Item")
	pdf.Cell(0, 7, "Value")
	pdf.Ln(7)
	pdf.SetFont("Helvetica", "", 10)
	for k, v := range rows {
		pdf.Cell(60, 7, k)
		pdf.Cell(0, 7, fmt.Sprint(v))
		pdf.Ln(7)
	}
}

// MIMEByFormat 返回 format 对应的 MIME 类型（供 handler 设置响应头）
func MIMEByFormat(format string) string {
	switch strings.ToLower(format) {
	case "pdf":
		return "application/pdf"
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case "html":
		return "text/html; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

// ExtensionByFormat 返回对应文件扩展名（不含点）
func ExtensionByFormat(format string) string {
	switch strings.ToLower(format) {
	case "pdf", "docx", "xlsx", "html":
		return format
	}
	return "bin"
}

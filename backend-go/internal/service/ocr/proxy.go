package ocr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type ProxyClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewProxyClient(baseURL string) *ProxyClient {
	return &ProxyClient{
		baseURL: baseURL,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

func (p *ProxyClient) Extract(fileName, mimeType string, content []byte) (*ExtractResult, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(content); err != nil {
		return nil, err
	}
	_ = w.Close()

	req, err := http.NewRequest(http.MethodPost, p.baseURL+"/api/v1/ocr/extract", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("OCR 服务错误: %s", string(raw))
	}

	var envelope struct {
		Data ExtractResult `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Data.RawText != "" {
		return &envelope.Data, nil
	}
	var direct ExtractResult
	if err := json.Unmarshal(raw, &direct); err != nil {
		return nil, err
	}
	return &direct, nil
}

func (p *ProxyClient) HTMLToPDF(html string) ([]byte, error) {
	payload, _ := json.Marshal(map[string]string{"html": html})
	req, err := http.NewRequest(http.MethodPost, p.baseURL+"/api/v1/pdf/from-html", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PDF 服务错误: %s", string(raw))
	}
	return io.ReadAll(resp.Body)
}

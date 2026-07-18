# 05 Python 报告 SDK

> `backend-python` 服务 SDK,负责 OCR / 报告渲染 / AI 推理

## 1. 启动

```bash
cd backend-python
pip install -r requirements.txt
python -m uvicorn app.main:app --host 0.0.0.0 --port 8083
```

## 2. 端点

| Method | Path | 说明 |
|--------|------|------|
| POST | `/api/render` | HTML → PDF/DOCX/XLSX |
| POST | `/api/ocr/contract` | 合同 OCR |
| POST | `/api/ocr/general` | 通用 OCR |
| POST | `/api/ai/predict` | 通用预测 (预留) |
| GET | `/healthz` | 健康检查 |

## 3. 调用范式 (从 Go)

```go
type renderReq struct {
    HTML    string `json:"html"`
    Format  string `json:"format"`            // pdf|docx|xlsx
    Options struct {
        PageSize string `json:"page_size,omitempty"`  // A4
        Landscape bool  `json:"landscape,omitempty"`
    } `json:"options"`
}

func (c *PythonClient) Render(ctx context.Context, html, format string) (string, error) {
    body := renderReq{HTML: html, Format: format}
    var resp struct {
        Data struct {
            FileID string `json:"file_id"`
            FileURL string `json:"file_url"`
            Size    int    `json:"size"`
        } `json:"data"`
    }
    err := c.http.Post(ctx, "/api/render", body, &resp)
    return resp.Data.FileID, err
}
```

## 4. 关键依赖

- `fastapi` / `uvicorn`: Web 框架
- `weasyprint`: HTML → PDF
- `python-docx`: Word 文档
- `openpyxl`: Excel
- `pytesseract` / `Pillow`: OCR
- `sqlalchemy` / `pymysql`: 数据库

## 5. 健康检查

```bash
curl http://localhost:8083/healthz
# {"status":"ok"}
```

Go 主服务启动时会调用一次,失败降级到纯 HTML 输出。

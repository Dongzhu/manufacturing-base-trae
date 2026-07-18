package handler

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

const (
	swaggerTitle       = "智造全链路管控系统 API 文档中心"
	openAPIRelPath     = "contracts/openapi.yaml"
	officialDistRelDir = "third-party/swagger-ui-official/node_modules/swagger-ui-dist"
)

// RegisterSwaggerRoutes 注册自研优先、官方 Swagger UI 兜底的 API 文档服务。
func RegisterSwaggerRoutes(r gin.IRouter) {
	root := findWorkspaceRoot()
	h := &SwaggerHandler{
		root:            root,
		openAPIPath:     filepath.Join(root, openAPIRelPath),
		officialDistDir: filepath.Join(root, officialDistRelDir),
	}

	r.GET("/openapi.yaml", h.OpenAPI)
	r.GET("/api/v1/openapi.yaml", h.OpenAPI)
	r.GET("/docs", h.Home)
	r.GET("/docs/", h.Home)
	r.GET("/docs/swagger", h.SelfHostedSwagger)
	r.GET("/docs/swagger-official", h.OfficialSwagger)
	r.GET("/docs/health", h.Health)

	if fileExists(h.officialDistDir) {
		r.StaticFS("/docs/swagger-official-assets", http.Dir(h.officialDistDir))
	}
}

// SwaggerHandler 提供 OpenAPI 原始契约、自研门户和官方 Swagger UI 兜底。
type SwaggerHandler struct {
	root            string
	openAPIPath     string
	officialDistDir string
}

func (h *SwaggerHandler) OpenAPI(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Type", "application/yaml; charset=utf-8")
	c.File(h.openAPIPath)
}

func (h *SwaggerHandler) Health(c *gin.Context) {
	info, err := h.loadSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"ok":      false,
			"message": err.Error(),
			"paths": gin.H{
				"workspace": h.root,
				"openapi":   h.openAPIPath,
				"official":  h.officialDistDir,
			},
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":                true,
		"title":             info.Title,
		"version":           info.Version,
		"path_count":        info.PathCount,
		"operation_count":   info.OperationCount,
		"schema_count":      info.SchemaCount,
		"tags":              info.Tags,
		"openapi_sha1":      info.SHA1,
		"self_channel":      "/docs/swagger",
		"official_fallback": "/docs/swagger-official",
		"openapi_url":       "/openapi.yaml",
		"official_assets":   fileExists(h.officialDistDir),
	})
}

func (h *SwaggerHandler) Home(c *gin.Context) {
	info, err := h.loadSummary()
	if err != nil {
		c.String(http.StatusInternalServerError, "OpenAPI 加载失败: %s", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderHome(info)))
}

func (h *SwaggerHandler) SelfHostedSwagger(c *gin.Context) {
	info, err := h.loadSummary()
	if err != nil {
		c.String(http.StatusInternalServerError, "OpenAPI 加载失败: %s", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderSelfHostedSwagger(info)))
}

func (h *SwaggerHandler) OfficialSwagger(c *gin.Context) {
	if !fileExists(h.officialDistDir) {
		c.String(http.StatusServiceUnavailable, "官方 Swagger UI 兜底资源未安装。请运行 scripts/sync-swagger-ui.ps1")
		return
	}
	info, err := h.loadSummary()
	if err != nil {
		c.String(http.StatusInternalServerError, "OpenAPI 加载失败: %s", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderOfficialSwagger(info)))
}

type openAPIDoc struct {
	OpenAPI string `yaml:"openapi"`
	Info    struct {
		Title       string `yaml:"title"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
	} `yaml:"info"`
	Servers []struct {
		URL         string `yaml:"url"`
		Description string `yaml:"description"`
	} `yaml:"servers"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

type swaggerSummary struct {
	Title          string
	Version        string
	OpenAPI        string
	Description    string
	PathCount      int
	OperationCount int
	SchemaCount    int
	Tags           []string
	GeneratedAt    string
	SHA1           string
	SpecJSON       string
}

func (h *SwaggerHandler) loadSummary() (swaggerSummary, error) {
	b, err := os.ReadFile(h.openAPIPath)
	if err != nil {
		return swaggerSummary{}, fmt.Errorf("读取 %s 失败: %w", openAPIRelPath, err)
	}
	var doc openAPIDoc
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return swaggerSummary{}, fmt.Errorf("解析 OpenAPI YAML 失败: %w", err)
	}
	sum := sha1.Sum(b)
	tags := collectTags(doc.Paths)
	specJSON, _ := json.Marshal(map[string]any{
		"title":      doc.Info.Title,
		"version":    doc.Info.Version,
		"openapi":    doc.OpenAPI,
		"paths":      len(doc.Paths),
		"operations": countOperations(doc.Paths),
		"schemas":    len(doc.Components.Schemas),
		"tags":       tags,
	})
	return swaggerSummary{
		Title:          defaultString(doc.Info.Title, swaggerTitle),
		Version:        defaultString(doc.Info.Version, "unknown"),
		OpenAPI:        defaultString(doc.OpenAPI, "unknown"),
		Description:    doc.Info.Description,
		PathCount:      len(doc.Paths),
		OperationCount: countOperations(doc.Paths),
		SchemaCount:    len(doc.Components.Schemas),
		Tags:           tags,
		GeneratedAt:    time.Now().Format("2006-01-02 15:04:05"),
		SHA1:           hex.EncodeToString(sum[:]),
		SpecJSON:       string(specJSON),
	}, nil
}

func collectTags(paths map[string]map[string]any) []string {
	set := map[string]struct{}{}
	for _, item := range paths {
		for method, raw := range item {
			if !isHTTPMethod(method) {
				continue
			}
			op, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tags, ok := op["tags"].([]any); ok {
				for _, tag := range tags {
					if s := fmt.Sprint(tag); s != "" {
						set[s] = struct{}{}
					}
				}
			}
		}
	}
	out := make([]string, 0, len(set))
	for tag := range set {
		out = append(out, tag)
	}
	sort.Strings(out)
	return out
}

func countOperations(paths map[string]map[string]any) int {
	n := 0
	for _, item := range paths {
		for method := range item {
			if isHTTPMethod(method) {
				n++
			}
		}
	}
	return n
}

func isHTTPMethod(method string) bool {
	switch strings.ToLower(method) {
	case "get", "post", "put", "patch", "delete", "head", "options":
		return true
	default:
		return false
	}
}

func findWorkspaceRoot() string {
	wd, _ := os.Getwd()
	for {
		if fileExists(filepath.Join(wd, openAPIRelPath)) {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	for _, candidate := range []string{
		"..",
		"../..",
		"d:/dev/manufacturing-base-trae",
		"d:\\dev\\manufacturing-base-trae",
	} {
		abs, _ := filepath.Abs(candidate)
		if fileExists(filepath.Join(abs, openAPIRelPath)) {
			return abs
		}
	}
	return wd
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func defaultString(v string, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func renderHome(info swaggerSummary) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s</title>
  <style>
    :root{color-scheme:light;--bg:#f6f8fb;--card:#fff;--line:#dbe3ef;--text:#172033;--muted:#64748b;--primary:#1d4ed8;--green:#047857}
    body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",Arial,sans-serif;background:linear-gradient(135deg,#eef4ff,#f8fafc);color:var(--text)}
    .wrap{max-width:1180px;margin:0 auto;padding:36px 24px 56px}
    .hero{display:grid;grid-template-columns:1.4fr .8fr;gap:24px;align-items:stretch}
    .card{background:rgba(255,255,255,.92);border:1px solid var(--line);border-radius:18px;box-shadow:0 12px 30px rgba(15,23,42,.08);padding:26px}
    h1{margin:0 0 12px;font-size:34px;line-height:1.2}
    h2{font-size:20px;margin:0 0 16px}
    p{line-height:1.75;color:var(--muted)}
    .actions{display:flex;gap:12px;flex-wrap:wrap;margin-top:24px}
    a.btn{display:inline-flex;align-items:center;gap:8px;padding:11px 16px;border-radius:12px;text-decoration:none;font-weight:700}
    .primary{background:var(--primary);color:#fff}.secondary{background:#eef2ff;color:#1e3a8a}.ghost{border:1px solid var(--line);color:#334155;background:#fff}
    .stats{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-top:20px}
    .stat{border:1px solid var(--line);border-radius:14px;padding:15px;background:#fff}
    .num{font-size:28px;font-weight:800;color:var(--primary)}
    .label{font-size:13px;color:var(--muted)}
    .tags{display:flex;gap:8px;flex-wrap:wrap;margin-top:14px}
    .tag{padding:5px 10px;border-radius:999px;background:#edf4ff;color:#1d4ed8;font-size:12px}
    .grid{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-top:20px}
    code{background:#f1f5f9;border:1px solid #e2e8f0;border-radius:8px;padding:2px 6px}
    .ok{color:var(--green);font-weight:800}
    @media(max-width:900px){.hero,.grid{grid-template-columns:1fr}.stats{grid-template-columns:1fr 1fr}}
  </style>
</head>
<body>
  <main class="wrap">
    <section class="hero">
      <div class="card">
        <h1>%s</h1>
        <p>这里是 API 文档的总入口。第一次接接口的人先点“查看 OpenAPI YAML”确认服务正常,再进“自研 Swagger 通道”搜索接口并试调。页面打不开时,用“官方兜底通道”。</p>
        <div class="actions">
          <a class="btn primary" href="/docs/swagger">进入自研 Swagger 通道</a>
          <a class="btn secondary" href="/docs/swagger-official">进入官方兜底通道</a>
          <a class="btn ghost" href="/openapi.yaml">查看 OpenAPI YAML</a>
          <a class="btn ghost" href="/docs/health">查看健康检查</a>
        </div>
        <div class="stats">
          <div class="stat"><div class="num">%d</div><div class="label">Paths</div></div>
          <div class="stat"><div class="num">%d</div><div class="label">Operations</div></div>
          <div class="stat"><div class="num">%d</div><div class="label">Schemas</div></div>
        </div>
      </div>
      <aside class="card">
        <h2>运行状态</h2>
        <p><span class="ok">●</span> OpenAPI %s · API 版本 %s</p>
        <p>契约指纹: <code>%s</code></p>
        <p>生成时间: <code>%s</code></p>
        <p>官方 Swagger UI 资源: <code>/docs/swagger-official-assets</code></p>
      </aside>
    </section>
    <section class="grid">
      <div class="card"><h2>怎么找接口</h2><p>进入自研 Swagger 后,先搜业务词,例如 <code>login</code>、<code>purchase</code>、<code>template</code>。不要从 YAML 开始读。</p></div>
      <div class="card"><h2>怎么试调用</h2><p>先调登录接口拿 token,再把 token 填到授权里。列表查询从 <code>GET</code> 接口开始,最容易验证链路。</p></div>
      <div class="card"><h2>出错看什么</h2><p>优先看返回里的 <code>code</code>、<code>message</code>、<code>trace_id</code>。把 <code>trace_id</code> 给后端能直接查日志。</p></div>
    </section>
    <section class="card" style="margin-top:20px">
      <h2>Tags</h2>
      <div class="tags">%s</div>
    </section>
  </main>
</body>
</html>`, html.EscapeString(info.Title), html.EscapeString(info.Title), info.PathCount, info.OperationCount, info.SchemaCount, html.EscapeString(info.OpenAPI), html.EscapeString(info.Version), html.EscapeString(info.SHA1[:12]), html.EscapeString(info.GeneratedAt), renderTags(info.Tags))
}

func renderSelfHostedSwagger(info swaggerSummary) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>自研 Swagger 通道 - %s</title>
  <link rel="stylesheet" href="/docs/swagger-official-assets/swagger-ui.css" />
  <style>
    body{margin:0;background:#f8fafc;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",Arial,sans-serif}
    .top{position:sticky;top:0;z-index:9;background:#0f172a;color:#fff;padding:12px 18px;display:flex;align-items:center;justify-content:space-between;gap:16px;box-shadow:0 8px 18px rgba(15,23,42,.18)}
    .top strong{font-size:16px}.top span{opacity:.78;font-size:13px}
    .top a{color:#bfdbfe;text-decoration:none;margin-left:12px;font-weight:700}
    #swagger-ui{max-width:1600px;margin:0 auto;background:#fff;min-height:calc(100vh - 56px)}
    .swagger-ui .topbar{display:none}
  </style>
</head>
<body>
  <header class="top">
    <div><strong>自研 Swagger 通道</strong> <span>OpenAPI %s · API %s · %d operations</span></div>
    <nav>
      <a href="/docs">文档门户</a>
      <a href="/docs/swagger-official">官方兜底</a>
      <a href="/openapi.yaml">openapi.yaml</a>
    </nav>
  </header>
  <div id="swagger-ui"></div>
  <script src="/docs/swagger-official-assets/swagger-ui-bundle.js"></script>
  <script src="/docs/swagger-official-assets/swagger-ui-standalone-preset.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: '/openapi.yaml',
      dom_id: '#swagger-ui',
      deepLinking: true,
      displayOperationId: true,
      defaultModelsExpandDepth: 1,
      defaultModelExpandDepth: 2,
      docExpansion: 'none',
      filter: true,
      persistAuthorization: true,
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
      layout: 'BaseLayout',
      requestInterceptor: function(req) {
        req.headers['X-Trace-Id'] = req.headers['X-Trace-Id'] || crypto.randomUUID?.() || String(Date.now())
        return req
      }
    })
  </script>
</body>
</html>`, html.EscapeString(info.Title), html.EscapeString(info.OpenAPI), html.EscapeString(info.Version), info.OperationCount)
}

func renderOfficialSwagger(info swaggerSummary) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>官方 Swagger UI 兜底 - %s</title>
  <link rel="stylesheet" href="/docs/swagger-official-assets/swagger-ui.css" />
  <style>
    body{margin:0;background:#fff}.swagger-ui .topbar{background:#1e293b}.fallback{padding:10px 16px;background:#fff7ed;border-bottom:1px solid #fed7aa;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",Arial,sans-serif}
    .fallback a{margin-left:12px;color:#1d4ed8;text-decoration:none;font-weight:700}
  </style>
</head>
<body>
  <div class="fallback">官方 Swagger UI 兜底通道 · 资源来自 <code>third-party/swagger-ui-official</code> · API %s <a href="/docs/swagger">返回自研通道</a><a href="/openapi.yaml">OpenAPI YAML</a></div>
  <div id="swagger-ui"></div>
  <script src="/docs/swagger-official-assets/swagger-ui-bundle.js"></script>
  <script src="/docs/swagger-official-assets/swagger-ui-standalone-preset.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: '/openapi.yaml',
      dom_id: '#swagger-ui',
      deepLinking: true,
      displayOperationId: true,
      filter: true,
      docExpansion: 'list',
      persistAuthorization: true,
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
      layout: 'StandaloneLayout'
    })
  </script>
</body>
</html>`, html.EscapeString(info.Title), html.EscapeString(info.Version))
}

func renderTags(tags []string) string {
	if len(tags) == 0 {
		return `<span class="tag">未声明</span>`
	}
	parts := make([]string, 0, len(tags))
	for _, tag := range tags {
		parts = append(parts, `<span class="tag">`+html.EscapeString(tag)+`</span>`)
	}
	return strings.Join(parts, "")
}

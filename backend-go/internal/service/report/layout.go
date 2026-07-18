package report

import (
	"bytes"
	"fmt"
	"html/template"
)

// ReportTheme 报告主题色
type ReportTheme struct {
	Accent   string // 主色，如 #165DFF
	Title    string // 报告标题
	DocTitle string // 浏览器标题 / 文档编号
}

const reportPageTmpl = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.DocTitle}}</title>
<style>
*,*::before,*::after{box-sizing:border-box}
body{
  font-family:"Microsoft YaHei","PingFang SC","Helvetica Neue",Arial,sans-serif;
  margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;
  line-height:1.6;font-size:14px;
  -webkit-print-color-adjust:exact;print-color-adjust:exact;
}
.page{
  max-width:880px;margin:0 auto;background:#fff;
  border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);
  overflow:hidden;
}
.header{
  padding:28px 32px 20px;
  border-bottom:3px solid {{.Accent}};
  background:linear-gradient(135deg,{{.Accent}}08 0%,transparent 60%);
}
.brand{display:flex;align-items:flex-start;justify-content:space-between;gap:16px}
.brand h1{margin:0;font-size:22px;font-weight:700;color:{{.Accent}};letter-spacing:.02em}
.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}
.badge{
  display:inline-block;padding:4px 12px;border-radius:20px;
  font-size:12px;font-weight:600;white-space:nowrap;
}
.badge.pass{background:#e8ffea;color:#00B42A}
.badge.fail{background:#ffece8;color:#F53F3F}
.badge.pending{background:#fff7e8;color:#FF7D00}
.badge.info{background:#e8f3ff;color:{{.Accent}}}
.content{padding:24px 32px 32px}
.section{margin-bottom:24px}
.section:last-child{margin-bottom:0}
.section-title{
  margin:0 0 12px;font-size:15px;font-weight:600;color:#1d2129;
  padding-left:10px;border-left:3px solid {{.Accent}};
}
.meta{
  display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;
}
@media(max-width:600px){.meta{grid-template-columns:1fr}}
.meta-item{
  background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;
  padding:12px 14px;
}
.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}
.meta-item .value{font-size:14px;font-weight:500;color:#1d2129;word-break:break-all}
.data-table{width:100%;border-collapse:collapse;font-size:13px}
.data-table th,.data-table td{
  border:1px solid #e5e6eb;padding:10px 12px;text-align:left;
}
.data-table th{background:#f2f3f5;font-weight:600;color:#4e5969}
.data-table tbody tr:nth-child(even){background:#fafafa}
.data-table .num{text-align:right;font-variant-numeric:tabular-nums}
.data-table tfoot td{font-weight:600;background:#f7f8fa}
.timeline{list-style:none;margin:0;padding:0}
.timeline li{
  position:relative;padding:0 0 16px 20px;border-left:2px solid #e5e6eb;
}
.timeline li:last-child{padding-bottom:0;border-left-color:transparent}
.timeline li::before{
  content:"";position:absolute;left:-5px;top:4px;
  width:8px;height:8px;border-radius:50%;background:{{.Accent}};
}
.timeline .time{font-size:12px;color:#86909c}
.timeline .desc{font-size:14px;color:#1d2129;margin-top:2px}
.remark{
  background:#fffbe6;border:1px solid #ffe58f;border-radius:8px;
  padding:12px 14px;font-size:13px;color:#4e5969;
}
.kv-list{margin:0;padding:0;list-style:none}
.kv-list li{
  display:flex;justify-content:space-between;gap:12px;
  padding:8px 0;border-bottom:1px dashed #e5e6eb;
}
.kv-list li:last-child{border-bottom:none}
.kv-list .k{color:#86909c;flex-shrink:0}
.kv-list .v{text-align:right;word-break:break-all}
.footer{
  padding:16px 32px;border-top:1px solid #e5e6eb;
  font-size:12px;color:#86909c;display:flex;
  justify-content:space-between;flex-wrap:wrap;gap:8px;
}
@media print{
  body{background:#fff;padding:0}
  .page{box-shadow:none;border-radius:0;max-width:none}
}
</style>
</head>
<body>
<div class="page">
  <div class="header">
    <div class="brand">
      <div>
        <h1>{{.Title}}</h1>
        {{if .Subtitle}}<p class="doc-id">{{.Subtitle}}</p>{{end}}
      </div>
      {{if .BadgeHTML}}{{.BadgeHTML}}{{end}}
    </div>
  </div>
  <div class="content">
    {{.BodyHTML}}
  </div>
  <div class="footer">
    <span>智造全链路管控系统</span>
    <span>生成时间：{{.GeneratedAt}}</span>
  </div>
</div>
</body>
</html>`

type reportPageData struct {
	Accent      string
	Title       string
	DocTitle    string
	Subtitle    string
	BadgeHTML   template.HTML
	BodyHTML    template.HTML
	GeneratedAt string
}

// RenderReportPage 渲染完整报告页面
func RenderReportPage(theme ReportTheme, subtitle, badgeHTML, bodyHTML, generatedAt string) (string, error) {
	t, err := template.New("report").Parse(reportPageTmpl)
	if err != nil {
		return "", err
	}
	docTitle := theme.DocTitle
	if docTitle == "" {
		docTitle = theme.Title
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, reportPageData{
		Accent:      theme.Accent,
		Title:       theme.Title,
		DocTitle:    docTitle,
		Subtitle:    subtitle,
		BadgeHTML:   template.HTML(badgeHTML),
		BodyHTML:    template.HTML(bodyHTML),
		GeneratedAt: generatedAt,
	})
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func resultBadge(resultCode, resultLabel string) string {
	code := resultCode
	if code == "" {
		code = "info"
	}
	return fmt.Sprintf(`<span class="badge %s">%s</span>`, code, template.HTMLEscapeString(resultLabel))
}

func metaGrid(items [][2]string) string {
	if len(items) == 0 {
		return ""
	}
	var b bytes.Buffer
	b.WriteString(`<div class="section"><div class="meta">`)
	for _, item := range items {
		b.WriteString(`<div class="meta-item"><div class="label">`)
		b.WriteString(template.HTMLEscapeString(item[0]))
		b.WriteString(`</div><div class="value">`)
		b.WriteString(template.HTMLEscapeString(item[1]))
		b.WriteString(`</div></div>`)
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

func sectionTitle(title string) string {
	return fmt.Sprintf(`<h3 class="section-title">%s</h3>`, template.HTMLEscapeString(title))
}

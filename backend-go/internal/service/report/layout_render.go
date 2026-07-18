package report

/**
 * layout_render.go
 *
 * 后端布局配置渲染引擎：将 LayoutConfig（组件树 JSON）转换为安全的 HTML。
 * 与前端 layoutRenderer.ts 逻辑对齐，用于服务端报告生成（HTML + PDF）。
 *
 * 支持组件：
 *  - 容器类：section / card / flex-row / flex-col / grid / tabs / absolute / columns
 *  - 内容类：heading / text / table / measurement-grid / meta-info / richtext
 *  - 媒体类：image / barcode / qrcode / signature（签章占位框）
 *  - 数据可视化：chart（轻量 SVG 折线/柱状图）
 *  - 控制流：condition（条件区块）/ repeat（重复区块）
 *  - 其他：hr / spacer / footer
 *
 * 安全设计：
 *  - 所有动态文本通过 html.EscapeString 转义，防止 XSS
 *  - URL 属性仅允许 http/https/相对路径/data:image
 *  - 组件类型采用白名单机制
 *  - 递归深度限制（maxRenderDepth），防止栈溢出
 *  - 内联 style 净化（移除 javascript:/expression/@import 等）
 */

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"math"
	"strconv"
	"strings"
)

const maxRenderDepth = 10

// LayoutComponent 布局组件
type LayoutComponent struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Props    map[string]interface{} `json:"props"`
	Children []LayoutComponent      `json:"children"`
}

// LayoutConfig 布局配置
type LayoutConfig struct {
	Components []LayoutComponent `json:"components"`
	Style      string            `json:"style"`
}

// RenderContext 渲染上下文（扩展：主题色、品牌名、Logo 元数据）
type RenderContext struct {
	InspectionNo   string
	InspectionType string
	InspectionDate string
	Result         string
	ResultLabel    string
	TemplateName   string
	DefectCount    int
	Measurements   map[string]interface{}
	SchemaFields   []RenderSchemaField
	Remark         string
	GeneratedAt    string
	// 主题与品牌元数据（渲染时使用，若为空则退化到默认样式）
	ThemeColor string
	BrandName  string
	LogoDataURL string
	// 额外业务字段（condition / repeat 读取）
	Fields map[string]interface{}
}

// RenderSchemaField 渲染用 Schema 字段
type RenderSchemaField struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Label    string   `json:"label"`
	Required bool     `json:"required"`
	Min      *float64 `json:"min"`
	Max      *float64 `json:"max"`
	Unit     string   `json:"unit"`
	Options  []string `json:"options"`
}

// 支持的组件类型白名单
var componentTypeWhitelist = map[string]bool{
	// 容器类
	"section": true, "card": true,
	"flex-row": true, "flex-col": true,
	"grid": true, "tabs": true, "absolute": true,
	"columns": true,
	// 内容类
	"header": true, "heading": true, "text": true,
	"table": true, "measurement-grid": true, "meta-info": true,
	"richtext": true,
	// 媒体类
	"image": true, "signature": true, "barcode": true, "qrcode": true,
	// 数据可视化
	"chart": true, "chart-advanced": true, "chartAdvanced": true,
	// 高级报告节点（Web3/Web4/PDF 增强）
	"metrics-card": true, "metricsCard": true,
	"data-table": true, "dataTable": true,
	"section-header": true, "sectionHeader": true,
	"callout": true, "quote-block": true, "quoteBlock": true,
	"data-block": true, "dataBlock": true,
	"variable-loop": true, "variableLoop": true,
	"page-number": true, "pageNumber": true,
	"toc": true, "watermark": true,
	// 控制流
	"condition": true, "repeat": true,
	// 工具类
	"hr": true, "spacer": true, "footer": true,
}

// 容器组件类型集合
var containerTypeSet = map[string]bool{
	"section": true, "card": true,
	"flex-row": true, "flex-col": true,
	"grid": true, "tabs": true, "absolute": true,
	"columns": true,
	// condition / repeat 本质上也是需要渲染 children 的容器
	"condition": true, "repeat": true,
}

// isContainerTypeGo 判断是否为容器组件
func isContainerTypeGo(t string) bool {
	return containerTypeSet[t]
}

// ParseLayoutConfig 从 JSON 字节解析布局配置
func ParseLayoutConfig(data []byte) (*LayoutConfig, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var cfg LayoutConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// GetReportThemeCSS 返回报告全局样式（可内联到 <style>）
func GetReportThemeCSS(ctx *RenderContext) string {
	accent := "#165DFF"
	if ctx != nil && ctx.ThemeColor != "" {
		accent = ctx.ThemeColor
	}
	return `/* quality report base theme */
.quality-report{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;color:#1d2129;line-height:1.6;font-size:14px;padding:24px;background:#fff;max-width:900px;margin:0 auto;}
.quality-report h1,.quality-report h2,.quality-report h3{color:` + accent + `;}
.quality-report a{color:` + accent + `;text-decoration:none;}
.quality-report .section{margin-bottom:20px;}
.quality-report .card{border:1px solid #e5e6eb;border-radius:8px;padding:16px;margin-bottom:16px;background:#fff;}
.quality-report table{width:100%;border-collapse:collapse;margin:8px 0;}
.quality-report table th,.quality-report table td{border:1px solid #e5e6eb;padding:8px 12px;text-align:left;}
.quality-report table th{background:#f2f3f5;font-weight:600;}
.quality-report hr{border:none;border-top:1px solid #e5e6eb;margin:16px 0;}
.quality-report .badge{display:inline-block;padding:2px 10px;border-radius:10px;font-size:12px;font-weight:600;background:` + accent + `22;color:` + accent + `;}
.quality-report .signature-box{border:2px dashed #c0c4cc;border-radius:8px;padding:24px;text-align:center;margin:16px 0;color:#86909c;}
.quality-report .measurement-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;margin:8px 0;}
.quality-report .measurement-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px;}
.quality-report .chart-wrap{margin:12px 0;padding:12px;background:#fafafa;border:1px solid #e5e6eb;border-radius:8px;}
.quality-report .richtext{color:#1d2129;word-break:break-word;}
.quality-report .richtext code{background:#f2f3f5;padding:1px 6px;border-radius:4px;font-family:Consolas,monospace;font-size:12px;}
.quality-report .richtext blockquote{border-left:3px solid ` + accent + `;margin:8px 0;padding:4px 12px;color:#4e5969;background:#f7f8fa;}
.quality-report .qrcode-box{display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#fff;}
@media print{.quality-report{box-shadow:none;}}
`
}

// RenderLayout 将布局配置渲染为 HTML 片段
func RenderLayout(cfg *LayoutConfig, ctx *RenderContext) string {
	if cfg == nil || len(cfg.Components) == 0 {
		return ""
	}
	if ctx == nil {
		ctx = &RenderContext{}
	}
	var b strings.Builder
	// 全局样式内联（报告 body 前输出 <style> 块）
	b.WriteString("<style>")
	b.WriteString(sanitizeStyleContent(GetReportThemeCSS(ctx)))
	b.WriteString("</style>")
	// 显式内联的用户样式
	if cfg.Style != "" {
		b.WriteString("<style>")
		b.WriteString(sanitizeStyleContent(cfg.Style))
		b.WriteString("</style>")
	}
	b.WriteString(`<div class="quality-report">`)
	for _, comp := range cfg.Components {
		b.WriteString(renderComponentGo(comp, ctx, 0))
	}
	b.WriteString("</div>")
	return b.String()
}

// renderComponentGo 渲染单个组件
func renderComponentGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	if depth > maxRenderDepth {
		return ""
	}
	if !componentTypeWhitelist[comp.Type] {
		return ""
	}

	switch comp.Type {
	case "header":
		return renderHeaderGo(comp.Props, ctx)
	case "section":
		var children strings.Builder
		for _, c := range comp.Children {
			children.WriteString(renderComponentGo(c, ctx, depth+1))
		}
		return renderSectionGo(comp.Props, children.String())
	case "card":
		var children strings.Builder
		for _, c := range comp.Children {
			children.WriteString(renderComponentGo(c, ctx, depth+1))
		}
		return renderCardGo(comp.Props, children.String())
	case "flex-row", "flex-col":
		return renderFlexContainerGo(comp, ctx, depth)
	case "grid":
		return renderGridContainerGo(comp, ctx, depth)
	case "tabs":
		return renderTabsContainerGo(comp, ctx, depth)
	case "absolute":
		return renderAbsoluteContainerGo(comp, ctx, depth)
	case "columns":
		return renderColumnsGo(comp, ctx, depth)
	case "heading":
		return renderHeadingGo(comp.Props)
	case "text":
		return renderTextGo(comp.Props)
	case "richtext":
		return renderRichTextGo(comp.Props)
	case "table":
		return renderTableGo(comp.Props)
	case "measurement-grid":
		return renderMeasurementGridGo(comp.Props, ctx)
	case "meta-info":
		return renderMetaInfoGo(comp.Props, ctx)
	case "image":
		return renderImageGo(comp.Props)
	case "signature":
		return renderSignaturePlaceholderGo(comp.Props)
	case "barcode":
		return renderBarcodeGo(comp.Props, ctx)
	case "qrcode":
		return renderQRCodeGo(comp.Props, ctx)
	case "chart":
		return renderChartGo(comp.Props, ctx)
	case "condition":
		return renderConditionGo(comp, ctx, depth)
	case "repeat":
		return renderRepeatGo(comp, ctx, depth)
	case "hr":
		return renderHrGo(comp.Props)
	case "spacer":
		return renderSpacerGo(comp.Props)
	case "footer":
		return renderFooterGo(comp.Props, ctx)
	case "metrics-card", "metricsCard":
		return renderMetricsCardGo(comp.Props)
	case "data-table", "dataTable":
		return renderDataTableGo(comp.Props)
	case "section-header", "sectionHeader":
		return renderSectionHeaderGo(comp.Props)
	case "callout":
		return renderCalloutGo(comp.Props)
	case "quote-block", "quoteBlock":
		return renderQuoteBlockGo(comp.Props)
	case "data-block", "dataBlock":
		return renderDataBlockGo(comp.Props)
	case "variable-loop", "variableLoop":
		return renderVariableLoopGo(comp.Props, ctx)
	case "page-number", "pageNumber":
		return renderPageNumberGo(comp.Props)
	case "toc":
		return renderTOCGo(comp.Props, nil)
	case "watermark":
		return renderWatermarkGo(comp.Props)
	case "chart-advanced", "chartAdvanced":
		return renderChartAdvancedGo(comp.Props, ctx)
	default:
		return ""
	}
}

func renderHeaderGo(props map[string]interface{}, ctx *RenderContext) string {
	title := getPropString(props, "title", "")
	if title == "" {
		title = ctx.TemplateName
	}
	if title == "" {
		title = "质量检验报告"
	}
	subtitle := getPropString(props, "subtitle", "")
	accent := getPropString(props, "accent", "")
	if accent == "" {
		accent = ctx.ThemeColor
	}
	if accent == "" {
		accent = "#165DFF"
	}
	subtitleHTML := ""
	if subtitle != "" {
		subtitleHTML = fmt.Sprintf(`<p style="margin:6px 0 0;font-size:13px;color:#4e5969">%s</p>`, html.EscapeString(subtitle))
	}
	brandLine := ""
	if ctx.BrandName != "" || ctx.LogoDataURL != "" {
		var parts []string
		if ctx.LogoDataURL != "" && isSafeURLGo(ctx.LogoDataURL) {
			parts = append(parts, fmt.Sprintf(`<img src="%s" alt="logo" style="height:32px;vertical-align:middle;margin-right:8px" />`, html.EscapeString(ctx.LogoDataURL)))
		}
		if ctx.BrandName != "" {
			parts = append(parts, fmt.Sprintf(`<span style="font-size:13px;color:#86909c">%s</span>`, html.EscapeString(ctx.BrandName)))
		}
		if len(parts) > 0 {
			brandLine = fmt.Sprintf(`<div style="margin-bottom:8px;text-align:right">%s</div>`, strings.Join(parts, ""))
		}
	}
	return fmt.Sprintf(`<div style="border-bottom:3px solid %s;padding:12px 0 16px;margin-bottom:20px">
%s
<h1 style="margin:0;font-size:22px;font-weight:700;color:%s;text-align:center">%s</h1>
%s
</div>`, html.EscapeString(accent), brandLine, html.EscapeString(accent), html.EscapeString(title), subtitleHTML)
}

func renderSectionGo(props map[string]interface{}, childrenHTML string) string {
	title := getPropString(props, "title", "")
	titleHTML := ""
	if title != "" {
		titleHTML = fmt.Sprintf(`<h3 style="margin:0 0 12px;font-size:15px;font-weight:600;color:#1d2129;padding-left:10px;border-left:3px solid #165DFF">%s</h3>`, html.EscapeString(title))
	}
	attrs := buildStyleAndClassGo("margin-bottom:20px", "section", props)
	return fmt.Sprintf(`<div %s>%s%s</div>`, attrs, titleHTML, childrenHTML)
}

// renderCardGo 卡片容器
func renderCardGo(props map[string]interface{}, childrenHTML string) string {
	title := getPropString(props, "title", "")
	bordered := getPropBool(props, "bordered", true)
	shadow := getPropBool(props, "shadow", false)
	padding := getPropString(props, "padding", "16px")
	borderStyle := ""
	if bordered {
		borderStyle = "border:1px solid #e5e6eb;"
	}
	shadowStyle := ""
	if shadow {
		shadowStyle = "box-shadow:0 2px 8px rgba(0,0,0,0.06);"
	}
	titleHTML := ""
	if title != "" {
		titleHTML = fmt.Sprintf(`<div style="font-size:14px;font-weight:600;color:#1d2129;margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid #f2f3f5">%s</div>`, html.EscapeString(title))
	}
	baseStyle := fmt.Sprintf("%s%sborder-radius:8px;padding:%s;margin-bottom:16px;background:#fff", borderStyle, shadowStyle, html.EscapeString(padding))
	attrs := buildStyleAndClassGo(baseStyle, "card", props)
	return fmt.Sprintf(`<div %s>%s%s</div>`, attrs, titleHTML, childrenHTML)
}

// renderFlexContainerGo Flex 布局容器
func renderFlexContainerGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	gap := getPropString(comp.Props, "gap", "12px")
	justify := getPropString(comp.Props, "justify", "flex-start")
	align := getPropString(comp.Props, "align", "stretch")
	wrap := getPropBool(comp.Props, "wrap", false)
	direction := "row"
	if comp.Type == "flex-col" {
		direction = "column"
	}
	wrapStyle := ""
	if wrap {
		wrapStyle = ";flex-wrap:wrap"
	}
	baseStyle := fmt.Sprintf("display:flex;flex-direction:%s;gap:%s;justify-content:%s;align-items:%s%s",
		direction, html.EscapeString(gap), html.EscapeString(justify), html.EscapeString(align), wrapStyle)
	attrs := buildStyleAndClassGo(baseStyle, "flex-"+direction, comp.Props)
	var children strings.Builder
	for _, c := range comp.Children {
		children.WriteString(renderComponentGo(c, ctx, depth+1))
	}
	return fmt.Sprintf(`<div %s>%s</div>`, attrs, children.String())
}

// renderGridContainerGo CSS Grid 网格容器
func renderGridContainerGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	gap := getPropString(comp.Props, "gap", "12px")
	templateColumns := getPropString(comp.Props, "templateColumns", "")
	templateRows := getPropString(comp.Props, "templateRows", "")
	colCount := getPropInt(comp.Props, "columns", 3)
	if colCount < 1 {
		colCount = 1
	}
	if colCount > 12 {
		colCount = 12
	}
	cols := templateColumns
	if cols == "" {
		cols = fmt.Sprintf("repeat(%d, minmax(0, 1fr))", colCount)
	}
	baseStyle := fmt.Sprintf("display:grid;grid-template-columns:%s;gap:%s", html.EscapeString(cols), html.EscapeString(gap))
	if templateRows != "" {
		baseStyle += ";grid-template-rows:" + html.EscapeString(templateRows)
	}
	attrs := buildStyleAndClassGo(baseStyle, "grid-container", comp.Props)
	var children strings.Builder
	for _, c := range comp.Children {
		children.WriteString(renderComponentGo(c, ctx, depth+1))
	}
	return fmt.Sprintf(`<div %s>%s</div>`, attrs, children.String())
}

// renderTabsContainerGo 标签页容器
func renderTabsContainerGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	tabLabels, _ := comp.Props["tabLabels"].([]interface{})
	if len(tabLabels) == 0 {
		tabLabels = []interface{}{"标签1", "标签2"}
	}
	activeIndex := getPropInt(comp.Props, "activeIndex", 0)
	if activeIndex < 0 {
		activeIndex = 0
	}
	if activeIndex >= len(comp.Children) {
		activeIndex = len(comp.Children) - 1
	}
	var labelsHTML strings.Builder
	for i, label := range tabLabels {
		isActive := i == activeIndex
		var style string
		if isActive {
			style = "padding:8px 16px;font-size:13px;font-weight:600;color:#165DFF;border-bottom:2px solid #165DFF;cursor:pointer"
		} else {
			style = "padding:8px 16px;font-size:13px;color:#4e5969;border-bottom:2px solid transparent;cursor:pointer"
		}
		labelsHTML.WriteString(fmt.Sprintf(`<span style="%s">%s</span>`, style, html.EscapeString(fmt.Sprint(label))))
	}
	contentHTML := ""
	if activeIndex >= 0 && activeIndex < len(comp.Children) {
		contentHTML = renderComponentGo(comp.Children[activeIndex], ctx, depth+1)
	}
	attrs := buildStyleAndClassGo("margin-bottom:16px", "tabs-container", comp.Props)
	return fmt.Sprintf(`<div %s>
<div style="display:flex;gap:4px;border-bottom:1px solid #e5e6eb;margin-bottom:12px">%s</div>
<div class="tab-content">%s</div>
</div>`, attrs, labelsHTML.String(), contentHTML)
}

// renderAbsoluteContainerGo 绝对定位容器
func renderAbsoluteContainerGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	width := getPropString(comp.Props, "width", "100%")
	height := getPropString(comp.Props, "height", "400px")
	baseStyle := fmt.Sprintf("position:relative;width:%s;height:%s;margin-bottom:16px;background:#fafafa;border:1px dashed #e5e6eb;border-radius:8px;overflow:hidden",
		html.EscapeString(width), html.EscapeString(height))
	attrs := buildStyleAndClassGo(baseStyle, "absolute-container", comp.Props)
	var children strings.Builder
	for _, c := range comp.Children {
		children.WriteString(renderComponentGo(c, ctx, depth+1))
	}
	return fmt.Sprintf(`<div %s>%s</div>`, attrs, children.String())
}

// renderHrGo 分割线
func renderHrGo(props map[string]interface{}) string {
	attrs := buildStyleAndClassGo("border:none;border-top:1px solid #e5e6eb;margin:16px 0", "divider", props)
	return fmt.Sprintf(`<hr %s />`, attrs)
}

// renderSpacerGo 间距
func renderSpacerGo(props map[string]interface{}) string {
	height := getPropString(props, "height", "24px")
	attrs := buildStyleAndClassGo(fmt.Sprintf("height:%s", html.EscapeString(height)), "spacer", props)
	return fmt.Sprintf(`<div %s></div>`, attrs)
}

func renderColumnsGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	colCount := getPropInt(comp.Props, "columns", 2)
	if colCount < 1 {
		colCount = 1
	}
	if colCount > 4 {
		colCount = 4
	}
	gap := getPropString(comp.Props, "gap", "16px")
	children := comp.Children
	perCol := len(children) / colCount
	if perCol == 0 {
		perCol = 1
	}
	var cols strings.Builder
	for i := 0; i < colCount; i++ {
		start := i * perCol
		end := start + perCol
		if i == colCount-1 {
			end = len(children)
		}
		var inner strings.Builder
		for j := start; j < end && j < len(children); j++ {
			inner.WriteString(renderComponentGo(children[j], ctx, depth+1))
		}
		cols.WriteString(fmt.Sprintf(`<div style="flex:1;min-width:0">%s</div>`, inner.String()))
	}
	return fmt.Sprintf(`<div style="display:flex;gap:%s;flex-wrap:wrap">%s</div>`, html.EscapeString(gap), cols.String())
}

func renderHeadingGo(props map[string]interface{}) string {
	level := getPropInt(props, "level", 3)
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	text := getPropString(props, "text", "")
	return fmt.Sprintf(`<h%d style="margin:12px 0 8px;font-weight:600;color:#1d2129">%s</h%d>`, level, html.EscapeString(text), level)
}

func renderTextGo(props map[string]interface{}) string {
	text := getPropString(props, "text", "")
	return fmt.Sprintf(`<p style="margin:8px 0;color:#4e5969;line-height:1.6">%s</p>`, html.EscapeString(text))
}

// renderRichTextGo 渲染 Markdown 子集（粗体、斜体、链接、标题、列表、行内代码、引用）
func renderRichTextGo(props map[string]interface{}) string {
	src := getPropString(props, "text", "")
	if src == "" {
		return ""
	}
	rendered := renderMiniMarkdown(src)
	attrs := buildStyleAndClassGo("margin:8px 0;color:#1d2129;line-height:1.7", "richtext", props)
	return fmt.Sprintf(`<div %s>%s</div>`, attrs, rendered)
}

// renderMiniMarkdown 将支持的 Markdown 子集转换为 HTML
func renderMiniMarkdown(src string) string {
	lines := strings.Split(src, "\n")
	var out strings.Builder
	inUL := false
	inOL := false
	flushLists := func() {
		if inUL {
			out.WriteString("</ul>")
			inUL = false
		}
		if inOL {
			out.WriteString("</ol>")
			inOL = false
		}
	}
	for _, raw := range lines {
		line := strings.TrimRight(raw, " \r")
		// 标题
		if strings.HasPrefix(line, "### ") {
			flushLists()
			out.WriteString(fmt.Sprintf("<h4>%s</h4>", html.EscapeString(strings.TrimSpace(line[4:]))))
			continue
		}
		if strings.HasPrefix(line, "## ") {
			flushLists()
			out.WriteString(fmt.Sprintf("<h3>%s</h3>", html.EscapeString(strings.TrimSpace(line[3:]))))
			continue
		}
		if strings.HasPrefix(line, "# ") {
			flushLists()
			out.WriteString(fmt.Sprintf("<h2>%s</h2>", html.EscapeString(strings.TrimSpace(line[2:]))))
			continue
		}
		// 引用
		if strings.HasPrefix(line, "> ") {
			flushLists()
			out.WriteString(fmt.Sprintf("<blockquote>%s</blockquote>", renderInlineMarkdown(line[2:])))
			continue
		}
		// 无序列表
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			if inOL {
				out.WriteString("</ol>")
				inOL = false
			}
			if !inUL {
				out.WriteString("<ul>")
				inUL = true
			}
			out.WriteString(fmt.Sprintf("<li>%s</li>", renderInlineMarkdown(strings.TrimSpace(line[2:]))))
			continue
		}
		// 有序列表："1. xxx"
		if len(line) > 2 && line[0] >= '0' && line[0] <= '9' && (line[1] == '.' || line[1] == ')') && line[2] == ' ' {
			if inUL {
				out.WriteString("</ul>")
				inUL = false
			}
			if !inOL {
				out.WriteString("<ol>")
				inOL = true
			}
			out.WriteString(fmt.Sprintf("<li>%s</li>", renderInlineMarkdown(strings.TrimSpace(line[3:]))))
			continue
		}
		// 水平分割线
		if line == "---" || line == "***" {
			flushLists()
			out.WriteString("<hr />")
			continue
		}
		flushLists()
		if line == "" {
			out.WriteString("<br />")
			continue
		}
		out.WriteString(fmt.Sprintf("<p>%s</p>", renderInlineMarkdown(line)))
	}
	flushLists()
	return out.String()
}

// renderInlineMarkdown 处理行内 Markdown：**bold**、*italic*、`code`、[text](url)
// 注意：输出文本已转义（html.EscapeString），URL 已通过白名单校验
func renderInlineMarkdown(line string) string {
	// 先转义整行，再按特殊 token 恢复结构
	// 为避免转义破坏标记，我们在未转义字符串上切分，然后对非标记部分转义
	var sb strings.Builder
	remaining := line
	for len(remaining) > 0 {
		// 链接：[text](url)
		if idx := strings.Index(remaining, "["); idx >= 0 {
			if closeIdx := strings.Index(remaining[idx:], "]"); closeIdx > 1 {
				if len(remaining) > idx+closeIdx+1 && remaining[idx+closeIdx+1] == '(' {
					if endParen := strings.Index(remaining[idx+closeIdx+1:], ")"); endParen > 1 {
						text := remaining[idx+1 : idx+closeIdx]
						url := remaining[idx+closeIdx+2 : idx+closeIdx+1+endParen]
						sb.WriteString(html.EscapeString(remaining[:idx]))
						if isSafeURLGo(url) {
							sb.WriteString(fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer">%s</a>`,
								html.EscapeString(url), html.EscapeString(text)))
						} else {
							sb.WriteString(html.EscapeString(text))
						}
						remaining = remaining[idx+closeIdx+1+endParen+1:]
						continue
					}
				}
			}
		}
		// **bold**
		if idx := strings.Index(remaining, "**"); idx >= 0 {
			if endIdx := strings.Index(remaining[idx+2:], "**"); endIdx > 0 {
				sb.WriteString(html.EscapeString(remaining[:idx]))
				sb.WriteString(fmt.Sprintf("<strong>%s</strong>", html.EscapeString(remaining[idx+2:idx+2+endIdx])))
				remaining = remaining[idx+2+endIdx+2:]
				continue
			}
		}
		// *italic*
		if idx := strings.Index(remaining, "*"); idx >= 0 {
			if endIdx := strings.Index(remaining[idx+1:], "*"); endIdx > 0 {
				sb.WriteString(html.EscapeString(remaining[:idx]))
				sb.WriteString(fmt.Sprintf("<em>%s</em>", html.EscapeString(remaining[idx+1:idx+1+endIdx])))
				remaining = remaining[idx+1+endIdx+1:]
				continue
			}
		}
		// `code`
		if idx := strings.Index(remaining, "`"); idx >= 0 {
			if endIdx := strings.Index(remaining[idx+1:], "`"); endIdx > 0 {
				sb.WriteString(html.EscapeString(remaining[:idx]))
				sb.WriteString(fmt.Sprintf("<code>%s</code>", html.EscapeString(remaining[idx+1:idx+1+endIdx])))
				remaining = remaining[idx+1+endIdx+1:]
				continue
			}
		}
		sb.WriteString(html.EscapeString(remaining))
		remaining = ""
	}
	return sb.String()
}

func renderTableGo(props map[string]interface{}) string {
	headers, _ := props["headers"].([]interface{})
	striped := getPropBool(props, "striped", true)
	var headerCells strings.Builder
	for _, h := range headers {
		headerCells.WriteString(fmt.Sprintf(`<th style="border:1px solid #e5e6eb;padding:8px 12px;background:#f2f3f5;font-weight:600;text-align:left">%s</th>`, html.EscapeString(fmt.Sprint(h))))
	}
	// 行数据
	rows, _ := props["rows"].([]interface{})
	var rowsHTML strings.Builder
	for i, r := range rows {
		rowStyle := ""
		if striped && i%2 == 1 {
			rowStyle = ` style="background:#fafafa"`
		}
		row, ok := r.([]interface{})
		if !ok {
			continue
		}
		rowsHTML.WriteString(fmt.Sprintf(`<tr%s>`, rowStyle))
		for _, cell := range row {
			rowsHTML.WriteString(fmt.Sprintf(`<td style="border:1px solid #e5e6eb;padding:8px 12px">%s</td>`, html.EscapeString(fmt.Sprint(cell))))
		}
		rowsHTML.WriteString("</tr>")
	}
	return fmt.Sprintf(`<table style="width:100%%;border-collapse:collapse;font-size:13px;margin:8px 0">
<thead><tr>%s</tr></thead>
<tbody>%s</tbody>
</table>`, headerCells.String(), rowsHTML.String())
}

func renderMeasurementGridGo(props map[string]interface{}, ctx *RenderContext) string {
	fields := ctx.SchemaFields
	if len(fields) == 0 {
		return `<p style="color:#86909c;margin:8px 0">暂无测量字段定义</p>`
	}
	colCount := getPropInt(props, "columns", 2)
	if colCount < 1 {
		colCount = 1
	}
	if colCount > 4 {
		colCount = 4
	}
	showUnit := getPropBool(props, "showUnit", true)
	showStatus := getPropBool(props, "showStatus", true)

	var cells strings.Builder
	for _, f := range fields {
		val := ctx.Measurements[f.Key]
		var valDisplay string
		if val != nil {
			valDisplay = html.EscapeString(fmt.Sprint(val))
		} else {
			valDisplay = `<span style="color:#c0c4cc">—</span>`
		}
		unitHTML := ""
		if showUnit && f.Unit != "" {
			unitHTML = fmt.Sprintf(` <span style="color:#86909c;font-size:12px">%s</span>`, html.EscapeString(f.Unit))
		}
		statusBadge := ""
		if showStatus && f.Type == "number" && val != nil {
			if numVal, ok := toFloat64Ptr(val); ok {
				passMin := f.Min == nil || numVal >= *f.Min
				passMax := f.Max == nil || numVal <= *f.Max
				isPass := passMin && passMax
				if isPass {
					statusBadge = ` <span style="display:inline-block;padding:2px 8px;border-radius:10px;font-size:11px;font-weight:600;background:#e8ffea;color:#00B42A">合格</span>`
				} else {
					statusBadge = ` <span style="display:inline-block;padding:2px 8px;border-radius:10px;font-size:11px;font-weight:600;background:#ffece8;color:#F53F3F">超差</span>`
				}
			}
		}
		requiredMark := ""
		if f.Required {
			requiredMark = ` <span style="color:#F53F3F">*</span>`
		}
		label := f.Label
		if label == "" {
			label = f.Key
		}
		cells.WriteString(fmt.Sprintf(`<div class="measurement-item">
<div style="font-size:12px;color:#86909c;margin-bottom:4px">%s%s</div>
<div style="font-size:14px;font-weight:500;color:#1d2129">%s%s%s</div>
</div>`, html.EscapeString(label), requiredMark, valDisplay, unitHTML, statusBadge))
	}
	return fmt.Sprintf(`<div class="measurement-grid">%s</div>`, cells.String())
}

func renderMetaInfoGo(props map[string]interface{}, ctx *RenderContext) string {
	fieldKeys, _ := props["fields"].([]interface{})
	if len(fieldKeys) == 0 {
		fieldKeys = []interface{}{"inspection_no", "inspection_type", "inspection_date", "result"}
	}
	colCount := getPropInt(props, "columns", 2)
	if colCount < 1 {
		colCount = 1
	}
	if colCount > 4 {
		colCount = 4
	}

	labelMap := map[string]string{
		"inspection_no":    "检验单号",
		"inspection_type":  "检验类型",
		"inspection_date":  "检验日期",
		"result":           "检验结果",
		"template_name":    "检验模板",
		"defect_count":     "缺陷数量",
		"remark":           "备注",
		"generated_at":     "生成时间",
	}
	valueMap := map[string]string{
		"inspection_no":    ctx.InspectionNo,
		"inspection_type":  ctx.InspectionType,
		"inspection_date":  ctx.InspectionDate,
		"result":           ctx.ResultLabel,
		"template_name":    ctx.TemplateName,
		"defect_count":     fmt.Sprint(ctx.DefectCount),
		"remark":           ctx.Remark,
		"generated_at":     ctx.GeneratedAt,
	}

	var cells strings.Builder
	for _, k := range fieldKeys {
		key := fmt.Sprint(k)
		label := labelMap[key]
		if label == "" {
			label = key
		}
		val := valueMap[key]
		// 允许从 Fields 中取自定义字段
		if val == "" && ctx.Fields != nil {
			if v, ok := ctx.Fields[key]; ok {
				val = fmt.Sprint(v)
			}
		}
		if val == "" {
			val = "—"
		}
		cells.WriteString(fmt.Sprintf(`<div style="background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px">
<div style="font-size:12px;color:#86909c;margin-bottom:4px">%s</div>
<div style="font-size:14px;font-weight:500;color:#1d2129;word-break:break-all">%s</div>
</div>`, html.EscapeString(label), html.EscapeString(val)))
	}
	return fmt.Sprintf(`<div style="display:grid;grid-template-columns:repeat(%d,minmax(0,1fr));gap:10px;margin:8px 0">%s</div>`, colCount, cells.String())
}

func renderImageGo(props map[string]interface{}) string {
	src := getPropString(props, "src", "")
	if src == "" || !isSafeURLGo(src) {
		return `<div style="color:#c0c4cc;text-align:center;padding:20px;border:1px dashed #e5e6eb;border-radius:8px">图片占位</div>`
	}
	alt := getPropString(props, "alt", "")
	width := getPropString(props, "width", "200px")
	return fmt.Sprintf(`<img src="%s" alt="%s" style="max-width:100%%;width:%s;border-radius:8px" />`, html.EscapeString(src), html.EscapeString(alt), html.EscapeString(width))
}

// renderSignaturePlaceholderGo 签章占位框（与签名区不同：此为矩形占位 + 文本“已签章”）
func renderSignaturePlaceholderGo(props map[string]interface{}) string {
	label := getPropString(props, "label", "已签章")
	width := getPropString(props, "width", "160px")
	height := getPropString(props, "height", "160px")
	accent := getPropString(props, "accent", "#F53F3F")
	note := getPropString(props, "note", "")
	noteHTML := ""
	if note != "" {
		noteHTML = fmt.Sprintf(`<div style="font-size:12px;color:#86909c;margin-top:8px">%s</div>`, html.EscapeString(note))
	}
	return fmt.Sprintf(`<div style="text-align:center;margin:16px 0">
<div style="display:inline-flex;align-items:center;justify-content:center;width:%s;height:%s;border:3px solid %s;border-radius:50%%;color:%s;font-weight:700;font-size:18px;background:#fff;letter-spacing:2px">%s</div>
%s
</div>`, html.EscapeString(width), html.EscapeString(height), html.EscapeString(accent), html.EscapeString(accent), html.EscapeString(label), noteHTML)
}

func renderBarcodeGo(props map[string]interface{}, ctx *RenderContext) string {
	bcType := getPropString(props, "type", "qr")
	field := getPropString(props, "field", "inspection_no")
	value := ""
	switch field {
	case "inspection_no":
		value = ctx.InspectionNo
	case "inspection_type":
		value = ctx.InspectionType
	default:
		if ctx.Fields != nil {
			if v, ok := ctx.Fields[field]; ok {
				value = fmt.Sprint(v)
			}
		}
		if value == "" {
			value = ctx.InspectionNo
		}
	}
	label := "条码"
	if bcType != "qr" {
		label = "条码"
	}
	// 简化：纯 SVG 竖线条纹（按 value 字符生成可识别但无意义的条纹图案，仅作视觉展示）
	stripes := generateBarcodeStripesSVG(value, 200, 60)
	return fmt.Sprintf(`<div style="text-align:center;margin:12px 0">
<div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#f7f8fa">
%s
<div style="font-size:12px;color:#4e5969;margin-top:6px">%s：%s</div>
</div>
</div>`, stripes, label, html.EscapeString(value))
}

// renderQRCodeGo 二维码（真实可扫描的 QR Code Model 2，Version 1-10）
// 使用自包含 Reed-Solomon 实现，输出 SVG 格式
func renderQRCodeGo(props map[string]interface{}, ctx *RenderContext) string {
	field := getPropString(props, "field", "inspection_no")
	value := getPropString(props, "value", "")
	if value == "" {
		switch field {
		case "inspection_no":
			value = ctx.InspectionNo
		case "inspection_type":
			value = ctx.InspectionType
		default:
			if ctx.Fields != nil {
				if v, ok := ctx.Fields[field]; ok {
					value = fmt.Sprint(v)
				}
			}
			if value == "" {
				value = ctx.InspectionNo
			}
		}
	}
	size := getPropInt(props, "size", 160)
	if size <= 0 {
		size = 160
	}
	svg := RenderQRCodeSVG(value, size)
	return fmt.Sprintf(`<div style="text-align:center;margin:12px 0">
<div class="qrcode-box" style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#fff">
%s
<div style="font-size:12px;color:#4e5969;margin-top:6px;max-width:%dpx;word-break:break-all">%s</div>
</div>
</div>`, svg, size, html.EscapeString(value))
}

// buildPseudoQRSVG 构造伪 QR 码 SVG（不依赖外部库）
func buildPseudoQRSVG(value string, size int) string {
	modules := 21 // 视觉上类似 QR 的模块数
	cell := float64(size) / float64(modules)
	// 基于字符串 hash 生成稳定伪随机矩阵
	seed := hashStringToSeed(value)
	rng := newLcgRng(seed)
	var cells strings.Builder
	for y := 0; y < modules; y++ {
		for x := 0; x < modules; x++ {
			// 定位角区域（左上、右上、左下）跳过，稍后单独绘制
			inFinder := (x < 7 && y < 7) || (x >= modules-7 && y < 7) || (x < 7 && y >= modules-7)
			if inFinder {
				continue
			}
			// 8% 概率留白，其他按 hash 决定
			if rng.next()%3 == 0 {
				cells.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#1d2129"/>`,
					float64(x)*cell, float64(y)*cell, cell, cell))
			}
		}
	}
	// 三个定位角：外黑、内白、中心黑
	drawFinder := func(x, y int) string {
		outer := fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#1d2129"/>`,
			float64(x)*cell, float64(y)*cell, 7*cell, 7*cell)
		inner1 := fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#fff"/>`,
			float64(x+1)*cell, float64(y+1)*cell, 5*cell, 5*cell)
		inner2 := fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#1d2129"/>`,
			float64(x+2)*cell, float64(y+2)*cell, 3*cell, 3*cell)
		return outer + inner1 + inner2
	}
	finder := drawFinder(0, 0) + drawFinder(modules-7, 0) + drawFinder(0, modules-7)
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d"><rect width="%d" height="%d" fill="#fff"/>%s%s</svg>`,
		size, size, size, size, size, size, finder, cells.String())
}

// generateBarcodeStripesSVG 生成简化竖线条码（纯视觉展示）
func generateBarcodeStripesSVG(value string, w, h int) string {
	seed := hashStringToSeed(value)
	rng := newLcgRng(seed)
	var stripes strings.Builder
	x := 0
	barIdx := 0
	for x < w {
		barWidth := 1 + int(rng.next()%3)
		if x+barWidth > w {
			barWidth = w - x
		}
		if barIdx%2 == 0 {
			stripes.WriteString(fmt.Sprintf(`<rect x="%d" y="0" width="%d" height="%d" fill="#1d2129"/>`, x, barWidth, h))
		}
		x += barWidth
		barIdx++
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">%s</svg>`, w, h, w, h, stripes.String())
}

// hashStringToSeed 字符串 → 32 位稳定种子（线性同余伪随机的种子）
func hashStringToSeed(s string) uint32 {
	if s == "" {
		return 1
	}
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	if h == 0 {
		h = 1
	}
	return h
}

type lcgRng struct{ state uint32 }

func newLcgRng(seed uint32) *lcgRng { return &lcgRng{state: seed | 1} }
func (r *lcgRng) next() uint32 {
	r.state = r.state*1103515245 + 12345
	return r.state
}

// renderChartGo 轻量 SVG 图（line / bar / donut）
// props:
//   - type: "line" | "bar" | "donut"
//   - title: string
//   - data: number[]
//   - labels: string[] (可选)
//   - field: string (可选，从 ctx.Measurements 中取值替代 data)
//   - width/height: 像素
//   - color: 主题色
func renderChartGo(props map[string]interface{}, ctx *RenderContext) string {
	chartType := getPropString(props, "type", "line")
	title := getPropString(props, "title", "")
	color := getPropString(props, "color", "")
	if color == "" && ctx != nil && ctx.ThemeColor != "" {
		color = ctx.ThemeColor
	}
	if color == "" {
		color = "#165DFF"
	}
	width := getPropInt(props, "width", 520)
	height := getPropInt(props, "height", 220)
	if width <= 0 {
		width = 520
	}
	if height <= 0 {
		height = 220
	}

	// 数据源：优先 props.data；其次 props.field（从 ctx.Measurements 取）
	var data []float64
	if field := getPropString(props, "field", ""); field != "" && ctx != nil {
		if v, ok := ctx.Measurements[field]; ok {
			if arr, ok2 := v.([]interface{}); ok2 {
				for _, item := range arr {
					if n, ok3 := toFloat64Ptr(item); ok3 {
						data = append(data, n)
					}
				}
			} else if n, ok3 := toFloat64Ptr(v); ok3 {
				data = append(data, n)
			}
		}
	}
	if len(data) == 0 {
		if raw, ok := props["data"].([]interface{}); ok {
			for _, item := range raw {
				if n, ok2 := toFloat64Ptr(item); ok2 {
					data = append(data, n)
				}
			}
		}
	}
	labels, _ := props["labels"].([]interface{})

	if len(data) == 0 {
		return fmt.Sprintf(`<div class="chart-wrap" style="margin:12px 0;padding:12px;background:#fafafa;border:1px solid #e5e6eb;border-radius:8px">
<div style="font-size:13px;color:#86909c;text-align:center">%s（暂无数据）</div></div>`, html.EscapeString(title))
	}

	var svg string
	switch chartType {
	case "bar":
		svg = buildBarSVG(data, labels, width, height, color)
	case "donut", "pie":
		svg = buildDonutSVG(data, labels, width, height, color)
	default: // line
		svg = buildLineSVG(data, labels, width, height, color)
	}

	titleHTML := ""
	if title != "" {
		titleHTML = fmt.Sprintf(`<div style="font-size:14px;font-weight:600;color:#1d2129;margin-bottom:8px">%s</div>`, html.EscapeString(title))
	}
	return fmt.Sprintf(`<div class="chart-wrap" style="margin:12px 0;padding:12px;background:#fafafa;border:1px solid #e5e6eb;border-radius:8px;overflow:auto">
%s%s</div>`, titleHTML, svg)
}

func svgPadding() (int, int, int, int) { return 24, 16, 28, 40 } // top right bottom left

func buildLineSVG(data []float64, labels []interface{}, w, h int, color string) string {
	pt, pr, pb, pl := svgPadding()
	innerW := w - pl - pr
	innerH := h - pt - pb
	if innerW <= 0 || innerH <= 0 {
		return ""
	}
	minVal, maxVal := minMaxF64(data)
	span := maxVal - minVal
	if span == 0 {
		span = 1
	}
	step := float64(innerW) / float64(max(len(data)-1, 1))
	// 生成折线点
	var points []string
	for i, v := range data {
		x := float64(pl) + float64(i)*step
		y := float64(pt) + float64(innerH)*(1-(v-minVal)/span)
		points = append(points, fmt.Sprintf("%.2f,%.2f", x, y))
	}
	polyline := strings.Join(points, " ")
	// 生成网格（y 轴 4 等分）
	var grid strings.Builder
	for i := 0; i <= 4; i++ {
		y := float64(pt) + float64(innerH)*float64(i)/4.0
		grid.WriteString(fmt.Sprintf(`<line x1="%d" y1="%.2f" x2="%d" y2="%.2f" stroke="#e5e6eb" stroke-width="1" stroke-dasharray="2,3"/>`,
			pl, y, w-pr, y))
		val := maxVal - float64(i)*(span/4.0)
		grid.WriteString(fmt.Sprintf(`<text x="%d" y="%.2f" font-size="10" fill="#86909c" dominant-baseline="middle">%s</text>`,
			pl-4, y, formatF64Short(val)))
	}
	// 画点
	var dots strings.Builder
	for _, p := range points {
		xy := strings.Split(p, ",")
		dots.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="3" fill="%s"/>`, xy[0], xy[1], color))
	}
	// X 轴标签（最多显示 6 个）
	var xlabels strings.Builder
	labelEvery := max(1, len(data)/6)
	for i := range data {
		if i%labelEvery != 0 && i != len(data)-1 {
			continue
		}
		x := float64(pl) + float64(i)*step
		lbl := ""
		if i < len(labels) {
			lbl = fmt.Sprint(labels[i])
		} else {
			lbl = strconv.Itoa(i + 1)
		}
		xlabels.WriteString(fmt.Sprintf(`<text x="%.2f" y="%d" font-size="10" fill="#86909c" text-anchor="middle">%s</text>`,
			x, h-8, html.EscapeString(truncateString(lbl, 8))))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect x="0" y="0" width="%d" height="%d" fill="#fff"/>
%s
<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>
%s
%s
</svg>`, w, h, w, h, w, h, grid.String(), polyline, color, dots.String(), xlabels.String())
}

func buildBarSVG(data []float64, labels []interface{}, w, h int, color string) string {
	pt, pr, pb, pl := svgPadding()
	innerW := w - pl - pr
	innerH := h - pt - pb
	if innerW <= 0 || innerH <= 0 {
		return ""
	}
	_, maxVal := minMaxF64(data)
	if maxVal <= 0 {
		maxVal = 1
	}
	n := len(data)
	barW := float64(innerW) / float64(n) * 0.6
	gap := float64(innerW) / float64(n) * 0.4
	var bars strings.Builder
	var xlabels strings.Builder
	for i, v := range data {
		barH := float64(innerH) * (v / maxVal)
		x := float64(pl) + float64(i)*(barW+gap) + gap/2
		y := float64(pt) + (float64(innerH) - barH)
		bars.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" opacity="0.85"/>`, x, y, barW, barH, color))
		bars.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="10" fill="#1d2129" text-anchor="middle">%s</text>`,
			x+barW/2, y-4, formatF64Short(v)))
		lbl := ""
		if i < len(labels) {
			lbl = fmt.Sprint(labels[i])
		} else {
			lbl = strconv.Itoa(i + 1)
		}
		xlabels.WriteString(fmt.Sprintf(`<text x="%.2f" y="%d" font-size="10" fill="#86909c" text-anchor="middle">%s</text>`,
			x+barW/2, h-8, html.EscapeString(truncateString(lbl, 8))))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect x="0" y="0" width="%d" height="%d" fill="#fff"/>
%s
%s
</svg>`, w, h, w, h, w, h, bars.String(), xlabels.String())
}

func buildDonutSVG(data []float64, labels []interface{}, w, h int, color string) string {
	// 取前 6 个值
	n := len(data)
	if n > 6 {
		n = 6
	}
	if n == 0 {
		return ""
	}
	total := 0.0
	for i := 0; i < n; i++ {
		if data[i] > 0 {
			total += data[i]
		}
	}
	if total <= 0 {
		return ""
	}
	cx := float64(w) * 0.38
	cy := float64(h) / 2
	rOut := math.Min(float64(w)*0.32, float64(h)*0.4)
	rIn := rOut * 0.55
	startAngle := -math.Pi / 2
	var arcs strings.Builder
	// 使用一组调色
	palette := []string{color, "#00B42A", "#F7BA1E", "#F53F3F", "#722ED1", "#14C9C9"}
	angle := startAngle
	for i := 0; i < n; i++ {
		portion := data[i] / total
		delta := portion * 2 * math.Pi
		endAngle := angle + delta
		largeArc := 0
		if delta > math.Pi {
			largeArc = 1
		}
		x1 := cx + rOut*math.Cos(angle)
		y1 := cy + rOut*math.Sin(angle)
		x2 := cx + rOut*math.Cos(endAngle)
		y2 := cy + rOut*math.Sin(endAngle)
		x3 := cx + rIn*math.Cos(endAngle)
		y3 := cy + rIn*math.Sin(endAngle)
		x4 := cx + rIn*math.Cos(angle)
		y4 := cy + rIn*math.Sin(angle)
		path := fmt.Sprintf("M %.2f %.2f A %.2f %.2f 0 %d 1 %.2f %.2f L %.2f %.2f A %.2f %.2f 0 %d 0 %.2f %.2f Z",
			x1, y1, rOut, rOut, largeArc, x2, y2, x3, y3, rIn, rIn, largeArc, x4, y4)
		fill := palette[i%len(palette)]
		arcs.WriteString(fmt.Sprintf(`<path d="%s" fill="%s" stroke="#fff" stroke-width="1"/>`, path, fill))
		angle = endAngle
	}
	// 图例
	var legend strings.Builder
	legendX := cx + rOut + 20
	for i := 0; i < n; i++ {
		lbl := ""
		if i < len(labels) {
			lbl = fmt.Sprint(labels[i])
		} else {
			lbl = fmt.Sprintf("系列 %d", i+1)
		}
		portion := data[i] / total * 100
		fill := palette[i%len(palette)]
		ly := float64(20 + i*22)
		legend.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="12" height="12" fill="%s"/>`, legendX, ly, fill))
		legend.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="11" fill="#1d2129" dominant-baseline="hanging">%s (%.1f%%)</text>`,
			legendX+16, ly, html.EscapeString(truncateString(lbl, 12)), portion))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect x="0" y="0" width="%d" height="%d" fill="#fff"/>
%s
%s
</svg>`, w, h, w, h, w, h, arcs.String(), legend.String())
}

func minMaxF64(data []float64) (float64, float64) {
	mn, mx := data[0], data[0]
	for _, v := range data {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return mn, mx
}

func formatF64Short(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func truncateString(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// renderConditionGo 条件区块：根据表达式 if/else 显示/隐藏子组件
// props:
//   - field: string (字段名，从 ctx.Measurements 或 ctx.Fields 取值)
//   - op: "eq" | "neq" | "gt" | "gte" | "lt" | "lte" | "exists" | "empty"
//   - value: any (比较值)
// children: [trueBranch, falseBranch]  或仅有 [trueBranch]
func renderConditionGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	if ctx == nil {
		return ""
	}
	field := getPropString(comp.Props, "field", "")
	op := getPropString(comp.Props, "op", "exists")
	expected := comp.Props["value"]

	actual := resolveFieldValue(ctx, field)
	matched := evalCondition(actual, expected, op)

	var branch *LayoutComponent
	if matched && len(comp.Children) > 0 {
		branch = &comp.Children[0]
	} else if !matched && len(comp.Children) > 1 {
		branch = &comp.Children[1]
	}
	if branch == nil {
		return ""
	}
	return renderComponentGo(*branch, ctx, depth+1)
}

func resolveFieldValue(ctx *RenderContext, field string) interface{} {
	if field == "" || ctx == nil {
		return nil
	}
	if v, ok := ctx.Fields[field]; ok {
		return v
	}
	if ctx.Measurements != nil {
		if v, ok := ctx.Measurements[field]; ok {
			return v
		}
	}
	switch field {
	case "inspection_no":
		return ctx.InspectionNo
	case "inspection_type":
		return ctx.InspectionType
	case "inspection_date":
		return ctx.InspectionDate
	case "result":
		return ctx.Result
	case "result_label":
		return ctx.ResultLabel
	case "defect_count":
		return ctx.DefectCount
	case "template_name":
		return ctx.TemplateName
	case "remark":
		return ctx.Remark
	case "generated_at":
		return ctx.GeneratedAt
	}
	return nil
}

func evalCondition(actual, expected interface{}, op string) bool {
	switch op {
	case "exists":
		return actual != nil && fmt.Sprint(actual) != ""
	case "empty":
		return actual == nil || fmt.Sprint(actual) == ""
	case "eq":
		return fmt.Sprint(actual) == fmt.Sprint(expected)
	case "neq":
		return fmt.Sprint(actual) != fmt.Sprint(expected)
	}
	// 数值比较
	a, aok := toFloat64Ptr(actual)
	b, bok := toFloat64Ptr(expected)
	if !aok || !bok {
		return false
	}
	switch op {
	case "gt":
		return a > b
	case "gte":
		return a >= b
	case "lt":
		return a < b
	case "lte":
		return a <= b
	}
	return false
}

// renderRepeatGo 重复区块：按字段列表迭代渲染
// props:
//   - items: []interface{} （直接传入数组）
//   - field: string （从 ctx.Fields/Measurements 中取数组）
//   - as: string （迭代变量名，默认为 "item"）
// children: 作为每个迭代项渲染一次
func renderRepeatGo(comp LayoutComponent, ctx *RenderContext, depth int) string {
	// 获取 items
	var items []interface{}
	if raw, ok := comp.Props["items"].([]interface{}); ok && len(raw) > 0 {
		items = raw
	} else if field := getPropString(comp.Props, "field", ""); field != "" {
		v := resolveFieldValue(ctx, field)
		if arr, ok := v.([]interface{}); ok {
			items = arr
		}
	}
	if len(items) == 0 {
		return ""
	}
	as := getPropString(comp.Props, "as", "item")
	if as == "" {
		as = "item"
	}
	var out strings.Builder
	for idx, item := range items {
		// 构造子 context：将 item 放入 Fields（浅覆盖）
		childCtx := ctx
		var newFields map[string]interface{}
		if ctx.Fields == nil {
			newFields = map[string]interface{}{}
		} else {
			newFields = make(map[string]interface{}, len(ctx.Fields)+2)
			for k, v := range ctx.Fields {
				newFields[k] = v
			}
		}
		newFields[as] = item
		newFields["index"] = idx + 1
		childCtx = &RenderContext{
			InspectionNo:   ctx.InspectionNo,
			InspectionType: ctx.InspectionType,
			InspectionDate: ctx.InspectionDate,
			Result:         ctx.Result,
			ResultLabel:    ctx.ResultLabel,
			TemplateName:   ctx.TemplateName,
			DefectCount:    ctx.DefectCount,
			Measurements:   ctx.Measurements,
			SchemaFields:   ctx.SchemaFields,
			Remark:         ctx.Remark,
			GeneratedAt:    ctx.GeneratedAt,
			ThemeColor:     ctx.ThemeColor,
			BrandName:      ctx.BrandName,
			LogoDataURL:    ctx.LogoDataURL,
			Fields:         newFields,
		}
		for _, c := range comp.Children {
			out.WriteString(renderComponentGo(c, childCtx, depth+1))
		}
	}
	return out.String()
}

func renderFooterGo(props map[string]interface{}, ctx *RenderContext) string {
	company := getPropString(props, "company", "智造全链路管控系统")
	showTime := getPropBool(props, "showTime", true)
	timeHTML := ""
	if showTime {
		genTime := ctx.GeneratedAt
		if genTime == "" {
			genTime = ctx.GeneratedAt
		}
		timeHTML = fmt.Sprintf(`<span>生成时间：%s</span>`, html.EscapeString(genTime))
	}
	return fmt.Sprintf(`<div style="padding:16px 0;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px;margin-top:20px">
<span>%s</span>
%s
</div>`, html.EscapeString(company), timeHTML)
}

// ============ 通用样式系统 ============

// safeCSSProperties 安全 CSS 属性白名单
var safeCSSProperties = map[string]bool{
	// 尺寸
	"margin": true, "padding": true, "width": true, "height": true,
	"min-width": true, "max-width": true, "min-height": true, "max-height": true,
	// 背景
	"background": true, "background-color": true, "background-image": true,
	"background-size": true, "background-position": true, "background-repeat": true,
	// 边框
	"border": true, "border-width": true, "border-style": true, "border-color": true, "border-radius": true,
	"box-shadow": true, "box-sizing": true,
	// 字体
	"color": true, "font": true, "font-size": true, "font-weight": true, "font-family": true, "font-style": true,
	"line-height": true, "letter-spacing": true, "text-align": true, "text-decoration": true,
	"text-indent": true, "text-transform": true, "white-space": true, "word-break": true, "word-wrap": true,
	// 布局
	"display": true, "position": true, "top": true, "left": true, "right": true, "bottom": true, "z-index": true,
	"flex": true, "flex-direction": true, "flex-wrap": true, "flex-grow": true, "flex-shrink": true, "flex-basis": true,
	"justify-content": true, "align-items": true, "align-content": true, "align-self": true, "gap": true, "order": true,
	"grid": true, "grid-template-columns": true, "grid-template-rows": true,
	"grid-column": true, "grid-row": true, "grid-gap": true,
	"grid-column-gap": true, "grid-row-gap": true,
	"grid-auto-flow": true, "grid-auto-columns": true, "grid-auto-rows": true,
	// 其他
	"opacity": true, "overflow": true, "overflow-x": true, "overflow-y": true, "visibility": true,
	"list-style": true, "list-style-type": true, "list-style-position": true,
	"table-layout": true, "border-collapse": true, "border-spacing": true,
	"vertical-align": true, "text-overflow": true, "word-spacing": true,
	"transition": true, "transform": true, "cursor": true, "user-select": true,
}

// sanitizeCustomCssGo 净化自定义 CSS：仅保留白名单属性
func sanitizeCustomCssGo(css string) string {
	if css == "" {
		return ""
	}
	// 移除危险协议/模式
	cleaned := strings.ReplaceAll(css, "/*", "")
	cleaned = strings.ReplaceAll(cleaned, "*/", "")
	cleaned = strings.ReplaceAll(cleaned, "javascript:", "")
	cleaned = strings.ReplaceAll(cleaned, "expression(", "expr_blocked(")
	cleaned = strings.ReplaceAll(cleaned, "@import", "@blocked")
	cleaned = strings.ReplaceAll(cleaned, "behavior:", "behavior-blocked:")
	cleaned = strings.ReplaceAll(cleaned, "-moz-binding", "-moz-blocked")
	cleaned = strings.ReplaceAll(cleaned, "vbscript:", "")

	var declarations []string
	parts := strings.Split(cleaned, ";")
	for _, part := range parts {
		colonIdx := strings.Index(part, ":")
		if colonIdx == -1 {
			continue
		}
		prop := strings.TrimSpace(strings.ToLower(part[:colonIdx]))
		value := strings.TrimSpace(part[colonIdx+1:])
		if prop == "" || value == "" {
			continue
		}
		if safeCSSProperties[prop] {
			lowerValue := strings.ToLower(value)
			if strings.Contains(lowerValue, "url(") && !strings.Contains(lowerValue, "data:image") {
				continue
			}
			declarations = append(declarations, prop+": "+value)
		}
	}
	return strings.Join(declarations, "; ")
}

// getCommonStyleGo 从 props 中提取 _style 对象
func getCommonStyleGo(props map[string]interface{}) map[string]interface{} {
	if s, ok := props["_style"].(map[string]interface{}); ok {
		return s
	}
	return nil
}

// buildCommonStyleStringGo 将通用样式对象转换为 style 字符串
func buildCommonStyleStringGo(style map[string]interface{}) string {
	if style == nil {
		return ""
	}
	var parts []string
	addStr := func(key, cssProp string) {
		if v, ok := style[key].(string); ok && v != "" {
			parts = append(parts, cssProp+":"+v)
		}
	}
	addStr("margin", "margin")
	addStr("padding", "padding")
	addStr("width", "width")
	addStr("height", "height")
	addStr("minWidth", "min-width")
	addStr("maxWidth", "max-width")
	addStr("background", "background")
	if bgImg, ok := style["backgroundImage"].(string); ok && bgImg != "" && isSafeURLGo(bgImg) {
		parts = append(parts, "background-image:url("+bgImg+")")
	}
	addStr("border", "border")
	addStr("borderRadius", "border-radius")
	addStr("boxShadow", "box-shadow")
	addStr("color", "color")
	addStr("fontSize", "font-size")
	addStr("fontWeight", "font-weight")
	if ta, ok := style["textAlign"].(string); ok && ta != "" {
		parts = append(parts, "text-align:"+ta)
	}
	if op, ok := style["opacity"].(float64); ok {
		if op < 0 {
			op = 0
		}
		if op > 1 {
			op = 1
		}
		parts = append(parts, fmt.Sprintf("opacity:%g", op))
	}
	addStr("display", "display")
	if custom, ok := style["customStyle"].(string); ok && custom != "" {
		parts = append(parts, sanitizeCustomCssGo(custom))
	}
	return strings.Join(parts, ";")
}

// sanitizeClassNameGo 净化 className：仅允许字母、数字、连字符、下划线、空格
func sanitizeClassNameGo(className string) string {
	if className == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range className {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// buildStyleAndClassGo 构建组件的 style + class 属性字符串
func buildStyleAndClassGo(baseStyle, baseClass string, props map[string]interface{}) string {
	commonStyle := getCommonStyleGo(props)
	var fullStyle string
	if commonStyle != nil {
		commonStr := buildCommonStyleStringGo(commonStyle)
		if commonStr != "" {
			if baseStyle != "" {
				fullStyle = baseStyle + ";" + commonStr
			} else {
				fullStyle = commonStr
			}
		} else {
			fullStyle = baseStyle
		}
	} else {
		fullStyle = baseStyle
	}

	var classes []string
	if baseClass != "" {
		classes = append(classes, baseClass)
	}
	if commonStyle != nil {
		if cn, ok := commonStyle["className"].(string); ok {
			cleaned := sanitizeClassNameGo(cn)
			if cleaned != "" {
				classes = append(classes, cleaned)
			}
		}
	}

	var attrs []string
	if len(classes) > 0 {
		attrs = append(attrs, `class="`+strings.Join(classes, " ")+`"`)
	}
	if fullStyle != "" {
		attrs = append(attrs, `style="`+html.EscapeString(fullStyle)+`"`)
	}
	return strings.Join(attrs, " ")
}

// ============ 辅助函数 ============

func getPropString(props map[string]interface{}, key, def string) string {
	if v, ok := props[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
		if s := fmt.Sprint(v); s != "" && s != "<nil>" {
			return s
		}
	}
	return def
}

func getPropInt(props map[string]interface{}, key string, def int) int {
	if v, ok := props[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		case json.Number:
			i, err := n.Int64()
			if err == nil {
				return int(i)
			}
		case string:
			if parsed, err := strconv.Atoi(n); err == nil {
				return parsed
			}
		}
	}
	return def
}

func getPropBool(props map[string]interface{}, key string, def bool) bool {
	if v, ok := props[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func toFloat64Ptr(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func isSafeURLGo(url string) bool {
	if url == "" {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "/") ||
		strings.HasPrefix(lower, "#") ||
		strings.HasPrefix(lower, "data:image/")
}

// sanitizeStyleContent 净化 CSS 内容，移除危险模式
func sanitizeStyleContent(style string) string {
	s := style
	s = strings.ReplaceAll(s, "javascript:", "")
	s = strings.ReplaceAll(s, "Javascript:", "")
	s = strings.ReplaceAll(s, "JAVASCRIPT:", "")
	s = strings.ReplaceAll(s, "vbscript:", "")
	s = strings.ReplaceAll(s, "expression(", "expr_blocked(")
	s = strings.ReplaceAll(s, "@import", "@blocked")
	s = strings.ReplaceAll(s, "behavior:", "behavior-blocked:")
	s = strings.ReplaceAll(s, "-moz-binding", "-moz-blocked")
	s = strings.ReplaceAll(s, "data:text/html", "data:blocked")
	return s
}

// RenderHTMLTemplate 安全渲染 HTML 模板（Go html/template）
// 支持 {{.InspectionNo}} {{.Result}} {{.Measurements}} 等变量绑定
func RenderHTMLTemplate(htmlTemplate string, data map[string]interface{}) (string, error) {
	if htmlTemplate == "" {
		return "", nil
	}
	t, err := template.New("quality_report").Parse(htmlTemplate)
	if err != nil {
		return "", fmt.Errorf("模板解析失败: %w", err)
	}
	var b strings.Builder
	if err := t.Execute(&b, data); err != nil {
		return "", fmt.Errorf("模板渲染失败: %w", err)
	}
	return b.String(), nil
}

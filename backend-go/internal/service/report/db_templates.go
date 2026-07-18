package report

import "strings"

// DBTemplateSpecs 供 migrate seed 写入 custom_templates 的默认报告模板（Go text/template 语法）
type DBTemplateSpec struct {
	Code       string
	Name       string
	EntityType string
	Content    string
}

var sharedReportCSS = `
*,*::before,*::after{box-sizing:border-box}
body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;line-height:1.6;font-size:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}
.page{max-width:880px;margin:0 auto;background:#fff;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}
.header{padding:28px 32px 20px;border-bottom:3px solid {{.Accent}};background:linear-gradient(135deg,{{.Accent}}08 0%,transparent 60%)}
.brand h1{margin:0;font-size:22px;font-weight:700;color:{{.Accent}}}
.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}
.badge{display:inline-block;padding:4px 12px;border-radius:20px;font-size:12px;font-weight:600}
.badge.pass{background:#e8ffea;color:#00B42A}.badge.fail{background:#ffece8;color:#F53F3F}.badge.pending{background:#fff7e8;color:#FF7D00}.badge.info{background:#e8f3ff;color:{{.Accent}}}
.content{padding:24px 32px 32px}
.section{margin-bottom:24px}
.section-title{margin:0 0 12px;font-size:15px;font-weight:600;padding-left:10px;border-left:3px solid {{.Accent}}}
.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.meta-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px}
.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}
.meta-item .value{font-size:14px;font-weight:500;word-break:break-all}
.data-table{width:100%;border-collapse:collapse;font-size:13px}
.data-table th,.data-table td{border:1px solid #e5e6eb;padding:10px 12px;text-align:left}
.data-table th{background:#f2f3f5;font-weight:600;color:#4e5969}
.data-table tbody tr:nth-child(even){background:#fafafa}
.data-table .num{text-align:right}
.timeline{list-style:none;margin:0;padding:0}
.timeline li{position:relative;padding:0 0 16px 20px;border-left:2px solid #e5e6eb}
.timeline li:last-child{border-left-color:transparent}
.timeline li::before{content:"";position:absolute;left:-5px;top:4px;width:8px;height:8px;border-radius:50%;background:{{.Accent}}}
.timeline .time{font-size:12px;color:#86909c}
.remark{background:#fffbe6;border:1px solid #ffe58f;border-radius:8px;padding:12px 14px;font-size:13px}
.footer{padding:16px 32px;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}
@media print{body{background:#fff;padding:0}.page{box-shadow:none;border-radius:0;max-width:none}}
`

// DefaultDBTemplates 系统默认报告模板（migrate 幂等 upsert）
func DefaultDBTemplates() []DBTemplateSpec {
	return []DBTemplateSpec{
		{Code: "QR-DEFAULT", Name: "标准质检报告", EntityType: "quality_report", Content: qualityDBTemplate()},
		{Code: "PO-DEFAULT", Name: "标准采购报告", EntityType: "purchase_order", Content: purchaseDBTemplate()},
		{Code: "SH-DEFAULT", Name: "标准发货报告", EntityType: "shipment", Content: shipmentDBTemplate()},
		{Code: "AC-DEFAULT", Name: "标准验收报告", EntityType: "acceptance_report", Content: acceptanceDBTemplate()},
	}
}

func qualityDBTemplate() string {
	return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title><style>` +
		replaceAccent(sharedReportCSS, "#165DFF") + `</style></head><body><div class="page">
<div class="header"><div class="brand"><div><h1>质量检验报告</h1><p class="doc-id">单号 {{.InspectionNo}} · 类型 {{.InspectionType}}</p></div>
<span class="badge {{.ResultCode}}">{{.Result}}</span></div></div>
<div class="content"><div class="section"><div class="meta">
<div class="meta-item"><div class="label">检验模板</div><div class="value">{{.TemplateName}}</div></div>
<div class="meta-item"><div class="label">检验日期</div><div class="value">{{.InspectionDate}}</div></div>
<div class="meta-item"><div class="label">缺陷数</div><div class="value">{{.DefectCount}}</div></div>
</div></div>
<h3 class="section-title">测量数据</h3>
<table class="data-table"><thead><tr><th>项目</th><th>数值</th></tr></thead><tbody>
{{range $k, $v := .Measurements}}<tr><td>{{$k}}</td><td>{{$v}}</td></tr>{{end}}
</tbody></table>
{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}
</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>`
}

func purchaseDBTemplate() string {
	return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.OrderNo}} 采购单</title><style>` +
		replaceAccent(sharedReportCSS, "#00B42A") + `</style></head><body><div class="page">
<div class="header"><div class="brand"><div><h1>采购订单</h1><p class="doc-id">单号 {{.OrderNo}} · 供应商 {{.SupplierName}}</p></div>
<span class="badge info">{{.Status}}</span></div></div>
<div class="content"><div class="section"><div class="meta">
<div class="meta-item"><div class="label">订单日期</div><div class="value">{{.OrderDate}}</div></div>
<div class="meta-item"><div class="label">币种</div><div class="value">{{.Currency}}</div></div>
</div></div>
<h3 class="section-title">明细清单</h3>
<table class="data-table"><thead><tr><th>物料编码</th><th>物料名称</th><th class="num">数量</th><th class="num">单价</th><th class="num">金额</th><th>批次</th></tr></thead><tbody>
{{range .Items}}<tr><td>{{.MaterialCode}}</td><td>{{.MaterialName}}</td><td class="num">{{.Quantity}}</td><td class="num">{{.UnitPrice}}</td><td class="num">{{.Amount}}</td><td>{{.LotNo}}</td></tr>{{end}}
</tbody><tfoot><tr><td colspan="4" style="text-align:right">合计</td><td class="num">{{.Currency}} {{.TotalAmount}}</td><td></td></tr></tfoot></table>
{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}
</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>`
}

func shipmentDBTemplate() string {
	return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.ShipmentNo}} 发货单</title><style>` +
		replaceAccent(sharedReportCSS, "#722ED1") + `</style></head><body><div class="page">
<div class="header"><div class="brand"><div><h1>物流发货单</h1><p class="doc-id">单号 {{.ShipmentNo}}</p></div>
<span class="badge info">{{.Status}}</span></div></div>
<div class="content"><div class="section"><div class="meta">
<div class="meta-item"><div class="label">承运商</div><div class="value">{{.Carrier}}</div></div>
<div class="meta-item"><div class="label">运单号</div><div class="value">{{.TrackingNo}}</div></div>
<div class="meta-item"><div class="label">客户</div><div class="value">{{.CustomerName}}</div></div>
<div class="meta-item"><div class="label">发货日期</div><div class="value">{{.ShippingDate}}</div></div>
</div></div>
<h3 class="section-title">物流轨迹</h3>
<ul class="timeline">{{range .Tracks}}<li><div class="time">{{.Time}}</div><div>{{.Status}}{{if .Location}} · {{.Location}}{{end}}</div></li>{{end}}</ul>
</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>`
}

func acceptanceDBTemplate() string {
	return `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.DocNo}} 验收报告</title><style>` +
		replaceAccent(sharedReportCSS, "#0FC6C2") + `</style></head><body><div class="page">
<div class="header"><div class="brand"><div><h1>验收报告</h1><p class="doc-id">单号 {{.DocNo}}</p></div>
<span class="badge info">{{.Status}}</span></div></div>
<div class="content"><div class="section"><div class="meta">
<div class="meta-item"><div class="label">状态</div><div class="value">{{.Status}}</div></div>
</div></div>
{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}
</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>`
}

func replaceAccent(css, color string) string {
	return strings.ReplaceAll(css, "{{.Accent}}", color)
}

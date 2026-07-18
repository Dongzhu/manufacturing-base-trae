package report

import (
	"bytes"
	"fmt"
	"html/template"
)

func buildQualityReportHTML(data map[string]interface{}) (string, error) {
	resultCode, _ := data["ResultCode"].(string)
	resultLabel := fmt.Sprint(data["Result"])
	badge := resultBadge(resultCode, resultLabel)

	meta := [][2]string{
		{"检验单号", fmt.Sprint(data["InspectionNo"])},
		{"检验类型", fmt.Sprint(data["InspectionType"])},
		{"检验模板", fmt.Sprint(data["TemplateName"])},
		{"检验日期", fmt.Sprint(data["InspectionDate"])},
		{"缺陷数", fmt.Sprint(data["DefectCount"])},
	}
	body := metaGrid(meta)
	body += sectionTitle("测量数据")
	body += measurementsTable(data["Measurements"])

	if remark := fmt.Sprint(data["Remark"]); remark != "" && remark != "<nil>" {
		body += `<div class="section">` + sectionTitle("备注")
		body += `<div class="remark">` + template.HTMLEscapeString(remark) + `</div></div>`
	}

	return RenderReportPage(
		ReportTheme{Accent: "#165DFF", Title: "质量检验报告", DocTitle: fmt.Sprint(data["InspectionNo"]) + " 检验报告"},
		fmt.Sprintf("单号 %s · 类型 %s", data["InspectionNo"], data["InspectionType"]),
		badge, body, fmt.Sprint(data["GeneratedAt"]),
	)
}

func measurementsTable(measurements interface{}) string {
	meas, ok := measurements.(map[string]interface{})
	if !ok || len(meas) == 0 {
		return `<p style="color:#86909c;margin:0">暂无测量数据</p>`
	}
	var b bytes.Buffer
	b.WriteString(`<div class="section"><table class="data-table"><thead><tr><th>检验项目</th><th>测量值</th></tr></thead><tbody>`)
	for k, v := range meas {
		b.WriteString(`<tr><td>`)
		b.WriteString(template.HTMLEscapeString(k))
		b.WriteString(`</td><td>`)
		b.WriteString(template.HTMLEscapeString(fmt.Sprint(v)))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

func buildShipmentReportHTML(data map[string]interface{}) (string, error) {
	statusCode, _ := data["StatusCode"].(string)
	badge := resultBadge(statusCode, fmt.Sprint(data["Status"]))

	meta := [][2]string{
		{"发货单号", fmt.Sprint(data["ShipmentNo"])},
		{"承运商", fmt.Sprint(data["Carrier"])},
		{"运单号", fmt.Sprint(data["TrackingNo"])},
		{"客户", fmt.Sprint(data["CustomerName"])},
	}
	if sd := fmt.Sprint(data["ShippingDate"]); sd != "" && sd != "<nil>" {
		meta = append(meta, [2]string{"发货日期", sd})
	}
	if so := fmt.Sprint(data["SalesOrderNo"]); so != "" && so != "<nil>" {
		meta = append(meta, [2]string{"销售订单", so})
	}
	body := metaGrid(meta)
	body += tracksSection(data["Tracks"])

	return RenderReportPage(
		ReportTheme{Accent: "#722ED1", Title: "物流发货单", DocTitle: fmt.Sprint(data["ShipmentNo"]) + " 发货单"},
		fmt.Sprintf("单号 %s", data["ShipmentNo"]),
		badge, body, fmt.Sprint(data["GeneratedAt"]),
	)
}

func tracksSection(tracks interface{}) string {
	rows, ok := tracks.([]map[string]interface{})
	if !ok || len(rows) == 0 {
		return ""
	}
	var b bytes.Buffer
	b.WriteString(`<div class="section">`)
	b.WriteString(sectionTitle("物流轨迹"))
	b.WriteString(`<ul class="timeline">`)
	for _, t := range rows {
		b.WriteString(`<li><div class="time">`)
		b.WriteString(template.HTMLEscapeString(fmt.Sprint(t["Time"])))
		b.WriteString(`</div><div class="desc">`)
		b.WriteString(`<strong>`)
		b.WriteString(template.HTMLEscapeString(fmt.Sprint(t["Status"])))
		b.WriteString(`</strong>`)
		if loc := fmt.Sprint(t["Location"]); loc != "" && loc != "<nil>" {
			b.WriteString(` · `)
			b.WriteString(template.HTMLEscapeString(loc))
		}
		if desc := fmt.Sprint(t["Description"]); desc != "" && desc != "<nil>" {
			b.WriteString(`<div style="color:#86909c;font-size:13px;margin-top:4px;">`)
			b.WriteString(template.HTMLEscapeString(desc))
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div></li>`)
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

func buildPurchaseReportHTML(data map[string]interface{}) (string, error) {
	badge := `<span class="badge info">` + template.HTMLEscapeString(fmt.Sprint(data["Status"])) + `</span>`

	meta := [][2]string{
		{"采购单号", fmt.Sprint(data["OrderNo"])},
		{"供应商", fmt.Sprint(data["SupplierName"])},
		{"订单日期", fmt.Sprint(data["OrderDate"])},
		{"币种", fmt.Sprint(data["Currency"])},
	}
	body := metaGrid(meta)
	body += itemsTable(data["Items"], fmt.Sprint(data["TotalAmount"]), fmt.Sprint(data["Currency"]))

	if remark := fmt.Sprint(data["Remark"]); remark != "" && remark != "<nil>" {
		body += `<div class="section">` + sectionTitle("备注")
		body += `<div class="remark">` + template.HTMLEscapeString(remark) + `</div></div>`
	}

	return RenderReportPage(
		ReportTheme{Accent: "#00B42A", Title: "采购订单", DocTitle: fmt.Sprint(data["OrderNo"]) + " 采购单"},
		fmt.Sprintf("单号 %s · 供应商 %s", data["OrderNo"], data["SupplierName"]),
		badge, body, fmt.Sprint(data["GeneratedAt"]),
	)
}

func itemsTable(items interface{}, totalAmount, currency string) string {
	rows, ok := items.([]map[string]interface{})
	var b bytes.Buffer
	b.WriteString(`<div class="section">`)
	b.WriteString(sectionTitle("明细清单"))
	if !ok || len(rows) == 0 {
		b.WriteString(`<p style="color:#86909c;margin:0">暂无明细</p></div>`)
		return b.String()
	}
	b.WriteString(`<table class="data-table"><thead><tr>`)
	b.WriteString(`<th>物料编码</th><th>物料名称</th><th class="num">数量</th><th class="num">单价</th><th class="num">金额</th><th>批次</th>`)
	b.WriteString(`</tr></thead><tbody>`)
	for _, row := range rows {
		b.WriteString(`<tr>`)
		for _, key := range []string{"MaterialCode", "MaterialName"} {
			b.WriteString(`<td>`)
			b.WriteString(template.HTMLEscapeString(fmt.Sprint(row[key])))
			b.WriteString(`</td>`)
		}
		for _, key := range []string{"Quantity", "UnitPrice", "Amount"} {
			b.WriteString(`<td class="num">`)
			b.WriteString(template.HTMLEscapeString(fmt.Sprint(row[key])))
			b.WriteString(`</td>`)
		}
		b.WriteString(`<td>`)
		b.WriteString(template.HTMLEscapeString(fmt.Sprint(row["LotNo"])))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody><tfoot><tr><td colspan="4" style="text-align:right">合计</td>`)
	b.WriteString(`<td class="num">`)
	b.WriteString(template.HTMLEscapeString(currency + " " + totalAmount))
	b.WriteString(`</td><td></td></tr></tfoot></table></div>`)
	return b.String()
}

func buildAcceptanceReportHTML(data map[string]interface{}) (string, error) {
	badge := `<span class="badge info">` + template.HTMLEscapeString(fmt.Sprint(data["Status"])) + `</span>`

	body := buildDLT283AcceptanceBody(data)

	// 非结构化扩展字段（兼容旧数据）
	if extra, ok := data["ExtraFields"].([][2]string); ok && len(extra) > 0 {
		body += extraFieldsSection(extra)
	}

	if remark := fmt.Sprint(data["Remark"]); remark != "" && remark != "<nil>" {
		body += `<div class="section">` + sectionTitle("备注")
		body += `<div class="remark">` + template.HTMLEscapeString(remark) + `</div></div>`
	}

	standard := fmt.Sprint(data["AcceptanceStandard"])
	subtitle := fmt.Sprintf("单号 %s", data["DocNo"])
	if standard != "" && standard != "<nil>" {
		subtitle = fmt.Sprintf("单号 %s · %s", data["DocNo"], standard)
	}

	return RenderReportPage(
		ReportTheme{Accent: "#0FC6C2", Title: "电力视频监控系统工程验收报告", DocTitle: fmt.Sprint(data["DocNo"]) + " 验收报告"},
		subtitle,
		badge, body, fmt.Sprint(data["GeneratedAt"]),
	)
}

func extraFieldsSection(fields interface{}) string {
	rows, ok := fields.([][2]string)
	if !ok || len(rows) == 0 {
		return ""
	}
	var b bytes.Buffer
	b.WriteString(`<div class="section">`)
	b.WriteString(sectionTitle("验收信息"))
	b.WriteString(`<ul class="kv-list">`)
	for _, row := range rows {
		b.WriteString(`<li><span class="k">`)
		b.WriteString(template.HTMLEscapeString(row[0]))
		b.WriteString(`</span><span class="v">`)
		b.WriteString(template.HTMLEscapeString(row[1]))
		b.WriteString(`</span></li>`)
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

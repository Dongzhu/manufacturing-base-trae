package report

import (
	"bytes"
	"fmt"
	"html/template"
)

// enrichAcceptanceDLT283 补全 DL/T 283.3-2018 验收报告结构化字段
func enrichAcceptanceDLT283(data map[string]interface{}) {
	if std, _ := data["acceptance_standard"].(string); std == "" {
		if items, ok := data["acceptance_items"].([]interface{}); ok && len(items) > 0 {
			data["acceptance_standard"] = "DL/T 283.3-2018"
		}
	}
	if _, ok := data["AcceptanceStandard"]; !ok {
		data["AcceptanceStandard"] = fmt.Sprint(data["acceptance_standard"])
		if data["AcceptanceStandard"] == "" || data["AcceptanceStandard"] == "<nil>" {
			data["AcceptanceStandard"] = "DL/T 283.3-2018《电力视频监控系统及接口 第3部分：工程验收》"
		}
	}
	if _, ok := data["AcceptanceType"]; !ok {
		data["AcceptanceType"] = fmt.Sprint(data["acceptance_type"])
	}
	if _, ok := data["Acceptor"]; !ok {
		data["Acceptor"] = fmt.Sprint(data["signoff_by"])
	}
	if _, ok := data["AcceptanceDate"]; !ok {
		data["AcceptanceDate"] = fmt.Sprint(data["go_live_date"])
	}
	if _, ok := data["PassedItems"]; !ok {
		data["PassedItems"] = fmt.Sprint(data["pass_items"])
	}
	if _, ok := data["FailedItems"]; !ok {
		if total, ok := data["total_items"].(float64); ok {
			if pass, ok2 := data["pass_items"].(float64); ok2 {
				data["FailedItems"] = fmt.Sprintf("%.0f", total-pass)
			}
		}
	}
	if _, ok := data["AcceptanceScore"]; !ok {
		data["AcceptanceScore"] = fmt.Sprint(data["acceptance_score"])
	}
	if _, ok := data["TrialRunHours"]; !ok {
		data["TrialRunHours"] = fmt.Sprint(data["vs_trial_run_hours"])
	}

	defaultDLT283Tables(data)
}

func defaultDLT283Tables(data map[string]interface{}) {
	if _, ok := data["installation_checks"]; !ok {
		data["installation_checks"] = []map[string]interface{}{}
	}
	if _, ok := data["function_tests"]; !ok {
		data["function_tests"] = []map[string]interface{}{}
	}
	if _, ok := data["image_quality_tests"]; !ok {
		data["image_quality_tests"] = []map[string]interface{}{}
	}
	if _, ok := data["storage_tests"]; !ok {
		data["storage_tests"] = []map[string]interface{}{}
	}
}

func acceptanceChecklistTable(title string, headers []string, keys []string, rows interface{}) string {
	list, ok := rows.([]interface{})
	if !ok {
		if typed, ok2 := rows.([]map[string]interface{}); ok2 {
			list = make([]interface{}, len(typed))
			for i, r := range typed {
				list[i] = r
			}
		}
	}
	if len(list) == 0 {
		return ""
	}
	var b bytes.Buffer
	b.WriteString(`<div class="section">`)
	b.WriteString(sectionTitle(title))
	b.WriteString(`<table class="data-table"><thead><tr>`)
	for _, h := range headers {
		b.WriteString(`<th>`)
		b.WriteString(template.HTMLEscapeString(h))
		b.WriteString(`</th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, row := range list {
		m, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		b.WriteString(`<tr>`)
		for _, k := range keys {
			b.WriteString(`<td>`)
			b.WriteString(template.HTMLEscapeString(fmt.Sprint(m[k])))
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

func buildDLT283AcceptanceBody(data map[string]interface{}) string {
	enrichAcceptanceDLT283(data)

	meta := [][2]string{
		{"验收单号", fmt.Sprint(data["DocNo"])},
		{"验收标准", fmt.Sprint(data["AcceptanceStandard"])},
		{"验收类型", fmt.Sprint(data["AcceptanceType"])},
		{"验收日期", fmt.Sprint(data["AcceptanceDate"])},
		{"验收签字人", fmt.Sprint(data["Acceptor"])},
		{"验收得分", fmt.Sprint(data["AcceptanceScore"])},
		{"合格项/总项", fmt.Sprintf("%s / %s", data["PassedItems"], data["total_items"])},
	}
	if hours := fmt.Sprint(data["TrialRunHours"]); hours != "" && hours != "<nil>" {
		meta = append(meta, [2]string{"试运行时长", hours + " 小时"})
	}
	if proj := fmt.Sprint(data["ProjectName"]); proj != "" && proj != "<nil>" {
		meta = append(meta, [2]string{"项目名称", proj})
	}
	if cust := fmt.Sprint(data["CustomerName"]); cust != "" && cust != "<nil>" {
		meta = append(meta, [2]string{"建设单位", cust})
	}

	body := metaGrid(meta)
	body += acceptanceChecklistTable(
		"一、设备安装检查表（DL/T 283.3）",
		[]string{"检查项", "安装位置", "固定方式", "接线规范性", "结论"},
		[]string{"item", "location", "fix_method", "wiring", "result"},
		data["installation_checks"],
	)
	body += acceptanceChecklistTable(
		"二、系统功能测试表",
		[]string{"测试项", "测试方法", "预期结果", "实测结果", "结论"},
		[]string{"item", "method", "expected", "actual", "result"},
		data["function_tests"],
	)
	body += acceptanceChecklistTable(
		"三、图像质量测试表",
		[]string{"测试点", "分辨率", "色彩还原", "低照度表现", "结论"},
		[]string{"point", "resolution", "color", "low_light", "result"},
		data["image_quality_tests"],
	)
	body += acceptanceChecklistTable(
		"四、存储功能测试表",
		[]string{"测试项", "录像时长", "覆盖策略", "回放流畅度", "结论"},
		[]string{"item", "duration", "policy", "playback", "result"},
		data["storage_tests"],
	)
	return body
}

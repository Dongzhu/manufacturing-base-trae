package report

import (
	"strings"
	"testing"
)

func TestBuildAcceptanceReportHTML_DLT283(t *testing.T) {
	data := map[string]interface{}{
		"DocNo":              "ACC-PWR-206",
		"Status":             "验收通过",
		"AcceptanceStandard": "DL/T 283.3-2018",
		"AcceptanceType":     "竣工验收",
		"AcceptanceDate":     "2026-05-01",
		"Acceptor":           "业主代表",
		"AcceptanceScore":    "96",
		"PassedItems":        "18",
		"total_items":        float64(20),
		"TrialRunHours":      "72",
		"ProjectName":        "110kV变电站视频监控",
		"installation_checks": []map[string]interface{}{
			{"item": "摄像机安装", "location": "主变区", "fix_method": "立杆", "wiring": "规范", "result": "合格"},
		},
		"function_tests": []map[string]interface{}{
			{"item": "实时监视", "method": "平台预览", "expected": "正常", "actual": "正常", "result": "合格"},
		},
		"GeneratedAt": "2026-06-19 12:00:00",
	}
	html, err := buildAcceptanceReportHTML(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"DL/T 283.3",
		"设备安装检查表",
		"系统功能测试表",
		"电力视频监控系统工程验收报告",
		"ACC-PWR-206",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q", want)
		}
	}
}

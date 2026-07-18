package idgen

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidationResult ID 格式校验结果。
type ValidationResult struct {
	Valid      bool
	Message    string
	ModuleType string
	Date       string
	Random     string
}

var idPattern = regexp.MustCompile(`^([A-Z]{2,4})(\d{6})([0-9a-fA-F]{2,12})$`)

var modulePrefixes = map[string]string{
	"project":              "PRJ",
	"goods_batch":          "BAT",
	"batch":                "BAT",
	"material":             "MAT",
	"product":              "PRD",
	"bom":                  "BOM",
	"bom_item":             "BOM",
	"purchase_order":       "PUO",
	"sales_order":          "SO",
	"production_order":     "PO",
	"shipment":             "SH",
	"invoice":              "INV",
	"cash_receipt":         "CR",
	"customs_payment":      "CP",
	"payment":              "PAY",
	"warehouse":            "WH",
	"customer":             "CUS",
	"supplier":             "SUP",
	"contract":             "CT",
	"quality_inspection":   "QI",
	"quality":              "QI",
	"delivery_receipt":     "DR",
	"installation":         "INS",
	"acceptance":           "ACC",
	"asset":                "AST",
	"field_document":       "FD",
	"field_doc":            "FD",
	"outbound_order":       "OO",
	"equipment":            "EQ",
	"user":                 "USR",
	"batch_lineage_event":  "LE",
	"lineage_event":        "LE",
	"project_relation":     "REL",
	"relation":             "REL",
}

// ValidateID 校验短 ID 是否符合 [前缀][YYMMDD][随机码] 规则。
func ValidateID(id string) ValidationResult {
	m := idPattern.FindStringSubmatch(strings.TrimSpace(id))
	if m == nil {
		return ValidationResult{Valid: false, Message: "格式不符：需为 [前缀2-4位大写][6位日期][2-12位十六进制]"}
	}
	prefix, date, random := m[1], m[2], m[3]
	month, day := date[2:4], date[4:6]
	if month < "01" || month > "12" {
		return ValidationResult{Valid: false, Message: "月份无效"}
	}
	if day < "01" || day > "31" {
		return ValidationResult{Valid: false, Message: "日期无效"}
	}
	module := ""
	for k, p := range modulePrefixes {
		if p == prefix {
			module = k
			break
		}
	}
	if module == "" {
		module = "unknown"
	}
	return ValidationResult{
		Valid:      true,
		Message:    "有效",
		ModuleType: module,
		Date:       date,
		Random:     random,
	}
}

// GetModulePrefixes 返回模块与前缀映射副本。
func GetModulePrefixes() map[string]string {
	out := make(map[string]string, len(modulePrefixes))
	for k, v := range modulePrefixes {
		out[k] = v
	}
	return out
}

// MustGenerate 测试辅助：按模块生成并保证非空。
func MustGenerate(module string) string {
	id := GenerateByModule(module)
	if id == "" {
		panic(fmt.Sprintf("empty id for module %s", module))
	}
	return id
}

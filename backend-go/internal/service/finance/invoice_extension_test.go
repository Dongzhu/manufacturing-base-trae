package finance

import (
	"testing"
)

// TestCalcLineAmount 测试发票明细行金额计算
// 依据数电票规范：金额 = 数量 × 单价（不含税），税额 = 金额 × 税率
func TestCalcLineAmount(t *testing.T) {
	tests := []struct {
		name         string
		quantity     float64
		unitPrice    float64
		taxRate      float64
		zeroTaxFlag  string
		wantAmount   float64
		wantTax      float64
	}{
		{
			name:       "标准13%税率",
			quantity:   10,
			unitPrice:  100,
			taxRate:    0.13,
			zeroTaxFlag: "",
			wantAmount: 1000.00,
			wantTax:    130.00,
		},
		{
			name:       "标准3%税率",
			quantity:   100,
			unitPrice:  50.5,
			taxRate:    0.03,
			zeroTaxFlag: "",
			wantAmount: 5050.00,
			wantTax:    151.50,
		},
		{
			name:       "零税率",
			quantity:   5,
			unitPrice:  200,
			taxRate:    0,
			zeroTaxFlag: "zero_rate",
			wantAmount: 1000.00,
			wantTax:    0,
		},
		{
			name:       "免税",
			quantity:   3,
			unitPrice:  333.33,
			taxRate:    0.13,
			zeroTaxFlag: "exempt",
			wantAmount: 999.99,
			wantTax:    0,
		},
		{
			name:       "不征税",
			quantity:   1,
			unitPrice:  1234.56,
			taxRate:    0.13,
			zeroTaxFlag: "no_tax",
			wantAmount: 1234.56,
			wantTax:    0,
		},
		{
			name:       "小数精度四舍五入",
			quantity:   3,
			unitPrice:  33.33,
			taxRate:    0.13,
			zeroTaxFlag: "",
			wantAmount: 99.99,
			wantTax:    13.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, taxAmount := calcLineAmount(tt.quantity, tt.unitPrice, tt.taxRate, tt.zeroTaxFlag)
			if amount != tt.wantAmount {
				t.Errorf("calcLineAmount() amount = %v, want %v", amount, tt.wantAmount)
			}
			if taxAmount != tt.wantTax {
				t.Errorf("calcLineAmount() taxAmount = %v, want %v", taxAmount, tt.wantTax)
			}
		})
	}
}

// TestRound2 测试两位小数四舍五入
func TestRound2(t *testing.T) {
	tests := []struct {
		input  float64
		expect float64
	}{
		{100.005, 100.01},
		{100.004, 100.00},
		{99.999, 100.00},
		{0.005, 0.01},
		{0.004, 0.00},
		{1234.567, 1234.57},
	}

	for _, tt := range tests {
		got := round2(tt.input)
		if got != tt.expect {
			t.Errorf("round2(%v) = %v, expect %v", tt.input, got, tt.expect)
		}
	}
}

// TestInvoiceStatusConstants 验证发票状态常量定义正确
func TestInvoiceStatusConstants(t *testing.T) {
	statuses := []string{
		InvoiceStatusDraft, InvoiceStatusIssuing, InvoiceStatusIssued,
		InvoiceStatusSent, InvoiceStatusPaid, InvoiceStatusVoid,
	}
	expected := []string{"draft", "issuing", "issued", "sent", "paid", "void"}
	for i, s := range statuses {
		if s != expected[i] {
			t.Errorf("status constant[%d] = %s, want %s", i, s, expected[i])
		}
	}
}

// TestInvoiceKindConstants 验证发票种类常量
func TestInvoiceKindConstants(t *testing.T) {
	if InvoiceKindDigitalNormal != "digital_normal" {
		t.Error("数电普票常量错误")
	}
	if InvoiceKindDigitalSpecial != "digital_special" {
		t.Error("数电专票常量错误")
	}
	if InvoiceKindForeignCommercial != "foreign_commercial" {
		t.Error("外币商业发票常量错误")
	}
	if InvoiceKindCustomsVAT != "customs_vat" {
		t.Error("海关缴款书常量错误")
	}
}

// TestVerifyStatusConstants 验真状态常量
func TestVerifyStatusConstants(t *testing.T) {
	if VerifyStatusUnverified != "unverified" {
		t.Error("未验真常量错误")
	}
	if VerifyStatusVerified != "verified" {
		t.Error("已验真常量错误")
	}
	if VerifyStatusInconsistent != "inconsistent" {
		t.Error("不一致常量错误")
	}
}

// TestRedLetterStatusConstants 红字信息表状态常量
func TestRedLetterStatusConstants(t *testing.T) {
	statuses := []string{
		RedLetterStatusDraft, RedLetterStatusSubmitted,
		RedLetterStatusConfirmed, RedLetterStatusRedIssued,
	}
	expected := []string{"draft", "submitted", "confirmed", "red_issued"}
	for i, s := range statuses {
		if s != expected[i] {
			t.Errorf("red letter status[%d] = %s, want %s", i, s, expected[i])
		}
	}
}

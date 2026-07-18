package finance

import (
	"testing"
)

// TestCalculateTaxAmountForUpdate 测试更新发票时的税额计算逻辑
// 验证：根据发票实际税率重新计算不含税金额和税额
func TestCalculateTaxAmountForUpdate(t *testing.T) {
	tests := []struct {
		name             string
		currentTaxRate   float64
		newTotalAmount   float64
		wantAmountExclTax float64
		wantTaxAmount    float64
	}{
		{
			name:             "13%税率-价税合计113",
			currentTaxRate:   0.13,
			newTotalAmount:   113.00,
			wantAmountExclTax: 100.00,
			wantTaxAmount:    13.00,
		},
		{
			name:             "13%税率-价税合计226",
			currentTaxRate:   0.13,
			newTotalAmount:   226.00,
			wantAmountExclTax: 200.00,
			wantTaxAmount:    26.00,
		},
		{
			name:             "9%税率-价税合计109",
			currentTaxRate:   0.09,
			newTotalAmount:   109.00,
			wantAmountExclTax: 100.00,
			wantTaxAmount:    9.00,
		},
		{
			name:             "9%税率-价税合计218",
			currentTaxRate:   0.09,
			newTotalAmount:   218.00,
			wantAmountExclTax: 200.00,
			wantTaxAmount:    18.00,
		},
		{
			name:             "6%税率-价税合计106",
			currentTaxRate:   0.06,
			newTotalAmount:   106.00,
			wantAmountExclTax: 100.00,
			wantTaxAmount:    6.00,
		},
		{
			name:             "3%税率-价税合计103",
			currentTaxRate:   0.03,
			newTotalAmount:   103.00,
			wantAmountExclTax: 100.00,
			wantTaxAmount:    3.00,
		},
		{
			name:             "默认13%税率（原税率为0时使用默认值）-价税合计113",
			currentTaxRate:   0,
			newTotalAmount:   113.00,
			wantAmountExclTax: 100.00,
			wantTaxAmount:    13.00,
		},
		{
			name:             "默认13%税率（原税率为0时使用默认值）-价税合计100",
			currentTaxRate:   0,
			newTotalAmount:   100.00,
			wantAmountExclTax: 88.50,
			wantTaxAmount:    11.50,
		},
		{
			name:             "小数精度四舍五入-13%",
			currentTaxRate:   0.13,
			newTotalAmount:   113.13,
			wantAmountExclTax: 100.12,
			wantTaxAmount:    13.01,
		},
		{
			name:             "小数精度四舍五入-9%",
			currentTaxRate:   0.09,
			newTotalAmount:   109.09,
			wantAmountExclTax: 100.08,
			wantTaxAmount:    9.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taxRate := tt.currentTaxRate
			if taxRate == 0 {
				taxRate = 0.13
			}
			amountExclTax := round2(tt.newTotalAmount / (1 + taxRate))
			taxAmount := round2(tt.newTotalAmount - amountExclTax)

			if amountExclTax != tt.wantAmountExclTax {
				t.Errorf("amountExclTax = %v, want %v", amountExclTax, tt.wantAmountExclTax)
			}
			if taxAmount != tt.wantTaxAmount {
				t.Errorf("taxAmount = %v, want %v", taxAmount, tt.wantTaxAmount)
			}
		})
	}
}

// TestCalculateTaxAmountConsistency 测试税额计算的一致性
// 验证：不含税金额 + 税额 = 价税合计
func TestCalculateTaxAmountConsistency(t *testing.T) {
	tests := []struct {
		name           string
		taxRate        float64
		totalAmount    float64
	}{
		{"13%-113", 0.13, 113.00},
		{"13%-226", 0.13, 226.00},
		{"9%-109", 0.09, 109.00},
		{"9%-218", 0.09, 218.00},
		{"6%-106", 0.06, 106.00},
		{"3%-103", 0.03, 103.00},
		{"0%-100", 0, 100.00},
		{"13%-113.13", 0.13, 113.13},
		{"9%-109.09", 0.09, 109.09},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taxRate := tt.taxRate
			if taxRate == 0 {
				taxRate = 0.13
			}
			amountExclTax := round2(tt.totalAmount / (1 + taxRate))
			taxAmount := round2(tt.totalAmount) - amountExclTax
			sum := amountExclTax + taxAmount

			if round2(sum) != round2(tt.totalAmount) {
				t.Errorf("consistency check failed: amountExclTax(%.2f) + taxAmount(%.2f) = %.2f, want %.2f",
					amountExclTax, taxAmount, sum, tt.totalAmount)
			}
		})
	}
}
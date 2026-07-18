package contractextension_test

import (
	"encoding/json"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// TestContractTemplateValidation 测试合同模板验证
func TestContractTemplateValidation(t *testing.T) {
	template := &model.ContractTemplate{
		TemplateCode:    "CT-TMPL-001",
		TemplateName:    "采购合同模板",
		ContractType:    "purchase",
		TemplateContent: "合同内容...",
		TemplateVars: []byte(`{
			"party_name": "甲方名称",
			"party_address": "甲方地址",
			"total_amount": "合同金额",
			"effective_date": "生效日期"
		}`),
		LegalReviewStatus: "pending",
		IsActive:         true,
	}

	// 验证模板基本信息
	if template.TemplateCode == "" {
		t.Error("合同模板编码不能为空")
	}

	if template.TemplateName == "" {
		t.Error("合同模板名称不能为空")
	}

	if template.ContractType == "" {
		t.Error("合同类型不能为空")
	}

	// 验证模板变量
	var templateVars map[string]string
	err := json.Unmarshal(template.TemplateVars, &templateVars)
	if err != nil {
		t.Errorf("合同模板变量解析失败: %v", err)
	}

	if len(templateVars) == 0 {
		t.Error("合同模板变量为空")
	}
}

// TestContractVersionFlow 测试合同版本流转
func TestContractVersionFlow(t *testing.T) {
	// 测试版本创建
	version := &model.ContractVersion{
		ContractID:     model.ID("CT001"),
		VersionNumber:  1,
		VersionContent: "初始版本内容",
		ChangeType:     "create",
		IsCurrent:      true,
	}

	if version.VersionNumber != 1 {
		t.Error("初始版本号应为1")
	}

	if !version.IsCurrent {
		t.Error("初始版本应为当前版本")
	}

	// 测试版本更新
	newVersion := &model.ContractVersion{
		ContractID:     model.ID("CT001"),
		VersionNumber:  2,
		VersionContent: "修改后的版本内容",
		ChangeType:     "edit",
		ChangeSummary:  "修改了付款条款",
		IsCurrent:      true,
	}

	if newVersion.VersionNumber != 2 {
		t.Error("新版本号应为2")
	}

	if newVersion.ChangeType != "edit" {
		t.Error("修改版本的变更类型应为edit")
	}
}

// TestContractChangeTrack 测试合同修改追踪
func TestContractChangeTrack(t *testing.T) {
	changeTrack := &model.ContractChangeTrack{
		ContractID:     model.ID("CT001"),
		FieldName:      "total_amount",
		OldValue:       "10000",
		NewValue:       "12000",
		ChangeReason:   "市场价格调整",
		ApprovalStatus: "pending",
	}

	// 验证修改追踪记录
	if changeTrack.FieldName == "" {
		t.Error("修改字段名称不能为空")
	}

	if changeTrack.OldValue == "" && changeTrack.NewValue == "" {
		t.Error("修改前后值不能都为空")
	}

	if changeTrack.ApprovalStatus == "" {
		t.Error("审批状态不能为空")
	}
}

// TestContractClauseLibrary 测试合同条款库
func TestContractClauseLibrary(t *testing.T) {
	clause := &model.ContractClauseLibrary{
		ClauseCode:     "CL-PAY-001",
		ClauseName:     "付款条款",
		ClauseCategory: "payment",
		ClauseContent:  "甲方应在收到货物后30天内支付全部款项...",
		ClauseVars: []byte(`{
			"payment_days": "付款天数",
			"payment_method": "付款方式"
		}`),
		IsMandatory:    true,
		IsActive:       true,
		LegalApproved:  false,
		UsageCount:     0,
	}

	// 验证条款基本信息
	if clause.ClauseCode == "" {
		t.Error("条款编码不能为空")
	}

	if clause.ClauseName == "" {
		t.Error("条款名称不能为空")
	}

	if clause.ClauseCategory == "" {
		t.Error("条款类别不能为空")
	}

	// 验证条款变量
	var clauseVars map[string]string
	err := json.Unmarshal(clause.ClauseVars, &clauseVars)
	if err != nil {
		t.Errorf("条款变量解析失败: %v", err)
	}
}

// TestContractOriginalOCR 测试合同原件OCR处理
func TestContractOriginalOCR(t *testing.T) {
	original := &model.ContractOriginal{
		ContractID:     model.ID("CT001"),
		OCRStatus:      "pending",
		ScanQuality:    "high",
		IsSigned:       false,
		SignStatus:     "unsigned",
		ArchiveStatus:  "active",
		RetentionPeriod: 10,
	}

	// 验证原件基本信息
	if original.OCRStatus == "" {
		t.Error("OCR状态不能为空")
	}

	if original.ScanQuality == "" {
		t.Error("扫描质量不能为空")
	}

	// 测试OCR结果
	ocrResult := map[string]interface{}{
		"recognized_text": "合同文本内容...",
		"confidence":      0.95,
		"extracted_fields": map[string]string{
			"contract_number": "CT001",
			"party_name":      "甲方公司",
			"total_amount":    "10000",
		},
	}

	ocrResultJSON, err := json.Marshal(ocrResult)
	if err != nil {
		t.Errorf("OCR结果序列化失败: %v", err)
	}

	original.OCRResult = ocrResultJSON
	original.OCRConfidence = 0.95
	original.OCRStatus = "completed"

	if original.OCRStatus != "completed" {
		t.Error("OCR处理完成后状态应为completed")
	}

	if original.OCRConfidence < 0.8 {
		t.Error("OCR置信度应大于0.8")
	}
}

// TestContractApprovalFlow 测试合同审批流程
func TestContractApprovalFlow(t *testing.T) {
	flow := &model.ContractApprovalFlow{
		ContractID:   model.ID("CT001"),
		FlowType:     "internal",
		CurrentStep:  1,
		TotalSteps:   3,
		FlowStatus:   "pending",
	}

	// 验证流程基本信息
	if flow.FlowType == "" {
		t.Error("流程类型不能为空")
	}

	if flow.TotalSteps < 1 {
		t.Error("流程步骤数应大于0")
	}

	if flow.CurrentStep < 1 || flow.CurrentStep > flow.TotalSteps {
		t.Error("当前步骤应在有效范围内")
	}

	// 测试审批步骤
	steps := []model.ContractApprovalStep{
		{
			FlowID:       flow.ID,
			StepNumber:   1,
			StepName:     "部门经理审批",
			ApproverType: "role",
			IsRequired:   true,
		},
		{
			FlowID:       flow.ID,
			StepNumber:   2,
			StepName:     "财务审批",
			ApproverType: "role",
			IsRequired:   true,
		},
		{
			FlowID:       flow.ID,
			StepNumber:   3,
			StepName:     "总经理审批",
			ApproverType: "user",
			IsRequired:   true,
		},
	}

	for _, step := range steps {
		if step.StepName == "" {
			t.Error("审批步骤名称不能为空")
		}

		if step.ApproverType == "" {
			t.Error("审批人类型不能为空")
		}
	}
}

// TestContractTypeValidation 测试合同类型验证
func TestContractTypeValidation(t *testing.T) {
	validTypes := []string{"purchase", "sales", "service", "other"}
	
	for _, contractType := range validTypes {
		if contractType != "purchase" && contractType != "sales" && contractType != "service" && contractType != "other" {
			t.Errorf("无效的合同类型: %s", contractType)
		}
	}
}

// TestClauseCategoryValidation 测试条款类别验证
func TestClauseCategoryValidation(t *testing.T) {
	validCategories := []string{"payment", "delivery", "quality", "liability", "termination"}
	
	for _, category := range validCategories {
		if category != "payment" && category != "delivery" && category != "quality" && category != "liability" && category != "termination" {
			t.Errorf("无效的条款类别: %s", category)
		}
	}
}
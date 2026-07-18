package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"gorm.io/gorm"
)

// M5 合同模板相关常量
const (
	// 模板状态
	TemplateStatusDraft      = "draft"
	TemplateStatusActive     = "active"
	TemplateStatusDeprecated = "deprecated"

	// 变量类型
	VarTypeString = "string"
	VarTypeNumber = "number"
	VarTypeDate   = "date"
	VarTypeSelect = "select"
	VarTypeText   = "text"

	// 变量分组
	VarGroupSubject  = "subject"  // 主体
	VarGroupObject   = "object"   // 标的
	VarGroupPrice    = "price"    // 价款
	VarGroupPerform  = "perform"  // 履约
	VarGroupBreach   = "breach"   // 违约
	VarGroupDispute  = "dispute"  // 争议
	VarGroupOther    = "other"    // 其他
)

// TemplateVarInput 模板变量输入
type TemplateVarInput struct {
	VarKey       string `json:"var_key"`
	VarLabel     string `json:"var_label"`
	VarType      string `json:"var_type"`
	VarOptions   []byte `json:"var_options"`
	DefaultValue string `json:"default_value"`
	Required     bool   `json:"required"`
	VarGroup     string `json:"var_group"`
	SortOrder    int    `json:"sort_order"`
}

// ListTemplateVars 列出模板变量
func (s *Service) ListTemplateVars(ctx context.Context, templateID model.ID) ([]model.ContractTemplateVar, error) {
	var vars []model.ContractTemplateVar
	err := s.db.WithContext(ctx).Where("template_id = ?", templateID).
		Order("sort_order ASC, created_at ASC").Find(&vars).Error
	return vars, err
}

// AddTemplateVar 添加模板变量
func (s *Service) AddTemplateVar(ctx context.Context, templateID model.ID, in TemplateVarInput) (*model.ContractTemplateVar, error) {
	if in.VarKey == "" {
		return nil, errors.New("变量键不能为空")
	}
	if in.VarLabel == "" {
		return nil, errors.New("变量显示名不能为空")
	}
	if in.VarType == "" {
		in.VarType = VarTypeString
	}
	if in.VarGroup == "" {
		in.VarGroup = VarGroupOther
	}

	// 验证变量键格式: system.xxx / entity.xxx / custom.xxx
	if !isValidVarKey(in.VarKey) {
		return nil, fmt.Errorf("变量键格式无效，应为 system.xxx / entity.xxx / custom.xxx")
	}

	v := model.ContractTemplateVar{
		ID:           model.NewUUID(),
		TemplateID:   templateID,
		VarKey:       in.VarKey,
		VarLabel:     in.VarLabel,
		VarType:      in.VarType,
		VarOptions:   in.VarOptions,
		DefaultValue: in.DefaultValue,
		Required:     in.Required,
		VarGroup:     in.VarGroup,
		SortOrder:    in.SortOrder,
	}
	if err := s.db.WithContext(ctx).Create(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// DeleteTemplateVar 删除模板变量
func (s *Service) DeleteTemplateVar(ctx context.Context, templateID, varID model.ID) error {
	result := s.db.WithContext(ctx).Where("id = ? AND template_id = ?", varID, templateID).
		Delete(&model.ContractTemplateVar{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// PublishTemplate 发布模板（draft → active）
func (s *Service) PublishTemplate(ctx context.Context, templateID model.ID) (*model.ContractTemplate, error) {
	var tpl model.ContractTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", templateID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if tpl.Status != TemplateStatusDraft {
		return nil, fmt.Errorf("当前状态 %s 不可发布", tpl.Status)
	}
	if err := s.db.WithContext(ctx).Model(&tpl).Update("status", TemplateStatusActive).Error; err != nil {
		return nil, err
	}
	tpl.Status = TemplateStatusActive
	return &tpl, nil
}

// DeprecateTemplate 废弃模板（active → deprecated）
func (s *Service) DeprecateTemplate(ctx context.Context, templateID model.ID) (*model.ContractTemplate, error) {
	var tpl model.ContractTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", templateID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if tpl.Status != TemplateStatusActive {
		return nil, fmt.Errorf("当前状态 %s 不可废弃", tpl.Status)
	}
	if err := s.db.WithContext(ctx).Model(&tpl).Update("status", TemplateStatusDeprecated).Error; err != nil {
		return nil, err
	}
	tpl.Status = TemplateStatusDeprecated
	return &tpl, nil
}

// RenderInput 模板渲染输入
type RenderInput struct {
	TemplateID model.ID              `json:"template_id"`
	Variables  map[string]string     `json:"variables"` // 变量键 → 值
}

// RenderResult 模板渲染结果
type RenderResult struct {
	HTML       string `json:"html"`
	VarCount   int    `json:"var_count"`
	Replaced   int    `json:"replaced"`
	Unresolved []string `json:"unresolved"` // 未解析的变量键
}

// RenderTemplate 渲染合同模板
// 变量系统支持三类变量:
// - system.xxx: 系统变量（自动填充，如 system.company.name）
// - entity.xxx: 实体变量（自动带入，如 entity.supplier.name）
// - custom.xxx: 自定义变量（用户手填）
func (s *Service) RenderTemplate(ctx context.Context, in RenderInput) (*RenderResult, error) {
	var tpl model.ContractTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", in.TemplateID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 获取模板变量定义
	vars, err := s.ListTemplateVars(ctx, in.TemplateID)
	if err != nil {
		return nil, err
	}

	// 合并变量: 用户输入 > 默认值 > 系统变量
	resolved := make(map[string]string)
	for _, v := range vars {
		if val, ok := in.Variables[v.VarKey]; ok && val != "" {
			resolved[v.VarKey] = val
		} else if v.DefaultValue != "" {
			resolved[v.VarKey] = v.DefaultValue
		} else if strings.HasPrefix(v.VarKey, "system.") {
			// 系统变量自动填充
			resolved[v.VarKey] = getSystemVar(v.VarKey)
		}
	}

	// 渲染 HTML
	bodyHTML := tpl.BodyHTML
	if bodyHTML == "" {
		bodyHTML = tpl.TemplateContent
	}

	replaced := 0
	unresolved := []string{}

	// 替换 {{var.key}} 格式的变量
	// 支持 {{system.company.name}}、{{entity.supplier.name}}、{{custom.project_name}}
	re := regexp.MustCompile(`\{\{([^}]+)\}\}`)
	rendered := re.ReplaceAllStringFunc(bodyHTML, func(match string) string {
		key := strings.TrimSpace(strings.Trim(match, "{}"))
		if val, ok := resolved[key]; ok {
			replaced++
			return val
		}
		unresolved = append(unresolved, key)
		return match
	})

	return &RenderResult{
		HTML:       rendered,
		VarCount:   len(vars),
		Replaced:   replaced,
		Unresolved: unresolved,
	}, nil
}

// CreateFromTemplate 从模板创建合同
func (s *Service) CreateFromTemplate(ctx context.Context, templateID model.ID, variables map[string]string, userID model.ID) (*model.Contract, error) {
	// 渲染模板
	renderResult, err := s.RenderTemplate(ctx, RenderInput{
		TemplateID: templateID,
		Variables:  variables,
	})
	if err != nil {
		return nil, err
	}

	// 获取模板
	var tpl model.ContractTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", templateID).Error; err != nil {
		return nil, err
	}

	// 生成合同编号（使用统一编号生成器，与 Create 方法一致）
	contractNo, err := s.generateContractNo(ctx, tpl.ContractType)
	if err != nil {
		return nil, err
	}

	// 创建合同
	contract := model.Contract{
		ID:              model.NewUUID(),
		ContractNo:      contractNo,
		Title:           tpl.TemplateName,
		ContractType:    tpl.ContractType,
		CorrelationID:   model.NewUUID(),
		Status:          "draft",
		Currency:        "CNY",
		TemplateID:      &templateID,
		TemplateVersion: &tpl.Version,
		BodyHTML:        renderResult.HTML,
		SignMethod:      SignMethodElectronicReliable,
		ArchiveStatus:   "active",
		Version:         1,
		CreatedBy:       &userID,
	}

	if err := s.db.WithContext(ctx).Create(&contract).Error; err != nil {
		return nil, err
	}

	return &contract, nil
}

// isValidVarKey 验证变量键格式
func isValidVarKey(key string) bool {
	prefixes := []string{"system.", "entity.", "custom."}
	for _, p := range prefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

// getSystemVar 获取系统变量值
func getSystemVar(key string) string {
	now := time.Now()
	switch key {
	case "system.company.name":
		return "本公司"
	case "system.company.tax_no":
		return ""
	case "system.date.today":
		return now.Format("2006-01-02")
	case "system.date.year":
		return fmt.Sprintf("%d", now.Year())
	case "system.date.month":
		return fmt.Sprintf("%d", now.Month())
	case "system.datetime.now":
		return now.Format("2006-01-02 15:04:05")
	default:
		return ""
	}
}

// generateContractNo 生成合同编号（使用统一的 docno.Contract，与 Create 方法保持一致）
func (s *Service) generateContractNo(ctx context.Context, contractType string) (string, error) {
	return docno.Contract(ctx, s.db, contractType)
}

// UpdateTemplateVars 批量更新模板变量（替换）
func (s *Service) UpdateTemplateVars(ctx context.Context, templateID model.ID, inputs []TemplateVarInput) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 删除旧变量
		if err := tx.Where("template_id = ?", templateID).
			Delete(&model.ContractTemplateVar{}).Error; err != nil {
			return err
		}
		// 创建新变量
		for _, in := range inputs {
			if !isValidVarKey(in.VarKey) {
				continue
			}
			v := model.ContractTemplateVar{
				ID:           model.NewUUID(),
				TemplateID:   templateID,
				VarKey:       in.VarKey,
				VarLabel:     in.VarLabel,
				VarType:      in.VarType,
				VarOptions:   in.VarOptions,
				DefaultValue: in.DefaultValue,
				Required:     in.Required,
				VarGroup:     in.VarGroup,
				SortOrder:    in.SortOrder,
			}
			if err := tx.Create(&v).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetTemplateWithVars 获取模板（含变量）
func (s *Service) GetTemplateWithVars(ctx context.Context, templateID model.ID) (*model.ContractTemplate, error) {
	var tpl model.ContractTemplate
	err := s.db.WithContext(ctx).Preload("Vars").First(&tpl, "id = ?", templateID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &tpl, nil
}

// ListActiveTemplates 列出活跃模板
func (s *Service) ListActiveTemplates(ctx context.Context, contractType string) ([]model.ContractTemplate, error) {
	dbq := s.db.WithContext(ctx).Where("status = ?", TemplateStatusActive)
	if contractType != "" {
		dbq = dbq.Where("contract_type = ?", contractType)
	}
	var templates []model.ContractTemplate
	err := dbq.Order("is_default DESC, updated_at DESC").Find(&templates).Error
	return templates, err
}

// ParseVarOptionsJSON 解析变量选项 JSON
func ParseVarOptionsJSON(jsonStr string) ([]byte, error) {
	if jsonStr == "" {
		return nil, nil
	}
	var v interface{}
	if err := json.Unmarshal([]byte(jsonStr), &v); err != nil {
		return nil, fmt.Errorf("变量选项 JSON 格式无效: %w", err)
	}
	return []byte(jsonStr), nil
}

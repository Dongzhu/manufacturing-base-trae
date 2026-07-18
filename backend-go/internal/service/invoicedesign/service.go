package invoicedesign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrTemplateNotFound = errors.New("模板不存在")
var ErrDesignNotFound = errors.New("设计不存在")
var ErrInvalidTemplateType = errors.New("无效的模板类型")
var ErrComplianceCheckFailed = errors.New("合规检查失败")

type Service struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewService(db *gorm.DB, c *cache.Cache) *Service {
	return &Service{db: db, cache: c}
}

// TemplateService 模板管理服务
type TemplateService struct {
	*Service
}

func NewTemplateService(db *gorm.DB, c *cache.Cache) *TemplateService {
	return &TemplateService{Service: NewService(db, c)}
}

// ListTemplates 获取发票模板列表
func (s *TemplateService) ListTemplates(ctx context.Context, q query.Page) (*query.Result[model.InvoiceTemplate], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.InvoiceTemplate{})

	if q.Status != "" {
		dbq = dbq.Where("is_active = ?", q.Status == "active")
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("template_code LIKE ? OR template_name LIKE ?", like, like)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.InvoiceTemplate
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &query.Result[model.InvoiceTemplate]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetTemplate 获取单个发票模板
func (s *TemplateService) GetTemplate(ctx context.Context, id model.ID) (*model.InvoiceTemplate, error) {
	var template model.InvoiceTemplate
	err := s.db.WithContext(ctx).First(&template, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, err
	}
	return &template, nil
}

// CreateTemplate 创建发票模板
func (s *TemplateService) CreateTemplate(ctx context.Context, input CreateTemplateInput) (*model.InvoiceTemplate, error) {
	// 验证模板类型
	if !isValidTemplateType(input.TemplateType) {
		return nil, ErrInvalidTemplateType
	}

	templateNo, err := docno.Sequential(ctx, s.db, "INV_TMPL", &model.InvoiceTemplate{}, "id")
	if err != nil {
		return nil, err
	}

	template := model.InvoiceTemplate{
		ID:             model.ID(templateNo),
		TemplateCode:   input.TemplateCode,
		TemplateName:   input.TemplateName,
		TemplateType:   input.TemplateType,
		CountryCode:    input.CountryCode,
		TemplateSchema: input.TemplateSchema,
		LayoutConfig:   input.LayoutConfig,
		IsActive:       true,
		IsDefault:      input.IsDefault,
		Version:        1,
		CreatedBy:      input.CreatedBy,
		Remark:         input.Remark,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&template).Error; err != nil {
		return nil, err
	}

	return &template, nil
}

// UpdateTemplate 更新发票模板
func (s *TemplateService) UpdateTemplate(ctx context.Context, id model.ID, input UpdateTemplateInput) (*model.InvoiceTemplate, error) {
	template, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.TemplateName != nil {
		template.TemplateName = *input.TemplateName
	}
	if input.TemplateSchema != nil {
		template.TemplateSchema = input.TemplateSchema
	}
	if input.LayoutConfig != nil {
		template.LayoutConfig = input.LayoutConfig
	}
	if input.IsActive != nil {
		template.IsActive = *input.IsActive
	}
	if input.IsDefault != nil {
		template.IsDefault = *input.IsDefault
	}
	if input.Remark != nil {
		template.Remark = *input.Remark
	}

	template.Version++
	template.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&template).Error; err != nil {
		return nil, err
	}

	return template, nil
}

// DeleteTemplate 删除发票模板
func (s *TemplateService) DeleteTemplate(ctx context.Context, id model.ID) error {
	result := s.db.WithContext(ctx).Delete(&model.InvoiceTemplate{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrTemplateNotFound
	}
	return nil
}

// DesignService 设计管理服务
type DesignService struct {
	*Service
	templateSvc *TemplateService
}

func NewDesignService(db *gorm.DB, c *cache.Cache, templateSvc *TemplateService) *DesignService {
	return &DesignService{Service: NewService(db, c), templateSvc: templateSvc}
}

// ListDesigns 获取发票设计列表
func (s *DesignService) ListDesigns(ctx context.Context, q ListDesignQuery) (*query.Result[model.InvoiceDesign], error) {
	query.NormalizePage(&q.Page)
	dbq := s.db.WithContext(ctx).Model(&model.InvoiceDesign{}).Preload("Template")

	if q.TemplateID != "" {
		dbq = dbq.Where("template_id = ?", q.TemplateID)
	}
	if q.InvoiceID != "" {
		dbq = dbq.Where("invoice_id = ?", q.InvoiceID)
	}
	if q.DesignStatus != "" {
		dbq = dbq.Where("design_status = ?", q.DesignStatus)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.InvoiceDesign
	offset := (q.Page.Page - 1) * q.Page.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.Page.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &query.Result[model.InvoiceDesign]{Items: items, Total: total, Page: q.Page.Page, PageSize: q.Page.PageSize}, nil
}

// GetDesign 获取单个发票设计
func (s *DesignService) GetDesign(ctx context.Context, id model.ID) (*model.InvoiceDesign, error) {
	var design model.InvoiceDesign
	err := s.db.WithContext(ctx).Preload("Template").Preload("Invoice").First(&design, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDesignNotFound
		}
		return nil, err
	}
	return &design, nil
}

// CreateDesign 创建发票设计
func (s *DesignService) CreateDesign(ctx context.Context, input CreateDesignInput) (*model.InvoiceDesign, error) {
	// 验证模板是否存在
	template, err := s.templateSvc.GetTemplate(ctx, input.TemplateID)
	if err != nil {
		return nil, err
	}

	// 执行合规检查
	if err := s.performComplianceCheck(ctx, template, input.DesignData); err != nil {
		return nil, err
	}

	designNo, err := docno.Sequential(ctx, s.db, "INV_DESG", &model.InvoiceDesign{}, "id")
	if err != nil {
		return nil, err
	}

	design := model.InvoiceDesign{
		ID:           model.ID(designNo),
		DesignNo:     designNo,
		TemplateID:   input.TemplateID,
		InvoiceID:    input.InvoiceID,
		DesignData:   input.DesignData,
		DesignStatus: "draft",
		Version:      1,
		CreatedBy:    input.CreatedBy,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&design).Error; err != nil {
		return nil, err
	}

	return &design, nil
}

// UpdateDesign 更新发票设计
func (s *DesignService) UpdateDesign(ctx context.Context, id model.ID, input UpdateDesignInput) (*model.InvoiceDesign, error) {
	design, err := s.GetDesign(ctx, id)
	if err != nil {
		return nil, err
	}

	if design.DesignStatus != "draft" {
		return nil, errors.New("只能编辑草稿状态的设计")
	}

	if input.DesignData != nil {
		// 验证模板是否存在
		template, err := s.templateSvc.GetTemplate(ctx, design.TemplateID)
		if err != nil {
			return nil, err
		}

		// 执行合规检查
		if err := s.performComplianceCheck(ctx, template, input.DesignData); err != nil {
			return nil, err
		}

		design.DesignData = input.DesignData
	}

	design.Version++
	design.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&design).Error; err != nil {
		return nil, err
	}

	return design, nil
}

// ApproveDesign 审批发票设计
func (s *DesignService) ApproveDesign(ctx context.Context, id model.ID, approvedBy model.ID) (*model.InvoiceDesign, error) {
	design, err := s.GetDesign(ctx, id)
	if err != nil {
		return nil, err
	}

	if design.DesignStatus != "draft" {
		return nil, errors.New("只能审批草稿状态的设计")
	}

	now := time.Now()
	design.DesignStatus = "approved"
	design.ApprovedBy = &approvedBy
	design.ApprovedAt = &now
	design.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&design).Error; err != nil {
		return nil, err
	}

	return design, nil
}

// ArchiveDesign 归档发票设计
func (s *DesignService) ArchiveDesign(ctx context.Context, id model.ID) (*model.InvoiceDesign, error) {
	design, err := s.GetDesign(ctx, id)
	if err != nil {
		return nil, err
	}

	if design.DesignStatus != "approved" {
		return nil, errors.New("只能归档已审批的设计")
	}

	design.DesignStatus = "archived"
	design.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&design).Error; err != nil {
		return nil, err
	}

	return design, nil
}

// DeleteDesign 删除发票设计
func (s *DesignService) DeleteDesign(ctx context.Context, id model.ID) error {
	design, err := s.GetDesign(ctx, id)
	if err != nil {
		return err
	}

	if design.DesignStatus != "draft" {
		return errors.New("只能删除草稿状态的设计")
	}

	result := s.db.WithContext(ctx).Delete(&model.InvoiceDesign{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// performComplianceCheck 执行合规检查
func (s *DesignService) performComplianceCheck(ctx context.Context, template *model.InvoiceTemplate, designData []byte) error {
	// 解析模板schema
	var templateSchema map[string]interface{}
	if err := json.Unmarshal(template.TemplateSchema, &templateSchema); err != nil {
		return err
	}

	// 解析设计数据
	var designDataMap map[string]interface{}
	if err := json.Unmarshal(designData, &designDataMap); err != nil {
		return err
	}

	// 检查必填字段
	if requiredFields, ok := templateSchema["required_fields"].([]interface{}); ok {
		for _, field := range requiredFields {
			fieldName := fmt.Sprintf("%v", field)
			if _, exists := designDataMap[fieldName]; !exists {
				return fmt.Errorf("缺少必填字段: %s", fieldName)
			}
		}
	}

	// 根据模板类型执行特定检查
	switch template.TemplateType {
	case "china_vat_normal", "china_vat_special":
		return s.checkChinaVATCompliance(ctx, template, designDataMap)
	case "foreign":
		return s.checkForeignInvoiceCompliance(ctx, template, designDataMap)
	}

	return nil
}

// checkChinaVATCompliance 检查中国增值税发票合规性
func (s *DesignService) checkChinaVATCompliance(ctx context.Context, template *model.InvoiceTemplate, designData map[string]interface{}) error {
	// 检查发票抬头
	if _, ok := designData["buyer_name"]; !ok {
		return errors.New("缺少购买方名称")
	}
	if _, ok := designData["seller_name"]; !ok {
		return errors.New("缺少销售方名称")
	}

	// 检查税号
	if _, ok := designData["buyer_tax_id"]; !ok {
		return errors.New("缺少购买方税号")
	}
	if _, ok := designData["seller_tax_id"]; !ok {
		return errors.New("缺少销售方税号")
	}

	// 检查金额和税额
	if _, ok := designData["total_amount"]; !ok {
		return errors.New("缺少合计金额")
	}
	if _, ok := designData["tax_amount"]; !ok {
		return errors.New("缺少税额")
	}

	// 记录合规检查结果
	checkRecord := model.InvoiceComplianceCheck{
		InvoiceID:   model.ID(fmt.Sprintf("%v", designData["invoice_id"])),
		CheckType:   "vat_format",
		CheckResult: "pass",
		CheckedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&checkRecord).Error; err != nil {
		return err
	}

	return nil
}

// checkForeignInvoiceCompliance 检查外国发票合规性
func (s *DesignService) checkForeignInvoiceCompliance(ctx context.Context, template *model.InvoiceTemplate, designData map[string]interface{}) error {
	// 根据国家代码执行特定检查
	// 这里可以根据不同国家的发票规范进行定制化检查
	return nil
}

// 辅助函数和类型定义
func isValidTemplateType(templateType string) bool {
	validTypes := []string{"china_vat_normal", "china_vat_special", "foreign"}
	for _, t := range validTypes {
		if t == templateType {
			return true
		}
	}
	return false
}

type CreateTemplateInput struct {
	TemplateCode   string
	TemplateName   string
	TemplateType   string
	CountryCode    string
	TemplateSchema []byte
	LayoutConfig   []byte
	IsDefault      bool
	CreatedBy      *model.ID
	Remark         string
}

type UpdateTemplateInput struct {
	TemplateName   *string
	TemplateSchema []byte
	LayoutConfig   []byte
	IsActive       *bool
	IsDefault      *bool
	Remark         *string
}

type CreateDesignInput struct {
	TemplateID model.ID
	InvoiceID  *model.ID
	DesignData []byte
	CreatedBy  *model.ID
}

type UpdateDesignInput struct {
	DesignData []byte
}

type ListDesignQuery struct {
	query.Page
	TemplateID   string
	InvoiceID    string
	DesignStatus string
}

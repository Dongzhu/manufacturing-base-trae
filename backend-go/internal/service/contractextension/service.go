package contractextension

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/storage"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrTemplateNotFound = errors.New("模板不存在")
var ErrVersionNotFound = errors.New("版本不存在")
var ErrClauseNotFound = errors.New("条款不存在")
var ErrFlowNotFound = errors.New("流程不存在")
var ErrOriginalNotFound = errors.New("原件不存在")

type Service struct {
	db          *gorm.DB
	cache       *cache.Cache
	contractSvc *contractsvc.Service
}

func NewService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *Service {
	return &Service{db: db, cache: c, contractSvc: contractSvc}
}

// TemplateService 合同模板管理服务
type TemplateService struct {
	*Service
}

func NewTemplateService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *TemplateService {
	return &TemplateService{Service: NewService(db, c, contractSvc)}
}

// ListTemplates 获取合同模板列表
func (s *TemplateService) ListTemplates(ctx context.Context, q query.Page) (*query.Result[model.ContractTemplate], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.ContractTemplate{})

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

	var items []model.ContractTemplate
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &query.Result[model.ContractTemplate]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetTemplate 获取单个合同模板
func (s *TemplateService) GetTemplate(ctx context.Context, id model.ID) (*model.ContractTemplate, error) {
	var template model.ContractTemplate
	err := s.db.WithContext(ctx).First(&template, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, err
	}
	return &template, nil
}

// CreateTemplate 创建合同模板
func (s *TemplateService) CreateTemplate(ctx context.Context, input CreateTemplateInput) (*model.ContractTemplate, error) {
	templateNo, err := docno.Sequential(ctx, s.db, "CT_TMPL", &model.ContractTemplate{}, "id")
	if err != nil {
		return nil, err
	}

	template := model.ContractTemplate{
		ID:                model.ID(templateNo),
		TemplateCode:      input.TemplateCode,
		TemplateName:      input.TemplateName,
		ContractType:      input.ContractType,
		TemplateContent:   input.TemplateContent,
		TemplateVars:      input.TemplateVars,
		ClauseLibrary:     input.ClauseLibrary,
		IsActive:          true,
		IsDefault:         input.IsDefault,
		Version:           1,
		CreatedBy:         input.CreatedBy,
		Remark:            input.Remark,
		LegalReviewStatus: "pending",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&template).Error; err != nil {
		return nil, err
	}

	return &template, nil
}

// UpdateTemplate 更新合同模板
func (s *TemplateService) UpdateTemplate(ctx context.Context, id model.ID, input UpdateTemplateInput) (*model.ContractTemplate, error) {
	template, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.TemplateName != nil {
		template.TemplateName = *input.TemplateName
	}
	if input.TemplateContent != nil {
		template.TemplateContent = *input.TemplateContent
	}
	if input.TemplateVars != nil {
		template.TemplateVars = input.TemplateVars
	}
	if input.ClauseLibrary != nil {
		template.ClauseLibrary = input.ClauseLibrary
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
	template.LegalReviewStatus = "pending" // 更新后需要重新审核

	if err := s.db.WithContext(ctx).Save(&template).Error; err != nil {
		return nil, err
	}

	return template, nil
}

// ApproveTemplate 审批合同模板（法务审核）
func (s *TemplateService) ApproveTemplate(ctx context.Context, id model.ID, approvedBy model.ID, status string) (*model.ContractTemplate, error) {
	template, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	template.LegalReviewStatus = status
	template.LegalReviewBy = &approvedBy
	template.LegalReviewAt = &now
	template.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&template).Error; err != nil {
		return nil, err
	}

	return template, nil
}

// DeleteTemplate 删除合同模板
func (s *TemplateService) DeleteTemplate(ctx context.Context, id model.ID) error {
	result := s.db.WithContext(ctx).Delete(&model.ContractTemplate{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrTemplateNotFound
	}
	return nil
}

// GenerateContractFromTemplate 从模板生成合同
func (s *TemplateService) GenerateContractFromTemplate(ctx context.Context, templateID model.ID, input GenerateContractInput) (*model.Contract, error) {
	template, err := s.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, err
	}

	if template.LegalReviewStatus != "approved" {
		return nil, errors.New("只能使用已审核通过的模板")
	}

	// 替换模板变量
	content := template.TemplateContent
	if template.TemplateVars != nil {
		var vars map[string]string
		if err := json.Unmarshal(template.TemplateVars, &vars); err == nil {
			for key := range vars {
				if input.Variables != nil {
					if replacement, exists := input.Variables[key]; exists {
						content = replaceVariable(content, key, replacement)
					}
				}
			}
		}
	}

	// 创建合同
	contractInput := contractsvc.CreateInput{
		Title:         input.Title,
		ContractType:  template.ContractType,
		Stage:         input.Stage,
		ReferenceType: input.ReferenceType,
		ReferenceID:   input.ReferenceID,
		PartyType:     input.PartyType,
		PartyID:       input.PartyID,
		MaterialID:    input.MaterialID,
		CorrelationID: input.CorrelationID,
		ProjectID:     input.ProjectID,
		BatchID:       input.BatchID,
		TotalAmount:   input.TotalAmount,
		Currency:      input.Currency,
		EffectiveDate: input.EffectiveDate,
		ExpiryDate:    input.ExpiryDate,
		Remark:        input.Remark,
		UserID:        input.CreatedBy,
	}

	contractResp, err := s.contractSvc.Create(ctx, contractInput)
	if err != nil {
		return nil, err
	}

	// 创建初始版本记录
	version := model.ContractVersion{
		ID:             model.ID(fmt.Sprintf("%s-V%d", contractResp.ID, 1)),
		ContractID:     contractResp.ID,
		VersionNumber:  1,
		VersionContent: content,
		ChangeSummary:  "从模板生成",
		ChangeType:     "create",
		ChangedBy:      input.CreatedBy,
		ChangedAt:      time.Now(),
		IsCurrent:      true,
	}

	if err := s.db.WithContext(ctx).Create(&version).Error; err != nil {
		return nil, err
	}

	return &contractResp.Contract, nil
}

// VersionService 合同版本管理服务
type VersionService struct {
	*Service
}

func NewVersionService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *VersionService {
	return &VersionService{Service: NewService(db, c, contractSvc)}
}

// ListVersions 获取合同版本历史
func (s *VersionService) ListVersions(ctx context.Context, contractID model.ID) ([]model.ContractVersion, error) {
	var versions []model.ContractVersion
	err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).Order("version_number DESC").Find(&versions).Error
	if err != nil {
		return nil, err
	}
	return versions, nil
}

// GetCurrentVersion 获取当前版本
func (s *VersionService) GetCurrentVersion(ctx context.Context, contractID model.ID) (*model.ContractVersion, error) {
	var version model.ContractVersion
	err := s.db.WithContext(ctx).Where("contract_id = ? AND is_current = ?", contractID, true).First(&version).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVersionNotFound
		}
		return nil, err
	}
	return &version, nil
}

// CreateVersion 创建新版本（修改合同内容）
func (s *VersionService) CreateVersion(ctx context.Context, contractID model.ID, input CreateVersionInput) (*model.ContractVersion, error) {
	// 获取当前版本
	currentVersion, err := s.GetCurrentVersion(ctx, contractID)
	if err != nil {
		return nil, err
	}

	// 标记旧版本为非当前版本
	currentVersion.IsCurrent = false
	if err := s.db.WithContext(ctx).Save(&currentVersion).Error; err != nil {
		return nil, err
	}

	// 创建新版本
	newVersionNumber := currentVersion.VersionNumber + 1
	newVersion := model.ContractVersion{
		ID:             model.ID(fmt.Sprintf("%s-V%d", contractID, newVersionNumber)),
		ContractID:     contractID,
		VersionNumber:  newVersionNumber,
		VersionContent: input.VersionContent,
		ChangeSummary:  input.ChangeSummary,
		ChangeType:     "edit",
		ChangedBy:      input.ChangedBy,
		ChangedAt:      time.Now(),
		IsCurrent:      true,
		Metadata:       input.Metadata,
	}

	if err := s.db.WithContext(ctx).Create(&newVersion).Error; err != nil {
		return nil, err
	}

	// 记录修改追踪
	if input.Changes != nil {
		for i, change := range input.Changes {
			track := model.ContractChangeTrack{
				ID:             model.ID(fmt.Sprintf("%s-CT-%d-%d", contractID, time.Now().UnixNano(), i)),
				ContractID:     contractID,
				VersionID:      &newVersion.ID,
				FieldName:      change.FieldName,
				OldValue:       change.OldValue,
				NewValue:       change.NewValue,
				ChangeReason:   change.ChangeReason,
				ChangedBy:      input.ChangedBy,
				ChangedAt:      time.Now(),
				ApprovalStatus: "pending",
			}
			if err := s.db.WithContext(ctx).Create(&track).Error; err != nil {
				return nil, err
			}
		}
	}

	return &newVersion, nil
}

// ClauseService 合同条款库服务
type ClauseService struct {
	*Service
}

func NewClauseService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *ClauseService {
	return &ClauseService{Service: NewService(db, c, contractSvc)}
}

// ListClauses 获取条款列表
func (s *ClauseService) ListClauses(ctx context.Context, q ListClauseQuery) (*query.Result[model.ContractClauseLibrary], error) {
	query.NormalizePage(&q.Page)
	dbq := s.db.WithContext(ctx).Model(&model.ContractClauseLibrary{})

	if q.ClauseCategory != "" {
		dbq = dbq.Where("clause_category = ?", q.ClauseCategory)
	}
	if q.IsActive != nil {
		dbq = dbq.Where("is_active = ?", *q.IsActive)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("clause_code LIKE ? OR clause_name LIKE ?", like, like)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.ContractClauseLibrary
	offset := (q.Page.Page - 1) * q.Page.PageSize
	if err := dbq.Order("usage_count DESC, created_at DESC").Offset(offset).Limit(q.Page.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &query.Result[model.ContractClauseLibrary]{Items: items, Total: total, Page: q.Page.Page, PageSize: q.Page.PageSize}, nil
}

// GetClause 获取单个条款
func (s *ClauseService) GetClause(ctx context.Context, id model.ID) (*model.ContractClauseLibrary, error) {
	var clause model.ContractClauseLibrary
	err := s.db.WithContext(ctx).First(&clause, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClauseNotFound
		}
		return nil, err
	}
	return &clause, nil
}

// CreateClause 创建条款
func (s *ClauseService) CreateClause(ctx context.Context, input CreateClauseInput) (*model.ContractClauseLibrary, error) {
	clause := model.ContractClauseLibrary{
		ID:             model.ID(fmt.Sprintf("CL-%d", time.Now().UnixNano())),
		ClauseCode:     input.ClauseCode,
		ClauseName:     input.ClauseName,
		ClauseCategory: input.ClauseCategory,
		ClauseContent:  input.ClauseContent,
		ClauseVars:     input.ClauseVars,
		IsMandatory:    input.IsMandatory,
		IsActive:       true,
		LegalApproved:  false,
		CreatedBy:      input.CreatedBy,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		UsageCount:     0,
	}

	if err := s.db.WithContext(ctx).Create(&clause).Error; err != nil {
		return nil, err
	}

	return &clause, nil
}

// UpdateClause 更新条款
func (s *ClauseService) UpdateClause(ctx context.Context, id model.ID, input UpdateClauseInput) (*model.ContractClauseLibrary, error) {
	clause, err := s.GetClause(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.ClauseName != nil {
		clause.ClauseName = *input.ClauseName
	}
	if input.ClauseContent != nil {
		clause.ClauseContent = *input.ClauseContent
	}
	if input.ClauseVars != nil {
		clause.ClauseVars = input.ClauseVars
	}
	if input.IsMandatory != nil {
		clause.IsMandatory = *input.IsMandatory
	}
	if input.IsActive != nil {
		clause.IsActive = *input.IsActive
	}

	clause.UpdatedAt = time.Now()
	clause.LegalApproved = false // 更新后需要重新审核

	if err := s.db.WithContext(ctx).Save(&clause).Error; err != nil {
		return nil, err
	}

	return clause, nil
}

// ApproveClause 审批条款
func (s *ClauseService) ApproveClause(ctx context.Context, id model.ID, approvedBy model.ID) (*model.ContractClauseLibrary, error) {
	clause, err := s.GetClause(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	clause.LegalApproved = true
	clause.ApprovedBy = &approvedBy
	clause.ApprovedAt = &now
	clause.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&clause).Error; err != nil {
		return nil, err
	}

	return clause, nil
}

// IncrementUsageCount 增加条款使用次数
func (s *ClauseService) IncrementUsageCount(ctx context.Context, id model.ID) error {
	return s.db.WithContext(ctx).Model(&model.ContractClauseLibrary{}).
		Where("id = ?", id).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error
}

// OriginalService 合同原件处理服务
type OriginalService struct {
	*Service
	ocrSvc  *ocr.Service    // OCR 识别服务
	storage storage.Backend // 文件存储后端（用于读取原件内容）
}

func NewOriginalService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *OriginalService {
	return &OriginalService{Service: NewService(db, c, contractSvc)}
}

// SetOCRService 注入 OCR 服务
func (s *OriginalService) SetOCRService(ocrSvc *ocr.Service) {
	s.ocrSvc = ocrSvc
}

// SetStorageBackend 注入存储后端
func (s *OriginalService) SetStorageBackend(b storage.Backend) {
	s.storage = b
}

// ListOriginals 获取原件列表
func (s *OriginalService) ListOriginals(ctx context.Context, contractID model.ID) ([]model.ContractOriginal, error) {
	var originals []model.ContractOriginal
	err := s.db.WithContext(ctx).Preload("OriginalFile").Where("contract_id = ?", contractID).Find(&originals).Error
	if err != nil {
		return nil, err
	}
	return originals, nil
}

// GetOriginal 获取单个原件
func (s *OriginalService) GetOriginal(ctx context.Context, id model.ID) (*model.ContractOriginal, error) {
	var original model.ContractOriginal
	err := s.db.WithContext(ctx).Preload("OriginalFile").First(&original, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOriginalNotFound
		}
		return nil, err
	}
	return &original, nil
}

// CreateOriginal 创建原件记录
func (s *OriginalService) CreateOriginal(ctx context.Context, input CreateOriginalInput) (*model.ContractOriginal, error) {
	original := model.ContractOriginal{
		ID:              model.ID(fmt.Sprintf("OR-%d", time.Now().UnixNano())),
		ContractID:      input.ContractID,
		OriginalFileID:  input.OriginalFileID,
		OCRStatus:       "pending",
		ScanQuality:     input.ScanQuality,
		IsSigned:        input.IsSigned,
		SignStatus:      input.SignStatus,
		ArchiveStatus:   "active",
		ArchiveLocation: input.ArchiveLocation,
		RetentionPeriod: input.RetentionPeriod,
		CreatedBy:       input.CreatedBy,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&original).Error; err != nil {
		return nil, err
	}

	// 异步启动OCR处理
	go s.processOCR(context.Background(), original.ID)

	return &original, nil
}

// ProcessOCR 处理OCR识别
func (s *OriginalService) processOCR(ctx context.Context, originalID model.ID) {
	// 更新状态为处理中
	s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Update("ocr_status", "processing")

	// 加载原件记录以获取文件信息
	var original model.ContractOriginal
	if err := s.db.WithContext(ctx).Preload("OriginalFile").First(&original, "id = ?", originalID).Error; err != nil {
		s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
			"ocr_status": "failed",
			"updated_at": time.Now(),
		})
		return
	}

	// 如果 OCR 服务或存储后端未注入，回退到 Mock
	if s.ocrSvc == nil || s.storage == nil || original.OriginalFile == nil {
		s.mockOCR(originalID)
		return
	}

	// 从存储后端读取原件文件内容
	reader, err := s.storage.Open(original.OriginalFile.StoragePath)
	if err != nil {
		s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
			"ocr_status": "failed",
			"updated_at": time.Now(),
		})
		return
	}
	defer reader.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
			"ocr_status": "failed",
			"updated_at": time.Now(),
		})
		return
	}

	// 调用 OCR 服务识别
	result, err := s.ocrSvc.Extract(original.OriginalFile.OriginalName, original.OriginalFile.MimeType, buf.Bytes())
	if err != nil {
		s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
			"ocr_status": "failed",
			"updated_at": time.Now(),
		})
		return
	}

	// 结构化 OCR 结果
	ocrResult := map[string]interface{}{
		"recognized_text": result.RawText,
		"confidence":      result.Confidence,
		"source_format":   result.SourceFormat,
		"layout_hints":    result.LayoutHints,
	}
	resultJSON, _ := json.Marshal(ocrResult)

	s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
		"ocr_status":     "completed",
		"ocr_result":     resultJSON,
		"ocr_confidence": result.Confidence,
		"updated_at":     time.Now(),
	})
}

// mockOCR Mock OCR 处理（OCR 服务或存储后端未注入时使用）
func (s *OriginalService) mockOCR(originalID model.ID) {
	ocrResult := map[string]interface{}{
		"recognized_text": "合同文本内容...",
		"confidence":      0.95,
	}
	resultJSON, _ := json.Marshal(ocrResult)
	s.db.Model(&model.ContractOriginal{}).Where("id = ?", originalID).Updates(map[string]interface{}{
		"ocr_status":     "completed",
		"ocr_result":     resultJSON,
		"ocr_confidence": 0.95,
		"updated_at":     time.Now(),
	})
}

// ArchiveOriginal 归档原件
func (s *OriginalService) ArchiveOriginal(ctx context.Context, id model.ID, archivedBy model.ID, archiveLocation string) (*model.ContractOriginal, error) {
	original, err := s.GetOriginal(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	original.ArchiveStatus = "archived"
	original.ArchiveLocation = archiveLocation
	original.ArchivedBy = &archivedBy
	original.ArchivedAt = &now
	original.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&original).Error; err != nil {
		return nil, err
	}

	return original, nil
}

// ApprovalFlowService 合同审批流程服务
type ApprovalFlowService struct {
	*Service
}

func NewApprovalFlowService(db *gorm.DB, c *cache.Cache, contractSvc *contractsvc.Service) *ApprovalFlowService {
	return &ApprovalFlowService{Service: NewService(db, c, contractSvc)}
}

// CreateFlow 创建审批流程
func (s *ApprovalFlowService) CreateFlow(ctx context.Context, input CreateFlowInput) (*model.ContractApprovalFlow, error) {
	flow := model.ContractApprovalFlow{
		ID:          model.ID(fmt.Sprintf("AF-%d", time.Now().UnixNano())),
		ContractID:  input.ContractID,
		FlowType:    input.FlowType,
		CurrentStep: 1,
		TotalSteps:  input.TotalSteps,
		FlowStatus:  "pending",
		FlowConfig:  input.FlowConfig,
		CreatedBy:   input.CreatedBy,
		CreatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&flow).Error; err != nil {
		return nil, err
	}

	// 创建审批步骤
	for i, step := range input.Steps {
		approvalStep := model.ContractApprovalStep{
			ID:           model.ID(fmt.Sprintf("AS-%d-%d", time.Now().UnixNano(), i)),
			FlowID:       flow.ID,
			StepNumber:   i + 1,
			StepName:     step.StepName,
			ApproverType: step.ApproverType,
			ApproverID:   step.ApproverID,
			IsRequired:   step.IsRequired,
			Deadline:     step.Deadline,
			CreatedAt:    time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(&approvalStep).Error; err != nil {
			return nil, err
		}
	}

	return &flow, nil
}

// ProcessStep 处理审批步骤
func (s *ApprovalFlowService) ProcessStep(ctx context.Context, flowID model.ID, stepNumber int, input ProcessStepInput) (*model.ContractApprovalFlow, error) {
	var flow model.ContractApprovalFlow
	err := s.db.WithContext(ctx).Preload("Contract").First(&flow, "id = ?", flowID).Error
	if err != nil {
		return nil, ErrFlowNotFound
	}

	if flow.FlowStatus != "pending" && flow.FlowStatus != "processing" {
		return nil, errors.New("流程已结束")
	}

	if flow.CurrentStep != stepNumber {
		return nil, errors.New("只能处理当前步骤")
	}

	// 更新步骤状态
	var step model.ContractApprovalStep
	err = s.db.WithContext(ctx).Where("flow_id = ? AND step_number = ?", flowID, stepNumber).First(&step).Error
	if err != nil {
		return nil, err
	}

	now := time.Now()
	step.ApprovalAction = input.Action
	step.ApprovalComment = input.Comment
	step.ApprovedAt = &now

	if err := s.db.WithContext(ctx).Save(&step).Error; err != nil {
		return nil, err
	}

	// 更新流程状态
	if input.Action == "reject" {
		flow.FlowStatus = "rejected"
		flow.CompletedAt = &now
	} else {
		flow.CurrentStep++
		if flow.CurrentStep > flow.TotalSteps {
			flow.FlowStatus = "completed"
			flow.CompletedAt = &now
		} else {
			flow.FlowStatus = "processing"
		}
	}

	if err := s.db.WithContext(ctx).Save(&flow).Error; err != nil {
		return nil, err
	}

	return &flow, nil
}

// 输入类型定义
type CreateTemplateInput struct {
	TemplateCode    string
	TemplateName    string
	ContractType    string
	TemplateContent string
	TemplateVars    []byte
	ClauseLibrary   []byte
	IsDefault       bool
	CreatedBy       *model.ID
	Remark          string
}

type UpdateTemplateInput struct {
	TemplateName    *string
	TemplateContent *string
	TemplateVars    []byte
	ClauseLibrary   []byte
	IsActive        *bool
	IsDefault       *bool
	Remark          *string
}

type GenerateContractInput struct {
	Title         string
	Stage         string
	ReferenceType string
	ReferenceID   *model.ID
	PartyType     string
	PartyID       *model.ID
	MaterialID    *model.ID
	CorrelationID model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
	TotalAmount   float64
	Currency      string
	EffectiveDate *time.Time
	ExpiryDate    *time.Time
	Remark        string
	Variables     map[string]string
	CreatedBy     model.ID
}

type CreateVersionInput struct {
	VersionContent string
	ChangeSummary  string
	ChangedBy      model.ID
	Metadata       []byte
	Changes        []ChangeTrackInput
}

type ChangeTrackInput struct {
	FieldName    string
	OldValue     string
	NewValue     string
	ChangeReason string
}

type ListClauseQuery struct {
	query.Page
	ClauseCategory string
	IsActive       *bool
}

type CreateClauseInput struct {
	ClauseCode     string
	ClauseName     string
	ClauseCategory string
	ClauseContent  string
	ClauseVars     []byte
	IsMandatory    bool
	CreatedBy      *model.ID
}

type UpdateClauseInput struct {
	ClauseName    *string
	ClauseContent *string
	ClauseVars    []byte
	IsMandatory   *bool
	IsActive      *bool
}

type CreateOriginalInput struct {
	ContractID      model.ID
	OriginalFileID  *model.ID
	ScanQuality     string
	IsSigned        bool
	SignStatus      string
	ArchiveLocation string
	RetentionPeriod int
	CreatedBy       *model.ID
}

type CreateFlowInput struct {
	ContractID model.ID
	FlowType   string
	TotalSteps int
	FlowConfig []byte
	CreatedBy  *model.ID
	Steps      []CreateStepInput
}

type CreateStepInput struct {
	StepName     string
	ApproverType string
	ApproverID   *model.ID
	IsRequired   bool
	Deadline     *time.Time
}

type ProcessStepInput struct {
	Action  string // approve, reject, delegate
	Comment string
}

// replaceVariable 替换模板中的变量
func replaceVariable(content, key, replacement string) string {
	return replaceAll(content, "{{"+key+"}}", replacement)
}

// replaceAll 替换字符串中所有匹配项
func replaceAll(str, old, new string) string {
	if len(old) == 0 {
		return str
	}
	result := ""
	i := 0
	for {
		j := indexOf(str[i:], old)
		if j == -1 {
			result += str[i:]
			break
		}
		result += str[i:i+j] + new
		i += j + len(old)
	}
	return result
}

// indexOf 返回子字符串第一次出现的位置
func indexOf(str, substr string) int {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

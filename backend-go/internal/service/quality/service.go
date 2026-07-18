package quality

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrPresetReadOnly = errors.New("预置模板为只读，不允许修改 template_code")

type Service struct {
	db       *gorm.DB
	trace    *trace.Service
	workflow WorkflowHook
	cache    *cache.Cache
}

func NewService(db *gorm.DB, traceSvc *trace.Service, c *cache.Cache) *Service {
	return &Service{db: db, trace: traceSvc, cache: c}
}

func (s *Service) SetWorkflow(wf WorkflowHook) {
	s.workflow = wf
}

func (s *Service) invalidateQualityCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.QualityInvalidate()...)
}

type CreateInspectionInput struct {
	TemplateID     *model.ID
	InspectionType string
	SourceType     string
	SourceID       model.ID
	CorrelationID  *model.ID
	ProjectID      *model.ID
	BatchID        *model.ID
	Measurements   map[string]interface{}
	Remark         string
	InspectorID    model.ID
}

type TemplateSchema struct {
	Fields []struct {
		Key      string   `json:"key"`
		Type     string   `json:"type"`
		Label    string   `json:"label"`
		Required bool     `json:"required"`
		Min      float64  `json:"min"`
		Max      float64  `json:"max"`
		Unit     string   `json:"unit"`
		Options  []string `json:"options"`
	} `json:"fields"`
}

// TemplateFilter 模板查询过滤条件
type TemplateFilter struct {
	Type     string // 检验类型 IQC/IPQC/FQC/OQC
	Category string // 分类 preset/custom
	IsPreset *bool  // 是否预置
	IsActive *bool  // 是否启用
	Search   string // 搜索关键词（名称/编码/标签）
}

func (s *Service) ListTemplates(ctx context.Context, inspectionType string) ([]model.QualityTemplate, error) {
	return s.ListTemplatesWithFilter(ctx, TemplateFilter{Type: inspectionType})
}

func (s *Service) ListTemplatesWithFilter(ctx context.Context, f TemplateFilter) ([]model.QualityTemplate, error) {
	if s.cache == nil {
		return s.listTemplatesDBWithFilter(ctx, f)
	}
	key := cachekeys.QualityTemplatesList(f.Type)
	var templates []model.QualityTemplate
	err := s.cache.GetJSON(ctx, key, &templates, cache.TTLList, func() ([]byte, error) {
		items, err := s.listTemplatesDBWithFilter(ctx, f)
		if err != nil {
			return nil, err
		}
		return json.Marshal(items)
	})
	return templates, err
}

func (s *Service) listTemplatesDBWithFilter(ctx context.Context, f TemplateFilter) ([]model.QualityTemplate, error) {
	var templates []model.QualityTemplate
	dbq := s.db.WithContext(ctx).Model(&model.QualityTemplate{})
	if f.Type != "" {
		dbq = dbq.Where("template_type = ?", f.Type)
	}
	if f.Category != "" {
		dbq = dbq.Where("category = ?", f.Category)
	}
	if f.IsPreset != nil {
		dbq = dbq.Where("is_preset = ?", *f.IsPreset)
	}
	if f.IsActive != nil {
		dbq = dbq.Where("is_active = ?", *f.IsActive)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		dbq = dbq.Where("template_name LIKE ? OR template_code LIKE ? OR tags LIKE ?", like, like, like)
	}
	err := dbq.Order("is_preset DESC, template_name ASC").Find(&templates).Error
	return templates, err
}

func (s *Service) GetTemplate(ctx context.Context, id model.ID) (*model.QualityTemplate, error) {
	var t model.QualityTemplate
	if err := s.db.WithContext(ctx).First(&t, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (s *Service) ListInspections(ctx context.Context, q query.Page) (*query.Result[model.QualityInspection], error) {
	if s.cache == nil {
		return s.listInspectionsDB(ctx, q)
	}
	key := cachekeys.InspectionsList(q.Page, q.PageSize, q.Type, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.QualityInspection]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listInspectionsDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) listInspectionsDB(ctx context.Context, q query.Page) (*query.Result[model.QualityInspection], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.QualityInspection{}).Preload("Template")
	if q.Type != "" {
		dbq = dbq.Where("inspection_type = ?", q.Type)
	}
	if q.Status != "" {
		dbq = dbq.Where("result = ?", q.Status)
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.QualityInspection
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("inspection_date DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.QualityInspection]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetInspection(ctx context.Context, id model.ID, scope query.Scope) (*model.QualityInspection, error) {
	var insp model.QualityInspection
	dbq := s.db.WithContext(ctx).Preload("Template").Where("id = ?", id)
	dbq = query.ApplyScope(dbq, scope)
	err := dbq.First(&insp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &insp, nil
}

func (s *Service) CreateInspection(ctx context.Context, in CreateInspectionInput) (*model.QualityInspection, error) {
	if in.CorrelationID == nil && (in.BatchID != nil || in.ProjectID != nil) {
		if resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID); err == nil {
			in.CorrelationID = &resolved.CorrelationID
			if in.ProjectID == nil {
				in.ProjectID = resolved.ProjectID
			}
			if in.BatchID == nil {
				in.BatchID = resolved.BatchID
			}
		}
	}
	if in.SourceID.IsEmpty() {
		if in.BatchID != nil {
			in.SourceType = "goods_batch"
			in.SourceID = *in.BatchID
		} else if in.ProjectID != nil {
			in.SourceType = "project"
			in.SourceID = *in.ProjectID
		}
	}
	result := "pass"
	defectCount := 0

	if in.TemplateID != nil {
		tpl, err := s.GetTemplate(ctx, *in.TemplateID)
		if err != nil {
			return nil, err
		}
		ok, defects, err := validateMeasurements(tpl.SchemaDefinition, in.Measurements)
		if err != nil {
			return nil, err
		}
		if !ok {
			result = "fail"
			defectCount = defects
		}
	}

	measBytes, _ := json.Marshal(in.Measurements)
	inspNo, err := s.generateInspectionNo(ctx)
	if err != nil {
		return nil, err
	}
	insp := model.QualityInspection{
		ID:             model.ID(idgen.QualityInspectionID()),
		InspectionNo:   inspNo,
		TemplateID:     in.TemplateID,
		InspectionType: in.InspectionType,
		SourceType:     in.SourceType,
		SourceID:       in.SourceID,
		CorrelationID:  in.CorrelationID,
		ProjectID:      in.ProjectID,
		BatchID:        in.BatchID,
		Result:         result,
		Measurements:   measBytes,
		DefectCount:    defectCount,
		InspectorID:    &in.InspectorID,
		InspectionDate: time.Now(),
		Remark:         in.Remark,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&insp).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "QUALITY_INSPECTION_" + result,
			AggregateType: "quality_inspection",
			AggregateID:   insp.ID,
			CorrelationID: in.CorrelationID,
			UserID:        &in.InspectorID,
			EventData:     insp,
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetInspection(ctx, insp.ID, query.Scope{})
}

func (s *Service) CreatePendingInspection(ctx context.Context, in CreateInspectionInput) (*model.QualityInspection, error) {
	measBytes, _ := json.Marshal(in.Measurements)
	if len(measBytes) == 0 || string(measBytes) == "null" {
		measBytes = []byte("{}")
	}
	inspNo, err := s.generateInspectionNo(ctx)
	if err != nil {
		return nil, err
	}
	insp := model.QualityInspection{
		ID:             model.ID(idgen.QualityInspectionID()),
		InspectionNo:   inspNo,
		TemplateID:     in.TemplateID,
		InspectionType: in.InspectionType,
		SourceType:     in.SourceType,
		SourceID:       in.SourceID,
		CorrelationID:  in.CorrelationID,
		ProjectID:      in.ProjectID,
		BatchID:        in.BatchID,
		Result:         "pending",
		Measurements:   measBytes,
		InspectorID:    &in.InspectorID,
		InspectionDate: time.Now(),
		Remark:         in.Remark,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&insp).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_INSPECTION_CREATED",
				AggregateType: "quality_inspection",
				AggregateID:   insp.ID,
				CorrelationID: in.CorrelationID,
				UserID:        &in.InspectorID,
				EventData:     insp,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetInspection(ctx, insp.ID, query.Scope{})
}

func validateMeasurements(schemaBytes []byte, measurements map[string]interface{}) (pass bool, defectCount int, err error) {
	var schema TemplateSchema
	if err = json.Unmarshal(schemaBytes, &schema); err != nil {
		return false, 0, err
	}
	pass = true
	for _, f := range schema.Fields {
		val, exists := measurements[f.Key]
		if f.Required && !exists {
			pass = false
			defectCount++
			continue
		}
		if !exists {
			continue
		}
		switch f.Type {
		case "number":
			num, ok := toFloat64(val)
			if !ok {
				pass = false
				defectCount++
				continue
			}
			if (f.Min != 0 || f.Max != 0) && (num < f.Min || num > f.Max) {
				pass = false
				defectCount++
			}
		case "boolean":
			if _, ok := val.(bool); !ok {
				pass = false
				defectCount++
			}
		case "select":
			if len(f.Options) > 0 {
				strVal, ok := val.(string)
				if !ok {
					pass = false
					defectCount++
					continue
				}
				found := false
				for _, opt := range f.Options {
					if opt == strVal {
						found = true
						break
					}
				}
				if !found {
					pass = false
					defectCount++
				}
			}
		case "text", "textarea", "date":
			// 文本/日期类型仅检查非空（required 已在上面处理）
		}
	}
	return pass, defectCount, nil
}

func (s *Service) SubmitInspection(ctx context.Context, id model.ID, measurements map[string]interface{}, remark string, inspectorID model.ID) (*model.QualityInspection, error) {
	insp, err := s.GetInspection(ctx, id, query.Scope{})
	if err != nil {
		return nil, err
	}
	if insp.Result != "pending" {
		return nil, errors.New("仅待检单据可提交")
	}

	result := "pass"
	defectCount := 0
	if insp.TemplateID != nil {
		tpl, err := s.GetTemplate(ctx, *insp.TemplateID)
		if err != nil {
			return nil, err
		}
		ok, defects, err := validateMeasurements(tpl.SchemaDefinition, measurements)
		if err != nil {
			return nil, err
		}
		if !ok {
			result = "fail"
			defectCount = defects
		}
	}

	measBytes, _ := json.Marshal(measurements)
	now := time.Now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(insp).Updates(map[string]interface{}{
			"result":          result,
			"measurements":    measBytes,
			"defect_count":    defectCount,
			"remark":          remark,
			"inspector_id":    inspectorID,
			"inspection_date": now,
		}).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "QUALITY_INSPECTION_" + result,
			AggregateType: "quality_inspection",
			AggregateID:   id,
			CorrelationID: insp.CorrelationID,
			UserID:        &inspectorID,
			EventData:     map[string]interface{}{"result": result, "defect_count": defectCount},
		})
	})
	if err != nil {
		return nil, err
	}
	updated, err := s.GetInspection(ctx, id, query.Scope{})
	if err != nil {
		return nil, err
	}
	if result == "fail" && updated.InspectionType == "IQC" && updated.SourceType == "purchase_order" {
		dberr.LogWarn("quality freeze purchase_order on IQC fail",
			s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).
				Where("id = ?", updated.SourceID).
				Update("remark", "来料检验不合格，已冻结。请前往【质量检验】处理后再重新采购或退货。").Error)
	}
	if result == "pass" && s.workflow != nil {
		_ = s.workflow.OnInspectionPassed(ctx, updated, inspectorID)
	}
	s.invalidateQualityCache(ctx)
	return updated, nil
}

func (s *Service) MarkReportGenerated(ctx context.Context, id model.ID, reportURL, pdfReportURL string) error {
	updates := map[string]interface{}{
		"report_generated": true,
		"report_url":       reportURL,
	}
	if pdfReportURL != "" {
		updates["pdf_report_url"] = pdfReportURL
	}
	return s.db.WithContext(ctx).Model(&model.QualityInspection{}).Where("id = ?", id).Updates(updates).Error
}

type UpsertTemplateInput struct {
	TemplateCode     string
	TemplateName     string
	TemplateType     string
	Description      string
	Category         string
	SchemaDefinition map[string]interface{}
	LayoutConfig     map[string]interface{}
	HTMLTemplate     string
	IsDefault        bool
	IsActive         bool
	Tags             string
}

func (s *Service) CreateTemplate(ctx context.Context, in UpsertTemplateInput) (*model.QualityTemplate, error) {
	schemaBytes, _ := json.Marshal(in.SchemaDefinition)
	var layoutBytes []byte
	if in.LayoutConfig != nil {
		layoutBytes, _ = json.Marshal(in.LayoutConfig)
		// 安全防护：校验布局配置大小与深度，防止 DoS
		if err := validateLayoutConfig(layoutBytes); err != nil {
			return nil, err
		}
	}
	// 安全防护：对HTML模板进行XSS净化
	safeHTML := in.HTMLTemplate
	if safeHTML != "" {
		safeHTML = sanitizeHTMLTemplate(safeHTML)
	}
	category := in.Category
	if category == "" {
		category = "custom"
	}
	tpl := model.QualityTemplate{
		ID:               model.NewUUID(),
		TemplateCode:     in.TemplateCode,
		TemplateName:     in.TemplateName,
		TemplateType:     in.TemplateType,
		Description:      in.Description,
		Category:         category,
		SchemaDefinition: schemaBytes,
		LayoutConfig:     layoutBytes,
		HTMLTemplate:     safeHTML,
		IsDefault:        in.IsDefault,
		IsPreset:         false,
		IsActive:         true,
		Tags:             in.Tags,
		Version:          1,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsDefault {
			if err := tx.Model(&model.QualityTemplate{}).
				Where("template_type = ?", in.TemplateType).
				Update("is_default", false).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&tpl).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_TEMPLATE_CREATED",
				AggregateType: "quality_template",
				AggregateID:   tpl.ID,
				EventData:     tpl,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return &tpl, nil
}

func (s *Service) UpdateTemplate(ctx context.Context, id model.ID, in UpsertTemplateInput) (*model.QualityTemplate, error) {
	tpl, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	// 预置模板：禁止修改 template_code（只读保护）
	if tpl.IsPreset && in.TemplateCode != "" && in.TemplateCode != tpl.TemplateCode {
		return nil, ErrPresetReadOnly
	}
	schemaBytes, _ := json.Marshal(in.SchemaDefinition)
	var layoutBytes []byte
	if in.LayoutConfig != nil {
		layoutBytes, _ = json.Marshal(in.LayoutConfig)
		// 安全防护：校验布局配置大小与深度，防止 DoS
		if err := validateLayoutConfig(layoutBytes); err != nil {
			return nil, err
		}
	}
	// 安全防护：对HTML模板进行XSS净化
	safeHTML := in.HTMLTemplate
	if safeHTML != "" {
		safeHTML = sanitizeHTMLTemplate(safeHTML)
	}
	updates := map[string]interface{}{
		"template_name":     in.TemplateName,
		"description":       in.Description,
		"schema_definition": schemaBytes,
		"layout_config":     layoutBytes,
		"html_template":     safeHTML,
		"tags":              in.Tags,
		"version":           tpl.Version + 1,
		"updated_at":        time.Now(),
	}
	if in.Category != "" {
		updates["category"] = in.Category
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsDefault {
			if err := tx.Model(&model.QualityTemplate{}).
				Where("template_type = ?", tpl.TemplateType).
				Update("is_default", false).Error; err != nil {
				return err
			}
			updates["is_default"] = true
		}
		if err := tx.Model(tpl).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_TEMPLATE_UPDATED",
				AggregateType: "quality_template",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old": tpl, "input": in},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetTemplate(ctx, id)
}

// CloneTemplate 克隆模板（预置模板和自定义模板均可克隆为自定义模板）
// cloneCode 使用时间戳后缀确保唯一。
func (s *Service) CloneTemplate(ctx context.Context, id model.ID, newName string) (*model.QualityTemplate, error) {
	src, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	cloneCode := fmt.Sprintf("%s-COPY-%s", src.TemplateCode, time.Now().Format("20060102150405"))
	name := newName
	if name == "" {
		name = src.TemplateName + "（副本）"
	}
	tpl := model.QualityTemplate{
		ID:               model.NewUUID(),
		TemplateCode:     cloneCode,
		TemplateName:     name,
		TemplateType:     src.TemplateType,
		Description:      src.Description,
		Category:         "custom",
		SchemaDefinition: src.SchemaDefinition,
		LayoutConfig:     src.LayoutConfig,
		HTMLTemplate:     src.HTMLTemplate,
		IsDefault:        false,
		IsPreset:         false,
		IsActive:         true,
		Tags:             src.Tags,
		Version:          1,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&tpl).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_TEMPLATE_CLONED",
				AggregateType: "quality_template",
				AggregateID:   tpl.ID,
				EventData:     map[string]interface{}{"source_id": id, "clone": tpl},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return &tpl, nil
}

// ToggleTemplateActive 切换模板启用/停用状态
func (s *Service) ToggleTemplateActive(ctx context.Context, id model.ID) (*model.QualityTemplate, error) {
	tpl, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	newActive := !tpl.IsActive
	if tpl.IsPreset && !newActive {
		return nil, errors.New("预置模板不可停用")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(tpl).Update("is_active", newActive).Error; err != nil {
			return err
		}
		if s.trace != nil {
			eventType := "QUALITY_TEMPLATE_ACTIVATED"
			if !newActive {
				eventType = "QUALITY_TEMPLATE_DEACTIVATED"
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     eventType,
				AggregateType: "quality_template",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old_active": tpl.IsActive, "new_active": newActive},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetTemplate(ctx, id)
}

func (s *Service) DeleteInspection(ctx context.Context, id model.ID) error {
	insp, err := s.GetInspection(ctx, id, query.Scope{})
	if err != nil {
		return err
	}
	if insp.Result != "pending" {
		return errors.New("仅待检可删除")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.QualityInspection{}, "id = ?", id)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_INSPECTION_DELETED",
				AggregateType: "quality_inspection",
				AggregateID:   id,
				CorrelationID: insp.CorrelationID,
				EventData:     insp,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateQualityCache(ctx)
	return nil
}

type UpdateInspectionInput struct {
	Measurements map[string]interface{}
	Remark       string
}

func (s *Service) UpdateInspection(ctx context.Context, id model.ID, in UpdateInspectionInput) (*model.QualityInspection, error) {
	insp, err := s.GetInspection(ctx, id, query.Scope{})
	if err != nil {
		return nil, err
	}
	if insp.Result != "pending" {
		return nil, errors.New("仅待检可编辑")
	}
	updates := map[string]interface{}{}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if in.Measurements != nil {
		raw, _ := json.Marshal(in.Measurements)
		updates["measurements"] = raw
	}
	if len(updates) == 0 {
		return insp, nil
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(insp).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_INSPECTION_UPDATED",
				AggregateType: "quality_inspection",
				AggregateID:   id,
				CorrelationID: insp.CorrelationID,
				EventData:     map[string]interface{}{"old": insp, "updates": updates},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetInspection(ctx, id, query.Scope{})
}

func (s *Service) ReviseInspection(ctx context.Context, id model.ID, reason string) (*model.QualityInspection, error) {
	insp, err := s.GetInspection(ctx, id, query.Scope{})
	if err != nil {
		return nil, err
	}
	if insp.Result == "pending" {
		return nil, errors.New("待检状态无需修正")
	}
	remark := insp.Remark
	if reason != "" {
		if remark != "" {
			remark += " | "
		}
		remark += "修正: " + reason
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(insp).Updates(map[string]interface{}{
			"result": "pending", "remark": remark, "report_generated": false,
		}).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_INSPECTION_REVISED",
				AggregateType: "quality_inspection",
				AggregateID:   id,
				CorrelationID: insp.CorrelationID,
				EventData:     map[string]interface{}{"from_result": insp.Result, "to_result": "pending", "reason": reason},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetInspection(ctx, id, query.Scope{})
}

func (s *Service) DeleteTemplate(ctx context.Context, id model.ID) error {
	// 预置模板不可删除
	var tpl model.QualityTemplate
	if err := s.db.WithContext(ctx).First(&tpl, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if tpl.IsPreset {
		return errors.New("预置模板不可删除，可停用或克隆后修改")
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.QualityTemplate{}, "id = ?", id)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "QUALITY_TEMPLATE_DELETED",
				AggregateType: "quality_template",
				AggregateID:   id,
				EventData:     tpl,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateQualityCache(ctx)
	return nil
}

// BatchUpdateTemplateActive 批量启停质检模板(预置模板不可停用)
func (s *Service) BatchUpdateTemplateActive(ctx context.Context, ids []model.ID, isActive bool) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	// 预置模板不可停用:仅操作非预置
	var affected int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.QualityTemplate{}).
			Where("id IN ? AND is_preset = ?", ids, false).
			Update("is_active", isActive)
		if res.Error != nil {
			return res.Error
		}
		affected = int(res.RowsAffected)
		if s.trace != nil && affected > 0 {
			eventType := "QUALITY_TEMPLATE_BATCH_ACTIVATED"
			if !isActive {
				eventType = "QUALITY_TEMPLATE_BATCH_DEACTIVATED"
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     eventType,
				AggregateType: "quality_template",
				AggregateID:   model.NewUUID(),
				EventData:     map[string]interface{}{"ids": ids, "is_active": isActive, "affected": affected},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	s.invalidateQualityCache(ctx)
	return affected, nil
}

// UpdateTemplateStatus 状态变更(quality_templates 表的 is_active 字段封装)
func (s *Service) UpdateTemplateStatus(ctx context.Context, id model.ID, isActive bool) (*model.QualityTemplate, error) {
	tpl, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	if tpl.IsPreset && !isActive {
		return nil, errors.New("预置模板不可停用")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(tpl).Update("is_active", isActive).Error; err != nil {
			return err
		}
		if s.trace != nil {
			eventType := "QUALITY_TEMPLATE_ACTIVATED"
			if !isActive {
				eventType = "QUALITY_TEMPLATE_DEACTIVATED"
			}
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     eventType,
				AggregateType: "quality_template",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old_active": tpl.IsActive, "new_active": isActive},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateQualityCache(ctx)
	return s.GetTemplate(ctx, id)
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func (s *Service) generateInspectionNo(ctx context.Context) (string, error) {
	prefix := settings.Prefix(ctx, s.db, "numbering.qr_prefix", "QR")
	return docno.Sequential(ctx, s.db, prefix, &model.QualityInspection{}, "inspection_no")
}

// sanitizeHTMLTemplate 对HTML模板进行安全净化，防止XSS攻击
// 移除危险标签(script/iframe/object/embed/form)、危险属性(on*事件/javascript:协议/data:协议)
// 限制模板大小，防止超大模板导致的 DoS 攻击
const maxHTMLTemplateSize = 512 * 1024 // 512KB 上限

var (
	dangerousTagPattern = regexp.MustCompile(`(?is)<\s*/?(script|iframe|object|embed|form|input|button|meta|link|base|applet)\b[^>]*>`)
	dangerousAttrPattern = regexp.MustCompile(`(?i)\s+on\w+\s*=\s*["'][^"']*["']`)
	dangerousAttrNoQuotePattern = regexp.MustCompile(`(?i)\s+on\w+\s*=\s*[^\s>]+`)
	jsProtocolPattern    = regexp.MustCompile(`(?i)(href|src|action|formaction|data|background|dynsrc|lowsrc)\s*=\s*["']javascript:[^"']*["']`)
	jsProtocolNoQuotePattern = regexp.MustCompile(`(?i)(href|src|action|formaction)\s*=\s*javascript:[^\s>]+`)
	dataProtocolPattern  = regexp.MustCompile(`(?i)(href|src)\s*=\s*["']data:text/html[^"']*["']`)
	scriptContentPattern = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	styleExpressionPattern = regexp.MustCompile(`(?i)expression\s*\(`)
	styleImportPattern     = regexp.MustCompile(`(?i)@import`)
	styleBindingPattern    = regexp.MustCompile(`(?i)-moz-binding`)
	styleBehaviorPattern   = regexp.MustCompile(`(?i)behavior\s*:`)
	vbscriptProtocolPattern = regexp.MustCompile(`(?i)(href|src)\s*=\s*["']vbscript:[^"']*["']`)
	svgScriptPattern       = regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg>`)
	conditionalCommentPattern = regexp.MustCompile(`(?is)<!--\[if\b.*?\]>.*?<!\[endif\]-->`)
	xmlProcessingPattern  = regexp.MustCompile(`(?is)<\?xml.*?\?>`)
)

func sanitizeHTMLTemplate(htmlStr string) string {
	if htmlStr == "" {
		return htmlStr
	}
	// 大小限制：防止超大模板 DoS
	if len(htmlStr) > maxHTMLTemplateSize {
		htmlStr = htmlStr[:maxHTMLTemplateSize]
	}
	// 移除 script 标签及其内容
	htmlStr = scriptContentPattern.ReplaceAllString(htmlStr, "")
	// 移除 SVG 中的脚本（SVG 可内嵌 script）
	htmlStr = svgScriptPattern.ReplaceAllString(htmlStr, "")
	// 移除危险标签（保留内容）
	htmlStr = dangerousTagPattern.ReplaceAllString(htmlStr, "")
	// 移除 on* 事件属性（带引号）
	htmlStr = dangerousAttrPattern.ReplaceAllString(htmlStr, "")
	// 移除 on* 事件属性（不带引号）
	htmlStr = dangerousAttrNoQuotePattern.ReplaceAllString(htmlStr, "")
	// 移除 javascript: 协议（带引号）
	htmlStr = jsProtocolPattern.ReplaceAllString(htmlStr, "")
	// 移除 javascript: 协议（不带引号）
	htmlStr = jsProtocolNoQuotePattern.ReplaceAllString(htmlStr, "")
	// 移除 vbscript: 协议
	htmlStr = vbscriptProtocolPattern.ReplaceAllString(htmlStr, "")
	// 移除 data:text/html 协议（可执行 HTML）
	htmlStr = dataProtocolPattern.ReplaceAllString(htmlStr, "")
	// 移除 CSS 中的危险模式
	htmlStr = styleExpressionPattern.ReplaceAllString(htmlStr, "")
	htmlStr = styleImportPattern.ReplaceAllString(htmlStr, "")
	htmlStr = styleBindingPattern.ReplaceAllString(htmlStr, "")
	htmlStr = styleBehaviorPattern.ReplaceAllString(htmlStr, "")
	// 移除 HTML 注释中的条件注释（可执行IE条件注释）
	htmlStr = conditionalCommentPattern.ReplaceAllString(htmlStr, "")
	// 移除 XML 处理指令
	htmlStr = xmlProcessingPattern.ReplaceAllString(htmlStr, "")
	// 清理多余的空行
	htmlStr = strings.TrimSpace(htmlStr)
	return htmlStr
}

// maxLayoutConfigSize 布局配置 JSON 最大大小（256KB）
const maxLayoutConfigSize = 256 * 1024

// maxLayoutDepth 布局组件树最大嵌套深度
const maxLayoutDepth = 10

// maxLayoutComponents 布局组件树最大组件总数
const maxLayoutComponents = 200

// validateLayoutConfig 校验布局配置的安全性与合理性
// 防止超大 JSON、过深嵌套、过多组件导致的 DoS 攻击
func validateLayoutConfig(data []byte) error {
	if len(data) > maxLayoutConfigSize {
		return errors.New("布局配置过大，超过 256KB 限制")
	}
	var cfg struct {
		Components []map[string]interface{} `json:"components"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return errors.New("布局配置 JSON 格式无效")
	}
	// 统计组件总数与最大深度
	count := 0
	maxDepth := 0
	for _, comp := range cfg.Components {
		c, d := countComponents(comp, 1)
		count += c
		if d > maxDepth {
			maxDepth = d
		}
	}
	if count > maxLayoutComponents {
		return errors.New("布局组件数量过多，超过 200 个限制")
	}
	if maxDepth > maxLayoutDepth {
		return errors.New("布局嵌套深度过大，超过 10 层限制")
	}
	return nil
}

// countComponents 递归统计组件数量与最大深度
func countComponents(comp map[string]interface{}, depth int) (count, maxDepth int) {
	count = 1
	maxDepth = depth
	children, ok := comp["children"].([]interface{})
	if !ok {
		return
	}
	for _, child := range children {
		childMap, ok := child.(map[string]interface{})
		if !ok {
			continue
		}
		c, d := countComponents(childMap, depth+1)
		count += c
		if d > maxDepth {
			maxDepth = d
		}
	}
	return
}

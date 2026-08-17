package field

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/service/contract"
	projsvc "github.com/manufacturing-base/backend-go/internal/service/project"
	"github.com/manufacturing-base/backend-go/internal/service/workflow"
	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("记录不存在")
	ErrInvalidState = errors.New("状态不允许此操作")
	ErrInvalidInput = errors.New("请求参数无效")
)

// FieldDocumentResponse 增强的字段文档响应结构
type FieldDocumentResponse struct {
	model.FieldDocument
	// 预填充的可读字段名称
	ProjectName    string `json:"project_name,omitempty"`
	BatchName      string `json:"batch_name,omitempty"`
	CreatorName    string `json:"creator_name,omitempty"`
	SupplierName   string `json:"supplier_name,omitempty"`
	MaterialName   string `json:"material_name,omitempty"`
	WarehouseName  string `json:"warehouse_name,omitempty"`
}

type Service struct {
	db       *gorm.DB
	project  *projsvc.Service
	workflow *workflow.Service
	cache    *cache.Cache
	contract *contract.Service
}

// EnrichDocumentResponse 将 FieldDocument 转换为 FieldDocumentResponse，填充可读字段
func (s *Service) EnrichDocumentResponse(doc *model.FieldDocument) *FieldDocumentResponse {
	resp := &FieldDocumentResponse{FieldDocument: *doc}

	// 填充项目名称
	if doc.ProjectID != nil {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", doc.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充批次名称
	if doc.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.Select("lot_no").First(&batch, "id = ?", doc.BatchID).Error; err == nil {
			resp.BatchName = batch.LotNo
		}
	}

	// 填充创建人名称
	if doc.CreatedBy != nil {
		var user model.User
		if err := s.db.Select("display_name").First(&user, "id = ?", doc.CreatedBy).Error; err == nil {
			resp.CreatorName = user.DisplayName
		}
	}

	// 从 ext_data 中提取供应商、物料、仓库信息（如果存在）
	if doc.Extra != nil {
		if supplierID, ok := doc.Extra["supplier_id"].(string); ok && supplierID != "" {
			var supplier model.Supplier
			if err := s.db.Select("name").First(&supplier, "id = ?", supplierID).Error; err == nil {
				resp.SupplierName = supplier.Name
			}
		}
		if materialID, ok := doc.Extra["material_id"].(string); ok && materialID != "" {
			var material model.Material
			if err := s.db.Select("name").First(&material, "id = ?", materialID).Error; err == nil {
				resp.MaterialName = material.Name
			}
		}
		if warehouseID, ok := doc.Extra["warehouse_id"].(string); ok && warehouseID != "" {
			var warehouse model.Warehouse
			if err := s.db.Select("name").First(&warehouse, "id = ?", warehouseID).Error; err == nil {
				resp.WarehouseName = warehouse.Name
			}
		}
	}

	return resp
}

// EnrichDocuments 批量填充文档的可读字段
func (s *Service) EnrichDocuments(docs []model.FieldDocument) []FieldDocumentResponse {
	responses := make([]FieldDocumentResponse, len(docs))
	for i := range docs {
		responses[i] = *s.EnrichDocumentResponse(&docs[i])
	}
	return responses
}

func NewService(db *gorm.DB, project *projsvc.Service, wf *workflow.Service, c *cache.Cache) *Service {
	return &Service{db: db, project: project, workflow: wf, cache: c}
}

func (s *Service) SetContractService(cs *contract.Service) {
	s.contract = cs
}

func (s *Service) invalidateFieldCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.FieldInvalidate()...)
}

func (s *Service) ListDocuments(ctx context.Context, modulePath string, q query.Page) (*query.Result[FieldDocumentResponse], error) {
	if s.cache == nil {
		return s.listDocumentsDB(ctx, modulePath, q)
	}
	moduleType := model.ModuleTypeFromPath(modulePath)
	key := cachekeys.FieldDocumentsList(moduleType, q.Page, q.PageSize, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[FieldDocumentResponse]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listDocumentsDB(ctx, modulePath, q)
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

func (s *Service) listDocumentsDB(ctx context.Context, modulePath string, q query.Page) (*query.Result[FieldDocumentResponse], error) {
	query.NormalizePage(&q)
	moduleType := model.ModuleTypeFromPath(modulePath)
	dbq := s.db.WithContext(ctx).Model(&model.FieldDocument{}).Where("module_type = ?", moduleType)
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	// 兼容 keyword / search 两种参数名，并支持精确/模糊匹配
	keyword := q.Search
	if keyword == "" {
		keyword = q.Keyword
	}
	if keyword != "" {
		if q.Exact {
			switch q.SearchField {
			case "id":
				dbq = dbq.Where("id = ?", keyword)
			case "field_doc_no", "doc_no":
				dbq = dbq.Where("field_doc_no = ?", keyword)
			case "correlation_id":
				dbq = dbq.Where("correlation_id = ?", keyword)
			case "module_type", "type":
				dbq = dbq.Where("module_type = ?", keyword)
			default:
				dbq = dbq.Where("field_doc_no = ? OR id = ? OR correlation_id = ?", keyword, keyword, keyword)
			}
		} else {
			like := "%" + keyword + "%"
			switch q.SearchField {
			case "field_doc_no", "doc_no":
				dbq = dbq.Where("field_doc_no LIKE ?", like)
			case "remark":
				dbq = dbq.Where("remark LIKE ?", like)
			case "module_type", "type":
				dbq = dbq.Where("module_type LIKE ?", like)
			case "project_code", "project_name":
				dbq = dbq.Where("project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)", like, like)
			default:
				// 跨字段模糊：单号、备注、关联项目编号/名称
				dbq = dbq.Where(
					`field_doc_no LIKE ? OR remark LIKE ?
					 OR project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)`,
					like, like, like, like,
				)
			}
		}
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.FieldDocument
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	// 填充可读字段
	responses := s.EnrichDocuments(items)
	return &query.Result[FieldDocumentResponse]{Items: responses, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetDocument(ctx context.Context, modulePath string, id model.ID) (*FieldDocumentResponse, error) {
	moduleType := model.ModuleTypeFromPath(modulePath)
	var doc model.FieldDocument
	err := s.db.WithContext(ctx).First(&doc, "id = ? AND module_type = ?", id, moduleType).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	// 填充可读字段
	return s.EnrichDocumentResponse(&doc), nil
}

type UpsertDocumentInput struct {
	ProjectID     *model.ID
	BatchID       *model.ID
	CorrelationID *model.ID
	Status        string
	Remark        string
	Extra         map[string]interface{}
	UserID        model.ID
}

func (s *Service) CreateDocument(ctx context.Context, modulePath string, in UpsertDocumentInput) (*FieldDocumentResponse, error) {
	moduleType := model.ModuleTypeFromPath(modulePath)
	resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID)
	if err != nil {
		return nil, err
	}
	corr := resolved.CorrelationID
	if in.CorrelationID != nil {
		corr = *in.CorrelationID
	}
	prefix := docno.FieldModulePrefix(moduleType)
	docNo, err := docno.Sequential(ctx, s.db, prefix, &model.FieldDocument{}, "field_doc_no")
	if err != nil {
		return nil, err
	}
	status := in.Status
	if status == "" {
		status = "draft"
	}
	doc := model.FieldDocument{
		ID:            model.NewID(idgen.GenerateByModule("field_document")),
		ModuleType:    moduleType,
		FieldDocNo:    docNo,
		ProjectID:     resolved.ProjectID,
		BatchID:       resolved.BatchID,
		CorrelationID: corr,
		Status:        status,
		Remark:        in.Remark,
		Extra:         in.Extra,
		CreatedBy:     &in.UserID,
	}
	if err := doc.BeforeSave(nil); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Create(&doc).Error; err != nil {
		return nil, err
	}
	s.advanceBatchStage(ctx, resolved.BatchID, modulePath, in.UserID)
	s.invalidateFieldCache(ctx)
	// 返回带可读字段的响应
	return s.EnrichDocumentResponse(&doc), nil
}

func (s *Service) UpdateDocument(ctx context.Context, modulePath string, id model.ID, in UpsertDocumentInput) (*FieldDocumentResponse, error) {
	doc, err := s.GetDocument(ctx, modulePath, id)
	if err != nil {
		return nil, err
	}
	editable := map[string]bool{"draft": true, "planned": true, "pending": true}
	if !editable[doc.Status] {
		return nil, ErrInvalidState
	}
	updates := map[string]interface{}{}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if in.Status != "" {
		updates["status"] = in.Status
	}
	if in.Extra != nil {
		doc.Extra = in.Extra
		_ = doc.BeforeSave(nil)
		updates["ext_data"] = doc.ExtData
	}
	if len(updates) == 0 {
		return doc, nil
	}
	if err := s.db.WithContext(ctx).Model(doc).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFieldCache(ctx)
	return s.GetDocument(ctx, modulePath, id)
}

func (s *Service) DeleteDocument(ctx context.Context, modulePath string, id model.ID) error {
	doc, err := s.GetDocument(ctx, modulePath, id)
	if err != nil {
		return err
	}
	allowed := map[string]bool{"draft": true, "planned": true, "pending": true, "cancelled": true}
	if !allowed[doc.Status] {
		return ErrInvalidState
	}
	if err := s.db.WithContext(ctx).Delete(doc).Error; err != nil {
		return err
	}
	s.invalidateFieldCache(ctx)
	return nil
}

func (s *Service) ConfirmDocument(ctx context.Context, modulePath string, id model.ID, userID model.ID) (*FieldDocumentResponse, error) {
	doc, err := s.GetDocument(ctx, modulePath, id)
	if err != nil {
		return nil, err
	}
	// 获取原始 model 以便更新
	var rawDoc model.FieldDocument
	if err := s.db.First(&rawDoc, "id = ?", id).Error; err != nil {
		return nil, err
	}
	status := map[string]string{
		"delivery_receipt": "received",
		"installation":     "completed",
		"acceptance":       "accepted",
		"asset":            "active",
	}[doc.ModuleType]
	if status == "" {
		status = "completed"
	}
	if err := s.db.Model(&rawDoc).Update("status", status).Error; err != nil {
		return nil, err
	}
	if s.workflow != nil {
		uid := userID
		switch doc.ModuleType {
		case "delivery_receipt":
			_ = s.workflow.OnDeliveryReceiptConfirmed(ctx, &rawDoc, uid)
		case "installation":
			_ = s.workflow.OnInstallationComplete(ctx, &rawDoc, uid)
		case "acceptance":
			_ = s.workflow.OnAcceptancePassed(ctx, &rawDoc, uid)
		}
	}
	stage := map[string]string{
		"delivery_receipt": "delivery-receipt",
		"installation":     "installation",
		"acceptance":       "acceptance",
		"asset":            "assets",
	}[doc.ModuleType]
	if doc.BatchID != nil && stage != "" {
		_, _ = s.project.AdvanceBatchStage(ctx, *doc.BatchID, stage, userID)
	}
	if s.contract != nil && (doc.ModuleType == "installation" || doc.ModuleType == "acceptance" || doc.ModuleType == "delivery_receipt") {
		_ = s.contract.EnsureFromFieldDocument(ctx, &rawDoc, userID)
	}
	s.invalidateFieldCache(ctx)
	// 重新获取填充后的数据
	return s.GetDocument(ctx, modulePath, id)
}

// ReviseDocument 将已确认单据退回草稿以便修正（保留链路 ID 不变）
func (s *Service) ReviseDocument(ctx context.Context, modulePath string, id model.ID, reason string) (*FieldDocumentResponse, error) {
	doc, err := s.GetDocument(ctx, modulePath, id)
	if err != nil {
		return nil, err
	}
	// 获取原始 model 以便更新
	var rawDoc model.FieldDocument
	if err := s.db.First(&rawDoc, "id = ?", id).Error; err != nil {
		return nil, err
	}
	confirmed := map[string]bool{
		"received": true, "completed": true, "accepted": true, "active": true, "confirmed": true,
	}
	if !confirmed[doc.Status] {
		return nil, ErrInvalidState
	}
	remark := doc.Remark
	if reason != "" {
		if remark != "" {
			remark += " | "
		}
		remark += "修正: " + reason
	}
	if err := s.db.Model(&rawDoc).Updates(map[string]interface{}{
		"status": "draft",
		"remark": remark,
	}).Error; err != nil {
		return nil, err
	}
	s.invalidateFieldCache(ctx)
	return s.GetDocument(ctx, modulePath, id)
}

func (s *Service) advanceBatchStage(ctx context.Context, batchID *model.ID, modulePath string, userID model.ID) {
	if batchID == nil {
		return
	}
	stage := map[string]string{
		"delivery-receipts": "delivery-receipt",
		"installations":     "installation",
		"acceptances":       "acceptance",
		"assets":            "assets",
	}[modulePath]
	if stage != "" {
		_, _ = s.project.AdvanceBatchStage(ctx, *batchID, stage, userID)
	}
}

// --- 出库备运 ---

func (s *Service) ListOutbound(ctx context.Context, q query.Page) (*query.Result[model.OutboundOrder], error) {
	if s.cache == nil {
		return s.listOutboundDB(ctx, q)
	}
	key := cachekeys.OutboundOrdersList(q.Page, q.PageSize, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.OutboundOrder]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listOutboundDB(ctx, q)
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

func (s *Service) listOutboundDB(ctx context.Context, q query.Page) (*query.Result[model.OutboundOrder], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.OutboundOrder{}).Preload("Material").Preload("Warehouse")
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.OutboundOrder
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.OutboundOrder]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

type CreateOutboundInput struct {
	ProjectID     *model.ID
	BatchID       *model.ID
	CorrelationID *model.ID
	MaterialID    model.ID
	WarehouseID   model.ID
	Quantity      float64
	LotNo         string
	ShipmentID    *model.ID
	Remark        string
	UserID        model.ID
}

func (s *Service) CreateOutbound(ctx context.Context, in CreateOutboundInput) (*model.OutboundOrder, error) {
	if in.Quantity <= 0 {
		return nil, ErrInvalidInput
	}
	resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID)
	if err != nil {
		return nil, err
	}
	if in.CorrelationID != nil {
		resolved.CorrelationID = *in.CorrelationID
	}
	lot := in.LotNo
	if lot == "" && resolved.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.WithContext(ctx).Select("lot_no").First(&batch, "id = ?", *resolved.BatchID).Error; err == nil && batch.LotNo != "" {
			lot = batch.LotNo
		}
	}
	if lot == "" {
		lot = "LOT-DEFAULT"
	}
	obNo, err := docno.OutboundOrder(ctx, s.db)
	if err != nil {
		return nil, err
	}
	ob := model.OutboundOrder{
		ID:              model.ID(idgen.OutboundOrderID()),
		OutboundOrderNo: obNo,
		ProjectID:       resolved.ProjectID,
		BatchID:         resolved.BatchID,
		CorrelationID:   resolved.CorrelationID,
		MaterialID:      in.MaterialID,
		WarehouseID:     in.WarehouseID,
		Quantity:        in.Quantity,
		LotNo:           lot,
		ShipmentID:      in.ShipmentID,
		Status:          "draft",
		Remark:          in.Remark,
		CreatedBy:       &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&ob).Error; err != nil {
		return nil, err
	}
	if resolved.BatchID != nil {
		_, _ = s.project.AdvanceBatchStage(ctx, *resolved.BatchID, "outbound", in.UserID)
	}
	s.invalidateFieldCache(ctx)
	return &ob, nil
}

func (s *Service) GetOutbound(ctx context.Context, id model.ID) (*model.OutboundOrder, error) {
	var ob model.OutboundOrder
	err := s.db.WithContext(ctx).Preload("Material").Preload("Warehouse").First(&ob, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ob, nil
}

type UpdateOutboundInput struct {
	Quantity float64
	LotNo    string
	Remark   string
}

func (s *Service) UpdateOutbound(ctx context.Context, id model.ID, in UpdateOutboundInput) (*model.OutboundOrder, error) {
	ob, err := s.GetOutbound(ctx, id)
	if err != nil {
		return nil, err
	}
	if ob.Status != "draft" {
		return nil, ErrInvalidState
	}
	updates := map[string]interface{}{}
	if in.Quantity > 0 {
		updates["quantity"] = in.Quantity
	}
	if in.LotNo != "" {
		updates["lot_no"] = in.LotNo
	}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if len(updates) == 0 {
		return ob, nil
	}
	if err := s.db.WithContext(ctx).Model(ob).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFieldCache(ctx)
	return s.GetOutbound(ctx, id)
}

func (s *Service) DeleteOutbound(ctx context.Context, id model.ID) error {
	ob, err := s.GetOutbound(ctx, id)
	if err != nil {
		return err
	}
	if ob.Status != "draft" {
		return ErrInvalidState
	}
	if err := s.db.WithContext(ctx).Delete(ob).Error; err != nil {
		return err
	}
	s.invalidateFieldCache(ctx)
	return nil
}

func (s *Service) ConfirmOutbound(ctx context.Context, id model.ID, userID model.ID) (*model.OutboundOrder, error) {
	ob, err := s.GetOutbound(ctx, id)
	if err != nil {
		return nil, err
	}
	if ob.Status != "draft" {
		return nil, ErrInvalidState
	}
	if s.workflow != nil {
		if _, err := s.workflow.OnOutboundConfirmed(ctx, ob, userID); err != nil {
			return nil, err
		}
	}
	if err := s.db.WithContext(ctx).Model(ob).Update("status", "confirmed").Error; err != nil {
		return nil, err
	}
	ob.Status = "confirmed"
	if ob.ShipmentID == nil && s.workflow != nil {
		var ship model.Shipment
		if err := s.db.WithContext(ctx).
			Where("correlation_id = ? AND status NOT IN ?", ob.CorrelationID, []string{"delivered", "closed"}).
			Order("created_at DESC").First(&ship).Error; err == nil {
			sid := ship.ID
			dberr.LogWarn("field link outbound to shipment",
				s.db.WithContext(ctx).Model(ob).Update("shipment_id", sid).Error)
			ob.ShipmentID = &sid
		}
	}
	if ob.BatchID != nil {
		_, _ = s.project.AdvanceBatchStage(ctx, *ob.BatchID, "shipping", userID)
	}
	s.invalidateFieldCache(ctx)
	return ob, nil
}

func (s *Service) ReviseOutbound(ctx context.Context, id model.ID, reason string) (*model.OutboundOrder, error) {
	ob, err := s.GetOutbound(ctx, id)
	if err != nil {
		return nil, err
	}
	if ob.Status != "confirmed" && ob.Status != "shipped" && ob.Status != "picked" {
		return nil, ErrInvalidState
	}
	remark := ob.Remark
	if reason != "" {
		if remark != "" {
			remark += " | "
		}
		remark += "修正: " + reason
	}
	if err := s.db.WithContext(ctx).Model(ob).Updates(map[string]interface{}{
		"status": "draft", "remark": remark,
	}).Error; err != nil {
		return nil, err
	}
	s.invalidateFieldCache(ctx)
	return s.GetOutbound(ctx, id)
}

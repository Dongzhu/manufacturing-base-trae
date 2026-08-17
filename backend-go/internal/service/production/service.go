package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	domain "github.com/manufacturing-base/backend-go/internal/domain/production"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/guard"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/pkg/stateguard"
	"github.com/manufacturing-base/backend-go/internal/service/approval"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/service/workflow"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrInvalidTransition = errors.New("状态流转不合法")

// normalizeJSONString 把空值规范化为合法 JSON 字符串（null），避免 MySQL JSON 字段 "document is empty" 错误
func normalizeJSONString(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || trimmed == "null" || trimmed == "{}" || trimmed == "[]" {
		return "null"
	}
	// 验证是合法 JSON
	var v interface{}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		log.Printf("[normalizeJSONString] INVALID JSON: %q err=%v\n", s, err)
		return "null"
	}
	return s
}

type Service struct {
	db       *gorm.DB
	trace    *trace.Service
	workflow *workflow.Service
	cache    *cache.Cache
	approval *approval.Service
	states   *stateguard.Guard
	audit    *BOMAuditService
	lineage  *BOMLineageService
	undo     *UndoStackService
	// 安全管线服务
	sandbox       *BOMSandboxService
	backup        *BOMBackupService
	approvalQueue *BOMApprovalService
	scopePassword *BOMScopePasswordService
}

func NewService(db *gorm.DB, traceSvc *trace.Service, wf *workflow.Service, c *cache.Cache, approvalSvc *approval.Service) *Service {
	backupSvc := NewBOMBackupService(db)
	scopePwdSvc := NewBOMScopePasswordService(db)
	sandboxSvc := NewBOMSandboxService(db, backupSvc, scopePwdSvc)
	approvalQueueSvc := NewBOMApprovalService(db, sandboxSvc)
	return &Service{
		db: db, trace: traceSvc, workflow: wf, cache: c, approval: approvalSvc,
		audit: NewBOMAuditService(db), lineage: NewBOMLineageService(db), undo: NewUndoStackService(),
		sandbox: sandboxSvc, backup: backupSvc, approvalQueue: approvalQueueSvc, scopePassword: scopePwdSvc,
	}
}

func (s *Service) SetStateGuard(g *stateguard.Guard) {
	s.states = g
}

// SetUndo 注入自定义 UndoStackService（测试时可用 SetClock 注入假时钟）
func (s *Service) SetUndo(u *UndoStackService) {
	s.undo = u
}

// GetUndo 获取当前 UndoStackService（handler/测试访问）
func (s *Service) GetUndo() *UndoStackService {
	if s.undo == nil {
		s.undo = NewUndoStackService()
	}
	return s.undo
}

// GetDB 暴露底层 GORM DB（供同步引擎/组态等高级特性使用）
func (s *Service) GetDB() *gorm.DB {
	return s.db
}

// GetSandbox 获取沙箱编辑服务
func (s *Service) GetSandbox() *BOMSandboxService {
	return s.sandbox
}

// GetBackup 获取操作前备份服务
func (s *Service) GetBackup() *BOMBackupService {
	return s.backup
}

// GetApprovalQueue 获取审核队列服务
func (s *Service) GetApprovalQueue() *BOMApprovalService {
	return s.approvalQueue
}

// GetScopePassword 获取作用域密码服务
func (s *Service) GetScopePassword() *BOMScopePasswordService {
	return s.scopePassword
}

// TraceLineage 委托给 lineage 服务
func (s *Service) TraceLineage(ctx context.Context, bomID model.ID) (*LineageResult, error) {
	return s.lineage.TraceLineage(ctx, bomID)
}

// GetContextualBOM 委托给 lineage 服务
func (s *Service) GetContextualBOM(ctx context.Context, bomID model.ID) (*ContextualBOM, error) {
	return s.lineage.GetContextualBOM(ctx, bomID)
}

// ListProjectBOMsTree 委托给 lineage 服务：列出项目下完整 BOM 树
func (s *Service) ListProjectBOMsTree(ctx context.Context, projectID model.ID) (*ProjectBOMTree, error) {
	return s.lineage.ListProjectBOMsTree(ctx, projectID)
}

// EnsureProjectBOMs 委托给 lineage 服务：确保项目下BOM数据完整（幂等补建）
func (s *Service) EnsureProjectBOMs(ctx context.Context, projectID model.ID) error {
	return s.lineage.EnsureProjectBOMs(ctx, projectID)
}

// GetBOMItemTree 委托给 lineage 服务：获取BOM完整物料项递归树（子系统→组件→零配件）
func (s *Service) GetBOMItemTree(ctx context.Context, bomID model.ID) (*BOMItemTreeNode, error) {
	return s.lineage.GetBOMItemTree(ctx, bomID)
}

// ListAuditLogs 委托给 audit 服务
func (s *Service) ListAuditLogs(ctx context.Context, filter AuditLogFilter) ([]model.BOMAuditLog, int64, error) {
	return s.audit.ListAuditLogs(ctx, filter)
}

// RecordAudit 委托给 audit 服务
func (s *Service) RecordAudit(ctx context.Context, in AuditLogInput) error {
	return s.audit.RecordAudit(ctx, in)
}

// RestoreFromAudit 委托给 audit 服务
func (s *Service) RestoreFromAudit(ctx context.Context, entityType string, entityID model.ID, targetTime time.Time) error {
	return s.audit.RestoreFromAudit(ctx, entityType, entityID, targetTime)
}

func (s *Service) invalidateProductionCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.ProductionInvalidate()...)
}

type CreateOrderInput struct {
	ProductID  model.ID
	BOMID      *model.ID
	ProjectID  *model.ID
	BatchID    *model.ID
	PlannedQty int
	Remark     string
	UserID     model.ID
}

type WorkReportInput struct {
	OrderID      model.ID
	OperationSeq int
	Qty          int
	Remark       string
	UserID       model.ID
}

func (s *Service) ListProducts(ctx context.Context, q query.Page) (*query.Result[model.Product], error) {
	if s.cache == nil {
		return s.listProductsDB(ctx, q)
	}
	key := cachekeys.ProductsList(q.Page, q.PageSize, q.Search)
	var result query.Result[model.Product]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listProductsDB(ctx, q)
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

func (s *Service) listProductsDB(ctx context.Context, q query.Page) (*query.Result[model.Product], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Product{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Product
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("code ASC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Product]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetProduct(ctx context.Context, id model.ID) (*model.Product, error) {
	var p model.Product
	if err := s.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (s *Service) CreateProduct(ctx context.Context, p *model.Product) error {
	if p.Code == "" || p.Name == "" {
		return errors.New("编码和名称必填")
	}
	if p.Unit == "" {
		p.Unit = "pcs"
	}
	if p.ID.IsEmpty() {
		p.ID = model.ID(idgen.ProductID())
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCT_CREATED",
				AggregateType: "product",
				AggregateID:   p.ID,
				EventData:     p,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateProductionCache(ctx)
	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, id model.ID, updates map[string]interface{}) (*model.Product, error) {
	oldProduct, err := s.GetProduct(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Product{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCT_UPDATED",
				AggregateType: "product",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old": oldProduct, "updates": updates},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetProduct(ctx, id)
}

func (s *Service) DeleteProduct(ctx context.Context, id model.ID) error {
	var bomCount int64
	if err := s.db.WithContext(ctx).Model(&model.BOM{}).Where("product_id = ?", id).Count(&bomCount).Error; err != nil {
		return err
	}
	if bomCount > 0 {
		return errors.New("产品存在关联 BOM，无法删除")
	}
	var orderCount int64
	if err := s.db.WithContext(ctx).Model(&model.ProductionOrder{}).Where("product_id = ?", id).Count(&orderCount).Error; err != nil {
		return err
	}
	if orderCount > 0 {
		return errors.New("产品存在关联生产工单，无法删除")
	}
	oldProduct, err := s.GetProduct(ctx, id)
	if err != nil {
		return err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.Product{}, "id = ?", id)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCT_DELETED",
				AggregateType: "product",
				AggregateID:   id,
				EventData:     oldProduct,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateProductionCache(ctx)
	return nil
}

type BOMItemInput struct {
	MaterialID   model.ID
	Quantity     float64
	Unit         string
	Level        int
	PositionNo   string
	IsKeyPart    bool
	ProcessStage string
	SubProcess   string
	SubsystemID  *model.ID
	ScrapRate    float64
	LaborMinutes float64
	SortOrder    int
	ParentItemID *model.ID
	// v4.2 BOM Studio 深化 - 基础属性
	Spec            string
	ItemType        string
	ItemNo          string
	DrawingNo       string
	MaterialVersion string
	IsVirtual       bool
	IsAuxiliary     bool
	IsCritical      bool
	LeadTimeDays    int
	// 工序相关
	Workstation  string
	OperationSeq int
	SetupMinutes float64
	RunMinutes   float64
	ToolingCode  string
	// 数量与损耗
	ConstructionScrapRate float64
	// 成本
	UnitPrice       float64
	UnitPriceQuoted float64
	// 供应
	SupplierID *model.ID
	// 工程 BOM 字段
	InstallationPoint string
	PointCode         string
	CableLength       float64
	CableSpec         string
	// 扩展字段
	MakeOrBuy    string
	MaterialType string
	Remark       string
	CustomFields string
	Model3D      string
}

type CreateBOMInput struct {
	ProductID     model.ID
	Version       string
	Remark        string
	IsActive      bool
	ProjectID     *model.ID
	BatchID       *model.ID
	CorrelationID *model.ID
	Items         []BOMItemInput
	Subsystems    []BOMSubsystemInput
}

type BOMSubsystemInput struct {
	Code      string
	Name      string
	SortOrder int
	Remark    string
}

func (s *Service) GetBOM(ctx context.Context, id model.ID) (*model.BOM, error) {
	var bom model.BOM
	err := s.db.WithContext(ctx).
		Preload("Product").
		Preload("Subsystems", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order ASC, code ASC") }).
		Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order ASC, item_no ASC, id ASC") }).
		Preload("Items.Material").
		First(&bom, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &bom, nil
}

func (s *Service) CreateBOM(ctx context.Context, in CreateBOMInput) (*model.BOM, error) {
	if in.Version == "" {
		in.Version = "1.0"
	}
	bomID := model.NewUUID()
	productID := in.ProductID
	bom := model.BOM{
		ID:            bomID,
		ProductID:     &productID,
		Version:       in.Version,
		IsActive:      in.IsActive,
		Remark:        in.Remark,
		BomNo:         fmt.Sprintf("BOM-%s-%s", in.ProductID, in.Version),
		Status:        "draft",
		ProjectID:     in.ProjectID,
		BatchID:       in.BatchID,
		CorrelationID: in.CorrelationID,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsActive {
			if err := tx.Model(&model.BOM{}).Where("product_id = ?", in.ProductID).Update("is_active", false).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&bom).Error; err != nil {
			return err
		}
		// 创建子系统
		subIDMap := make(map[string]model.ID) // code -> id
		for i, sub := range in.Subsystems {
			subID := model.NewUUID()
			subIDMap[sub.Code] = subID
			if err := tx.Create(&model.BOMSubsystem{
				ID:        subID,
				BOMID:     bomID,
				Code:      sub.Code,
				Name:      sub.Name,
				SortOrder: sub.SortOrder,
				Remark:    sub.Remark,
			}).Error; err != nil {
				return fmt.Errorf("创建子系统失败: %w", err)
			}
			_ = i
		}
		for i, item := range in.Items {
			unit := item.Unit
			if unit == "" {
				unit = "pcs"
			}
			level := item.Level
			if level <= 0 {
				level = 4
			}
			var subID *model.ID
			if item.SubsystemID != nil {
				if mapped, ok := subIDMap[string(*item.SubsystemID)]; ok {
					sid := mapped
					subID = &sid
				}
			}
			bomItem := model.BOMItem{
				ID:                    model.NewUUID(),
				BOMID:                 bomID,
				MaterialID:            item.MaterialID,
				ParentItemID:          item.ParentItemID,
				Quantity:              item.Quantity,
				Unit:                  unit,
				Level:                 level,
				PositionNo:            item.PositionNo,
				SortOrder:             item.SortOrder,
				SubsystemID:           subID,
				// 基础属性
				Spec:            item.Spec,
				ItemType:        item.ItemType,
				ItemNo:          item.ItemNo,
				DrawingNo:       item.DrawingNo,
				MaterialVersion: item.MaterialVersion,
				MakeOrBuy:       item.MakeOrBuy,
				IsVirtual:       item.IsVirtual,
				IsAuxiliary:     item.IsAuxiliary,
				IsCritical:      item.IsCritical,
				IsKeyPart:       item.IsKeyPart,
				LeadTimeDays:    item.LeadTimeDays,
				// 工序相关
				ProcessStage: item.ProcessStage,
				SubProcess:   item.SubProcess,
				Workstation:  item.Workstation,
				OperationSeq: item.OperationSeq,
				SetupMinutes: item.SetupMinutes,
				RunMinutes:   item.RunMinutes,
				LaborMinutes: item.LaborMinutes,
				ToolingCode:  item.ToolingCode,
				// 数量与损耗
				ScrapRate:             item.ScrapRate,
				ConstructionScrapRate: item.ConstructionScrapRate,
				// 成本
				UnitPrice:       item.UnitPrice,
				UnitPriceQuoted: item.UnitPriceQuoted,
				// 供应
				SupplierID: item.SupplierID,
				// 工程 BOM
				InstallationPoint: item.InstallationPoint,
				PointCode:         item.PointCode,
				CableLength:       item.CableLength,
				CableSpec:         item.CableSpec,
				// 扩展
				MaterialType: item.MaterialType,
				Remark:       item.Remark,
			}
			cfNormC := normalizeJSONString(item.CustomFields)
			m3dNormC := normalizeJSONString(item.Model3D)
			bomItem.CustomFields = nil
			bomItem.Model3D = nil
			if cfNormC != "null" {
				bomItem.CustomFields = &cfNormC
			}
			if m3dNormC != "null" {
				bomItem.Model3D = &m3dNormC
			}
			if item.SortOrder == 0 {
				bomItem.SortOrder = i + 1
			}
			if err := tx.Create(&bomItem).Error; err != nil {
				return err
			}
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BOM_CREATED",
				AggregateType: "bom",
				AggregateID:   bomID,
				EventData:     bom,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetBOM(ctx, bomID)
}

func (s *Service) UpdateBOM(ctx context.Context, id model.ID, in CreateBOMInput) (*model.BOM, error) {
	bom, err := s.GetBOM(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsActive {
			if err := tx.Model(&model.BOM{}).Where("product_id = ? AND id != ?", bom.ProductID, id).Update("is_active", false).Error; err != nil {
				return err
			}
		}
		updates := map[string]interface{}{
			"version":    in.Version,
			"remark":     in.Remark,
			"is_active":  in.IsActive,
			"updated_at": time.Now(),
		}
		if in.Version != "" {
			pidStr := ""
			if bom.ProductID != nil {
				pidStr = bom.ProductID.String()
			}
			updates["bom_no"] = fmt.Sprintf("BOM-%s-%s", pidStr, in.Version)
		}
		if err := tx.Model(bom).Updates(updates).Error; err != nil {
			return err
		}
		// 删除旧的子系统和项目（先删项目再删子系统）
		if err := tx.Where("bom_id = ?", id).Delete(&model.BOMItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bom_id = ?", id).Delete(&model.BOMSubsystem{}).Error; err != nil {
			return err
		}
		// 创建子系统
		subIDMap := make(map[string]model.ID)
		for _, sub := range in.Subsystems {
			subID := model.NewUUID()
			subIDMap[sub.Code] = subID
			if err := tx.Create(&model.BOMSubsystem{
				ID:        subID,
				BOMID:     id,
				Code:      sub.Code,
				Name:      sub.Name,
				SortOrder: sub.SortOrder,
				Remark:    sub.Remark,
			}).Error; err != nil {
				return err
			}
		}
		for i, item := range in.Items {
			unit := item.Unit
			if unit == "" {
				unit = "pcs"
			}
			level := item.Level
			if level <= 0 {
				level = 4
			}
			var subID *model.ID
			if item.SubsystemID != nil {
				if mapped, ok := subIDMap[string(*item.SubsystemID)]; ok {
					sid := mapped
					subID = &sid
				}
			}
			// 自定义字段：空值用 nil 指针，让 GORM 写入 SQL NULL（MySQL JSON 字段不接受空字符串）
			cfNorm := normalizeJSONString(item.CustomFields)
			m3dNorm := normalizeJSONString(item.Model3D)
			log.Printf("[UpdateBOM-debug] item[%d] material=%s cf_in=%q cf_norm=%q m3d_in=%q m3d_norm=%q\n",
				i, item.MaterialID, item.CustomFields, cfNorm, item.Model3D, m3dNorm)
			bomItem := model.BOMItem{
				ID:                    model.NewUUID(),
				BOMID:                 id,
				MaterialID:            item.MaterialID,
				ParentItemID:          item.ParentItemID,
				Quantity:              item.Quantity,
				Unit:                  unit,
				Level:                 level,
				PositionNo:            item.PositionNo,
				SortOrder:             item.SortOrder,
				SubsystemID:           subID,
				// 基础属性
				Spec:            item.Spec,
				ItemType:        item.ItemType,
				ItemNo:          item.ItemNo,
				DrawingNo:       item.DrawingNo,
				MaterialVersion: item.MaterialVersion,
				MakeOrBuy:       item.MakeOrBuy,
				IsVirtual:       item.IsVirtual,
				IsAuxiliary:     item.IsAuxiliary,
				IsCritical:      item.IsCritical,
				IsKeyPart:       item.IsKeyPart,
				LeadTimeDays:    item.LeadTimeDays,
				// 工序相关
				ProcessStage: item.ProcessStage,
				SubProcess:   item.SubProcess,
				Workstation:  item.Workstation,
				OperationSeq: item.OperationSeq,
				SetupMinutes: item.SetupMinutes,
				RunMinutes:   item.RunMinutes,
				LaborMinutes: item.LaborMinutes,
				ToolingCode:  item.ToolingCode,
				// 数量与损耗
				ScrapRate:             item.ScrapRate,
				ConstructionScrapRate: item.ConstructionScrapRate,
				// 成本
				UnitPrice:       item.UnitPrice,
				UnitPriceQuoted: item.UnitPriceQuoted,
				// 供应
				SupplierID: item.SupplierID,
				// 工程 BOM
				InstallationPoint: item.InstallationPoint,
				PointCode:         item.PointCode,
				CableLength:       item.CableLength,
				CableSpec:         item.CableSpec,
				// 扩展
				MaterialType: item.MaterialType,
				Remark:       item.Remark,
			}
			// 自定义字段：空值用 nil 指针，让 GORM 写入 SQL NULL（MySQL JSON 字段不接受空字符串）
			bomItem.CustomFields = nil
			bomItem.Model3D = nil
			if cfNorm != "null" {
				bomItem.CustomFields = &cfNorm
			}
			if m3dNorm != "null" {
				bomItem.Model3D = &m3dNorm
			}
			if item.SortOrder == 0 {
				bomItem.SortOrder = i + 1
			}
			if err := tx.Create(&bomItem).Error; err != nil {
				return err
			}
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BOM_UPDATED",
				AggregateType: "bom",
				AggregateID:   id,
				EventData:     map[string]interface{}{"old": bom, "input": in},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetBOM(ctx, id)
}

func (s *Service) ActivateBOM(ctx context.Context, id model.ID) (*model.BOM, error) {
	bom, err := s.GetBOM(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.BOM{}).Where("product_id = ?", bom.ProductID).Update("is_active", false).Error; err != nil {
			return err
		}
		if err := tx.Model(bom).Update("is_active", true).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BOM_ACTIVATED",
				AggregateType: "bom",
				AggregateID:   id,
				EventData:     bom,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetBOM(ctx, id)
}

func (s *Service) DeleteBOM(ctx context.Context, id model.ID) error {
	bom, err := s.GetBOM(ctx, id)
	if err != nil {
		return err
	}
	if bom.IsActive {
		return errors.New("激活中的 BOM 不可删除")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("bom_id = ?", id).Delete(&model.BOMItem{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.BOM{}, "id = ?", id)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "BOM_DELETED",
				AggregateType: "bom",
				AggregateID:   id,
				EventData:     bom,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateProductionCache(ctx)
	return nil
}

func (s *Service) ListBOMs(ctx context.Context, productID model.ID, scope query.Scope) ([]model.BOM, error) {
	return s.listBOMsDB(ctx, productID, scope)
}

func (s *Service) listBOMsDB(ctx context.Context, productID model.ID, scope query.Scope) ([]model.BOM, error) {
	var boms []model.BOM
	dbq := s.db.WithContext(ctx).
		Preload("Items").
		Preload("Items.Material").
		Where("product_id = ?", productID)
	// 应用scope过滤：在项目上下文下只显示该项目关联的BOM
	if scope.ProjectID != "" || scope.BatchID != "" || scope.CorrelationID != "" {
		dbq = query.ApplyScope(dbq, scope)
	}
	err := dbq.Order("version DESC").Find(&boms).Error
	return boms, err
}

func (s *Service) ListAllBOMs(ctx context.Context, q query.Page) (*query.Result[model.BOM], error) {
	if s.cache == nil {
		return s.listAllBOMsDB(ctx, q)
	}
	key := cachekeys.AllBOMsList(q.Page, q.PageSize, q.Search, q.ProjectID)
	var result query.Result[model.BOM]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listAllBOMsDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	return &result, err
}

func (s *Service) listAllBOMsDB(ctx context.Context, q query.Page) (*query.Result[model.BOM], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.BOM{}).
		Preload("Product").
		Preload("Items").
		Preload("Items.Material")
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Joins("JOIN products ON products.id = boms.product_id").
			Where("products.name LIKE ? OR products.code LIKE ?", like, like)
	}
	// 应用scope过滤（project_id / batch_id / correlation_id）
	scope := query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID)
	dbq = query.ApplyScope(dbq, scope)
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.BOM
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.BOM]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) ListOrders(ctx context.Context, q query.Page) (*query.Result[model.ProductionOrder], error) {
	if s.cache == nil {
		return s.listOrdersDB(ctx, q)
	}
	key := cachekeys.ProductionOrdersList(q.Page, q.PageSize, q.Status, q.Search, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.ProductionOrder]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listOrdersDB(ctx, q)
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

func (s *Service) listOrdersDB(ctx context.Context, q query.Page) (*query.Result[model.ProductionOrder], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.ProductionOrder{}).Preload("Product")
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.Search != "" {
		dbq = dbq.Where("production_order_no LIKE ?", "%"+q.Search+"%")
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.ProductionOrder
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.ProductionOrder]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetOrder(ctx context.Context, id model.ID) (*model.ProductionOrder, error) {
	var order model.ProductionOrder
	err := s.db.WithContext(ctx).
		Preload("Product").
		Preload("BOM").
		Preload("BOM.Items").
		Preload("BOM.Items.Material").
		Preload("WorkReports").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (s *Service) CreateOrder(ctx context.Context, in CreateOrderInput) (*model.ProductionOrder, error) {
	if in.PlannedQty < 1 {
		return nil, errors.New("计划数量必须大于 0")
	}
	resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID)
	if err != nil {
		return nil, err
	}
	if err := guard.CheckProductionAllowed(ctx, s.db, resolved.BatchID); err != nil {
		return nil, err
	}
	orderNo, err := s.generateOrderNo(ctx)
	if err != nil {
		return nil, err
	}
	order := model.ProductionOrder{
		ID:                model.ID(idgen.ProductionOrderID()),
		ProductionOrderNo: orderNo,
		ProductID:         in.ProductID,
		BOMID:             in.BOMID,
		CorrelationID:     resolved.CorrelationID,
		ProjectID:         resolved.ProjectID,
		BatchID:           resolved.BatchID,
		Status:            "planned",
		PlannedQty:        in.PlannedQty,
		Remark:            in.Remark,
		CreatedBy:         &in.UserID,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		corr := resolved.CorrelationID
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "PRODUCTION_ORDER_CREATED",
			AggregateType: "production_order",
			AggregateID:   order.ID,
			CorrelationID: &corr,
			UserID:        &in.UserID,
			EventData:     order,
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetOrder(ctx, order.ID)
}

func (s *Service) Transition(ctx context.Context, orderID model.ID, action string, userID model.ID) (*model.ProductionOrder, error) {
	newStatus, ok := domain.ActionToStatus(action)
	if !ok {
		return nil, errors.New("未知操作")
	}
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if !s.states.CanTransition(ctx, "production_order", order.Status, newStatus, domain.CanTransition) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, order.Status, newStatus)
	}
	if newStatus == "in_progress" {
		if err := guard.CheckProductionAllowed(ctx, s.db, order.BatchID); err != nil {
			return nil, err
		}
	}

	updates := map[string]interface{}{"status": newStatus}
	now := time.Now()
	if newStatus == "in_progress" && order.StartDate == nil {
		updates["start_date"] = now
	}
	if newStatus == "completed" {
		updates["end_date"] = now
		updates["actual_qty"] = order.PlannedQty
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.ProductionOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "PRODUCTION_ORDER_" + newStatus,
			AggregateType: "production_order",
			AggregateID:   orderID,
			CorrelationID: &order.CorrelationID,
			UserID:        &userID,
			EventData:     map[string]string{"from": order.Status, "to": newStatus},
		})
	})
	if err != nil {
		return nil, err
	}
	if s.approval != nil {
		_ = s.approval.Record(ctx, approval.RecordInput{
			EntityType: "production_order",
			EntityID:   orderID,
			Action:     action,
			FromStatus: order.Status,
			ToStatus:   newStatus,
			ActorID:    userID,
		})
	}
	if s.workflow != nil {
		switch newStatus {
		case "in_progress":
			_ = s.workflow.OnProductionStart(ctx, orderID, userID)
		case "completed":
			_ = s.workflow.OnProductionComplete(ctx, orderID, userID)
		}
	}
	s.invalidateProductionCache(ctx)
	return s.GetOrder(ctx, orderID)
}

func (s *Service) ReportWork(ctx context.Context, in WorkReportInput) (*model.WorkReport, error) {
	order, err := s.GetOrder(ctx, in.OrderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "in_progress" && order.Status != "released" {
		return nil, errors.New("仅进行中工单可报工")
	}
	report := model.WorkReport{
		ID:           model.NewUUID(),
		OrderID:      in.OrderID,
		OperationSeq: in.OperationSeq,
		Qty:          in.Qty,
		Remark:       in.Remark,
		ReportedBy:   &in.UserID,
		ReportedAt:   time.Now(),
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&report).Error; err != nil {
			return err
		}
		var total int
		tx.Model(&model.WorkReport{}).Where("order_id = ?", in.OrderID).Select("COALESCE(SUM(qty),0)").Scan(&total)
		if err := tx.Model(&model.ProductionOrder{}).Where("id = ?", in.OrderID).Update("actual_qty", total).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORK_REPORTED",
			AggregateType: "production_order",
			AggregateID:   in.OrderID,
			CorrelationID: &order.CorrelationID,
			UserID:        &in.UserID,
			EventData:     report,
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return &report, nil
}

type UpdateOrderInput struct {
	Remark     string
	PlannedQty *int
}

func (s *Service) UpdateOrder(ctx context.Context, orderID model.ID, in UpdateOrderInput) (*model.ProductionOrder, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "planned" {
		return nil, errors.New("仅计划中工单可编辑")
	}
	updates := map[string]interface{}{}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if in.PlannedQty != nil && *in.PlannedQty > 0 {
		updates["planned_qty"] = *in.PlannedQty
	}
	if len(updates) == 0 {
		return order, nil
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(order).Updates(updates).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCTION_ORDER_UPDATED",
				AggregateType: "production_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     map[string]interface{}{"old": order, "updates": updates},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetOrder(ctx, orderID)
}

func (s *Service) ReviseOrder(ctx context.Context, orderID model.ID, reason string) (*model.ProductionOrder, error) {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{"released": true, "in_progress": true, "paused": true, "quality_check": true}
	if !allowed[order.Status] {
		return nil, errors.New("当前状态不可退回修正")
	}
	remark := order.Remark
	if reason != "" {
		if remark != "" {
			remark += " | "
		}
		remark += "修正: " + reason
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(order).Updates(map[string]interface{}{
			"status": "planned", "remark": remark,
		}).Error; err != nil {
			return err
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCTION_ORDER_REVISED",
				AggregateType: "production_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     map[string]interface{}{"from_status": order.Status, "to_status": "planned", "reason": reason},
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateProductionCache(ctx)
	return s.GetOrder(ctx, orderID)
}

func (s *Service) DeleteOrder(ctx context.Context, orderID model.ID) error {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "planned" {
		return errors.New("仅计划中工单可删除")
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.ProductionOrder{}, "id = ?", orderID)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if res.Error != nil {
			return res.Error
		}
		if s.trace != nil {
			if err := s.trace.Record(ctx, trace.RecordInput{
				EventType:     "PRODUCTION_ORDER_DELETED",
				AggregateType: "production_order",
				AggregateID:   orderID,
				CorrelationID: &order.CorrelationID,
				EventData:     order,
			}); err != nil {
				return fmt.Errorf("记录追溯事件失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.invalidateProductionCache(ctx)
	return nil
}

func (s *Service) generateOrderNo(ctx context.Context) (string, error) {
	prefix := settings.Prefix(ctx, s.db, "numbering.mo_prefix", "MO")
	return docno.Sequential(ctx, s.db, prefix, &model.ProductionOrder{}, "production_order_no")
}

package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// =========================
// 同步引擎
// =========================

// BOMSyncEngine 跨层级 BOM 同步引擎
type BOMSyncEngine struct {
	db    *gorm.DB
	trace *trace.Service
}

// NewBOMSyncEngine 创建同步引擎
func NewBOMSyncEngine(db *gorm.DB, traceSvc *trace.Service) *BOMSyncEngine {
	return &BOMSyncEngine{db: db, trace: traceSvc}
}

// SyncResult 同步结果
type SyncResult struct {
	SourceBOMID  model.ID             `json:"source_bom_id"`
	TargetBOMID  model.ID             `json:"target_bom_id"`
	SyncType     string               `json:"sync_type"`
	AddedItems   []model.BOMItem      `json:"added_items"`
	UpdatedItems []model.BOMItem      `json:"updated_items"`
	RemovedItems []string             `json:"removed_items"`
	Notifications []model.BOMChangeNotification `json:"notifications"`
	Duration     time.Duration        `json:"duration"`
}

// SyncBOM 执行同步
func (e *BOMSyncEngine) SyncBOM(ctx context.Context, ruleID model.ID, userID model.ID) (*SyncResult, error) {
	start := time.Now()
	var rule model.BOMSyncRule
	if err := e.db.WithContext(ctx).First(&rule, "id = ?", ruleID).Error; err != nil {
		return nil, fmt.Errorf("同步规则不存在: %w", err)
	}
	if !rule.IsActive {
		return nil, errors.New("同步规则已禁用")
	}

	// 加载源/目标 BOM 物料
	var sourceItems, targetItems []model.BOMItem
	if err := e.db.WithContext(ctx).Where("bom_id = ?", rule.SourceBOMID).Find(&sourceItems).Error; err != nil {
		return nil, err
	}
	if err := e.db.WithContext(ctx).Where("bom_id = ?", rule.TargetBOMID).Find(&targetItems).Error; err != nil {
		return nil, err
	}

	result := &SyncResult{
		SourceBOMID: rule.SourceBOMID,
		TargetBOMID: rule.TargetBOMID,
		SyncType:    rule.SyncStrategy,
	}

	// 构建索引：material_id -> BOMItem
	sourceIdx := make(map[string]model.BOMItem)
	for _, it := range sourceItems {
		sourceIdx[it.MaterialID.String()] = it
	}
	targetIdx := make(map[string]model.BOMItem)
	for _, it := range targetItems {
		targetIdx[it.MaterialID.String()] = it
	}

	// 事务：新增/更新/删除物料项
	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 源中存在但目标不存在的 → 新增
		for k, src := range sourceIdx {
			if _, exists := targetIdx[k]; !exists {
				newItem := src
				newItem.ID = model.NewUUID()
				newItem.BOMID = rule.TargetBOMID
				newItem.CreatedAt = time.Now()
				if err := tx.Create(&newItem).Error; err != nil {
					return err
				}
				result.AddedItems = append(result.AddedItems, newItem)
			}
		}

		// 2. 双方都存在的 → 冲突检测
		for k, src := range sourceIdx {
			if tgt, exists := targetIdx[k]; exists {
				if shouldUpdate(src, tgt, rule.ConflictRule) {
					tgt.Quantity = src.Quantity
					tgt.UnitPrice = src.UnitPrice
					tgt.PositionNo = src.PositionNo
					if err := tx.Save(&tgt).Error; err != nil {
						return err
					}
					result.UpdatedItems = append(result.UpdatedItems, tgt)
				}
			}
		}

		// 3. 目标中存在但源中不存在的 → 删除（仅全量同步）
		if rule.SyncStrategy == "full" {
			for k, tgt := range targetIdx {
				if _, exists := sourceIdx[k]; !exists {
					if err := tx.Delete(&tgt).Error; err != nil {
						return err
					}
					result.RemovedItems = append(result.RemovedItems, tgt.ID.String())
				}
			}
		}

		// 4. 记录同步时间
		now := time.Now()
		rule.LastSyncAt = &now
		if err := tx.Save(&rule).Error; err != nil {
			return err
		}

		// 5. 生成变更通知
		if rule.AutoNotify {
			notif := model.BOMChangeNotification{
				ID:         model.NewUUID(),
				BOMID:      rule.TargetBOMID,
				BOMScope:   rule.TargetScope,
				ChangeType: "sync",
				Severity:   "info",
				Status:     "pending",
				ChangedBy:  &userID,
			}
			extra := map[string]interface{}{
				"source_bom":  rule.SourceBOMID,
				"added":       len(result.AddedItems),
				"updated":     len(result.UpdatedItems),
				"removed":     len(result.RemovedItems),
			}
			extraJSON, _ := json.Marshal(extra)
			notif.NewValue = extraJSON
			if err := tx.Create(&notif).Error; err != nil {
				return err
			}
			result.Notifications = append(result.Notifications, notif)
		}

		// 6. 记录追溯事件
		if e.trace != nil {
			_ = e.trace.Record(ctx, trace.RecordInput{
				EventType:     "BOM_SYNC_EXECUTED",
				AggregateType: "bom",
				AggregateID:   rule.TargetBOMID,
				UserID:        &userID,
				EventData: map[string]interface{}{
					"source":     rule.SourceBOMID,
					"target":     rule.TargetBOMID,
					"added":      len(result.AddedItems),
					"updated":    len(result.UpdatedItems),
					"removed":    len(result.RemovedItems),
				},
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	result.Duration = time.Since(start)
	return result, nil
}

// SyncBOMWithRetry 带重试的同步执行
func (e *BOMSyncEngine) SyncBOMWithRetry(ctx context.Context, ruleID model.ID, userID model.ID) (*SyncResult, error) {
	var lastErr error
	backoffs := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second}

	for attempt := 0; attempt <= len(backoffs); attempt++ {
		result, err := e.SyncBOM(ctx, ruleID, userID)
		if err == nil {
			// 成功后重置重试计数
			e.db.WithContext(ctx).Model(&model.BOMSyncRule{}).Where("id = ?", ruleID).Updates(map[string]interface{}{
				"sync_retry_count":   0,
				"sync_last_error":    "",
				"sync_next_retry_at": nil,
			})
			return result, nil
		}

		lastErr = err
		retryCount := attempt + 1

		if attempt < len(backoffs) {
			// 更新重试状态
			nextRetry := time.Now().Add(backoffs[attempt])
			e.db.WithContext(ctx).Model(&model.BOMSyncRule{}).Where("id = ?", ruleID).Updates(map[string]interface{}{
				"sync_retry_count":   retryCount,
				"sync_last_error":    err.Error(),
				"sync_next_retry_at": nextRetry,
			})
			time.Sleep(backoffs[attempt])
		} else {
			// 最终失败：记录错误并创建告警通知
			e.db.WithContext(ctx).Model(&model.BOMSyncRule{}).Where("id = ?", ruleID).Updates(map[string]interface{}{
				"sync_retry_count": retryCount,
				"sync_last_error":  err.Error(),
			})

			var rule model.BOMSyncRule
			if e.db.WithContext(ctx).First(&rule, "id = ?", ruleID).Error == nil {
				notif := model.BOMChangeNotification{
					ID:         model.NewUUID(),
					BOMID:      rule.TargetBOMID,
					BOMScope:   rule.TargetScope,
					ChangeType: "sync_failed",
					Severity:   "critical",
					Status:     "pending",
					ChangedBy:  &userID,
					Remark:     fmt.Sprintf("同步失败(已重试%d次): %s", retryCount, err.Error()),
				}
				_ = e.db.WithContext(ctx).Create(&notif).Error
			}
		}
	}

	return nil, fmt.Errorf("同步失败(已重试%d次): %w", len(backoffs), lastErr)
}

// shouldUpdate 判断是否更新
func shouldUpdate(src, tgt model.BOMItem, rule string) bool {
	switch rule {
	case "source_wins":
		return true
	case "target_wins":
		return false
	default: // manual
		// 数量差异 > 1% 才更新
		if src.Quantity == 0 {
			return false
		}
		diff := (src.Quantity - tgt.Quantity) / src.Quantity
		return diff > 0.01 || diff < -0.01
	}
}

// =========================
// 批量操作
// =========================

// BatchCreateBOMItems 批量创建 BOM 物料项（单次 1000+）
func (s *Service) BatchCreateBOMItems(ctx context.Context, bomID model.ID, items []model.BOMItem, userID model.ID) (*BatchOpResult, error) {
	start := time.Now()
	opLog := model.BOMBatchOperation{
		ID:            model.NewUUID(),
		OperationType: "batch_create",
		TargetType:    "bom_item",
		TotalCount:    len(items),
		Status:        "processing",
		CreatedBy:     &userID,
	}
	result := &BatchOpResult{TotalCount: len(items)}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 批量插入：分批 200 条
		const batchSize = 200
		// 准备审计日志 + undo ops
		var auditLogs []model.BOMAuditLog
		var undoOps []UndoOp
		for i := 0; i < len(items); i += batchSize {
			end := i + batchSize
			if end > len(items) {
				end = len(items)
			}
			batch := items[i:end]
			for j := range batch {
				batch[j].ID = model.NewUUID()
				batch[j].BOMID = bomID
				batch[j].CreatedAt = time.Now()
				// 准备审计日志
				log := model.BOMAuditLog{
					ID:          model.NewUUID(),
					EntityType:  "bom_item",
					EntityID:    batch[j].ID,
					Action:      "create",
					ChangedBy:   &userID,
					ChangedAt:   time.Now(),
					BomScope:    "", // bomScope 在父级填充
				}
				auditLogs = append(auditLogs, log)
				// 准备 undo op（创建的物料项可被 undo 删除）
				newVal, _ := json.Marshal(map[string]interface{}{
					"bom_id":       batch[j].BOMID.String(),
					"material_id":  batch[j].MaterialID.String(),
					"quantity":     batch[j].Quantity,
					"unit_price":   batch[j].UnitPrice,
					"position_no":  batch[j].PositionNo,
					"unit":         batch[j].Unit,
					"level":        batch[j].Level,
					"lock_version": 0,
				})
				undoOps = append(undoOps, UndoOp{
					BOMID:      bomID.String(),
					UserID:     userID.String(),
					EntityType: UndoEntityBOMItem,
					EntityID:   batch[j].ID.String(),
					Action:     UndoOpCreate,
					OldValue:   "",
					NewValue:   string(newVal),
				})
			}
			if err := tx.CreateInBatches(batch, batchSize).Error; err != nil {
				return err
			}
			result.SuccessCount += len(batch)
		}

		// 批量记录审计日志
		if s.audit != nil && len(auditLogs) > 0 {
			_ = s.audit.RecordAuditBatch(ctx, auditLogs)
		}
		// v2.1: push undo ops
		if s.undo != nil {
			for _, op := range undoOps {
				s.undo.Push(op)
			}
		}
		return nil
	})

	if err != nil {
		opLog.Status = "failed"
		opLog.ErrorLog = err.Error()
		result.Errors = append(result.Errors, err.Error())
	} else {
		opLog.Status = "success"
		opLog.SuccessCount = result.SuccessCount
	}

	opLog.CompletedAt = &[]time.Time{time.Now()}[0]
	opLog.DurationMs = time.Since(start).Milliseconds()
	result.Duration = time.Since(start)
	result.OperationID = opLog.ID

	_ = s.db.WithContext(ctx).Create(&opLog).Error
	s.invalidateProductionCache(ctx)
	s.cache.InvalidatePrefixes(ctx, cachekeys.ProductionInvalidate()...)
	return result, err
}

// BatchUpdateBOMItems 批量更新 BOM 物料项
// v3.1 增强：完整持久化 + 变更通知 + updated_at 跟踪
func (s *Service) BatchUpdateBOMItems(ctx context.Context, items []model.BOMItem, userID model.ID) (*BatchOpResult, error) {
	start := time.Now()
	result := &BatchOpResult{TotalCount: len(items)}
	opLog := model.BOMBatchOperation{
		ID:            model.NewUUID(),
		OperationType: "batch_update",
		TargetType:    "bom_item",
		TotalCount:    len(items),
		Status:        "processing",
		CreatedBy:     &userID,
	}

	// 收集变更前数据（用于变更通知与冲突检测）
	oldItems := make(map[string]model.BOMItem, len(items))
	itemIDs := make([]string, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			result.FailedCount++
			result.Errors = append(result.Errors, "缺少 item.id")
			continue
		}
		itemIDs = append(itemIDs, it.ID.String())
	}
	if len(itemIDs) > 0 {
		var olds []model.BOMItem
		if err := s.db.WithContext(ctx).Where("id IN ?", itemIDs).Find(&olds).Error; err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("加载旧数据失败: %v", err))
		} else {
			for _, o := range olds {
				oldItems[o.ID.String()] = o
			}
		}
	}

	// 收集本批次涉及的 BOM（用于变更通知 scope）
	affectedBOMs := make(map[string]string)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var auditLogs []model.BOMAuditLog
		// v2.1: 收集本批次需要 push 到 undo 栈的 op
		var undoOps []UndoOp
		for _, item := range items {
			if item.ID == "" {
				continue
			}
			// v3.1: 使用 updated_at 作乐观锁——客户端可传 ExpectedUpdatedAt；缺省则直接更新
			// v2.1: 同时支持 lock_version 作乐观锁（双策略共存，client 任传其一）
			query := tx.Model(&model.BOMItem{}).Where("id = ?", item.ID)
			if !item.UpdatedAt.IsZero() {
				query = query.Where("updated_at = ? OR updated_at IS NULL", item.UpdatedAt)
			}
			if item.LockVersion > 0 {
				query = query.Where("lock_version = ?", item.LockVersion)
			}
			now := time.Now()
			res := query.Updates(map[string]interface{}{
				"quantity":     item.Quantity,
				"unit":         item.Unit,
				"unit_price":   item.UnitPrice,
				"position_no":  item.PositionNo,
				"is_key_part":  item.IsKeyPart,
				"lock_version": gorm.Expr("lock_version + 1"),
				"updated_at":   now,
			})
			if res.Error != nil {
				result.FailedCount++
				result.Errors = append(result.Errors, res.Error.Error())
				continue
			}
			if res.RowsAffected == 0 {
				result.FailedCount++
				result.Errors = append(result.Errors, fmt.Sprintf("item %s 更新失败（数据已被修改或不存在）", item.ID))
				continue
			}
			result.SuccessCount++

			// 准备审计日志
			auditLog := model.BOMAuditLog{
				ID:         model.NewUUID(),
				EntityType: "bom_item",
				EntityID:   item.ID,
				Action:     "update",
				ChangedBy:  &userID,
				ChangedAt:  now,
			}
			if old, ok := oldItems[item.ID.String()]; ok {
				oldVal, _ := json.Marshal(map[string]interface{}{
					"quantity":     old.Quantity,
					"unit_price":   old.UnitPrice,
					"position_no":  old.PositionNo,
					"lock_version": old.LockVersion,
				})
				newVal, _ := json.Marshal(map[string]interface{}{
					"quantity":     item.Quantity,
					"unit_price":   item.UnitPrice,
					"position_no":  item.PositionNo,
					"lock_version": old.LockVersion + 1,
				})
				auditLog.OldValue = string(oldVal)
				auditLog.NewValue = string(newVal)

				// 准备 undo op（物料项更新）
				undoOps = append(undoOps, UndoOp{
					BOMID:      old.BOMID.String(),
					UserID:     userID.String(),
					EntityType: UndoEntityBOMItem,
					EntityID:   item.ID.String(),
					Action:     UndoOpUpdate,
					OldValue:   string(oldVal),
					NewValue:   string(newVal),
				})
			}
			auditLogs = append(auditLogs, auditLog)

			// 收集 BOM scope
			if old, ok := oldItems[item.ID.String()]; ok {
				affectedBOMs[old.BOMID.String()] = ""
			}
		}

		// 批量记录审计日志
		if s.audit != nil && len(auditLogs) > 0 {
			_ = s.audit.RecordAuditBatch(ctx, auditLogs)
		}
		// v2.1: push undo ops
		if s.undo != nil {
			for _, op := range undoOps {
				s.undo.Push(op)
			}
		}
		return nil
	})

	// 写变更通知（每个受影响 BOM 一条）
	for bomIDStr := range affectedBOMs {
		oldVal, _ := json.Marshal(map[string]interface{}{"items": len(items)})
		newVal, _ := json.Marshal(map[string]interface{}{"items": len(items), "operation": "batch_update"})
		notif := model.BOMChangeNotification{
			ID:         model.NewUUID(),
			BOMID:      model.ID(bomIDStr),
			BOMScope:   "product", // 缺省；具体 scope 由前端的 BOM 详情回填
			ChangeType: "update",
			Severity:   "info",
			Status:     "pending",
			OldValue:   oldVal,
			NewValue:   newVal,
			ChangedBy:  &userID,
		}
		_ = s.db.WithContext(ctx).Create(&notif).Error
	}

	opLog.CompletedAt = &[]time.Time{time.Now()}[0]
	opLog.DurationMs = time.Since(start).Milliseconds()
	opLog.SuccessCount = result.SuccessCount
	opLog.FailedCount = result.FailedCount
	if result.FailedCount > 0 && result.SuccessCount > 0 {
		opLog.Status = "partial"
	} else if result.FailedCount == 0 {
		opLog.Status = "success"
	} else {
		opLog.Status = "failed"
	}
	_ = s.db.WithContext(ctx).Create(&opLog).Error
	s.invalidateProductionCache(ctx)
	s.InvalidateAllBOMCache(ctx)
	return result, err
}

// BatchDeleteBOMItems 批量删除
// v3.1 增强：删除前捕获旧值写入变更通知
func (s *Service) BatchDeleteBOMItems(ctx context.Context, itemIDs []string, userID model.ID) (*BatchOpResult, error) {
	start := time.Now()
	result := &BatchOpResult{TotalCount: len(itemIDs)}
	opLog := model.BOMBatchOperation{
		ID:            model.NewUUID(),
		OperationType: "batch_delete",
		TargetType:    "bom_item",
		TotalCount:    len(itemIDs),
		Status:        "processing",
		CreatedBy:     &userID,
	}

	// 加载待删除项的 BOM 归属，用于变更通知
	var olds []model.BOMItem
	if err := s.db.WithContext(ctx).Where("id IN ?", itemIDs).Find(&olds).Error; err == nil {
		affectedBOMs := make(map[string]int)
		for _, o := range olds {
			affectedBOMs[o.BOMID.String()]++
		}
		for bomID, cnt := range affectedBOMs {
			oldVal, _ := json.Marshal(map[string]interface{}{"items": cnt, "operation": "before_delete"})
			notif := model.BOMChangeNotification{
				ID:         model.NewUUID(),
				BOMID:      model.ID(bomID),
				BOMScope:   "product",
				ChangeType: "delete",
				Severity:   "warning",
				Status:     "pending",
				OldValue:   oldVal,
				ChangedBy:  &userID,
			}
			_ = s.db.WithContext(ctx).Create(&notif).Error
		}
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 准备审计日志 + undo ops
		var auditLogs []model.BOMAuditLog
		var undoOps []UndoOp
		now := time.Now()
		for _, old := range olds {
			oldVal, _ := json.Marshal(map[string]interface{}{
				"material_id":  old.MaterialID,
				"quantity":     old.Quantity,
				"unit_price":   old.UnitPrice,
				"position_no":  old.PositionNo,
				"lock_version": old.LockVersion,
			})
			auditLogs = append(auditLogs, model.BOMAuditLog{
				ID:         model.NewUUID(),
				EntityType: "bom_item",
				EntityID:   old.ID,
				Action:     "delete",
				OldValue:   string(oldVal),
				ChangedBy:  &userID,
				ChangedAt:  now,
			})
			// 准备 undo op（删除的物料项可被 undo 恢复）
			undoOps = append(undoOps, UndoOp{
				BOMID:      old.BOMID.String(),
				UserID:     userID.String(),
				EntityType: UndoEntityBOMItem,
				EntityID:   old.ID.String(),
				Action:     UndoOpDelete,
				OldValue:   string(oldVal),
				NewValue:   "",
			})
		}

		// 分批删除
		const batchSize = 200
		for i := 0; i < len(itemIDs); i += batchSize {
			end := i + batchSize
			if end > len(itemIDs) {
				end = len(itemIDs)
			}
			batch := itemIDs[i:end]
			res := tx.Where("id IN ?", batch).Delete(&model.BOMItem{})
			if res.Error != nil {
				return res.Error
			}
			result.SuccessCount += int(res.RowsAffected)
		}

		// 批量记录审计日志
		if s.audit != nil && len(auditLogs) > 0 {
			_ = s.audit.RecordAuditBatch(ctx, auditLogs)
		}
		// v2.1: push undo ops
		if s.undo != nil {
			for _, op := range undoOps {
				s.undo.Push(op)
			}
		}
		return nil
	})
	opLog.CompletedAt = &[]time.Time{time.Now()}[0]
	opLog.DurationMs = time.Since(start).Milliseconds()
	opLog.SuccessCount = result.SuccessCount
	if err != nil {
		opLog.Status = "failed"
	} else {
		opLog.Status = "success"
	}
	_ = s.db.WithContext(ctx).Create(&opLog).Error
	s.invalidateProductionCache(ctx)
	s.InvalidateAllBOMCache(ctx)
	return result, err
}

// BatchOpResult 批量操作结果
type BatchOpResult struct {
	OperationID model.ID   `json:"operation_id"`
	TotalCount  int        `json:"total_count"`
	SuccessCount int       `json:"success_count"`
	FailedCount int        `json:"failed_count"`
	Errors      []string  `json:"errors,omitempty"`
	Duration    time.Duration `json:"duration"`
}

// =========================
// 缓存键（已存在）
// =========================

// 注释：cachekeys.ProductionInvalidate() 已在 pkg/cachekeys 中定义

// =========================
// 数据校验
// =========================

// ValidationIssue 校验问题
type ValidationIssue struct {
	Severity   string `json:"severity"` // error/warning/info
	Code       string `json:"code"`
	Message    string `json:"message"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Field      string `json:"field,omitempty"`
}

// ValidateBOM 综合校验
func (s *Service) ValidateBOM(ctx context.Context, bomID model.ID) ([]ValidationIssue, error) {
	issues := make([]ValidationIssue, 0)
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, err
	}
	if bom.BomNo == "" {
		issues = append(issues, ValidationIssue{Severity: "error", Code: "BOM001", Message: "BOM编号不能为空", EntityType: "BOM", EntityID: bomID.String()})
	}
	if bom.Version == "" {
		issues = append(issues, ValidationIssue{Severity: "error", Code: "BOM002", Message: "BOM版本不能为空", EntityType: "BOM", EntityID: bomID.String()})
	}
	if bom.ProductID == nil || *bom.ProductID == "" {
		issues = append(issues, ValidationIssue{Severity: "error", Code: "BOM003", Message: "BOM必须关联产品", EntityType: "BOM", EntityID: bomID.String()})
	}

	// 校验物料项
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&items).Error; err != nil {
		return issues, err
	}
	if len(items) == 0 {
		issues = append(issues, ValidationIssue{Severity: "warning", Code: "BOM101", Message: "BOM没有任何物料项", EntityType: "BOM", EntityID: bomID.String()})
	}
	materialCount := make(map[string]int)
	for _, item := range items {
		if item.MaterialID == "" {
			issues = append(issues, ValidationIssue{Severity: "error", Code: "BOM010", Message: "物料项缺少物料ID", EntityType: "BOMItem", EntityID: item.ID.String()})
		}
		if item.Quantity <= 0 {
			issues = append(issues, ValidationIssue{Severity: "error", Code: "BOM011", Message: "物料数量必须大于0", EntityType: "BOMItem", EntityID: item.ID.String(), Field: "quantity"})
		}
		if item.Unit == "" {
			issues = append(issues, ValidationIssue{Severity: "warning", Code: "BOM012", Message: "物料单位为空", EntityType: "BOMItem", EntityID: item.ID.String(), Field: "unit"})
		}
		if item.IsKeyPart && item.UnitPrice == 0 {
			issues = append(issues, ValidationIssue{Severity: "info", Code: "BOM013", Message: "关键部件单价为0", EntityType: "BOMItem", EntityID: item.ID.String(), Field: "unit_price"})
		}
		materialCount[item.MaterialID.String()]++
	}
	// 检查重复物料
	for matID, cnt := range materialCount {
		if cnt > 1 {
			issues = append(issues, ValidationIssue{Severity: "warning", Code: "BOM020", Message: fmt.Sprintf("物料%s出现%d次，建议合并", matID, cnt), EntityType: "BOM", EntityID: bomID.String()})
		}
	}
	return issues, nil
}

// CrossLevelConsistency 跨层级一致性校验
func (s *Service) CrossLevelConsistency(ctx context.Context, bomID model.ID) ([]ValidationIssue, error) {
	issues := make([]ValidationIssue, 0)
	// 找父 BOM
	var inheritance model.BOMInheritance
	if err := s.db.WithContext(ctx).Where("child_bom_id = ?", bomID).First(&inheritance).Error; err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return issues, nil // 无父级
		}
		return issues, err
	}
	// 比对子BOM与父BOM的物料差异
	var childItems, parentItems []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&childItems).Error; err != nil {
		return issues, err
	}
	if err := s.db.WithContext(ctx).Where("bom_id = ?", inheritance.ParentBOMID).Find(&parentItems).Error; err != nil {
		return issues, err
	}
	parentMap := make(map[string]float64)
	for _, p := range parentItems {
		parentMap[p.MaterialID.String()] = p.Quantity
	}
	for _, c := range childItems {
		if parentQty, ok := parentMap[c.MaterialID.String()]; ok {
			if c.Quantity > parentQty*2 {
				issues = append(issues, ValidationIssue{
					Severity: "warning", Code: "CROSS001",
					Message: fmt.Sprintf("子BOM数量(%v)超过父BOM数量(%v)的2倍", c.Quantity, parentQty),
					EntityType: "BOMItem", EntityID: c.ID.String(),
				})
			}
		}
	}
	return issues, nil
}

// =========================
// 优化建议引擎（v3.1 新增）
// =========================

// OptimizationSuggestion 优化建议
type OptimizationSuggestion struct {
	ID             string  `json:"id"`
	Type           string  `json:"type"`           // duplicate/qty_abnormal/zero_price/substitute_recommend/stock_short
	Severity       string  `json:"severity"`       // high/medium/low
	Message        string  `json:"message"`
	EntityType     string  `json:"entity_type"`    // BOM / BOMItem
	EntityID       string  `json:"entity_id"`
	Field          string  `json:"field,omitempty"`
	CurrentValue   interface{} `json:"current_value,omitempty"`
	SuggestedValue interface{} `json:"suggested_value,omitempty"`
	ImpactScore    float64 `json:"impact_score"`   // 0-100
	Action         string  `json:"action"`         // apply/skip
	AutoApplicable bool    `json:"auto_applicable"`
}

// OptimizeBOM 综合优化分析
// 1. 重复物料合并建议
// 2. 数量异常（>1000 或 <0.001）检测
// 3. 关键件单价=0 检测
// 4. 替代件推荐（基于库存）
// 5. 库存不足预警
func (s *Service) OptimizeBOM(ctx context.Context, bomID model.ID) ([]OptimizationSuggestion, error) {
	suggestions := make([]OptimizationSuggestion, 0)
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, err
	}
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&items).Error; err != nil {
		return nil, err
	}

	// 1) 重复物料合并
	matIdx := make(map[string][]model.BOMItem)
	for _, it := range items {
		matIdx[it.MaterialID.String()] = append(matIdx[it.MaterialID.String()], it)
	}
	for matID, list := range matIdx {
		if len(list) > 1 {
			totalQty := 0.0
			for _, it := range list {
				totalQty += it.Quantity
			}
			suggestions = append(suggestions, OptimizationSuggestion{
				ID:           fmt.Sprintf("opt-dup-%s", matID),
				Type:         "duplicate",
				Severity:     "medium",
				Message:      fmt.Sprintf("物料 %s 出现 %d 次，建议合并为单行（总数量 %.3f）", matID, len(list), totalQty),
				EntityType:   "BOM",
				EntityID:     bomID.String(),
				CurrentValue: len(list),
				SuggestedValue: 1,
				ImpactScore: float64(len(list)-1) * 15,
				Action:         "manual",
				AutoApplicable: false,
			})
		}
	}

	// 2) 数量异常 + 3) 关键件单价=0
	for _, it := range items {
		if it.Quantity > 1000 {
			suggestions = append(suggestions, OptimizationSuggestion{
				ID:         fmt.Sprintf("opt-qty-%s", it.ID),
				Type:       "qty_abnormal",
				Severity:   "low",
				Message:    fmt.Sprintf("物料项 %s 数量 %.3f 异常大，请确认是否输入有误", it.ID, it.Quantity),
				EntityType: "BOMItem",
				EntityID:   it.ID.String(),
				Field:      "quantity",
				CurrentValue:   it.Quantity,
				SuggestedValue: 1.0,
				ImpactScore:    20,
				Action:         "manual",
				AutoApplicable: false,
			})
		}
		if it.Quantity < 0.001 && it.Quantity > 0 {
			suggestions = append(suggestions, OptimizationSuggestion{
				ID:         fmt.Sprintf("opt-qty2-%s", it.ID),
				Type:       "qty_abnormal",
				Severity:   "low",
				Message:    fmt.Sprintf("物料项 %s 数量 %.6f 异常小", it.ID, it.Quantity),
				EntityType: "BOMItem",
				EntityID:   it.ID.String(),
				Field:      "quantity",
				CurrentValue:   it.Quantity,
				ImpactScore:    10,
				Action:         "manual",
				AutoApplicable: false,
			})
		}
		if it.IsKeyPart && it.UnitPrice == 0 {
			suggestions = append(suggestions, OptimizationSuggestion{
				ID:         fmt.Sprintf("opt-price-%s", it.ID),
				Type:       "zero_price",
				Severity:   "high",
				Message:    fmt.Sprintf("关键件 %s 单价为 0，将影响成本核算", it.ID),
				EntityType: "BOMItem",
				EntityID:   it.ID.String(),
				Field:      "unit_price",
				CurrentValue:   0,
				SuggestedValue: "请录入实际单价",
				ImpactScore:    60,
				Action:         "manual",
				AutoApplicable: false,
			})
		}
	}

	// 4) 库存不足检测
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.MaterialID.String())
	}
	if len(ids) > 0 {
		var invs []model.Inventory
		if err := s.db.WithContext(ctx).Where("material_id IN ?", ids).Find(&invs).Error; err == nil {
			invIdx := make(map[string]float64, len(invs))
			for _, inv := range invs {
				invIdx[inv.MaterialID.String()] += inv.Quantity
			}
			for _, it := range items {
				stock := invIdx[it.MaterialID.String()]
				if stock < it.Quantity {
					suggestions = append(suggestions, OptimizationSuggestion{
						ID:         fmt.Sprintf("opt-stock-%s", it.ID),
						Type:       "stock_short",
						Severity:   "medium",
						Message:    fmt.Sprintf("物料 %s 库存 %.0f 不足以满足 BOM 需求 %.0f", it.MaterialID, stock, it.Quantity),
						EntityType: "BOMItem",
						EntityID:   it.ID.String(),
						CurrentValue:   stock,
						SuggestedValue: it.Quantity,
						ImpactScore:    40,
						Action:         "manual",
						AutoApplicable: false,
					})
				}
			}
		}
	}

	// 5) 替代件推荐（已有替代件的物料标记）
	for _, it := range items {
		var subCount int64
		_ = s.db.WithContext(ctx).Model(&model.BOMItemSubstitute{}).Where("bom_item_id = ?", it.ID).Count(&subCount).Error
		if subCount == 0 {
			suggestions = append(suggestions, OptimizationSuggestion{
				ID:         fmt.Sprintf("opt-sub-%s", it.ID),
				Type:       "substitute_recommend",
				Severity:   "info",
				Message:    fmt.Sprintf("物料 %s 尚未配置替代件，建议补充以提升供应链弹性", it.MaterialID),
				EntityType: "BOMItem",
				EntityID:   it.ID.String(),
				ImpactScore: 15,
				Action:         "manual",
				AutoApplicable: false,
			})
		}
	}

	// 按 impact_score 倒序
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].ImpactScore > suggestions[i].ImpactScore {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
	return suggestions, nil
}

// =========================
// Keyset 分页（v3.1 性能优化）
// =========================

// BOMItemCursor 游标（Keyset 分页用）
type BOMItemCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

// BOMItemKeysetResult 游标分页结果
type BOMItemKeysetResult struct {
	Items      []model.BOMItem `json:"items"`
	NextCursor *BOMItemCursor  `json:"next_cursor,omitempty"`
	HasMore    bool            `json:"has_more"`
}

// ListBOMItemsKeyset 基于 (created_at, id) 元组的 Keyset 分页
// 优势：1000+ 行物料查询 O(log N) 复杂度，OFFSET 性能差
// 依赖索引：idx_bom_items_bom_created_id (bom_id, created_at DESC, id DESC)
// 用法：首次 cursor=nil，返回 items + next_cursor；下一次传 next_cursor
func (s *Service) ListBOMItemsKeyset(ctx context.Context, bomID model.ID, cursor *BOMItemCursor, limit int) (*BOMItemKeysetResult, error) {
	if limit <= 0 || limit > 2000 {
		limit = 200
	}
	q := s.db.WithContext(ctx).
		Where("bom_id = ?", bomID).
		Order("created_at DESC, id DESC").
		Limit(limit + 1) // 多取 1 条用于判断 has_more

	if cursor != nil && !cursor.CreatedAt.IsZero() && cursor.ID != "" {
		q = q.Where("(created_at, id) < (?, ?)", cursor.CreatedAt, cursor.ID)
	}

	var items []model.BOMItem
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}

	result := &BOMItemKeysetResult{Items: []model.BOMItem{}, HasMore: false}
	if len(items) > limit {
		result.Items = items[:limit]
		result.HasMore = true
		last := items[limit-1]
		result.NextCursor = &BOMItemCursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID.String(),
		}
	} else {
		result.Items = items
		result.HasMore = false
	}
	return result, nil
}

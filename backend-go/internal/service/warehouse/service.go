package warehouse

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("记录不存在")
var ErrInsufficientStock = errors.New("库存不足，无法完成出库。请前往【仓储库存】核对可用库存，或前往【原料采购】补录采购单")

type Service struct {
	db    *gorm.DB
	trace *trace.Service
	cache *cache.Cache
}

func NewService(db *gorm.DB, traceSvc *trace.Service, c *cache.Cache) *Service {
	return &Service{db: db, trace: traceSvc, cache: c}
}

func (s *Service) invalidateWarehouseCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.WarehouseInvalidate()...)
}

type StockMovementInput struct {
	MaterialID    model.ID
	WarehouseID   model.ID
	LotNo         string
	Quantity      float64
	SourceType    string
	SourceID      *model.ID
	ReferenceNo   string
	CorrelationID *model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
	UserID        model.ID
}

func (s *Service) ListWarehouses(ctx context.Context) ([]model.Warehouse, error) {
	if s.cache == nil {
		return s.listWarehousesDB(ctx)
	}
	key := cachekeys.WarehousesList()
	var whs []model.Warehouse
	err := s.cache.GetJSON(ctx, key, &whs, cache.TTLList, func() ([]byte, error) {
		items, err := s.listWarehousesDB(ctx)
		if err != nil {
			return nil, err
		}
		return json.Marshal(items)
	})
	return whs, err
}

func (s *Service) listWarehousesDB(ctx context.Context) ([]model.Warehouse, error) {
	var whs []model.Warehouse
	err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("code ASC").Find(&whs).Error
	return whs, err
}

// v1.7.3-correction-phase2: 补全仓库主数据 CRUD(原 ListWarehouses 不支持写操作)
// 用户原话:"检查所有要求、代码和数据库,数据必须从数据库查出,并100%完成CRUD闭环"

func (s *Service) GetWarehouse(ctx context.Context, id model.ID) (*model.Warehouse, error) {
	var wh model.Warehouse
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&wh).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &wh, nil
}

func (s *Service) CreateWarehouse(ctx context.Context, wh *model.Warehouse) error {
	if wh.ID.IsEmpty() {
		wh.ID = model.ID(idgen.WarehouseID())
	}
	if err := s.db.WithContext(ctx).Create(wh).Error; err != nil {
		return err
	}
	s.invalidateWarehouseCache(ctx)
	return nil
}

func (s *Service) UpdateWarehouse(ctx context.Context, id model.ID, updates map[string]any) (*model.Warehouse, error) {
	if len(updates) == 0 {
		return s.GetWarehouse(ctx, id)
	}
	res := s.db.WithContext(ctx).Model(&model.Warehouse{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		// 没有更新并不一定意味着记录不存在 — 显式校验
		if _, err := s.GetWarehouse(ctx, id); err != nil {
			return nil, err
		}
	}
	s.invalidateWarehouseCache(ctx)
	return s.GetWarehouse(ctx, id)
}

func (s *Service) DeleteWarehouse(ctx context.Context, id model.ID) error {
	// 软删:将 is_active 置为 false,避免破坏外键引用
	res := s.db.WithContext(ctx).Model(&model.Warehouse{}).Where("id = ?", id).Update("is_active", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidateWarehouseCache(ctx)
	return nil
}

func (s *Service) ListInventory(ctx context.Context, q query.Page) (*query.Result[model.Inventory], error) {
	if s.cache == nil {
		return s.listInventoryDB(ctx, q)
	}
	key := cachekeys.InventoryList(q.Page, q.PageSize, q.Search, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.Inventory]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listInventoryDB(ctx, q)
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

func (s *Service) listInventoryDB(ctx context.Context, q query.Page) (*query.Result[model.Inventory], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Inventory{}).
		Preload("Material").
		Preload("Warehouse")
	scope := query.ResolveScope(ctx, s.db, q.ProjectID, q.ProjectCode, q.BatchID, q.CorrelationID)
	if scope.ProjectID != "" || scope.BatchID != "" {
		sub := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).Select("DISTINCT material_id, warehouse_id, lot_no")
		sub = query.ApplyScope(sub, scope)
		dbq = dbq.Where("(material_id, warehouse_id, lot_no) IN (?)", sub)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		dbq = dbq.Joins("JOIN materials ON materials.id = inventory.material_id").
			Where("materials.name LIKE ? OR materials.code LIKE ?", like, like)
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Inventory
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Inventory]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) ListTransactions(ctx context.Context, q query.Page) (*query.Result[model.InventoryTransaction], error) {
	if s.cache == nil {
		return s.listTransactionsDB(ctx, q)
	}
	key := cachekeys.InventoryTransactionsList(q.Page, q.PageSize, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.InventoryTransaction]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listTransactionsDB(ctx, q)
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

func (s *Service) listTransactionsDB(ctx context.Context, q query.Page) (*query.Result[model.InventoryTransaction], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).
		Preload("Material").
		Preload("Warehouse")
	scope := query.ResolveScope(ctx, s.db, q.ProjectID, q.ProjectCode, q.BatchID, q.CorrelationID)
	dbq = query.ApplyScope(dbq, scope)
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.InventoryTransaction
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.InventoryTransaction]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) Receipt(ctx context.Context, in StockMovementInput) (*model.InventoryTransaction, error) {
	if in.Quantity <= 0 {
		return nil, errors.New("入库数量必须大于 0")
	}
	return s.move(ctx, in, "receipt", 1)
}

func (s *Service) Issue(ctx context.Context, in StockMovementInput) (*model.InventoryTransaction, error) {
	if in.Quantity <= 0 {
		return nil, errors.New("出库数量必须大于 0")
	}
	return s.move(ctx, in, "issue", -1)
}

func (s *Service) move(ctx context.Context, in StockMovementInput, txType string, sign float64) (*model.InventoryTransaction, error) {
	lotNo := in.LotNo
	if lotNo == "" {
		lotNo = "DEFAULT"
	}

	txNo, err := s.generateTxNo(ctx, txType)
	if err != nil {
		return nil, err
	}

	var txn model.InventoryTransaction
	err = s.db.WithContext(ctx).Transaction(func(dbtx *gorm.DB) error {
		var inv model.Inventory
		findErr := dbtx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("material_id = ? AND warehouse_id = ? AND lot_no = ?", in.MaterialID, in.WarehouseID, lotNo).
			First(&inv).Error

		isNew := errors.Is(findErr, gorm.ErrRecordNotFound)
		if findErr != nil && !isNew {
			return findErr
		}

		beforeQty := 0.0
		if !isNew {
			beforeQty = inv.Quantity
		} else {
			if sign < 0 {
				return ErrInsufficientStock
			}
			inv = model.Inventory{
				ID:          model.NewUUID(),
				MaterialID:  in.MaterialID,
				WarehouseID: in.WarehouseID,
				LotNo:       lotNo,
				Quantity:    0,
			}
		}

		delta := in.Quantity * sign
		afterQty := beforeQty + delta
		if afterQty < 0 {
			return ErrInsufficientStock
		}

		txn = model.InventoryTransaction{
			ID:              model.NewUUID(),
			TransactionNo:   txNo,
			MaterialID:      in.MaterialID,
			WarehouseID:     in.WarehouseID,
			LotNo:           lotNo,
			TransactionType: txType,
			Quantity:        in.Quantity,
			BeforeQty:       beforeQty,
			AfterQty:        afterQty,
			SourceType:      in.SourceType,
			SourceID:        in.SourceID,
			ReferenceNo:     in.ReferenceNo,
			ProjectID:       in.ProjectID,
			BatchID:         in.BatchID,
			CreatedBy:       &in.UserID,
			CreatedAt:       time.Now(),
		}

		inv.Quantity = afterQty
		inv.UpdatedAt = time.Now()
		if isNew {
			if err := dbtx.Create(&inv).Error; err != nil {
				return err
			}
		} else if err := dbtx.Save(&inv).Error; err != nil {
			return err
		}
		if err := dbtx.Create(&txn).Error; err != nil {
			return err
		}
		corr := s.resolveCorrelation(ctx, in)
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "INVENTORY_" + txType,
			AggregateType: "inventory",
			AggregateID:   inv.ID,
			CorrelationID: &corr,
			UserID:        &in.UserID,
			EventData:     txn,
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidateWarehouseCache(ctx)
	return &txn, nil
}

func (s *Service) resolveCorrelation(ctx context.Context, in StockMovementInput) model.ID {
	if in.CorrelationID != nil {
		return *in.CorrelationID
	}
	if in.BatchID != nil || in.ProjectID != nil {
		if resolved, err := scopepkg.Resolve(ctx, s.db, in.ProjectID, in.BatchID); err == nil {
			return resolved.CorrelationID
		}
	}
	if in.SourceID != nil {
		switch in.SourceType {
		case "purchase_order":
			var o model.PurchaseOrder
			if err := s.db.WithContext(ctx).Select("correlation_id").First(&o, "id = ?", *in.SourceID).Error; err == nil {
				return o.CorrelationID
			}
		case "production_order":
			var o model.ProductionOrder
			if err := s.db.WithContext(ctx).Select("correlation_id").First(&o, "id = ?", *in.SourceID).Error; err == nil {
				return o.CorrelationID
			}
		}
	}
	return model.NewUUID()
}

func (s *Service) generateTxNo(ctx context.Context, txType string) (string, error) {
	tag := "TXN"
	if txType == "receipt" {
		tag = "IN"
	} else if txType == "issue" {
		tag = "OUT"
	}
	return docno.Sequential(ctx, s.db, tag, &model.InventoryTransaction{}, "transaction_no")
}

// =============== Inventory 单条 CRUD ===============

// GetInventory 读取单条库存记录
func (s *Service) GetInventory(ctx context.Context, id model.ID) (*model.Inventory, error) {
	var inv model.Inventory
	err := s.db.WithContext(ctx).Preload("Material").Preload("Warehouse").
		Where("id = ?", id).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// UpdateInventory 更新库存预留/批次/库位
func (s *Service) UpdateInventory(ctx context.Context, id model.ID, updates map[string]interface{}) (*model.Inventory, error) {
	allowed := map[string]bool{
		"reserved_qty": true,
		"lot_no":       true,
	}
	filtered := map[string]interface{}{}
	for k, v := range updates {
		if allowed[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		return nil, errors.New("无可更新字段")
	}
	res := s.db.WithContext(ctx).Model(&model.Inventory{}).Where("id = ?", id).Updates(filtered)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	s.invalidateWarehouseCache(ctx)
	return s.GetInventory(ctx, id)
}

// AdjustInventory 库存调整(盘点):手动覆盖数量,生成 adjustment 类型事务
func (s *Service) AdjustInventory(ctx context.Context, id model.ID, newQty float64, reason string, userID model.ID) (*model.InventoryTransaction, error) {
	if newQty < 0 {
		return nil, errors.New("调整后数量不能为负")
	}
	txNo, err := s.generateTxNo(ctx, "adjust")
	if err != nil {
		return nil, err
	}
	var inv model.Inventory
	err = s.db.WithContext(ctx).Transaction(func(dbtx *gorm.DB) error {
		findErr := dbtx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).First(&inv).Error
		if findErr != nil {
			return findErr
		}
		before := inv.Quantity
		delta := newQty - before
		inv.Quantity = newQty
		inv.UpdatedAt = time.Now()
		if err := dbtx.Save(&inv).Error; err != nil {
			return err
		}
		txn := model.InventoryTransaction{
			ID:              model.NewUUID(),
			TransactionNo:   txNo,
			MaterialID:      inv.MaterialID,
			WarehouseID:     inv.WarehouseID,
			LotNo:           inv.LotNo,
			TransactionType: "adjust",
			Quantity:        delta,
			BeforeQty:       before,
			AfterQty:        newQty,
			ReferenceNo:     reason,
			CreatedBy:       &userID,
			CreatedAt:       time.Now(),
		}
		return dbtx.Create(&txn).Error
	})
	if err != nil {
		return nil, err
	}
	s.invalidateWarehouseCache(ctx)
	// 重新查询带 preload
	var fullTxn model.InventoryTransaction
	s.db.WithContext(ctx).Preload("Material").Preload("Warehouse").Where("transaction_no = ?", txNo).First(&fullTxn)
	return &fullTxn, nil
}

// DeleteInventory 删除库存记录(仅在 quantity=0 时允许)
func (s *Service) DeleteInventory(ctx context.Context, id model.ID) error {
	var inv model.Inventory
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&inv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if inv.Quantity != 0 {
		return errors.New("库存数量不为 0,不可删除")
	}
	if err := s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Inventory{}).Error; err != nil {
		return err
	}
	s.invalidateWarehouseCache(ctx)
	return nil
}

// =============== InventoryTransaction 单条 CRUD ===============

// GetTransaction 读取单条事务
func (s *Service) GetTransaction(ctx context.Context, id model.ID) (*model.InventoryTransaction, error) {
	var txn model.InventoryTransaction
	err := s.db.WithContext(ctx).Preload("Material").Preload("Warehouse").
		Where("id = ?", id).First(&txn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &txn, nil
}

// ListTransactionsByMaterial 列出某物料的全部事务
func (s *Service) ListTransactionsByMaterial(ctx context.Context, materialID model.ID, limit int) ([]model.InventoryTransaction, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var txns []model.InventoryTransaction
	err := s.db.WithContext(ctx).Preload("Warehouse").
		Where("material_id = ?", materialID).
		Order("created_at DESC").
		Limit(limit).
		Find(&txns).Error
	return txns, err
}

// InventoryStats 库存汇总统计
func (s *Service) InventoryStats(ctx context.Context) (map[string]interface{}, error) {
	type statRow struct {
		TotalQty     float64
		TotalRecords int64
	}
	var row statRow
	if err := s.db.WithContext(ctx).Model(&model.Inventory{}).
		Select("COALESCE(SUM(quantity), 0) as total_qty, COUNT(*) as total_records").
		Scan(&row).Error; err != nil {
		return nil, err
	}
	// 按类型汇总今日事务数
	var receiptCount, issueCount, adjustCount int64
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if err := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).
		Where("transaction_type = ? AND created_at >= ?", "receipt", todayStart).
		Count(&receiptCount).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).
		Where("transaction_type = ? AND created_at >= ?", "issue", todayStart).
		Count(&issueCount).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&model.InventoryTransaction{}).
		Where("transaction_type = ? AND created_at >= ?", "adjust", todayStart).
		Count(&adjustCount).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"total_quantity":     row.TotalQty,
		"inventory_records":  row.TotalRecords,
		"today_receipts":     receiptCount,
		"today_issues":       issueCount,
		"today_adjustments":  adjustCount,
	}, nil
}

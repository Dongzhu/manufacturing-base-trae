package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// =========================
// BOM 版本对比 / 回滚
// v3.1 三级 BOM 系统核心服务
// =========================

// BOMVersionInfo 版本摘要
type BOMVersionInfo struct {
	ID          string    `json:"id"`
	BOMID       string    `json:"bom_id"`
	Version     string    `json:"version"`
	ChangeNote  string    `json:"change_note"`
	ChangedBy   *string   `json:"changed_by"`
	ChangedByName string  `json:"changed_by_name"`
	CreatedAt   time.Time `json:"created_at"`
	ChangeSummary *BOMChangeSummary `json:"change_summary,omitempty"`
}

// BOMChangeSummary 变更摘要
type BOMChangeSummary struct {
	Added    int `json:"added"`
	Updated  int `json:"updated"`
	Removed  int `json:"removed"`
	Total    int `json:"total"`
}

// BOMItemSnapshot 物料快照
type BOMItemSnapshot struct {
	ID                string  `json:"id"`
	MaterialID        string  `json:"material_id"`
	MaterialCode      string  `json:"material_code,omitempty"`
	MaterialName      string  `json:"material_name,omitempty"`
	Quantity          float64 `json:"quantity"`
	Unit              string  `json:"unit"`
	UnitPrice         float64 `json:"unit_price"`
	PositionNo        string  `json:"position_no"`
	IsKeyPart         bool    `json:"is_key_part"`
	Level             int     `json:"level"`
	SubsystemCode     string  `json:"subsystem_code,omitempty"`
	ProcessStage      string  `json:"process_stage,omitempty"`
}

// BOMFullSnapshot 完整快照
type BOMFullSnapshot struct {
	BOM       BOMItemMeta          `json:"bom"`
	Items     []BOMItemSnapshot    `json:"items"`
	CreatedAt time.Time            `json:"created_at"`
}

// BOMItemMeta BOM 元数据
type BOMItemMeta struct {
	ID         string `json:"id"`
	BomNo      string `json:"bom_no"`
	Version    string `json:"version"`
	BomScope   string `json:"bom_scope"`
	ProductID  string `json:"product_id"`
	ProjectID  string `json:"project_id,omitempty"`
	BatchID    string `json:"batch_id,omitempty"`
	IsActive   bool   `json:"is_active"`
	Remark     string `json:"remark"`
}

// VersionDiff 版本差异
type VersionDiff struct {
	BomID      string                  `json:"bom_id"`
	VersionA   string                  `json:"version_a"`
	VersionB   string                  `json:"version_b"`
	Added      []BOMItemSnapshot       `json:"added"`
	Updated    []BOMItemUpdateDiff     `json:"updated"`
	Removed    []BOMItemSnapshot       `json:"removed"`
	Unchanged  int                     `json:"unchanged_count"`
	Stats      BOMChangeSummary        `json:"stats"`
}

// BOMItemUpdateDiff 物料更新差异
type BOMItemUpdateDiff struct {
	ItemID  string             `json:"item_id"`
	MaterialID string           `json:"material_id"`
	Before  BOMItemSnapshot    `json:"before"`
	After   BOMItemSnapshot    `json:"after"`
	ChangedFields []string      `json:"changed_fields"`
}

// =========================
// 服务方法
// =========================

// ListBOMVersions 列出 BOM 的所有版本
func (s *Service) ListBOMVersions(ctx context.Context, bomID model.ID) ([]BOMVersionInfo, error) {
	var versions []model.BOMVersion
	if err := s.db.WithContext(ctx).
		Where("bom_id = ?", bomID).
		Order("created_at DESC").
		Find(&versions).Error; err != nil {
		return nil, err
	}
	result := make([]BOMVersionInfo, 0, len(versions))
	for _, v := range versions {
		info := BOMVersionInfo{
			ID:        v.ID.String(),
			BOMID:     v.BOMID.String(),
			Version:   v.Version,
			ChangeNote: v.ChangeNote,
			CreatedAt: v.CreatedAt,
		}
		if v.ChangedBy != nil {
			uid := v.ChangedBy.String()
			info.ChangedBy = &uid
		}
		// 解析 change_summary（如果是 JSON 字段）
		// 由于 BOMVersion.ChangeSummary 是 []byte 类型，迁移后该列存在
		if len(v.ChangeSummary) > 0 {
			var summary BOMChangeSummary
			if err := json.Unmarshal(v.ChangeSummary, &summary); err == nil {
				info.ChangeSummary = &summary
			}
		}
		result = append(result, info)
	}
	return result, nil
}

// CreateBOMSnapshot 创建 BOM 快照
func (s *Service) CreateBOMSnapshot(ctx context.Context, bomID model.ID, changeNote string, userID model.ID) (*model.BOMVersion, error) {
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, fmt.Errorf("BOM 不存在: %w", err)
	}
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&items).Error; err != nil {
		return nil, err
	}
	snapItems := make([]BOMItemSnapshot, 0, len(items))
	for _, it := range items {
		snapItems = append(snapItems, BOMItemSnapshot{
			ID:         it.ID.String(),
			MaterialID: it.MaterialID.String(),
			Quantity:   it.Quantity,
			Unit:       it.Unit,
			UnitPrice:  it.UnitPrice,
			PositionNo: it.PositionNo,
			IsKeyPart:  it.IsKeyPart,
			Level:      it.Level,
		})
	}
	snap := BOMFullSnapshot{
		BOM: BOMItemMeta{
			ID:        bom.ID.String(),
			BomNo:     bom.BomNo,
			Version:   bom.Version,
			BomScope:  bom.BomScope,
			ProductID: func() string {
				if bom.ProductID != nil {
					return bom.ProductID.String()
				}
				return ""
			}(),
			IsActive:  bom.IsActive,
			Remark:    bom.Remark,
		},
		Items:     snapItems,
		CreatedAt: time.Now(),
	}
	if bom.ProjectID != nil {
		snap.BOM.ProjectID = bom.ProjectID.String()
	}
	if bom.BatchID != nil {
		snap.BOM.BatchID = bom.BatchID.String()
	}
	snapJSON, err := json.Marshal(snap)
	if err != nil {
		return nil, fmt.Errorf("序列化快照失败: %w", err)
	}
	summary := BOMChangeSummary{Total: len(snapItems)}
	summaryJSON, _ := json.Marshal(summary)

	version := &model.BOMVersion{
		ID:            model.NewUUID(),
		BOMID:         bomID,
		Version:       bom.Version,
		Snapshot:      snapJSON,
		ChangeNote:    changeNote,
		ChangedBy:     &userID,
		CreatedAt:     time.Now(),
		ChangeSummary: summaryJSON,
	}
	if err := s.db.WithContext(ctx).Create(version).Error; err != nil {
		return nil, err
	}
	// 失效版本缓存
	s.InvalidateBOMExtended(ctx, bomID, model.ID(""))
	return version, nil
}

// CompareBOMVersions 对比两个版本
func (s *Service) CompareBOMVersions(ctx context.Context, bomID model.ID, versionA, versionB string) (*VersionDiff, error) {
	snapA, err := s.loadSnapshot(ctx, bomID, versionA)
	if err != nil {
		return nil, fmt.Errorf("版本 A 加载失败: %w", err)
	}
	snapB, err := s.loadSnapshot(ctx, bomID, versionB)
	if err != nil {
		return nil, fmt.Errorf("版本 B 加载失败: %w", err)
	}

	// 索引 B（新版）按 material_id + position_no
	indexA := make(map[string]BOMItemSnapshot, len(snapA.Items))
	for _, it := range snapA.Items {
		indexA[itKey(it)] = it
	}
	indexB := make(map[string]BOMItemSnapshot, len(snapB.Items))
	for _, it := range snapB.Items {
		indexB[itKey(it)] = it
	}

	diff := &VersionDiff{
		BomID:    bomID.String(),
		VersionA: versionA,
		VersionB: versionB,
		Added:    []BOMItemSnapshot{},
		Updated:  []BOMItemUpdateDiff{},
		Removed:  []BOMItemSnapshot{},
	}

	for k, b := range indexB {
		if a, ok := indexA[k]; ok {
			if changedFields := diffFields(a, b); len(changedFields) > 0 {
				diff.Updated = append(diff.Updated, BOMItemUpdateDiff{
					ItemID:        b.ID,
					MaterialID:    b.MaterialID,
					Before:        a,
					After:         b,
					ChangedFields: changedFields,
				})
			} else {
				diff.Unchanged++
			}
		} else {
			diff.Added = append(diff.Added, b)
		}
	}
	for k, a := range indexA {
		if _, ok := indexB[k]; !ok {
			diff.Removed = append(diff.Removed, a)
		}
	}
	diff.Stats = BOMChangeSummary{
		Added:   len(diff.Added),
		Updated: len(diff.Updated),
		Removed: len(diff.Removed),
		Total:   len(snapB.Items),
	}
	return diff, nil
}

// loadSnapshot 从 bom_versions 加载指定版本快照
func (s *Service) loadSnapshot(ctx context.Context, bomID model.ID, version string) (*BOMFullSnapshot, error) {
	var v model.BOMVersion
	q := s.db.WithContext(ctx).Where("bom_id = ?", bomID)
	if version == "current" {
		// current = 当前 BOM 状态
		var bom model.BOM
		if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
			return nil, err
		}
		var items []model.BOMItem
		if err := s.db.WithContext(ctx).Where("bom_id = ?", bomID).Find(&items).Error; err != nil {
			return nil, err
		}
		snapItems := make([]BOMItemSnapshot, 0, len(items))
		for _, it := range items {
			snapItems = append(snapItems, BOMItemSnapshot{
				ID:         it.ID.String(),
				MaterialID: it.MaterialID.String(),
				Quantity:   it.Quantity,
				Unit:       it.Unit,
				UnitPrice:  it.UnitPrice,
				PositionNo: it.PositionNo,
				IsKeyPart:  it.IsKeyPart,
				Level:      it.Level,
			})
		}
		return &BOMFullSnapshot{
			BOM: BOMItemMeta{
				ID: bom.ID.String(), BomNo: bom.BomNo, Version: bom.Version,
				BomScope: bom.BomScope, ProductID: func() string {
					if bom.ProductID != nil {
						return bom.ProductID.String()
					}
					return ""
				}(),
				IsActive: bom.IsActive, Remark: bom.Remark,
			},
			Items: snapItems,
		}, nil
	}
	if err := q.Where("version = ?", version).First(&v).Error; err != nil {
		return nil, err
	}
	var snap BOMFullSnapshot
	if err := json.Unmarshal(v.Snapshot, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// RollbackToVersion 回滚到指定版本
func (s *Service) RollbackToVersion(ctx context.Context, bomID model.ID, targetVersion, reason string, userID model.ID) error {
	snap, err := s.loadSnapshot(ctx, bomID, targetVersion)
	if err != nil {
		return fmt.Errorf("加载目标版本失败: %w", err)
	}

	// 当前 BOM 备份成新版本
	_, _ = s.CreateBOMSnapshot(ctx, bomID, fmt.Sprintf("回滚前自动备份（目标版本：%s）", targetVersion), userID)

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 删除当前物料行
		if err := tx.Where("bom_id = ?", bomID).Delete(&model.BOMItem{}).Error; err != nil {
			return err
		}
		// 重新插入目标版本的物料
		for _, it := range snap.Items {
			newItem := model.BOMItem{
				ID:         model.NewUUID(),
				BOMID:      bomID,
				MaterialID: model.ID(it.MaterialID),
				Quantity:   it.Quantity,
				Unit:       it.Unit,
				UnitPrice:  it.UnitPrice,
				PositionNo: it.PositionNo,
				IsKeyPart:  it.IsKeyPart,
				Level:      it.Level,
				CreatedAt:  time.Now(),
			}
			if err := tx.Create(&newItem).Error; err != nil {
				return err
			}
		}
		// 写回滚变更通知
		rollbackNote := fmt.Sprintf("已回滚至版本 %s。%s", targetVersion, reason)
		oldVal, _ := json.Marshal(map[string]interface{}{"target_version": targetVersion, "reason": reason})
		notif := model.BOMChangeNotification{
			ID:         model.NewUUID(),
			BOMID:      bomID,
			BOMScope:   snap.BOM.BomScope,
			ChangeType: "rollback",
			Severity:   "warning",
			Status:     "pending",
			OldValue:   oldVal,
			NewValue:   []byte(rollbackNote),
			ChangedBy:  &userID,
		}
		if err := tx.Create(&notif).Error; err != nil {
			return err
		}
		return nil
	})
}

// =========================
// 工具函数
// =========================

func itKey(it BOMItemSnapshot) string {
	if it.MaterialID != "" {
		return it.MaterialID + "|" + it.PositionNo
	}
	return it.ID
}

func diffFields(a, b BOMItemSnapshot) []string {
	fields := []string{}
	if a.Quantity != b.Quantity {
		fields = append(fields, "quantity")
	}
	if a.Unit != b.Unit {
		fields = append(fields, "unit")
	}
	if a.UnitPrice != b.UnitPrice {
		fields = append(fields, "unit_price")
	}
	if a.PositionNo != b.PositionNo {
		fields = append(fields, "position_no")
	}
	if a.IsKeyPart != b.IsKeyPart {
		fields = append(fields, "is_key_part")
	}
	if a.Level != b.Level {
		fields = append(fields, "level")
	}
	return fields
}

// ErrVersionNotFound 版本不存在
var ErrVersionNotFound = errors.New("版本不存在")

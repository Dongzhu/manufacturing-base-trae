package production

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// BomTreeNode 四级 BOM 树节点
type BomTreeNode struct {
	ID         string         `json:"id"`
	Code       string         `json:"code"`
	Name       string         `json:"name"`
	Level      int            `json:"level"`
	LevelLabel string         `json:"level_label"`
	Quantity   float64        `json:"quantity"`
	Unit       string         `json:"unit"`
	Spec       string         `json:"spec"`
	PositionNo string         `json:"position_no"`
	IsKeyPart  bool           `json:"is_key_part"`
	ProcessStage string       `json:"process_stage"`
	SubProcess string         `json:"sub_process"`
	Subsystem  string         `json:"subsystem"`
	Children   []BomTreeNode `json:"children,omitempty"`
}

// BomDiffResult BOM 版本差异对比结果
type BomDiffResult struct {
	Added     []BomTreeNode `json:"added"`
	Removed   []BomTreeNode `json:"removed"`
	Changed   []BomChange   `json:"changed"`
	Unchanged int           `json:"unchanged"`
}

// BomChange 单个物料行项目变更
type BomChange struct {
	MaterialID   string  `json:"material_id"`
	MaterialName string  `json:"material_name"`
	QtyFrom      float64 `json:"qty_from"`
	QtyTo        float64 `json:"qty_to"`
	UnitFrom     string  `json:"unit_from"`
	UnitTo       string  `json:"unit_to"`
}

// MaterialDemand 物料总需求（含损耗折算）
type MaterialDemand struct {
	MaterialID   string  `json:"material_id"`
	MaterialCode string  `json:"material_code"`
	MaterialName string  `json:"material_name"`
	Spec         string  `json:"spec"`
	Qty          float64 `json:"qty"`
	Unit         string  `json:"unit"`
	IsKeyPart    bool    `json:"is_key_part"`
	HasSubstitute bool   `json:"has_substitute"`
}

var levelLabels = map[int]string{
	1: "成品",
	2: "子系统",
	3: "设备",
	4: "物料",
}

// GetBOMTree 获取四级 BOM 树
func (s *Service) GetBOMTree(ctx context.Context, bomID model.ID) ([]BomTreeNode, error) {
	var bom model.BOM
	if err := s.db.WithContext(ctx).
		Preload("Product").
		Preload("Subsystems").
		Preload("Items.Material").
		First(&bom, "id = ?", bomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// L1 根节点
	root := BomTreeNode{
		ID:         string(bom.ID),
		Code:       bom.BomNo,
		Name:       bom.Product.Name,
		Level:      1,
		LevelLabel: levelLabels[1],
		Children:   []BomTreeNode{},
	}

	// 按 subsystem 分组
	subMap := make(map[string]*BomTreeNode)
	for _, sub := range bom.Subsystems {
		node := BomTreeNode{
			ID:         string(sub.ID),
			Code:       sub.Code,
			Name:       sub.Name,
			Level:      2,
			LevelLabel: levelLabels[2],
			Children:   []BomTreeNode{},
		}
		subMap[string(sub.ID)] = &node
		root.Children = append(root.Children, node)
	}

	// 按 level 分组 items
	for _, item := range bom.Items {
		name := ""
		spec := ""
		code := ""
		if item.Material != nil {
			name = item.Material.Name
			spec = item.Material.Spec
			code = item.Material.Code
		}
		subsystemName := ""
		if item.Subsystem != nil {
			subsystemName = item.Subsystem.Name
		}

		node := BomTreeNode{
			ID:           string(item.ID),
			Code:         code,
			Name:         name,
			Level:        item.Level,
			LevelLabel:   levelLabels[item.Level],
			Quantity:     item.Quantity,
			Unit:         item.Unit,
			Spec:         spec,
			PositionNo:   item.PositionNo,
			IsKeyPart:    item.IsKeyPart,
			ProcessStage: item.ProcessStage,
			SubProcess:   item.SubProcess,
			Subsystem:    subsystemName,
		}

		if item.Level <= 2 {
			// 子系统级别直接挂在 root
			root.Children = append(root.Children, node)
		} else if item.SubsystemID != nil {
			if parent, ok := subMap[string(*item.SubsystemID)]; ok {
				parent.Children = append(parent.Children, node)
			}
		} else {
			root.Children = append(root.Children, node)
		}
	}

	return []BomTreeNode{root}, nil
}

// DiffBOM 对比两个 BOM 版本的差异
func (s *Service) DiffBOM(ctx context.Context, fromID, toID model.ID) (*BomDiffResult, error) {
	var fromItems, toItems []model.BOMItem

	if err := s.db.WithContext(ctx).Preload("Material").Where("bom_id = ?", fromID).Find(&fromItems).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Preload("Material").Where("bom_id = ?", toID).Find(&toItems).Error; err != nil {
		return nil, err
	}

	fromMap := make(map[string]model.BOMItem)
	for _, item := range fromItems {
		fromMap[string(item.MaterialID)] = item
	}
	toMap := make(map[string]model.BOMItem)
	for _, item := range toItems {
		toMap[string(item.MaterialID)] = item
	}

	result := &BomDiffResult{}

	for _, toItem := range toItems {
		fromItem, exists := fromMap[string(toItem.MaterialID)]
		if !exists {
			result.Added = append(result.Added, bomItemToNode(toItem))
		} else if toItem.Quantity != fromItem.Quantity || toItem.Unit != fromItem.Unit {
			result.Changed = append(result.Changed, BomChange{
				MaterialID:   string(toItem.MaterialID),
				MaterialName: matName(toItem),
				QtyFrom:      fromItem.Quantity,
				QtyTo:        toItem.Quantity,
				UnitFrom:     fromItem.Unit,
				UnitTo:       toItem.Unit,
			})
		} else {
			result.Unchanged++
		}
	}
	for _, fromItem := range fromItems {
		if _, exists := toMap[string(fromItem.MaterialID)]; !exists {
			result.Removed = append(result.Removed, bomItemToNode(fromItem))
		}
	}

	return result, nil
}

// CopyBOM 复制 BOM 为新版本
func (s *Service) CopyBOM(ctx context.Context, sourceID model.ID, newVersion string, userID model.ID) (*model.BOM, error) {
	source, err := s.GetBOM(ctx, sourceID)
	if err != nil {
		return nil, err
	}

	in := CreateBOMInput{
		ProductID:     model.IDFromPtr(source.ProductID),
		Version:       newVersion,
		Remark:        "从版本 " + source.Version + " 复制",
		IsActive:      false,
		ProjectID:     source.ProjectID,
		BatchID:       source.BatchID,
		CorrelationID: source.CorrelationID,
	}
	for _, item := range source.Items {
		in.Items = append(in.Items, BOMItemInput{
			MaterialID: item.MaterialID,
			Quantity:   item.Quantity,
			Unit:       item.Unit,
		})
	}

	newBOM, err := s.CreateBOM(ctx, in)
	if err != nil {
		return nil, err
	}

	// 记录 parent_bom_id
	s.db.WithContext(ctx).Model(&model.BOM{}).Where("id = ?", newBOM.ID).Update("parent_bom_id", sourceID)

	return newBOM, nil
}

// CalculateTotalQty 计算物料总需求（含损耗折算）
func (s *Service) CalculateTotalQty(ctx context.Context, bomID model.ID, plannedQty int) ([]MaterialDemand, error) {
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Preload("Material").Where("bom_id = ?", bomID).Find(&items).Error; err != nil {
		return nil, err
	}

	var demands []MaterialDemand
	for _, item := range items {
		qty := item.Quantity * float64(plannedQty) * (1 + item.ScrapRate/100)
		name := ""
		spec := ""
		code := ""
		if item.Material != nil {
			name = item.Material.Name
			spec = item.Material.Spec
			code = item.Material.Code
		}

		var subCount int64
		s.db.WithContext(ctx).Model(&model.BOMItemSubstitute{}).Where("bom_item_id = ?", item.ID).Count(&subCount)

		demands = append(demands, MaterialDemand{
			MaterialID:    string(item.MaterialID),
			MaterialCode:  code,
			MaterialName:  name,
			Spec:          spec,
			Qty:           qty,
			Unit:          item.Unit,
			IsKeyPart:     item.IsKeyPart,
			HasSubstitute: subCount > 0,
		})
	}
	return demands, nil
}

// SnapshotBOM 生成 BOM 版本快照
func (s *Service) SnapshotBOM(ctx context.Context, bomID model.ID, note string, userID model.ID) error {
	bom, err := s.GetBOM(ctx, bomID)
	if err != nil {
		return err
	}

	snapshot, err := json.Marshal(bom)
	if err != nil {
		return err
	}

	ver := model.BOMVersion{
		ID:          model.NewUUID(),
		BOMID:       bomID,
		Version:     bom.Version,
		Snapshot:    snapshot,
		ChangeNote:  note,
		ChangedBy:   &userID,
	}
	return s.db.WithContext(ctx).Create(&ver).Error
}

func bomItemToNode(item model.BOMItem) BomTreeNode {
	name := ""
	spec := ""
	code := ""
	if item.Material != nil {
		name = item.Material.Name
		spec = item.Material.Spec
		code = item.Material.Code
	}
	return BomTreeNode{
		ID:         string(item.ID),
		Code:       code,
		Name:       name,
		Level:      item.Level,
		LevelLabel: levelLabels[item.Level],
		Quantity:   item.Quantity,
		Unit:       item.Unit,
		Spec:       spec,
		IsKeyPart:  item.IsKeyPart,
	}
}

func matName(item model.BOMItem) string {
	if item.Material != nil {
		return item.Material.Name
	}
	return ""
}

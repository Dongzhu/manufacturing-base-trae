package bomvisual

import (
	"context"
	"math"
	"sort"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// GraphNode 关系图节点
type GraphNode struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Level     string  `json:"level"` // project/batch/product/subsystem/item
	BOMID     string  `json:"bom_id"`
	ItemCount int     `json:"item_count"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	W         float64 `json:"w"`
	H         float64 `json:"h"`
	Color     string  `json:"color"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
}

// GraphEdge 关系图边
type GraphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"` // decompose/contain/reference
}

// GraphResult 关系图数据
type GraphResult struct {
	Mode  string      `json:"mode"`  // project / bom
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
	Width float64     `json:"width"`
	Height float64    `json:"height"`
}

// 节点配色
const (
	colorProject    = "#4f8cff" // 蓝
	colorBatch      = "#48bb78" // 绿
	colorProduct    = "#9f7aea" // 紫
	colorSubsystem  = "#f6ad55" // 橙
	colorItem       = "#cbd5e0" // 灰
	colorKeyItem    = "#ed8936" // 关键件
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// BuildProjectGraph 构建项目→批次→产品三级关系图
func (s *Service) BuildProjectGraph(ctx context.Context, projectID model.ID) (*GraphResult, error) {
	// 1. 查项目级 BOM
	var projectBOMs []model.BOM
	if err := s.db.WithContext(ctx).
		Where("bom_scope = ? AND project_id = ?", model.BOMScopeProject, projectID).
		Order("created_at ASC").
		Find(&projectBOMs).Error; err != nil {
		return nil, err
	}

	if len(projectBOMs) == 0 {
		return &GraphResult{Mode: "project", Nodes: []GraphNode{}, Edges: []GraphEdge{}, Width: 800, Height: 600}, nil
	}

	// 2. 批量查项目级 BOM 的子 BOM（批次级）
	projIDs := make([]model.ID, 0, len(projectBOMs))
	for _, b := range projectBOMs {
		projIDs = append(projIDs, b.ID)
	}
	var projInheritances []model.BOMInheritance
	if err := s.db.WithContext(ctx).
		Where("parent_bom_id IN ?", projIDs).
		Find(&projInheritances).Error; err != nil {
		return nil, err
	}
	childIDs := make([]model.ID, 0, len(projInheritances))
	for _, inh := range projInheritances {
		childIDs = append(childIDs, inh.ChildBOMID)
	}
	var batchBOMs []model.BOM
	if len(childIDs) > 0 {
		if err := s.db.WithContext(ctx).
			Where("id IN ?", childIDs).
			Find(&batchBOMs).Error; err != nil {
			return nil, err
		}
	}
	batchByID := make(map[model.ID]model.BOM, len(batchBOMs))
	for _, b := range batchBOMs {
		batchByID[b.ID] = b
	}

	// 3. 查批次级的子 BOM（产品级）
	batchIDs := make([]model.ID, 0, len(batchBOMs))
	for _, b := range batchBOMs {
		batchIDs = append(batchIDs, b.ID)
	}
	var batchInheritances []model.BOMInheritance
	if len(batchIDs) > 0 {
		if err := s.db.WithContext(ctx).
			Where("parent_bom_id IN ?", batchIDs).
			Find(&batchInheritances).Error; err != nil {
			return nil, err
		}
	}
	prodChildIDs := make([]model.ID, 0, len(batchInheritances))
	for _, inh := range batchInheritances {
		prodChildIDs = append(prodChildIDs, inh.ChildBOMID)
	}
	var productBOMs []model.BOM
	if len(prodChildIDs) > 0 {
		if err := s.db.WithContext(ctx).
			Where("id IN ?", prodChildIDs).
			Find(&productBOMs).Error; err != nil {
			return nil, err
		}
	}
	prodByID := make(map[model.ID]model.BOM, len(productBOMs))
	for _, b := range productBOMs {
		prodByID[b.ID] = b
	}

	// 4. 批量查所有 BOM 的物料项数量
	allIDs := make([]model.ID, 0, len(projectBOMs)+len(batchBOMs)+len(productBOMs))
	for _, b := range projectBOMs {
		allIDs = append(allIDs, b.ID)
	}
	for _, b := range batchBOMs {
		allIDs = append(allIDs, b.ID)
	}
	for _, b := range productBOMs {
		allIDs = append(allIDs, b.ID)
	}
	itemCountMap := s.countItemsByBOM(ctx, allIDs)
	_ = s.countSubsystemsByBOM(ctx, allIDs) // 预留：未来展示子系统数量

	// 5. 构建子节点索引
	batchChildrenByParent := make(map[string][]model.BOM)
	for _, inh := range projInheritances {
		if b, ok := batchByID[inh.ChildBOMID]; ok {
			batchChildrenByParent[string(inh.ParentBOMID)] = append(batchChildrenByParent[string(inh.ParentBOMID)], b)
		}
	}
	productChildrenByParent := make(map[string][]model.BOM)
	for _, inh := range batchInheritances {
		if p, ok := prodByID[inh.ChildBOMID]; ok {
			productChildrenByParent[string(inh.ParentBOMID)] = append(productChildrenByParent[string(inh.ParentBOMID)], p)
		}
	}

	// 6. 布局：项目级居中，每行排开；batch 在第二行，product 在第三行
	projectCount := len(projectBOMs)
	projectSpacing := 260.0
	projectStartX := -float64(projectCount-1) * projectSpacing / 2.0

	nodes := []GraphNode{}
	edges := []GraphEdge{}
	projectNodeY := 60.0
	batchNodeY := 280.0
	productNodeY := 500.0

	for pi, pb := range projectBOMs {
		pn := GraphNode{
			ID:        string(pb.ID),
			Code:      pb.BomNo,
			Name:      "v" + pb.Version,
			Level:     model.BOMScopeProject,
			BOMID:     string(pb.ID),
			ItemCount: itemCountMap[string(pb.ID)],
			X:         projectStartX + float64(pi)*projectSpacing,
			Y:         projectNodeY,
			W:         220,
			H:         80,
			Color:     colorProject,
			Meta: map[string]interface{}{
				"is_active": pb.IsActive,
				"status":    pb.Status,
			},
		}
		nodes = append(nodes, pn)

		// 批次级
		batchChildren := batchChildrenByParent[string(pb.ID)]
		bcCount := len(batchChildren)
		bcSpacing := 200.0
		bcStartX := pn.X - float64(bcCount-1)*bcSpacing/2.0
		for bi, bc := range batchChildren {
			bn := GraphNode{
				ID:        string(bc.ID),
				Code:      bc.BomNo,
				Name:      "v" + bc.Version,
				Level:     model.BOMScopeBatch,
				BOMID:     string(bc.ID),
				ItemCount: itemCountMap[string(bc.ID)],
				X:         bcStartX + float64(bi)*bcSpacing,
				Y:         batchNodeY,
				W:         180,
				H:         70,
				Color:     colorBatch,
			}
			nodes = append(nodes, bn)
			edges = append(edges, GraphEdge{From: string(pb.ID), To: string(bc.ID), Kind: "decompose"})

			// 产品级
			prodChildren := productChildrenByParent[string(bc.ID)]
			pcCount := len(prodChildren)
			pcSpacing := 170.0
			pcStartX := bn.X - float64(pcCount-1)*pcSpacing/2.0
			for k, pc := range prodChildren {
				pr := GraphNode{
					ID:        string(pc.ID),
					Code:      pc.BomNo,
					Name:      "v" + pc.Version,
					Level:     model.BOMScopeProduct,
					BOMID:     string(pc.ID),
					ItemCount: itemCountMap[string(pc.ID)],
					X:         pcStartX + float64(k)*pcSpacing,
					Y:         productNodeY,
					W:         150,
					H:         60,
					Color:     colorProduct,
				}
				nodes = append(nodes, pr)
				edges = append(edges, GraphEdge{From: string(bc.ID), To: string(pc.ID), Kind: "decompose"})
			}
		}
	}

	// 计算画布尺寸
	width := float64(projectCount) * projectSpacing + 200
	height := 600.0
	return &GraphResult{Mode: "project", Nodes: nodes, Edges: edges, Width: width, Height: height}, nil
}

// BuildBOMGraph 构建单 BOM 子系统→物料关系图
func (s *Service) BuildBOMGraph(ctx context.Context, bomID model.ID) (*GraphResult, error) {
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, err
	}

	// 子系统
	var subs []model.BOMSubsystem
	if err := s.db.WithContext(ctx).
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, code ASC").
		Find(&subs).Error; err != nil {
		return nil, err
	}

	// 物料项（含 material）
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).
		Preload("Material").
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, item_no ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	nodes := []GraphNode{}
	edges := []GraphEdge{}

	// BOM 头节点
	headNode := GraphNode{
		ID:        "bom:" + string(bom.ID),
		Code:      bom.BomNo,
		Name:      "v" + bom.Version + " · " + bom.BomScope,
		Level:     "bom",
		BOMID:     string(bom.ID),
		ItemCount: len(items),
		X:         0,
		Y:         0,
		W:         240,
		H:         90,
		Color:     colorProject,
	}
	nodes = append(nodes, headNode)

	// 子系统节点 + 物料项节点
	subCols := int(math.Ceil(math.Sqrt(float64(len(subs)+len(items)) * 1.3)))
	if subCols < 1 {
		subCols = 1
	}
	cellW := 180.0
	cellH := 90.0
	row := 0
	col := 0
	hasNoSub := len(subs) == 0
	noSubIndex := 0

	// 把物料按 subsystem_id 分组
	itemsBySub := make(map[string][]model.BOMItem)
	noSubItems := []model.BOMItem{}
	for _, it := range items {
		if it.SubsystemID == nil || *it.SubsystemID == "" {
			noSubItems = append(noSubItems, it)
		} else {
			itemsBySub[string(*it.SubsystemID)] = append(itemsBySub[string(*it.SubsystemID)], it)
		}
	}

	// 渲染子系统
	for _, sub := range subs {
		x := float64(col)*cellW - float64(subCols)*cellW/2
		y := 200 + float64(row)*cellH
		subNode := GraphNode{
			ID:        "sub:" + string(sub.ID),
			Code:      sub.Code,
			Name:      sub.Name,
			Level:     "subsystem",
			BOMID:     string(bom.ID),
			ItemCount: len(itemsBySub[string(sub.ID)]),
			X:         x,
			Y:         y,
			W:         160,
			H:         70,
			Color:     colorSubsystem,
		}
		nodes = append(nodes, subNode)
		edges = append(edges, GraphEdge{From: headNode.ID, To: subNode.ID, Kind: "contain"})

		// 该子系统下的物料
		col++
		if col >= subCols {
			col = 0
			row++
		}
		for _, it := range itemsBySub[string(sub.ID)] {
			ix := float64(col)*cellW - float64(subCols)*cellW/2
			iy := 200 + float64(row)*cellH
			matCode := ""
			matName := ""
			if it.Material != nil {
				matCode = it.Material.Code
				matName = it.Material.Name
			}
			color := colorItem
			if it.IsKeyPart {
				color = colorKeyItem
			}
			itemNode := GraphNode{
				ID:        "item:" + string(it.ID),
				Code:      matCode,
				Name:      matName,
				Level:     "item",
				BOMID:     string(bom.ID),
				ItemCount: 0,
				X:         ix,
				Y:         iy,
				W:         150,
				H:         60,
				Color:     color,
				Meta: map[string]interface{}{
					"bom_item_id":  it.ID,
					"quantity":     it.Quantity,
					"unit":         it.Unit,
					"is_key":       it.IsKeyPart,
					"is_virtual":   it.IsVirtual,
					"is_auxiliary": it.IsAuxiliary,
					"item_type":    it.ItemType,
				},
			}
			nodes = append(nodes, itemNode)
			edges = append(edges, GraphEdge{From: subNode.ID, To: itemNode.ID, Kind: "contain"})
			col++
			if col >= subCols {
				col = 0
				row++
			}
		}
		col = 0
		row++
	}

	// 无子系统的物料直接挂在 BOM 头下
	for _, it := range noSubItems {
		_ = hasNoSub
		_ = noSubIndex
		x := float64(col)*cellW - float64(subCols)*cellW/2
		y := 200 + float64(row)*cellH
		matCode := ""
		matName := ""
		if it.Material != nil {
			matCode = it.Material.Code
			matName = it.Material.Name
		}
		color := colorItem
		if it.IsKeyPart {
			color = colorKeyItem
		}
		itemNode := GraphNode{
			ID:        "item:" + string(it.ID),
			Code:      matCode,
			Name:      matName,
			Level:     "item",
			BOMID:     string(bom.ID),
			ItemCount: 0,
			X:         x,
			Y:         y,
			W:         150,
			H:         60,
			Color:     color,
			Meta: map[string]interface{}{
				"bom_item_id":  it.ID,
				"quantity":     it.Quantity,
				"unit":         it.Unit,
				"is_key":       it.IsKeyPart,
				"is_auxiliary": it.IsAuxiliary,
				"item_type":    it.ItemType,
			},
		}
		nodes = append(nodes, itemNode)
		edges = append(edges, GraphEdge{From: headNode.ID, To: itemNode.ID, Kind: "contain"})
		col++
		if col >= subCols {
			col = 0
			row++
		}
	}

	// 画布尺寸
	totalRows := row + 1
	width := float64(subCols)*cellW + 200
	height := 200 + float64(totalRows)*cellH + 100

	// 排序节点确保稳定渲染
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Level != nodes[j].Level {
			return nodes[i].Level < nodes[j].Level
		}
		return nodes[i].ID < nodes[j].ID
	})

	return &GraphResult{Mode: "bom", Nodes: nodes, Edges: edges, Width: width, Height: height}, nil
}

func (s *Service) countItemsByBOM(ctx context.Context, bomIDs []model.ID) map[string]int {
	out := make(map[string]int, len(bomIDs))
	if len(bomIDs) == 0 {
		return out
	}
	type rec struct {
		BOMID string
		Count int
	}
	var recs []rec
	s.db.WithContext(ctx).Model(&model.BOMItem{}).
		Select("bom_id AS bom_id, COUNT(*) AS count").
		Where("bom_id IN ?", bomIDs).
		Group("bom_id").
		Scan(&recs)
	for _, r := range recs {
		out[r.BOMID] = r.Count
	}
	return out
}

func (s *Service) countSubsystemsByBOM(ctx context.Context, bomIDs []model.ID) map[string]int {
	out := make(map[string]int, len(bomIDs))
	if len(bomIDs) == 0 {
		return out
	}
	type rec struct {
		BOMID string
		Count int
	}
	var recs []rec
	s.db.WithContext(ctx).Model(&model.BOMSubsystem{}).
		Select("bom_id AS bom_id, COUNT(*) AS count").
		Where("bom_id IN ?", bomIDs).
		Group("bom_id").
		Scan(&recs)
	for _, r := range recs {
		out[r.BOMID] = r.Count
	}
	return out
}

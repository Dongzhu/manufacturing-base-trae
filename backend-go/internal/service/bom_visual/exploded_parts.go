package bomvisual

import (
	"context"
	"encoding/json"
	"math"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// ExplodedGeometry 三维几何描述
type ExplodedGeometry struct {
	Shape   string    `json:"shape"`   // box / cylinder / sphere
	Size    [3]float64 `json:"size"`  // 长宽高（box）或 半径高（cylinder）或 半径（sphere）
	Color   string    `json:"color"`
	MeshRef string    `json:"mesh_ref,omitempty"`
}

// ExplodedPart 拆解图部件
type ExplodedPart struct {
	BOMItemID    string          `json:"bom_item_id"`
	ItemNo       string          `json:"item_no"`
	Name         string          `json:"name"`
	MaterialCode string          `json:"material_code"`
	ItemType     string          `json:"item_type"`
	Position     [3]float64      `json:"position"`
	Direction    [3]float64      `json:"direction"`
	Geometry     *ExplodedGeometry `json:"geometry"`
	IsKey        bool            `json:"is_key"`
	Quantity     float64         `json:"quantity"`
	Unit         string          `json:"unit"`
}

// ExplodedResult 拆解图结果
type ExplodedResult struct {
	BOMID   string         `json:"bom_id"`
	BomNo   string         `json:"bom_no"`
	Parts   []ExplodedPart `json:"parts"`
	Center  [3]float64     `json:"center"`
	Bounds  [2][3]float64  `json:"bounds"`
	Mode    string         `json:"mode"` // auto / by_model3d
}

// 颜色集（按 item_type）
const (
	colorPart      = "#5b8dff"
	colorComponent = "#48bb78"
	colorSemi      = "#f6ad55"
	colorAux       = "#cbd5e0"
	colorPackage   = "#9f7aea"
	colorCable     = "#ed8936"
	colorDefault   = "#a0aec0"
)

// BuildExplodedParts 构建 BOM 拆解图数据
func (s *Service) BuildExplodedParts(ctx context.Context, bomID model.ID) (*ExplodedResult, error) {
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, err
	}

	var items []model.BOMItem
	if err := s.db.WithContext(ctx).
		Preload("Material").
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, item_no ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	parts := make([]ExplodedPart, 0, len(items))
	useModel3DCount := 0

	for i, item := range items {
		geom, useModel := deriveGeometry(&item)
		if useModel {
			useModel3DCount++
		}

		// 布局：环形布局，按 sort_order 顺时针排开
		n := float64(len(items))
		angle := float64(i) * 2 * math.Pi / n
		radius := 2.5
		position := [3]float64{
			radius * math.Cos(angle),
			0,
			radius * math.Sin(angle),
		}
		direction := [3]float64{
			math.Cos(angle),
			0,
			math.Sin(angle),
		}

		matCode := ""
		matName := ""
		if item.Material != nil {
			matCode = item.Material.Code
			matName = item.Material.Name
		}
		if matName == "" {
			matName = item.ItemNo
		}

		parts = append(parts, ExplodedPart{
			BOMItemID:    string(item.ID),
			ItemNo:       item.ItemNo,
			Name:         matName,
			MaterialCode: matCode,
			ItemType:     item.ItemType,
			Position:     position,
			Direction:    direction,
			Geometry:     geom,
			IsKey:        item.IsKeyPart,
			Quantity:     item.Quantity,
			Unit:         item.Unit,
		})
	}

	// 中心点和包围盒
	bounds := [2][3]float64{
		{-3, -3, -3},
		{3, 3, 3},
	}
	for _, p := range parts {
		for axis := 0; axis < 3; axis++ {
			if p.Position[axis] < bounds[0][axis] {
				bounds[0][axis] = p.Position[axis]
			}
			if p.Position[axis] > bounds[1][axis] {
				bounds[1][axis] = p.Position[axis]
			}
		}
	}

	mode := "auto"
	if useModel3DCount > 0 {
		mode = "by_model3d"
	}
	return &ExplodedResult{
		BOMID:  string(bom.ID),
		BomNo:  bom.BomNo,
		Parts:  parts,
		Center: [3]float64{0, 0, 0},
		Bounds: bounds,
		Mode:   mode,
	}, nil
}

// deriveGeometry 推导部件几何
// 优先解析 model_3d JSON 字段；否则按 item_type 推导
// 返回 (geometry, usedModel3D)
func deriveGeometry(item *model.BOMItem) (*ExplodedGeometry, bool) {
	// 1. 优先 model_3d
	if item.Model3D != nil && *item.Model3D != "" && *item.Model3D != "null" {
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(*item.Model3D), &raw); err == nil {
			g := parseModel3DGeometry(raw)
			if g != nil {
				return g, true
			}
		}
	}
	// 2. 按 item_type 推导
	return defaultGeometryByType(item.ItemType), false
}

func parseModel3DGeometry(raw map[string]interface{}) *ExplodedGeometry {
	shape, _ := raw["shape"].(string)
	if shape == "" {
		return nil
	}
	g := &ExplodedGeometry{Shape: shape, Color: colorDefault}
	if sizeRaw, ok := raw["size"].([]interface{}); ok && len(sizeRaw) == 3 {
		for i := 0; i < 3; i++ {
			if v, ok := sizeRaw[i].(float64); ok {
				g.Size[i] = v
			}
		}
	} else {
		g.Size = defaultSizeForShape(shape)
	}
	if c, ok := raw["color"].(string); ok && c != "" {
		g.Color = c
	}
	if m, ok := raw["mesh_ref"].(string); ok {
		g.MeshRef = m
	}
	return g
}

func defaultGeometryByType(itemType string) *ExplodedGeometry {
	switch itemType {
	case "part":
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.3, 0.5}, Color: colorPart}
	case "component":
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.0, 0.6, 1.0}, Color: colorComponent}
	case "semi", "semi_finished":
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.4, 0.2, 0.4}, Color: colorSemi}
	case "auxiliary":
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.2, 0.2, 0.2}, Color: colorAux}
	case "package":
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{1.5, 1.5, 2.5}, Color: colorPackage}
	case "cable":
		return &ExplodedGeometry{Shape: "cylinder", Size: [3]float64{0.05, 0.05, 0.6}, Color: colorCable}
	default:
		return &ExplodedGeometry{Shape: "box", Size: [3]float64{0.5, 0.5, 0.5}, Color: colorDefault}
	}
}

func defaultSizeForShape(shape string) [3]float64 {
	switch shape {
	case "box":
		return [3]float64{0.5, 0.5, 0.5}
	case "cylinder":
		return [3]float64{0.3, 0.3, 0.6}
	case "sphere":
		return [3]float64{0.4, 0.4, 0.4}
	}
	return [3]float64{0.5, 0.5, 0.5}
}

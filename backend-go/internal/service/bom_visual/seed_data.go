package bomvisual

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// SeedResult 一键导入结果
type SeedResult struct {
	Projects int `json:"projects"`
	Batches  int `json:"batches"`
	Products int `json:"products"`
	BOMs     int `json:"boms"`
	Items    int `json:"items"`
}

var ErrMainDBNotEmpty = errors.New("主库已有 BOM 数据，禁止导入示例数据")

// SeedDemoData 一键导入示例 BOM 数据
// 守卫：boms 表 count 必须为 0；admin 角色
// 行为：创建 3 个项目 × 2 批次/项目 × 3 产品/批次 = 18 BOM
//       每个产品 BOM 加 8 个物料（从已有 materials 随机抽）
//       写 bom_audit_logs 标记 seed=true
func (s *Service) SeedDemoData(ctx context.Context, userID model.ID) (*SeedResult, error) {
	// 1. 守卫：boms 表 count 必须为 0
	var bomCount int64
	if err := s.db.WithContext(ctx).Model(&model.BOM{}).Count(&bomCount).Error; err != nil {
		return nil, fmt.Errorf("检查 BOM 表失败: %w", err)
	}
	if bomCount > 0 {
		return nil, ErrMainDBNotEmpty
	}

	// 2. 准备物料样本（必须先有 materials，否则无法创建 BOM items）
	var materials []model.Material
	if err := s.db.WithContext(ctx).Order("id ASC").Limit(200).Find(&materials).Error; err != nil {
		return nil, fmt.Errorf("查询物料失败: %w", err)
	}
	if len(materials) == 0 {
		return nil, fmt.Errorf("materials 表为空，请先导入物料基础数据")
	}

	// 3. 预生成随机种子
	rng := rand.New(rand.NewSource(20260709))

	result := &SeedResult{}
	now := time.Now()

	// 4. 在一个事务中创建所有数据
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for pi := 1; pi <= 3; pi++ {
			project := model.Project{
				ID:                model.ID(uuid.NewString()),
				Code:              fmt.Sprintf("DEMO-PRJ-%02d", pi),
				Name:              fmt.Sprintf("示例项目 %02d", pi),
				Status:            "planning",
				CurrentStage:      "design",
				RootCorrelationID: model.ID(uuid.NewString()),
				CreatedBy:         &userID,
			}
			if err := tx.Create(&project).Error; err != nil {
				return fmt.Errorf("创建项目失败: %w", err)
			}
			result.Projects++

			// 创建项目级 BOM
			projectBOM := model.BOM{
				ID:            model.ID(uuid.NewString()),
				BomNo:         fmt.Sprintf("BOM-PRJ-%02d-1.0", pi),
				BomType:       "mbom",
				BomScope:      model.BOMScopeProject,
				IndustryType:  "manufacturing",
				ProjectID:     &project.ID,
				Version:       "1.0",
				IsActive:      true,
				Status:        "active",
				BOMLevel:      "production",
				CreatedBy:     &userID,
			}
			if err := tx.Create(&projectBOM).Error; err != nil {
				return fmt.Errorf("创建项目 BOM 失败: %w", err)
			}
			result.BOMs++

			for bi := 1; bi <= 2; bi++ {
				// 批次
				batch := model.GoodsBatch{
					ID:            model.ID(uuid.NewString()),
					LotNo:         fmt.Sprintf("DEMO-LOT-%02d-%02d", pi, bi),
					ProjectID:     project.ID,
					ProjectName:   project.Name,
					MaterialName:  fmt.Sprintf("演示物料%d-%d", pi, bi),
					Quantity:      100,
					Unit:          "pcs",
					FlowLineID:    "standard",
					Lifecycle:     "active",
					CurrentStage:  "procurement",
					CorrelationID: model.ID(uuid.NewString()),
				}
				if err := tx.Create(&batch).Error; err != nil {
					return fmt.Errorf("创建批次失败: %w", err)
				}
				result.Batches++

				// 批次级 BOM
				batchBOM := model.BOM{
					ID:            model.ID(uuid.NewString()),
					BomNo:         fmt.Sprintf("BOM-BAT-%02d-%02d-1.0", pi, bi),
					BomType:       "mbom",
					BomScope:      model.BOMScopeBatch,
					IndustryType:  "manufacturing",
					ProjectID:     &project.ID,
					BatchID:       &batch.ID,
					Version:       "1.0",
					IsActive:      true,
					Status:        "active",
					BOMLevel:      "production",
					CreatedBy:     &userID,
				}
				if err := tx.Create(&batchBOM).Error; err != nil {
					return fmt.Errorf("创建批次 BOM 失败: %w", err)
				}
				result.BOMs++

				// 关联项目 BOM → 批次 BOM
				inh := model.BOMInheritance{
					ID:              model.ID(uuid.NewString()),
					ParentBOMID:     projectBOM.ID,
					ChildBOMID:      batchBOM.ID,
					InheritanceType: "full",
				}
				if err := tx.Create(&inh).Error; err != nil {
					return fmt.Errorf("创建继承关系失败: %w", err)
				}

				for pri := 1; pri <= 3; pri++ {
					// 产品
					product := model.Product{
						ID:       model.ID(uuid.NewString()),
						Code:     fmt.Sprintf("DEMO-PROD-%02d-%02d-%02d", pi, bi, pri),
						Name:     fmt.Sprintf("示例产品 P%d-B%d-#%d", pi, bi, pri),
						Unit:     "pcs",
						Category: "demo",
					}
					if err := tx.Create(&product).Error; err != nil {
						return fmt.Errorf("创建产品失败: %w", err)
					}
					result.Products++

					// 产品级 BOM
					prodBOM := model.BOM{
						ID:            model.ID(uuid.NewString()),
						ProductID:     &product.ID,
						BomNo:         fmt.Sprintf("BOM-PRD-%02d-%02d-%02d-1.0", pi, bi, pri),
						BomType:       "mbom",
						BomScope:      model.BOMScopeProduct,
						IndustryType:  "manufacturing",
						ProjectID:     &project.ID,
						BatchID:       &batch.ID,
						Version:       "1.0",
						IsActive:      true,
						Status:        "active",
						BOMLevel:      "production",
						CreatedBy:     &userID,
					}
					if err := tx.Create(&prodBOM).Error; err != nil {
						return fmt.Errorf("创建产品 BOM 失败: %w", err)
					}
					result.BOMs++

					// 关联批次 BOM → 产品 BOM
					prodInh := model.BOMInheritance{
						ID:              model.ID(uuid.NewString()),
						ParentBOMID:     batchBOM.ID,
						ChildBOMID:      prodBOM.ID,
						InheritanceType: "full",
					}
					if err := tx.Create(&prodInh).Error; err != nil {
						return fmt.Errorf("创建产品继承关系失败: %w", err)
					}

					// 8 个物料
					itemTypes := []string{"part", "component", "part", "semi", "auxiliary", "part", "component", "package"}
					for ii := 0; ii < 8; ii++ {
						mat := materials[rng.Intn(len(materials))]
						itemType := itemTypes[ii]
						itemNo := fmt.Sprintf("ITM-%s-%02d-%02d-%02d", product.Code, pi, bi, ii+1)
						bomItem := model.BOMItem{
							ID:           model.ID(uuid.NewString()),
							BOMID:        prodBOM.ID,
							MaterialID:   mat.ID,
							Level:        4,
							ItemType:     itemType,
							ItemNo:       itemNo,
							MakeOrBuy:    "buy",
							Quantity:     float64(1 + rng.Intn(10)),
							Unit:         mat.Unit,
							SortOrder:    ii,
							IsKeyPart:    ii == 0, // 第一个设为关键件
							ProcessStage: "assembly",
							CreatedAt:    now,
							UpdatedAt:    now,
						}
						if err := tx.Create(&bomItem).Error; err != nil {
							return fmt.Errorf("创建物料项失败: %w", err)
						}
						result.Items++
					}
				}
			}
		}

		// 5. 写审计日志（标记 seed=true）
		auditLog := model.BOMAuditLog{
			ID:           model.NewUUID(),
			EntityType:   "system",
			EntityID:     model.ID("seed-demo-data"),
			Action:       "SEED_DEMO_DATA",
			ChangedBy:    &userID,
			ChangedAt:    now,
			ChangeReason: fmt.Sprintf("一键导入示例数据：%d 项目 %d 批次 %d 产品 %d BOM %d 物料", result.Projects, result.Batches, result.Products, result.BOMs, result.Items),
		}
		if err := tx.Create(&auditLog).Error; err != nil {
			return fmt.Errorf("写审计日志失败: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return result, nil
}

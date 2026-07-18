// Package production 提供 BOM Studio v4.4 BOM 工时统计服务
package production

import (
	"context"
	"fmt"
	"sort"

	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// =============================================================================
// v4.4 BOM 工时统计
// =============================================================================

// WorkHoursItem 单项 BOMItem 的工时明细
type WorkHoursItem struct {
	ItemID        string  `json:"item_id"`
	ItemNo        string  `json:"item_no"`
	MaterialID    string  `json:"material_id"`
	ProcessStage  string  `json:"process_stage"`
	SubProcess    string  `json:"sub_process"`
	Workstation   string  `json:"workstation"`
	Quantity      float64 `json:"quantity"`
	SetupMinutes  float64 `json:"setup_minutes"`
	RunMinutes    float64 `json:"run_minutes"`
	TotalSetupMin float64 `json:"total_setup_minutes"`
	TotalRunMin   float64 `json:"total_run_minutes"`
	TotalMinutes  float64 `json:"total_minutes"`
}

// ProcessGroup 按工序分组
type ProcessGroup struct {
	ProcessStage string  `json:"process_stage"`
	ItemsCount   int     `json:"items_count"`
	TotalMinutes float64 `json:"total_minutes"`
	TotalHours   float64 `json:"total_hours"`
}

// WorkstationGroup 按工位分组
type WorkstationGroup struct {
	Workstation  string  `json:"workstation"`
	ItemsCount   int     `json:"items_count"`
	TotalMinutes float64 `json:"total_minutes"`
	TotalHours   float64 `json:"total_hours"`
}

// WorkHoursSummary BOM 总体工时汇总
type WorkHoursSummary struct {
	BOMID             string             `json:"bom_id"`
	BomNo             string             `json:"bom_no"`
	Items             []WorkHoursItem    `json:"items"`
	TotalSetupMinutes float64            `json:"total_setup_minutes"`
	TotalRunMinutes   float64            `json:"total_run_minutes"`
	GrandTotalMinutes float64            `json:"grand_total_minutes"`
	GrandTotalHours   float64            `json:"grand_total_hours"`
	ByProcessStage    []ProcessGroup     `json:"by_process_stage"`
	ByWorkstation     []WorkstationGroup `json:"by_workstation"`
}

// WorkHoursService BOM 工时统计服务
type WorkHoursService struct {
	db *gorm.DB
}

// NewWorkHoursService 构造函数
func NewWorkHoursService(db *gorm.DB) *WorkHoursService {
	return &WorkHoursService{db: db}
}

// GetBOMWorkHours 计算指定 BOM 的工时统计
//
// 计算规则：
//  1. 拉取 BOM + 所有 items
//  2. 每项工时 = setup_minutes + run_minutes * quantity
//  3. 顶级分组：按 process_stage 聚合（无 process_stage 不入分组）
//  4. 工位分组：按 workstation 聚合
func (s *WorkHoursService) GetBOMWorkHours(ctx context.Context, bomID string) (*WorkHoursSummary, error) {
	// 1. 验证 BOM 存在并取 BomNo
	var bom model.BOM
	if err := s.db.WithContext(ctx).First(&bom, "id = ?", bomID).Error; err != nil {
		return nil, fmt.Errorf("bom not found: %w", err)
	}

	// 2. 拉取 items
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).
		Where("bom_id = ?", bomID).
		Order("sort_order ASC, item_no ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("load items: %w", err)
	}

	summary := &WorkHoursSummary{
		BOMID: bomID,
		BomNo: bom.BomNo,
		Items: make([]WorkHoursItem, 0, len(items)),
	}

	// 3. 逐项计算 + 聚合
	processMap := make(map[string]*ProcessGroup)
	workMap := make(map[string]*WorkstationGroup)

	for _, it := range items {
		setup := it.SetupMinutes
		run := it.RunMinutes
		qty := it.Quantity
		if qty <= 0 {
			qty = 1 // 防止零数量导致 0 工时
		}
		totalSetup := setup
		totalRun := run * qty
		total := totalSetup + totalRun

		item := WorkHoursItem{
			ItemID:        string(it.ID),
			ItemNo:        it.ItemNo,
			MaterialID:    string(it.MaterialID),
			ProcessStage:  it.ProcessStage,
			SubProcess:    it.SubProcess,
			Workstation:   it.Workstation,
			Quantity:      qty,
			SetupMinutes:  setup,
			RunMinutes:    run,
			TotalSetupMin: totalSetup,
			TotalRunMin:   totalRun,
			TotalMinutes:  roundToTwo(total),
		}
		summary.Items = append(summary.Items, item)

		summary.TotalSetupMinutes += totalSetup
		summary.TotalRunMinutes += totalRun

		// 按 process_stage 聚合（仅当存在时）
		if it.ProcessStage != "" {
			pg, ok := processMap[it.ProcessStage]
			if !ok {
				pg = &ProcessGroup{ProcessStage: it.ProcessStage}
				processMap[it.ProcessStage] = pg
			}
			pg.ItemsCount++
			pg.TotalMinutes += total
		}

		// 按 workstation 聚合（仅当存在时）
		if it.Workstation != "" {
			wg, ok := workMap[it.Workstation]
			if !ok {
				wg = &WorkstationGroup{Workstation: it.Workstation}
				workMap[it.Workstation] = wg
			}
			wg.ItemsCount++
			wg.TotalMinutes += total
		}
	}

	summary.GrandTotalMinutes = summary.TotalSetupMinutes + summary.TotalRunMinutes
	summary.GrandTotalHours = roundToTwo(summary.GrandTotalMinutes / 60.0)
	summary.TotalSetupMinutes = roundToTwo(summary.TotalSetupMinutes)
	summary.TotalRunMinutes = roundToTwo(summary.TotalRunMinutes)
	summary.GrandTotalMinutes = roundToTwo(summary.GrandTotalMinutes)

	// 4. 转换 map → slice（按 total_minutes DESC 排序）
	summary.ByProcessStage = make([]ProcessGroup, 0, len(processMap))
	for _, pg := range processMap {
		pg.TotalMinutes = roundToTwo(pg.TotalMinutes)
		pg.TotalHours = roundToTwo(pg.TotalMinutes / 60.0)
		summary.ByProcessStage = append(summary.ByProcessStage, *pg)
	}
	sort.Slice(summary.ByProcessStage, func(i, j int) bool {
		return summary.ByProcessStage[i].TotalMinutes > summary.ByProcessStage[j].TotalMinutes
	})

	summary.ByWorkstation = make([]WorkstationGroup, 0, len(workMap))
	for _, wg := range workMap {
		wg.TotalMinutes = roundToTwo(wg.TotalMinutes)
		wg.TotalHours = roundToTwo(wg.TotalMinutes / 60.0)
		summary.ByWorkstation = append(summary.ByWorkstation, *wg)
	}
	sort.Slice(summary.ByWorkstation, func(i, j int) bool {
		return summary.ByWorkstation[i].TotalMinutes > summary.ByWorkstation[j].TotalMinutes
	})

	return summary, nil
}

// roundToTwo 四舍五入保留两位小数（按用户硬约束）
func roundToTwo(v float64) float64 {
	if v >= 0 {
		return float64(int64(v*100+0.5)) / 100
	}
	return float64(int64(v*100-0.5)) / 100
}

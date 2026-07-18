// Package production 测试 - v4.4 BOM 工时统计服务
// 覆盖：8 个核心测试用例
package production

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newWorkHoursTestService 创建工时统计测试服务
func newWorkHoursTestService(t *testing.T) (*WorkHoursService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewWorkHoursService(db), db
}

// almostEqual 浮点近似相等（保留 2 位小数）
func almostEqual(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < 0.01
}

// T01 GetBOMWorkHours BOM 不存在
func TestWorkHours_BOM_NotFound(t *testing.T) {
	svc, _ := newWorkHoursTestService(t)
	_, err := svc.GetBOMWorkHours(context.Background(), "DOES_NOT_EXIST_ID")
	if err == nil {
		t.Fatal("expected error for non-existent BOM, got nil")
	}
}

// T02 空 BOM：所有汇总为 0，items 数组为空
func TestWorkHours_EmptyBOM(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}
	if summary.BOMID != string(bom.ID) {
		t.Fatalf("expected bom_id=%s, got %s", bom.ID, summary.BOMID)
	}
	if summary.BomNo != bom.BomNo {
		t.Fatalf("expected bom_no=%s, got %s", bom.BomNo, summary.BomNo)
	}
	if len(summary.Items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(summary.Items))
	}
	if summary.GrandTotalMinutes != 0 {
		t.Fatalf("expected grand_total_minutes=0, got %v", summary.GrandTotalMinutes)
	}
	if summary.GrandTotalHours != 0 {
		t.Fatalf("expected grand_total_hours=0, got %v", summary.GrandTotalHours)
	}
	if len(summary.ByProcessStage) != 0 {
		t.Fatalf("expected empty by_process_stage, got %d groups", len(summary.ByProcessStage))
	}
	if len(summary.ByWorkstation) != 0 {
		t.Fatalf("expected empty by_workstation, got %d groups", len(summary.ByWorkstation))
	}
}

// T03 单个 item：setup + run*qty
func TestWorkHours_SingleItem(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)

	// setup=10, run=2, qty=5 → 单项 total=10+2*5=20 分钟
	seedBOMItem(t, db, bom.ID, mat.ID, func(it *model.BOMItem) {
		it.Quantity = 5
		it.SetupMinutes = 10
		it.RunMinutes = 2
		it.ProcessStage = "OP-010"
		it.Workstation = "WS-A"
		it.ItemNo = "ITEM-001"
		it.SortOrder = 1
	})

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}
	if len(summary.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(summary.Items))
	}
	item := summary.Items[0]
	if !almostEqual(item.TotalMinutes, 20) {
		t.Fatalf("expected total_minutes=20, got %v", item.TotalMinutes)
	}
	if !almostEqual(summary.GrandTotalMinutes, 20) {
		t.Fatalf("expected grand_total_minutes=20, got %v", summary.GrandTotalMinutes)
	}
	if !almostEqual(summary.GrandTotalHours, 20.0/60) {
		t.Fatalf("expected grand_total_hours=0.33, got %v", summary.GrandTotalHours)
	}
}

// T04 多个 items：按 process_stage 分组聚合
func TestWorkHours_MultipleItems_GroupByProcessStage(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	m1 := seedMaterial(t, db)
	m2 := seedMaterial(t, db)
	m3 := seedMaterial(t, db)

	// 工序 OP-010 下 2 项：(setup=5, run=1, qty=10) + (setup=3, run=2, qty=4) = 5+10 + 3+8 = 26
	// 工序 OP-020 下 1 项：(setup=2, run=1, qty=6) = 2+6 = 8
	// 总计 26 + 8 = 34
	seedBOMItem(t, db, bom.ID, m1.ID, func(it *model.BOMItem) {
		it.Quantity = 10
		it.SetupMinutes = 5
		it.RunMinutes = 1
		it.ProcessStage = "OP-010"
		it.ItemNo = "I1"
		it.SortOrder = 1
	})
	seedBOMItem(t, db, bom.ID, m2.ID, func(it *model.BOMItem) {
		it.Quantity = 4
		it.SetupMinutes = 3
		it.RunMinutes = 2
		it.ProcessStage = "OP-010"
		it.ItemNo = "I2"
		it.SortOrder = 2
	})
	seedBOMItem(t, db, bom.ID, m3.ID, func(it *model.BOMItem) {
		it.Quantity = 6
		it.SetupMinutes = 2
		it.RunMinutes = 1
		it.ProcessStage = "OP-020"
		it.ItemNo = "I3"
		it.SortOrder = 3
	})

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}

	// 总计验证
	if !almostEqual(summary.GrandTotalMinutes, 34) {
		t.Fatalf("expected grand_total_minutes=34, got %v", summary.GrandTotalMinutes)
	}
	// setup 总计 5+3+2=10
	if !almostEqual(summary.TotalSetupMinutes, 10) {
		t.Fatalf("expected total_setup_minutes=10, got %v", summary.TotalSetupMinutes)
	}
	// run 总计 1*10 + 2*4 + 1*6 = 10+8+6 = 24
	if !almostEqual(summary.TotalRunMinutes, 24) {
		t.Fatalf("expected total_run_minutes=24, got %v", summary.TotalRunMinutes)
	}

	// by_process_stage 验证：应有 2 个组
	if len(summary.ByProcessStage) != 2 {
		t.Fatalf("expected 2 process groups, got %d", len(summary.ByProcessStage))
	}
	// 第一个应为 OP-010 (26 分钟) - 按 total_minutes DESC 排序
	if summary.ByProcessStage[0].ProcessStage != "OP-010" {
		t.Fatalf("expected first group OP-010, got %s", summary.ByProcessStage[0].ProcessStage)
	}
	if summary.ByProcessStage[0].ItemsCount != 2 {
		t.Fatalf("expected OP-010 has 2 items, got %d", summary.ByProcessStage[0].ItemsCount)
	}
	if !almostEqual(summary.ByProcessStage[0].TotalMinutes, 26) {
		t.Fatalf("expected OP-010 total=26, got %v", summary.ByProcessStage[0].TotalMinutes)
	}
	if summary.ByProcessStage[1].ProcessStage != "OP-020" {
		t.Fatalf("expected second group OP-020, got %s", summary.ByProcessStage[1].ProcessStage)
	}
	if !almostEqual(summary.ByProcessStage[1].TotalMinutes, 8) {
		t.Fatalf("expected OP-020 total=8, got %v", summary.ByProcessStage[1].TotalMinutes)
	}
}

// T05 多个 items：按 workstation 分组聚合
func TestWorkHours_MultipleItems_GroupByWorkstation(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	m1 := seedMaterial(t, db)
	m2 := seedMaterial(t, db)

	// WS-A: (setup=2, run=3, qty=4) = 2+12 = 14
	// WS-B: (setup=1, run=2, qty=5) = 1+10 = 11
	seedBOMItem(t, db, bom.ID, m1.ID, func(it *model.BOMItem) {
		it.Quantity = 4
		it.SetupMinutes = 2
		it.RunMinutes = 3
		it.Workstation = "WS-A"
		it.ItemNo = "A1"
		it.SortOrder = 1
	})
	seedBOMItem(t, db, bom.ID, m2.ID, func(it *model.BOMItem) {
		it.Quantity = 5
		it.SetupMinutes = 1
		it.RunMinutes = 2
		it.Workstation = "WS-B"
		it.ItemNo = "B1"
		it.SortOrder = 2
	})

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}

	if len(summary.ByWorkstation) != 2 {
		t.Fatalf("expected 2 workstation groups, got %d", len(summary.ByWorkstation))
	}
	// 第一个应为 WS-A (14 分钟) - 按 total_minutes DESC
	if summary.ByWorkstation[0].Workstation != "WS-A" {
		t.Fatalf("expected first WS-A, got %s", summary.ByWorkstation[0].Workstation)
	}
	if !almostEqual(summary.ByWorkstation[0].TotalMinutes, 14) {
		t.Fatalf("expected WS-A total=14, got %v", summary.ByWorkstation[0].TotalMinutes)
	}
	if !almostEqual(summary.ByWorkstation[0].TotalHours, 14.0/60) {
		t.Fatalf("expected WS-A hours=0.23, got %v", summary.ByWorkstation[0].TotalHours)
	}
}

// T06 qty=0 或缺失应被规整为 1（防止 0 工时丢失）
func TestWorkHours_ZeroQuantity_NormalizedToOne(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)

	// setup=5, run=3, qty=0 → 应规整为 qty=1 → 5+3=8
	seedBOMItem(t, db, bom.ID, mat.ID, func(it *model.BOMItem) {
		it.Quantity = 0
		it.SetupMinutes = 5
		it.RunMinutes = 3
		it.ItemNo = "ZQ"
		it.SortOrder = 1
	})

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}
	if len(summary.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(summary.Items))
	}
	item := summary.Items[0]
	if item.Quantity != 1 {
		t.Fatalf("expected qty normalized to 1, got %v", item.Quantity)
	}
	if !almostEqual(item.TotalMinutes, 8) {
		t.Fatalf("expected total=8, got %v", item.TotalMinutes)
	}
}

// T07 没有 process_stage / workstation 的 item 不入分组
func TestWorkHours_NoProcessStage_NotInGroup(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	m1 := seedMaterial(t, db)
	m2 := seedMaterial(t, db)

	// 有工序
	seedBOMItem(t, db, bom.ID, m1.ID, func(it *model.BOMItem) {
		it.Quantity = 1
		it.SetupMinutes = 1
		it.RunMinutes = 1
		it.ProcessStage = "OP-010"
		it.Workstation = "WS-X"
		it.ItemNo = "WITH"
		it.SortOrder = 1
	})
	// 无工序、无工位
	seedBOMItem(t, db, bom.ID, m2.ID, func(it *model.BOMItem) {
		it.Quantity = 1
		it.SetupMinutes = 1
		it.RunMinutes = 1
		it.ItemNo = "WITHOUT"
		it.SortOrder = 2
	})

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}

	// 2 个 items 都计入总计
	if !almostEqual(summary.GrandTotalMinutes, 4) {
		t.Fatalf("expected grand_total=4, got %v", summary.GrandTotalMinutes)
	}
	// 但 process_stage 分组只 1 个
	if len(summary.ByProcessStage) != 1 {
		t.Fatalf("expected 1 process group, got %d", len(summary.ByProcessStage))
	}
	// workstation 分组只 1 个
	if len(summary.ByWorkstation) != 1 {
		t.Fatalf("expected 1 workstation group, got %d", len(summary.ByWorkstation))
	}
}

// T08 items 按 sort_order ASC 排序输出
func TestWorkHours_ItemsSortedBySortOrder(t *testing.T) {
	svc, db := newWorkHoursTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	m1 := seedMaterial(t, db)
	m2 := seedMaterial(t, db)
	m3 := seedMaterial(t, db)

	// 故意乱序插入
	seedBOMItem(t, db, bom.ID, m1.ID, func(it *model.BOMItem) { it.ItemNo = "C"; it.SortOrder = 30 })
	seedBOMItem(t, db, bom.ID, m2.ID, func(it *model.BOMItem) { it.ItemNo = "A"; it.SortOrder = 10 })
	seedBOMItem(t, db, bom.ID, m3.ID, func(it *model.BOMItem) { it.ItemNo = "B"; it.SortOrder = 20 })

	summary, err := svc.GetBOMWorkHours(context.Background(), string(bom.ID))
	if err != nil {
		t.Fatalf("GetBOMWorkHours err: %v", err)
	}
	if len(summary.Items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(summary.Items))
	}
	if summary.Items[0].ItemNo != "A" {
		t.Fatalf("expected first=A, got %s", summary.Items[0].ItemNo)
	}
	if summary.Items[1].ItemNo != "B" {
		t.Fatalf("expected second=B, got %s", summary.Items[1].ItemNo)
	}
	if summary.Items[2].ItemNo != "C" {
		t.Fatalf("expected third=C, got %s", summary.Items[2].ItemNo)
	}
}

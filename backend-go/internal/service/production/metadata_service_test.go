// Package production 测试 - v4.3 元数据服务（subsystem / process-route 独立 CRUD）
// 覆盖：11 个 service 方法 + 13 个测试用例
package production

import (
	"context"
	"strings"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newMetadataTestService 创建带 BOMProcessRoute 表的测试服务
func newMetadataTestService(t *testing.T) (*MetadataService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	// BOMProcessRoute 未在 testutil.NewTestDB 默认迁移列表中，本测试单独迁移
	if err := db.AutoMigrate(&model.BOMProcessRoute{}); err != nil {
		t.Fatalf("migrate BOMProcessRoute: %v", err)
	}
	return NewMetadataService(db), db
}

func ptrStr(s string) *string { return &s }
func ptrInt(i int) *int       { return &i }

// =============================================================================
// Subsystem 测试
// =============================================================================

// T01 ListSubsystems 不带 bom_id 返回全部
func TestMetadata_ListSubsystems_All(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	// 准备 2 个 subsystems（不同 BOM）
	seedBOMSubsystem(t, db, bom.ID, "OPTIC", func(s *model.BOMSubsystem) { s.SortOrder = 1 })
	seedBOMSubsystem(t, db, bom.ID, "POWER", func(s *model.BOMSubsystem) { s.SortOrder = 2 })

	subs, err := svc.ListSubsystems(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListSubsystems err: %v", err)
	}
	if len(subs) < 2 {
		t.Fatalf("expected >=2 subsystems, got %d", len(subs))
	}
}

// T02 ListSubsystems 带 bom_id 过滤
func TestMetadata_ListSubsystems_FilterByBOM(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom1 := seedBOM(t, db, product.ID)
	bom2 := seedBOM(t, db, product.ID)

	seedBOMSubsystem(t, db, bom1.ID, "OPTIC")
	seedBOMSubsystem(t, db, bom2.ID, "POWER")

	bomIDStr := string(bom1.ID)
	subs, err := svc.ListSubsystems(context.Background(), &bomIDStr)
	if err != nil {
		t.Fatalf("ListSubsystems err: %v", err)
	}
	if len(subs) != 1 {
		t.Fatalf("expected 1 subsystem for bom1, got %d", len(subs))
	}
	if subs[0].Code != "OPTIC" {
		t.Fatalf("expected OPTIC, got %s", subs[0].Code)
	}
}

// T03 GetSubsystem 存在/不存在
func TestMetadata_GetSubsystem_NotFound(t *testing.T) {
	svc, _ := newMetadataTestService(t)
	_, err := svc.GetSubsystem(context.Background(), "DOES_NOT_EXIST")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestMetadata_GetSubsystem_Found(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	seeded := seedBOMSubsystem(t, db, bom.ID, "OPTI")

	got, err := svc.GetSubsystem(context.Background(), string(seeded.ID))
	if err != nil {
		t.Fatalf("GetSubsystem err: %v", err)
	}
	if got.Code != "OPTI" {
		t.Fatalf("expected OPTI, got %s", got.Code)
	}
}

// T04 CreateSubsystem code 唯一性（同一 BOM 内）
func TestMetadata_CreateSubsystem_DuplicateCode(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	bomID := string(bom.ID)

	// 第一个创建成功
	_, err := svc.CreateSubsystem(context.Background(), SubsystemCreateInput{
		BOMID: &bomID, Code: "DUP", Name: "first",
	})
	if err != nil {
		t.Fatalf("first create err: %v", err)
	}

	// 第二个相同 code 应失败
	_, err = svc.CreateSubsystem(context.Background(), SubsystemCreateInput{
		BOMID: &bomID, Code: "DUP", Name: "second",
	})
	if err == nil {
		t.Fatal("expected duplicate code error, got nil")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected 'already exists' error, got: %v", err)
	}
}

// T05 CreateSubsystem 必填校验
func TestMetadata_CreateSubsystem_RequiredFields(t *testing.T) {
	svc, _ := newMetadataTestService(t)
	// 空 code
	_, err := svc.CreateSubsystem(context.Background(), SubsystemCreateInput{
		Code: "", Name: "name",
	})
	if err == nil {
		t.Fatal("expected empty code error")
	}
	// 空 name
	_, err = svc.CreateSubsystem(context.Background(), SubsystemCreateInput{
		Code: "X", Name: "",
	})
	if err == nil {
		t.Fatal("expected empty name error")
	}
}

// T06 UpdateSubsystem 部分更新
func TestMetadata_UpdateSubsystem_Partial(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	seeded := seedBOMSubsystem(t, db, bom.ID, "OPTI", func(s *model.BOMSubsystem) {
		s.Name = "原始"
		s.SortOrder = 1
	})

	// 只更新 name
	updated, err := svc.UpdateSubsystem(context.Background(), string(seeded.ID), SubsystemUpdateInput{
		Name: ptrStr("更新后"),
	})
	if err != nil {
		t.Fatalf("Update err: %v", err)
	}
	if updated.Name != "更新后" {
		t.Fatalf("expected name '更新后', got %s", updated.Name)
	}
	if updated.SortOrder != 1 {
		t.Fatalf("expected sort_order unchanged=1, got %d", updated.SortOrder)
	}
	if updated.LockVersion <= seeded.LockVersion {
		t.Fatalf("expected lock_version increment, got %d -> %d", seeded.LockVersion, updated.LockVersion)
	}
}

// T07 DeleteSubsystem 无引用 → 成功
func TestMetadata_DeleteSubsystem_NoRef(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	seeded := seedBOMSubsystem(t, db, bom.ID, "TEMP")

	err := svc.DeleteSubsystem(context.Background(), string(seeded.ID))
	if err != nil {
		t.Fatalf("DeleteSubsystem err: %v", err)
	}

	// 验证已删除
	_, err = svc.GetSubsystem(context.Background(), string(seeded.ID))
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

// T08 DeleteSubsystem 有引用 → 报错
func TestMetadata_DeleteSubsystem_HasRef(t *testing.T) {
	svc, db := newMetadataTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)
	seeded := seedBOMSubsystem(t, db, bom.ID, "REF")

	// 创建引用此 subsystem 的 BOMItem
	seedBOMItem(t, db, bom.ID, mat.ID, func(it *model.BOMItem) {
		it.SubsystemID = &seeded.ID
	})

	err := svc.DeleteSubsystem(context.Background(), string(seeded.ID))
	if err == nil {
		t.Fatal("expected error for referenced subsystem, got nil")
	}
	if !strings.Contains(err.Error(), "referenced") {
		t.Fatalf("expected 'referenced' error, got: %v", err)
	}
}

// =============================================================================
// ProcessRoute 测试
// =============================================================================

// 辅助：插入工序
func seedProcessRoute(t *testing.T, db *gorm.DB, code, name, parentCode string, setupMin, runMin float64) model.BOMProcessRoute {
	t.Helper()
	pr := model.BOMProcessRoute{
		ID:           model.NewUUID(),
		Code:         code,
		Name:         name,
		ParentCode:   parentCode,
		Workstation:  "WS-" + code,
		SetupMinutes: setupMin,
		RunMinutes:   runMin,
		SortOrder:    10,
	}
	if err := db.Create(&pr).Error; err != nil {
		t.Fatalf("seed process route: %v", err)
	}
	return pr
}

// T09 ListProcessRoutes 平铺 + 排序
func TestMetadata_ListProcessRoutes_OrderBySortOrder(t *testing.T) {
	svc, db := newMetadataTestService(t)
	seedProcessRoute(t, db, "OP-010", "A", "", 1, 2)
	seedProcessRoute(t, db, "OP-030", "C", "", 3, 4)
	seedProcessRoute(t, db, "OP-020", "B", "", 2, 3)

	routes, err := svc.ListProcessRoutes(context.Background())
	if err != nil {
		t.Fatalf("ListProcessRoutes err: %v", err)
	}
	if len(routes) != 3 {
		t.Fatalf("expected 3, got %d", len(routes))
	}
	// 默认按 sort_order ASC: OP-010(10) → OP-030(10) → OP-020(10) 同 sort_order 按 code
	// 但本测试 sortOrder 都=10，应按 code 排序
	if routes[0].Code != "OP-010" {
		t.Fatalf("expected first OP-010, got %s", routes[0].Code)
	}
}

// T10 ListProcessRoutesTree 树形结构
func TestMetadata_ListProcessRoutesTree(t *testing.T) {
	svc, db := newMetadataTestService(t)
	// 顶级
	seedProcessRoute(t, db, "OP-010", "SMT", "", 1, 2)
	// 子级
	seedProcessRoute(t, db, "OP-020", "PCBA测试", "OP-010", 2, 3)
	seedProcessRoute(t, db, "OP-030", "组装", "OP-010", 3, 4)
	// 另一个顶级
	seedProcessRoute(t, db, "OP-100", "包装", "", 1, 1)

	tree, err := svc.ListProcessRoutesTree(context.Background())
	if err != nil {
		t.Fatalf("ListProcessRoutesTree err: %v", err)
	}
	if len(tree) != 2 {
		t.Fatalf("expected 2 root nodes, got %d", len(tree))
	}
	// 找 OP-010 节点，应有 2 个 children
	var root *ProcessRouteNode
	for i := range tree {
		if tree[i].Code == "OP-010" {
			root = &tree[i]
			break
		}
	}
	if root == nil {
		t.Fatal("OP-010 not found in tree roots")
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected OP-010 has 2 children, got %d", len(root.Children))
	}
}

// T11 CreateProcessRoute code 唯一性
func TestMetadata_CreateProcessRoute_Duplicate(t *testing.T) {
	svc, _ := newMetadataTestService(t)
	_, err := svc.CreateProcessRoute(context.Background(), ProcessRouteInput{
		Code: "OP-DUP", Name: "first",
	})
	if err != nil {
		t.Fatalf("first create err: %v", err)
	}
	_, err = svc.CreateProcessRoute(context.Background(), ProcessRouteInput{
		Code: "OP-DUP", Name: "second",
	})
	if err == nil {
		t.Fatal("expected duplicate code error")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected 'already exists', got: %v", err)
	}
}

func TestMetadata_CreateProcessRoute_RequiredFields(t *testing.T) {
	svc, _ := newMetadataTestService(t)
	_, err := svc.CreateProcessRoute(context.Background(), ProcessRouteInput{Code: "", Name: "x"})
	if err == nil {
		t.Fatal("expected empty code error")
	}
	_, err = svc.CreateProcessRoute(context.Background(), ProcessRouteInput{Code: "X", Name: ""})
	if err == nil {
		t.Fatal("expected empty name error")
	}
}

// T12 UpdateProcessRoute 联动子级
func TestMetadata_UpdateProcessRoute_PreservesChildren(t *testing.T) {
	svc, db := newMetadataTestService(t)
	parent := seedProcessRoute(t, db, "OP-P", "Parent", "", 1, 2)
	child := seedProcessRoute(t, db, "OP-C", "Child", "OP-P", 1, 1)

	// 更新 parent 的 name
	updated, err := svc.UpdateProcessRoute(context.Background(), string(parent.ID), ProcessRouteInput{
		Code: "OP-P", Name: "ParentUpdated", SetupMinutes: 5, RunMinutes: 10,
	})
	if err != nil {
		t.Fatalf("Update err: %v", err)
	}
	if updated.Name != "ParentUpdated" {
		t.Fatalf("expected name updated, got %s", updated.Name)
	}
	if updated.LockVersion <= parent.LockVersion {
		t.Fatalf("expected lock_version increment")
	}

	// 子级应仍在
	childAfter, err := svc.GetProcessRoute(context.Background(), string(child.ID))
	if err != nil {
		t.Fatalf("GetProcessRoute child err: %v", err)
	}
	if childAfter.ParentCode != "OP-P" {
		t.Fatalf("expected child parent_code unchanged, got %s", childAfter.ParentCode)
	}
}

// T13 DeleteProcessRoute 有子级 → 报错
func TestMetadata_DeleteProcessRoute_HasChildren(t *testing.T) {
	svc, db := newMetadataTestService(t)
	parent := seedProcessRoute(t, db, "OP-P", "Parent", "", 1, 2)
	seedProcessRoute(t, db, "OP-C", "Child", "OP-P", 1, 1)

	err := svc.DeleteProcessRoute(context.Background(), string(parent.ID))
	if err == nil {
		t.Fatal("expected error when deleting parent with children")
	}
	if !strings.Contains(err.Error(), "child") {
		t.Fatalf("expected 'child' error, got: %v", err)
	}
}

func TestMetadata_DeleteProcessRoute_NoChildren(t *testing.T) {
	svc, db := newMetadataTestService(t)
	seeded := seedProcessRoute(t, db, "OP-LEAF", "Leaf", "", 1, 1)

	err := svc.DeleteProcessRoute(context.Background(), string(seeded.ID))
	if err != nil {
		t.Fatalf("DeleteProcessRoute err: %v", err)
	}
	_, err = svc.GetProcessRoute(context.Background(), string(seeded.ID))
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

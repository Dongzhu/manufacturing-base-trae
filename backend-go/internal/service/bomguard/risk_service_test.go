package bomguard

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestRiskService_LoadFromDB(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	// 插入 3 条规则
	rules := []model.BOMGuardRiskRule{
		{ID: "r1", Action: "create", BOMScope: "project", RiskLevel: "low", RequiredLevels: 1},
		{ID: "r2", Action: "update", BOMScope: "batch", RiskLevel: "mid", RequiredLevels: 2},
		{ID: "r3", Action: "delete", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3},
	}
	for i := range rules {
		if err := db.Create(&rules[i]).Error; err != nil {
			t.Fatalf("insert rule: %v", err)
		}
	}

	if err := svc.LoadFromDB(ctx); err != nil {
		t.Fatalf("LoadFromDB: %v", err)
	}

	all, err := svc.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("expected 3 rules, got %d", len(all))
	}
}

func TestRiskService_Evaluate_ExactMatch(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	_ = db.Create(&model.BOMGuardRiskRule{
		ID: "r1", Action: "delete", BOMScope: "project", RiskLevel: "high", RequiredLevels: 3,
	}).Error
	_ = svc.LoadFromDB(ctx)

	level, lvls := svc.Evaluate("delete", "project")
	if level != "high" || lvls != 3 {
		t.Errorf("expected high/3, got %s/%d", level, lvls)
	}
}

func TestRiskService_Evaluate_WildcardFallback(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	_ = db.Create(&model.BOMGuardRiskRule{
		ID: "r1", Action: "delete", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3,
	}).Error
	_ = svc.LoadFromDB(ctx)

	// product scope 没有具体规则,应该 fall back 到 *
	level, lvls := svc.Evaluate("delete", "product")
	if level != "high" || lvls != 3 {
		t.Errorf("expected fallback high/3, got %s/%d", level, lvls)
	}
}

func TestRiskService_Evaluate_DefaultHigh(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	_ = svc.LoadFromDB(ctx) // 空 cache

	level, lvls := svc.Evaluate("unknown_action", "unknown_scope")
	if level != "high" || lvls != 3 {
		t.Errorf("expected default high/3, got %s/%d", level, lvls)
	}
}

func TestRiskService_Match(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	_ = db.Create(&model.BOMGuardRiskRule{
		ID: "r1", Action: "sync", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3,
	}).Error
	_ = svc.LoadFromDB(ctx)

	r, ok := svc.Match("sync", "batch")
	if !ok {
		t.Fatalf("expected match")
	}
	if r.RiskLevel != "high" {
		t.Errorf("expected high, got %s", r.RiskLevel)
	}

	_, ok = svc.Match("nonexistent", "scope")
	if ok {
		t.Errorf("expected no match")
	}
}

func TestRiskService_Upsert(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	svc := NewRiskService(db)
	ctx := context.Background()

	rule := model.BOMGuardRiskRule{
		Action: "custom", BOMScope: "project", RiskLevel: "low", RequiredLevels: 1,
	}
	if err := svc.Upsert(ctx, rule); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	all, _ := svc.ListAll(ctx)
	if len(all) != 1 {
		t.Errorf("expected 1 rule, got %d", len(all))
	}
	// ID 应已自动生成
	if all[0].ID == "" {
		t.Errorf("ID should be auto-generated")
	}
	// 缓存应该已更新
	level, _ := svc.Evaluate("custom", "project")
	if level != "low" {
		t.Errorf("expected low from cache, got %s", level)
	}
}

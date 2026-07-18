package production

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// TestGetLock_Initial 验证新创建 BOM 的 lock_version=0
func TestGetLock_Initial(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	lock, err := svc.GetLock(context.Background(), bom.ID)
	if err != nil {
		t.Fatalf("GetLock err: %v", err)
	}
	if lock.LockVersion != 0 {
		t.Fatalf("expected lock_version=0, got %d", lock.LockVersion)
	}
	if lock.BOMID != bom.ID.String() {
		t.Fatalf("expected bom_id=%s, got %s", bom.ID, lock.BOMID)
	}
}

// TestGetLock_NotFound 验证不存在 BOM 返回 ErrNotFound
func TestGetLock_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	_, err := svc.GetLock(context.Background(), "DOES_NOT_EXIST")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

// TestCheckConflict_StaleVersion 验证版本过期返回 conflict=true
func TestCheckConflict_StaleVersion(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	// 直接 bump lock_version
	if err := db.Model(&bom).Update("lock_version", 3).Error; err != nil {
		t.Fatalf("update lock: %v", err)
	}

	result, err := svc.CheckConflict(context.Background(), bom.ID, 1, nil)
	if err != nil {
		t.Fatalf("CheckConflict err: %v", err)
	}
	if !result.Conflict {
		t.Fatal("expected conflict=true")
	}
	if result.CurrentVersion != 3 || result.YourVersion != 1 {
		t.Fatalf("expected current=3 your=1, got %+v", result.ConflictDiff)
	}
}

// TestCheckConflict_CurrentVersion 验证版本一致返回 conflict=false
func TestCheckConflict_CurrentVersion(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)

	result, err := svc.CheckConflict(context.Background(), bom.ID, 0, nil)
	if err != nil {
		t.Fatalf("CheckConflict err: %v", err)
	}
	if result.Conflict {
		t.Fatal("expected conflict=false when versions match")
	}
}

// TestBatchUpdate_VersionIncrement 验证批量更新 lock_version 自增
func TestBatchUpdate_VersionIncrement(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)
	item := seedBOMItem(t, db, bom.ID, mat.ID)

	if err := db.Model(&item).Update("lock_version", 5).Error; err != nil {
		t.Fatalf("seed lock: %v", err)
	}

	updateItem := item
	updateItem.LockVersion = 5
	updateItem.Quantity = 99

	res, err := svc.BatchUpdateBOMItems(context.Background(), []model.BOMItem{updateItem}, model.NewUUID())
	if err != nil {
		t.Fatalf("BatchUpdate err: %v", err)
	}
	if res.SuccessCount != 1 {
		t.Fatalf("expected 1 success, got %d (errors=%v)", res.SuccessCount, res.Errors)
	}
	var after model.BOMItem
	if err := db.First(&after, "id = ?", item.ID).Error; err != nil {
		t.Fatalf("read after: %v", err)
	}
	if after.LockVersion != 6 {
		t.Fatalf("expected lock_version=6, got %d", after.LockVersion)
	}
}

// TestBatchUpdate_StaleVersionFails 验证过期版本写入失败
func TestBatchUpdate_StaleVersionFails(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)
	item := seedBOMItem(t, db, bom.ID, mat.ID)

	if err := db.Model(&item).Update("lock_version", 10).Error; err != nil {
		t.Fatalf("seed lock: %v", err)
	}

	updateItem := item
	updateItem.LockVersion = 5 // 过期
	updateItem.Quantity = 99

	res, err := svc.BatchUpdateBOMItems(context.Background(), []model.BOMItem{updateItem}, model.NewUUID())
	if err != nil {
		t.Fatalf("BatchUpdate err: %v", err)
	}
	if res.FailedCount != 1 {
		t.Fatalf("expected 1 failed, got %d (success=%d)", res.FailedCount, res.SuccessCount)
	}
}

// TestBatchUpdate_PartialStaleFail 验证部分过期：成功与失败分别计数
func TestBatchUpdate_PartialStaleFail(t *testing.T) {
	svc, db := newTestService(t)
	product := seedProduct(t, db)
	bom := seedBOM(t, db, product.ID)
	mat := seedMaterial(t, db)
	i1 := seedBOMItem(t, db, bom.ID, mat.ID)
	i2 := seedBOMItem(t, db, bom.ID, mat.ID)

	if err := db.Model(&i1).Update("lock_version", 3).Error; err != nil {
		t.Fatalf("seed i1: %v", err)
	}
	if err := db.Model(&i2).Update("lock_version", 3).Error; err != nil {
		t.Fatalf("seed i2: %v", err)
	}

	u1 := i1
	u1.LockVersion = 3 // 正确
	u1.Quantity = 11

	u2 := i2
	u2.LockVersion = 1 // 过期
	u2.Quantity = 22

	res, err := svc.BatchUpdateBOMItems(context.Background(), []model.BOMItem{u1, u2}, model.NewUUID())
	if err != nil {
		t.Fatalf("BatchUpdate err: %v", err)
	}
	if res.SuccessCount != 1 || res.FailedCount != 1 {
		t.Fatalf("expected 1 success + 1 failed, got success=%d failed=%d", res.SuccessCount, res.FailedCount)
	}
}

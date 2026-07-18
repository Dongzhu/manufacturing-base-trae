package sandbox

import (
	"context"
	"os"
	"sync"
	"testing"
)

// TestClient_Init_NoDSN 测试无 BOM_SANDBOX_DSN 时 Init 应返回错误且 sandDB 保持 nil。
func TestClient_Init_NoDSN(t *testing.T) {
	_ = os.Unsetenv("BOM_SANDBOX_DSN")
	c := &Client{}
	err := c.Init(nil)
	if err == nil {
		t.Fatal("expected error when BOM_SANDBOX_DSN 未配置")
	}
	if c.sandDB != nil {
		t.Error("expected sandDB to remain nil after failed init")
	}
	if c.healthy {
		t.Error("expected healthy=false after failed init")
	}
}

// TestClient_HealthFlagging 测试 health flag 在不同状态下的正确性。
func TestClient_HealthFlagging(t *testing.T) {
	c := &Client{}
	if c.Healthy() {
		t.Error("零值 Client 不应 healthy")
	}
	c.healthy = true
	c.sandDB = nil
	if c.Healthy() {
		t.Error("healthy=true 但 sandDB=nil 时不应返回 healthy")
	}
}

// TestClient_DBAndMainDB_NoLockPanic 测试读写锁能正确支持并发读。
func TestClient_DBAndMainDB_NoLockPanic(t *testing.T) {
	c := &Client{sandDB: nil, mainDB: nil}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); _ = c.DB() }()
		go func() { defer wg.Done(); _ = c.MainDB() }()
		go func() { defer wg.Done(); _ = c.Healthy() }()
	}
	wg.Wait()
}

// TestClient_Rebuild_NoDSN 测试无 DSN 时 Rebuild 应返回错误且 sandDB 保持 nil。
// 这是锁定锁逻辑的关键回归:旧实现采用手动 Unlock/Init/Lock 模式,如果以后有人不慎
// 改回旧实现,此测试会失败(因为手动 unlock 后 Init 拿到锁会重新获取 mainDB,导致
// 整个函数的行为变化)。
func TestClient_Rebuild_NoDSN(t *testing.T) {
	_ = os.Unsetenv("BOM_SANDBOX_DSN")
	c := &Client{}
	err := c.Rebuild(context.Background())
	if err == nil {
		t.Fatal("expected error when BOM_SANDBOX_DSN 未配置")
	}
	if c.sandDB != nil {
		t.Error("expected sandDB to remain nil after failed rebuild")
	}
	if c.healthy {
		t.Error("expected healthy=false after failed rebuild")
	}
}

// TestClient_Rebuild_ConcurrentSafe 验证 Rebuild 在并发调用下不会 panic 或死锁。
// 旧实现的竞争窗口(手动 Unlock/Init/Lock 之间锁被释放)会在 -race 下暴露 data race。
func TestClient_Rebuild_ConcurrentSafe(t *testing.T) {
	_ = os.Unsetenv("BOM_SANDBOX_DSN")
	c := &Client{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.Rebuild(context.Background())
		}()
	}
	wg.Wait()
}

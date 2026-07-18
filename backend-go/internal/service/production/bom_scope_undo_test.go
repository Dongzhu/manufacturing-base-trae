package production

import (
	"sync"
	"testing"
	"time"
)

// TestUndoStack_PushPop 验证 Push / PopUndo 基本语义
func TestUndoStack_PushPop(t *testing.T) {
	svc := NewUndoStackService()

	svc.Push(UndoOp{
		BOMID:      "B1",
		UserID:     "U1",
		EntityType: UndoEntityBOMItem,
		EntityID:   "I1",
		Action:     UndoOpUpdate,
		OldValue:   `{"q":1}`,
		NewValue:   `{"q":2}`,
	})

	op, ok := svc.PopUndo("B1", "U1")
	if !ok {
		t.Fatal("expected PopUndo to return true")
	}
	if op.EntityID != "I1" || op.Action != UndoOpUpdate {
		t.Fatalf("unexpected op: %+v", op)
	}
	if !op.Reverted {
		t.Fatal("expected Reverted=true after PopUndo")
	}
}

// TestUndoStack_PopUndoClearsRedo 验证 PopUndo 后 redo 栈非空，再次 Push 清空 redo
func TestUndoStack_PushClearsRedo(t *testing.T) {
	svc := NewUndoStackService()

	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I1", Action: UndoOpUpdate})
	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I2", Action: UndoOpUpdate})

	// PopUndo 一次
	_, ok := svc.PopUndo("B1", "U1")
	if !ok {
		t.Fatal("expected first PopUndo to succeed")
	}
	snap := svc.Snapshot("B1", "U1", false, 0)
	if !snap.CanRedo {
		t.Fatal("expected CanRedo=true after PopUndo")
	}

	// 再次 Push 应该清空 redo
	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I3", Action: UndoOpUpdate})
	snap2 := svc.Snapshot("B1", "U1", false, 0)
	if snap2.CanRedo {
		t.Fatal("expected CanRedo=false after new Push")
	}
}

// TestUndoStack_TTLExpiry 验证 TTL 过期后栈被清空
// undoStackTTL = 30 分钟；测试用注入时钟推进 31 分钟以触发过期
func TestUndoStack_TTLExpiry(t *testing.T) {
	now := time.Now()
	svc := NewUndoStackService()
	svc.SetClock(func() time.Time { return now })

	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I1", Action: UndoOpUpdate})
	// 推进 31 分钟（> TTL=30min）触发过期
	now = now.Add(31 * time.Minute)
	snap := svc.Snapshot("B1", "U1", false, 0)
	if snap.UndoCount != 0 {
		t.Fatalf("expected TTL expiry to evict stack, got %d ops", snap.UndoCount)
	}
}

// TestUndoStack_Capacity50 验证容量上限为 50
func TestUndoStack_Capacity50(t *testing.T) {
	svc := NewUndoStackService()
	for i := 0; i < 80; i++ {
		svc.Push(UndoOp{
			BOMID:      "B1",
			UserID:     "U1",
			EntityType: UndoEntityBOMItem,
			EntityID:   "I" + itoa(i),
			Action:     UndoOpUpdate,
		})
	}
	snap := svc.Snapshot("B1", "U1", false, 0)
	if snap.UndoCount != 50 {
		t.Fatalf("expected capacity=50, got %d", snap.UndoCount)
	}
	// 最早的应被丢弃，最新的应在栈顶
	top, _ := svc.PopUndo("B1", "U1")
	if top.EntityID != "I79" {
		t.Fatalf("expected top op I79, got %s", top.EntityID)
	}
}

// TestUndoStack_RedoAfterUndo 验证 undo → redo 重新应用
func TestUndoStack_RedoAfterUndo(t *testing.T) {
	svc := NewUndoStackService()
	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I1", Action: UndoOpUpdate, OldValue: "a", NewValue: "b"})

	op1, _ := svc.PopUndo("B1", "U1")
	if op1.EntityID != "I1" {
		t.Fatalf("first pop mismatch: %s", op1.EntityID)
	}
	if op1.Reverted != true {
		t.Fatal("expected Reverted=true on undo")
	}
	op2, ok := svc.PopRedo("B1", "U1")
	if !ok {
		t.Fatal("expected PopRedo to succeed")
	}
	if op2.EntityID != "I1" || op2.Reverted {
		t.Fatalf("redo op mismatch: %+v", op2)
	}
}

// TestUndoStack_ConcurrentSafe 验证并发 Push 安全
func TestUndoStack_ConcurrentSafe(t *testing.T) {
	svc := NewUndoStackService()
	var wg sync.WaitGroup
	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				svc.Push(UndoOp{
					BOMID:      "B1",
					UserID:     "U1",
					EntityType: UndoEntityBOMItem,
					EntityID:   itoa(gid*100 + i),
					Action:     UndoOpUpdate,
				})
			}
		}(g)
	}
	wg.Wait()
	snap := svc.Snapshot("B1", "U1", false, 0)
	// 容量 50，应填满
	if snap.UndoCount != 50 {
		t.Fatalf("expected capacity=50, got %d", snap.UndoCount)
	}
}

// TestUndoStack_DifferentKeys 验证不同 (bom,user) 互不影响
func TestUndoStack_DifferentKeys(t *testing.T) {
	svc := NewUndoStackService()
	svc.Push(UndoOp{BOMID: "B1", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I1", Action: UndoOpUpdate})
	svc.Push(UndoOp{BOMID: "B1", UserID: "U2", EntityType: UndoEntityBOMItem, EntityID: "I2", Action: UndoOpUpdate})
	svc.Push(UndoOp{BOMID: "B2", UserID: "U1", EntityType: UndoEntityBOMItem, EntityID: "I3", Action: UndoOpUpdate})

	if _, ok := svc.PopUndo("B1", "U1"); !ok {
		t.Fatal("U1 B1 should have op")
	}
	if _, ok := svc.PopUndo("B1", "U2"); !ok {
		t.Fatal("U2 B1 should have op")
	}
	if _, ok := svc.PopUndo("B2", "U1"); !ok {
		t.Fatal("U1 B2 should have op")
	}
	// 全部消费完
	if _, ok := svc.PopUndo("B1", "U1"); ok {
		t.Fatal("expected empty for U1 B1")
	}
}

// itoa 简易整数转字符串（避免 strconv 引入）
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

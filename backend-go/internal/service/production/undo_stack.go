package production

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
)

// UndoOpType 操作类型
type UndoOpType string

const (
	UndoOpCreate UndoOpType = "create"
	UndoOpUpdate UndoOpType = "update"
	UndoOpDelete UndoOpType = "delete"
)

// UndoEntityType 实体类型
type UndoEntityType string

const (
	UndoEntityBOM       UndoEntityType = "bom"
	UndoEntityBOMItem   UndoEntityType = "bom_item"
	UndoEntityBOMSub    UndoEntityType = "bom_subsystem"
	UndoEntityBOMSubst  UndoEntityType = "bom_item_substitute"
)

// UndoOp 撤销/重做操作单元
type UndoOp struct {
	ID         string         `json:"id"`
	BOMID      string         `json:"bom_id"`
	UserID     string         `json:"user_id"`
	EntityType UndoEntityType `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	Action     UndoOpType     `json:"action"`
	// OldValue / NewValue 序列化为 JSON 字符串；删除时 NewValue 为空
	OldValue  string    `json:"old_value,omitempty"`
	NewValue  string    `json:"new_value,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	// Reverted 用于 redo 时的反向标记
	Reverted bool `json:"reverted,omitempty"`
}

// stackBuffer 每 (bomID, userID) 的环形缓冲
type stackBuffer struct {
	undo []UndoOp
	redo []UndoOp
}

const (
	undoStackCapacity = 50
	undoStackTTL      = 30 * time.Minute
)

// UndoStackService BOM 编辑撤销/重做服务（内存版）
//
// 设计要点：
//  1. 每 (bomID, userID) 维护独立 undo/redo 双栈；容量上限 50；TTL 30 分钟
//  2. 服务重启后栈清空（session-scoped），与 plan 中"0 新表"决策一致
//  3. 每次 push 自动清空 redo 栈（标准撤销语义）
//  4. 线程安全：每键独立 mutex，避免全局锁瓶颈
type UndoStackService struct {
	mu    sync.RWMutex
	stacks map[string]*stackBuffer // key = "bomID|userID"
	locks map[string]*sync.Mutex    // 每键互斥锁
	lastActive map[string]time.Time  // 用于 TTL 清理
	now   func() time.Time           // 可注入时钟用于测试
}

// NewUndoStackService 构造 UndoStackService
func NewUndoStackService() *UndoStackService {
	return &UndoStackService{
		stacks:     make(map[string]*stackBuffer),
		locks:      make(map[string]*sync.Mutex),
		lastActive: make(map[string]time.Time),
		now:        time.Now,
	}
}

// SetClock 注入时钟（仅测试使用）
func (u *UndoStackService) SetClock(now func() time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.now = now
}

func (u *UndoStackService) key(bomID, userID string) string {
	return bomID + "|" + userID
}

func (u *UndoStackService) lockFor(bomID, userID string) *sync.Mutex {
	u.mu.Lock()
	defer u.mu.Unlock()
	k := u.key(bomID, userID)
	if m, ok := u.locks[k]; ok {
		return m
	}
	m := &sync.Mutex{}
	u.locks[k] = m
	return m
}

// Push 记录一次操作（自动清空 redo 栈）
func (u *UndoStackService) Push(op UndoOp) {
	if op.ID == "" {
		op.ID = uuid.New().String()
	}
	if op.CreatedAt.IsZero() {
		op.CreatedAt = u.now()
	}
	mu := u.lockFor(op.BOMID, op.UserID)
	mu.Lock()
	defer mu.Unlock()

	u.mu.Lock()
	defer u.mu.Unlock()

	// TTL 清理
	if last, ok := u.lastActive[u.key(op.BOMID, op.UserID)]; ok {
		if u.now().Sub(last) > undoStackTTL {
			delete(u.stacks, u.key(op.BOMID, op.UserID))
		}
	}
	u.lastActive[u.key(op.BOMID, op.UserID)] = u.now()

	buf, ok := u.stacks[u.key(op.BOMID, op.UserID)]
	if !ok {
		buf = &stackBuffer{}
		u.stacks[u.key(op.BOMID, op.UserID)] = buf
	}
	buf.undo = append(buf.undo, op)
	if len(buf.undo) > undoStackCapacity {
		// 丢弃最早的
		buf.undo = buf.undo[len(buf.undo)-undoStackCapacity:]
	}
	// 任何新操作清空 redo
	buf.redo = buf.redo[:0]
}

// PopUndo 弹出最近一次可撤销的 op，并把它推入 redo
func (u *UndoStackService) PopUndo(bomID, userID string) (UndoOp, bool) {
	mu := u.lockFor(bomID, userID)
	mu.Lock()
	defer mu.Unlock()

	u.mu.Lock()
	defer u.mu.Unlock()

	u.evictStale(bomID, userID)

	buf, ok := u.stacks[u.key(bomID, userID)]
	if !ok || len(buf.undo) == 0 {
		return UndoOp{}, false
	}
	op := buf.undo[len(buf.undo)-1]
	buf.undo = buf.undo[:len(buf.undo)-1]
	// 加入 redo（标记 Reverted=true 表示该 op 已被撤销，可被 redo 重新应用）
	op.Reverted = true
	buf.redo = append(buf.redo, op)
	if len(buf.redo) > undoStackCapacity {
		buf.redo = buf.redo[len(buf.redo)-undoStackCapacity:]
	}
	u.lastActive[u.key(bomID, userID)] = u.now()
	return op, true
}

// PopRedo 弹出最近一次可重做的 op，并把它推回 undo
func (u *UndoStackService) PopRedo(bomID, userID string) (UndoOp, bool) {
	mu := u.lockFor(bomID, userID)
	mu.Lock()
	defer mu.Unlock()

	u.mu.Lock()
	defer u.mu.Unlock()

	u.evictStale(bomID, userID)

	buf, ok := u.stacks[u.key(bomID, userID)]
	if !ok || len(buf.redo) == 0 {
		return UndoOp{}, false
	}
	op := buf.redo[len(buf.redo)-1]
	buf.redo = buf.redo[:len(buf.redo)-1]
	op.Reverted = false
	buf.undo = append(buf.undo, op)
	if len(buf.undo) > undoStackCapacity {
		buf.undo = buf.undo[len(buf.undo)-undoStackCapacity:]
	}
	u.lastActive[u.key(bomID, userID)] = u.now()
	return op, true
}

// Snapshot 返回当前 undo/redo 栈的快照（不消费）
type UndoSnapshot struct {
	BOMID     string    `json:"bom_id"`
	UserID    string    `json:"user_id"`
	CanUndo   bool      `json:"can_undo"`
	CanRedo   bool      `json:"can_redo"`
	UndoCount int       `json:"undo_count"`
	RedoCount int       `json:"redo_count"`
	UndoOps   []UndoOp  `json:"undo_ops,omitempty"`
	RedoOps   []UndoOp  `json:"redo_ops,omitempty"`
	ServerTime time.Time `json:"server_time"`
}

// Snapshot 获取指定 (bomID, userID) 当前栈状态
func (u *UndoStackService) Snapshot(bomID, userID string, includeOps bool, limit int) UndoSnapshot {
	mu := u.lockFor(bomID, userID)
	mu.Lock()
	defer mu.Unlock()

	u.mu.Lock()
	defer u.mu.Unlock()

	u.evictStale(bomID, userID)

	snap := UndoSnapshot{
		BOMID:      bomID,
		UserID:     userID,
		ServerTime: u.now(),
	}
	if buf, ok := u.stacks[u.key(bomID, userID)]; ok {
		snap.UndoCount = len(buf.undo)
		snap.RedoCount = len(buf.redo)
		snap.CanUndo = len(buf.undo) > 0
		snap.CanRedo = len(buf.redo) > 0
		if includeOps {
			if limit <= 0 || limit > len(buf.undo) {
				limit = len(buf.undo)
			}
			if limit > 0 {
				start := len(buf.undo) - limit
				snap.UndoOps = append([]UndoOp(nil), buf.undo[start:]...)
			}
			if rl := len(buf.redo); rl > 0 {
				rs := rl
				if limit > 0 && limit < rs {
					rs = limit
				}
				start := len(buf.redo) - rs
				snap.RedoOps = append([]UndoOp(nil), buf.redo[start:]...)
			}
		}
	}
	return snap
}

// Clear 清空指定 (bomID, userID) 的栈
func (u *UndoStackService) Clear(bomID, userID string) {
	mu := u.lockFor(bomID, userID)
	mu.Lock()
	defer mu.Unlock()

	u.mu.Lock()
	defer u.mu.Unlock()

	delete(u.stacks, u.key(bomID, userID))
	delete(u.lastActive, u.key(bomID, userID))
}

// evictStale 清理过期栈（必须已持 u.mu）
func (u *UndoStackService) evictStale(bomID, userID string) {
	k := u.key(bomID, userID)
	if last, ok := u.lastActive[k]; ok {
		if u.now().Sub(last) > undoStackTTL {
			delete(u.stacks, k)
			delete(u.lastActive, k)
		}
	}
}

// MarshalValue 辅助：把任意结构序列化为 JSON 字符串
func MarshalValue(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

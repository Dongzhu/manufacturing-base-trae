// Package auditlog — 通用审计日志服务
// 为系统中所有关键业务实体(项目/合同/生产/采购/发票/发货/库存/BOM等)提供变更追踪能力。
//
// 与 bomguard.AuditLogService 的区别:
//   - 本服务面向**所有业务实体**的通用 CRUD 变更追踪
//   - bomguard.AuditLogService 专门服务于 BOM 8 层防护链的细粒度操作日志
//
// 两者并存互补: 本服务记录 HTTP 层级的"谁在何时通过什么接口改了什么",
// bomguard 服务记录 BOM 沙箱会话内的每一步编辑、验证、备份、审核。
package auditlog

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

const (
	// asyncBufferSize 异步队列缓冲大小; 当写入速率持续超过消费速率时,
	// 超过此缓冲的 RecordAsync 调用会降级为同步写并打印警告日志, 避免无限创建 goroutine 导致 OOM。
	asyncBufferSize = 1000
	// asyncWorkerNum 异步消费 worker 数量; 单 worker 串行写入即可满足审计场景(写入吞吐要求不高, 顺序性更重要)。
	asyncWorkerNum = 2
	// asyncWriteTimeout 单条异步写入的 context 超时时间。
	asyncWriteTimeout = 5 * time.Second
)

// Service 通用审计日志服务
type Service struct {
	db        *gorm.DB
	ch        chan RecordInput  // 异步投递通道
	wg        sync.WaitGroup    // 等待 worker 退出
	closeOnce sync.Once         // 保证 Close 幂等
	closed    chan struct{}     // Close 调用后关闭, 用于安全退出
}

// NewService 构造审计日志服务实例, 启动后台 worker goroutine 消费异步队列
func NewService(db *gorm.DB) *Service {
	s := &Service{
		db:     db,
		ch:     make(chan RecordInput, asyncBufferSize),
		closed: make(chan struct{}),
	}
	for i := 0; i < asyncWorkerNum; i++ {
		s.wg.Add(1)
		go s.worker(i)
	}
	return s
}

// Close 优雅关闭: 停止接收新的异步事件, 等待队列中已有的事件处理完毕后返回。
// 可重复调用, 第二次及之后的调用直接返回。
func (s *Service) Close() {
	s.closeOnce.Do(func() {
		close(s.closed) // 通知 worker 停止接收
		close(s.ch)     // 关闭通道, worker 消费完剩余数据后退出
		s.wg.Wait()     // 等待所有 worker 结束
	})
}

// worker 从 channel 消费审计事件并落库
func (s *Service) worker(id int) {
	defer s.wg.Done()
	for in := range s.ch {
		s.writeOne(in, id)
	}
}

// writeOne 同步写入一条审计日志, 供 worker 与降级同步路径复用
func (s *Service) writeOne(in RecordInput, workerID int) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[auditlog] worker-%d panic recovered: %v, resourceType=%s, action=%s",
				workerID, r, in.ResourceType, in.Action)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), asyncWriteTimeout)
	defer cancel()
	entry := s.buildLog(in)
	if err := s.db.WithContext(ctx).Create(&entry).Error; err != nil {
		log.Printf("[auditlog] worker-%d record failed: %v, resourceType=%s, action=%s",
			workerID, err, in.ResourceType, in.Action)
	}
}

// RecordInput 一次审计日志的输入参数
// 用于在中间件/handler 中灵活记录,只需填充必要字段
type RecordInput struct {
	UserID       string
	Action       string            // create / update / delete / read / import / export / commit / rollback
	ResourceType string            // project / contract / production_order / ...
	ResourceID   string            // 资源 ID(可选)
	ProjectID    string            // 业务上下文:项目 ID(便于过滤,可空)
	RequestID    string            // 业务上下文:链路 ID(便于过滤,可空)
	IP           string
	UserAgent    string
	Method       string            // HTTP method
	Path         string            // HTTP path
	HTTPStatus   int               // 响应状态码
	Result       string            // success / fail
	ErrorMsg     string            // 失败原因
	Before       interface{}       // 变更前数据(可序列化为 JSON)
	After        interface{}       // 变更后数据
}

// Record 同步落库(不推荐,会阻塞业务; 建议使用 RecordAsync)
func (s *Service) Record(ctx context.Context, in RecordInput) error {
	entry := s.buildLog(in)
	return s.db.WithContext(ctx).Create(&entry).Error
}

// RecordAsync 异步落库; 不影响业务响应延迟。
//
// 实现策略:
//  1. 优先将事件投递到带缓冲 channel, 由后台 worker 批量串行写入;
//  2. 若 channel 已满(缓冲=1000), 降级为当前 goroutine 同步写入, 打印警告日志,
//     避免无限创建 goroutine 导致内存暴涨;
//  3. 若服务已 Close, 直接丢弃并告警, 避免向已关闭 channel 发送引发 panic。
func (s *Service) RecordAsync(in RecordInput) {
	// 服务已关闭: 直接丢弃
	select {
	case <-s.closed:
		log.Printf("[auditlog] RecordAsync called after Close, dropping event: resourceType=%s, action=%s",
			in.ResourceType, in.Action)
		return
	default:
	}

	select {
	case s.ch <- in:
		// 正常投递到队列
	default:
		// 队列已满: 降级为同步写入(在新的 goroutine 中执行, 避免阻塞业务请求 goroutine)
		log.Printf("[auditlog] async queue full (buffer=%d), falling back to sync write: resourceType=%s, action=%s",
			asyncBufferSize, in.ResourceType, in.Action)
		go s.writeOne(in, -1) // workerID=-1 表示降级路径
	}
}

// buildLog 构造 AuditLog 实体
func (s *Service) buildLog(in RecordInput) model.AuditLog {
	entry := model.AuditLog{
		ID:           uuid.NewString(),
		UserID:       in.UserID,
		Action:       in.Action,
		ResourceType: in.ResourceType,
		ResourceID:   in.ResourceID,
		ProjectID:    in.ProjectID,
		RequestID:    in.RequestID,
		IP:           in.IP,
		UserAgent:    in.UserAgent,
		Method:       in.Method,
		Path:         in.Path,
		HTTPStatus:   in.HTTPStatus,
		Result:       in.Result,
		CreatedAt:    time.Now().UTC(),
	}
	if in.Before != nil {
		if b, err := json.Marshal(in.Before); err == nil {
			entry.BeforeData = b
		}
	}
	if in.After != nil {
		if b, err := json.Marshal(in.After); err == nil {
			entry.AfterData = b
		}
	}
	return entry
}

// ListFilter 审计日志查询过滤条件
type ListFilter struct {
	UserID       string
	ResourceType string
	ResourceID   string
	ProjectID    string
	Action       string
	StartTime    *time.Time
	EndTime      *time.Time
	Keyword      string // 模糊搜索 IP/ResourceID/UserAgent
	Page         int
	PageSize     int
}

// ListResult 审计日志分页结果
type ListResult struct {
	Items   []model.AuditLog `json:"items"`
	Total   int64            `json:"total"`
	Page    int              `json:"page"`
	Size    int              `json:"size"`
	HasMore bool             `json:"has_more"`
}

// List 分页查询审计日志
func (s *Service) List(ctx context.Context, f ListFilter) (*ListResult, error) {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.PageSize > 200 {
		f.PageSize = 200
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	q := s.db.WithContext(ctx).Model(&model.AuditLog{})
	if f.UserID != "" {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.ResourceType != "" {
		q = q.Where("resource_type = ?", f.ResourceType)
	}
	if f.ResourceID != "" {
		q = q.Where("resource_id = ?", f.ResourceID)
	}
	if f.ProjectID != "" {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.StartTime != nil {
		q = q.Where("created_at >= ?", *f.StartTime)
	}
	if f.EndTime != nil {
		q = q.Where("created_at <= ?", *f.EndTime)
	}
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("ip LIKE ? OR user_agent LIKE ? OR resource_id LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.AuditLog
	if err := q.Order("created_at DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize + 1). // 多取 1 条用于判断 has_more
		Find(&items).Error; err != nil {
		return nil, err
	}
	hasMore := false
	if len(items) > f.PageSize {
		hasMore = true
		items = items[:f.PageSize]
	}
	return &ListResult{
		Items:   items,
		Total:   total,
		Page:    f.Page,
		Size:    f.PageSize,
		HasMore: hasMore,
	}, nil
}

// GetByID 获取单条审计日志
func (s *Service) GetByID(ctx context.Context, id string) (*model.AuditLog, error) {
	var entry model.AuditLog
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

// StatsByResource 按资源类型统计审计日志数量
// 用于审计仪表盘展示
type ResourceStat struct {
	ResourceType string `json:"resource_type"`
	Count        int64  `json:"count"`
}

// StatsByResource 按资源类型统计
func (s *Service) StatsByResource(ctx context.Context, startTime, endTime *time.Time) ([]ResourceStat, error) {
	q := s.db.WithContext(ctx).Model(&model.AuditLog{}).
		Select("resource_type, COUNT(*) as count").
		Group("resource_type")
	if startTime != nil {
		q = q.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		q = q.Where("created_at <= ?", *endTime)
	}
	var stats []ResourceStat
	if err := q.Scan(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

// DeleteBefore 删除指定时间之前的审计日志(用于容量控制, 一般仅供管理员调用)
func (s *Service) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	res := s.db.WithContext(ctx).Where("created_at < ?", before).Delete(&model.AuditLog{})
	return res.RowsAffected, res.Error
}

// RecordBulk 批量记录审计日志(用于系统级同步/初始化等场景)
func (s *Service) RecordBulk(ctx context.Context, inputs []RecordInput) error {
	if len(inputs) == 0 {
		return nil
	}
	logs := make([]model.AuditLog, 0, len(inputs))
	for _, in := range inputs {
		logs = append(logs, s.buildLog(in))
	}
	return s.db.WithContext(ctx).CreateInBatches(logs, 100).Error
}

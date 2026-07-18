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
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// Service 通用审计日志服务
type Service struct {
	db *gorm.DB
}

// NewService 构造审计日志服务实例
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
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
	log := s.buildLog(in)
	return s.db.WithContext(ctx).Create(&log).Error
}

// RecordAsync 异步落库(5s 超时); 不影响业务响应延迟
func (s *Service) RecordAsync(in RecordInput) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.Record(ctx, in); err != nil {
			// 审计失败仅打印, 不向上抛
			println("[auditlog] record failed:", err.Error(),
				" resourceType=", in.ResourceType, " action=", in.Action)
		}
	}()
}

// buildLog 构造 AuditLog 实体
func (s *Service) buildLog(in RecordInput) model.AuditLog {
	log := model.AuditLog{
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
			log.BeforeData = b
		}
	}
	if in.After != nil {
		if b, err := json.Marshal(in.After); err == nil {
			log.AfterData = b
		}
	}
	return log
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
	var log model.AuditLog
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&log).Error; err != nil {
		return nil, err
	}
	return &log, nil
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

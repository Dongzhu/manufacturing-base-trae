package bomguard

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// DirectApprovalPrefix 直接审批模式的伪 session ID 前缀
const DirectApprovalPrefix = "direct-"

// DirectApprovalService 直接审批服务
// 提供"轻量级"审批通路,无需沙箱会话,适用于:
//   - 前端直接发起 BOM 写操作(不经过完整沙箱编辑流程)
//   - 审批通过后,前端携带 X-BOM-Guard-Session-ID + X-BOM-Guard-Request-ID 头
//     发起实际写请求,RequireBOMGuardApproval 中间件验证通过后放行
//
// 与完整流程的区别:
//   完整流程: open session → edit → validate → backup → approval → staging → commit
//   直接流程: create direct approval → approve steps → write (with headers)
type DirectApprovalService struct {
	db       *gorm.DB
	approval *ApprovalService
	audit    *AuditLogService
}

// NewDirectApprovalService
func NewDirectApprovalService(db *gorm.DB, approval *ApprovalService, audit *AuditLogService) *DirectApprovalService {
	return &DirectApprovalService{db: db, approval: approval, audit: audit}
}

// CreateDirectInput 创建直接审批请求
type CreateDirectInput struct {
	BOMID          string   `json:"bom_id"`
	BOMScope       string   `json:"bom_scope"`
	Action         string   `json:"action"`
	RequesterID    string   `json:"requester_id"`
	RequestReason  string   `json:"request_reason"`
	LevelPasswords []string `json:"level_passwords"`
	IP             string   `json:"ip"`
}

// CreateDirectResult
type CreateDirectResult struct {
	SessionID     string   `json:"session_id"`
	RequestID     string   `json:"request_id"`
	RiskLevel     string   `json:"risk_level"`
	RequiredLevels int     `json:"required_levels"`
	Steps         []string `json:"step_ids"`
}

// CreateDirect 创建直接审批请求(伪 session,无需沙箱)
func (s *DirectApprovalService) CreateDirect(ctx context.Context, in CreateDirectInput) (*CreateDirectResult, error) {
	if in.BOMID == "" || in.BOMScope == "" || in.Action == "" {
		return nil, errors.New("bom_id, bom_scope, action 必填")
	}
	if in.RequesterID == "" {
		return nil, errors.New("requester_id 必填")
	}

	// 生成伪 session ID(直接审批模式标识)
	pseudoSessionID := DirectApprovalPrefix + uuid.NewString()

	// 复用已有 ApprovalService.CreateRequest,传入伪 session ID
	result, err := s.approval.CreateRequest(ctx, CreateRequestInput{
		SessionID:      pseudoSessionID,
		BOMID:          in.BOMID,
		BOMScope:       in.BOMScope,
		Action:         in.Action,
		RequesterID:    in.RequesterID,
		RequestReason:  in.RequestReason,
		LevelPasswords: in.LevelPasswords,
		IP:             in.IP,
	})
	if err != nil {
		return nil, err
	}

	stepIDs := make([]string, len(result.Steps))
	for i, st := range result.Steps {
		stepIDs[i] = st.ID
	}

	return &CreateDirectResult{
		SessionID:      pseudoSessionID,
		RequestID:      result.Request.ID,
		RiskLevel:      result.RiskLevel,
		RequiredLevels: result.RequiredLevels,
		Steps:          stepIDs,
	}, nil
}

// SubmitStep 提交审批步骤(复用已有 ApprovalService.SubmitStep)
func (s *DirectApprovalService) SubmitStep(ctx context.Context, in SubmitStepInput) (*SubmitStepResult, error) {
	// 验证请求是直接审批模式
	if err := s.assertDirectMode(ctx, in.RequestID); err != nil {
		return nil, err
	}
	return s.approval.SubmitStep(ctx, in)
}

// GetStatus 查询审批状态(复用已有 ApprovalService.GetStatus)
func (s *DirectApprovalService) GetStatus(ctx context.Context, requestID string) (*DirectStatusResult, error) {
	if err := s.assertDirectMode(ctx, requestID); err != nil {
		return nil, err
	}
	req, steps, err := s.approval.GetStatus(ctx, requestID)
	if err != nil {
		return nil, err
	}
	return &DirectStatusResult{
		Request: req,
		Steps:   steps,
	}, nil
}

// ListDirectPending 列出待审批的直接审批请求
func (s *DirectApprovalService) ListDirectPending(ctx context.Context, level, page, size int) ([]DirectApprovalSummary, int64, error) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	q := s.db.WithContext(ctx).Table("bom_guard_approval_requests").
		Where("session_id LIKE ? AND status IN ? AND current_level = ?",
			DirectApprovalPrefix+"%",
			[]string{"pending", "reviewing"},
			level)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var summaries []DirectApprovalSummary
	err := q.Select("id, session_id, bom_id, bom_scope, action, risk_level, status, requester_id, current_level, required_levels, created_at").
		Order("created_at ASC").
		Offset((page - 1) * size).Limit(size).
		Find(&summaries).Error
	return summaries, total, err
}

// ListByRequester 列出某用户发起的直接审批请求
func (s *DirectApprovalService) ListByRequester(ctx context.Context, requesterID string, page, size int) ([]DirectApprovalSummary, int64, error) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	q := s.db.WithContext(ctx).Table("bom_guard_approval_requests").
		Where("session_id LIKE ? AND requester_id = ?",
			DirectApprovalPrefix+"%", requesterID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var summaries []DirectApprovalSummary
	err := q.Select("id, session_id, bom_id, bom_scope, action, risk_level, status, requester_id, current_level, required_levels, created_at").
		Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&summaries).Error
	return summaries, total, err
}

// Cancel 取消直接审批请求(复用已有 ApprovalService.Cancel)
func (s *DirectApprovalService) Cancel(ctx context.Context, requestID, actorID, ip string) error {
	if err := s.assertDirectMode(ctx, requestID); err != nil {
		return err
	}
	return s.approval.Cancel(ctx, requestID, actorID, ip)
}

// assertDirectMode 验证审批请求是直接审批模式(session_id 以 direct- 开头)
func (s *DirectApprovalService) assertDirectMode(ctx context.Context, requestID string) error {
	var sessionID string
	err := s.db.WithContext(ctx).Table("bom_guard_approval_requests").
		Where("id = ?", requestID).
		Select("session_id").Row().Scan(&sessionID)
	if err != nil {
		return fmt.Errorf("审批请求不存在: %w", err)
	}
	if !strings.HasPrefix(sessionID, DirectApprovalPrefix) {
		return errors.New("该审批请求不是直接审批模式,请使用完整流程端点")
	}
	return nil
}

// DirectApprovalSummary 直接审批请求摘要(列表用)
type DirectApprovalSummary struct {
	ID             string `json:"id"`
	SessionID      string `json:"session_id"`
	BOMID          string `json:"bom_id"`
	BOMScope       string `json:"bom_scope"`
	Action         string `json:"action"`
	RiskLevel      string `json:"risk_level"`
	Status         string `json:"status"`
	RequesterID    string `json:"requester_id"`
	CurrentLevel   int    `json:"current_level"`
	RequiredLevels int    `json:"required_levels"`
	CreatedAt      string `json:"created_at"`
}

// DirectStatusResult 直接审批状态查询结果
type DirectStatusResult struct {
	Request *model.BOMGuardApprovalRequest  `json:"request"`
	Steps   []model.BOMGuardApprovalStep   `json:"steps"`
}

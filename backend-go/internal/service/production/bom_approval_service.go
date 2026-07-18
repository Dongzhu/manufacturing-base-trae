package production

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

var (
	ErrApprovalNotFound = errors.New("审核请求不存在")
	ErrApprovalNotPending = errors.New("审核请求已处理")
)

// BOMApprovalService 高危操作审核服务
// 高危操作（delete_bom/delete_items/version_rollback/audit_restore/decompose/apply_template）
// 必须提交审核，批准后才写主库
type BOMApprovalService struct {
	db      *gorm.DB
	sandbox *BOMSandboxService
}

func NewBOMApprovalService(db *gorm.DB, sandbox *BOMSandboxService) *BOMApprovalService {
	return &BOMApprovalService{db: db, sandbox: sandbox}
}

// IsHighRiskOp 判断是否高危操作
func IsHighRiskOp(opType string) bool {
	switch opType {
	case model.ApprovalOpDeleteBOM, model.ApprovalOpDeleteItems,
		model.ApprovalOpVersionRollback, model.ApprovalOpAuditRestore,
		model.ApprovalOpDecompose, model.ApprovalOpApplyTemplate:
		return true
	}
	return false
}

// SubmitInput 提交审核的输入参数
type SubmitInput struct {
	OpType           string
	Scope            string
	TargetBOMID      string
	SandboxSessionID *string
	Payload          string
	BeforeSnapshotRef *string
	RequesterID      string
	RequesterName    string
}

// SubmitApproval 提交审核请求
func (s *BOMApprovalService) SubmitApproval(ctx context.Context, in SubmitInput) (*model.BOMApprovalRequest, error) {
	if !IsHighRiskOp(in.OpType) {
		return nil, fmt.Errorf("操作类型 %s 不属于高危操作，无需审核", in.OpType)
	}

	req := model.BOMApprovalRequest{
		ID:                uuid.NewString(),
		OpType:            in.OpType,
		Scope:             in.Scope,
		TargetBOMID:       in.TargetBOMID,
		SandboxSessionID:  in.SandboxSessionID,
		Payload:           in.Payload,
		BeforeSnapshotRef: in.BeforeSnapshotRef,
		RequesterID:       in.RequesterID,
		RequesterName:     in.RequesterName,
		Status:            model.ApprovalStatusPending,
		CreatedAt:         time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&req).Error; err != nil {
		return nil, err
	}
	return &req, nil
}

// Approve 批准审核请求（触发沙箱提交）
func (s *BOMApprovalService) Approve(ctx context.Context, requestID, approverID, approverName, comment, scopePassword string) error {
	req, err := s.getRequest(ctx, requestID)
	if err != nil {
		return err
	}
	if req.Status != model.ApprovalStatusPending {
		return ErrApprovalNotPending
	}

	now := time.Now()

	// 如果关联了沙箱会话，执行提交
	if req.SandboxSessionID != nil && scopePassword != "" {
		if err := s.sandbox.CommitSession(ctx, *req.SandboxSessionID, approverID, scopePassword); err != nil {
			return fmt.Errorf("沙箱提交失败: %w", err)
		}
	}

	return s.db.WithContext(ctx).Model(&model.BOMApprovalRequest{}).Where("id = ?", requestID).
		Updates(map[string]interface{}{
			"status":          model.ApprovalStatusApproved,
			"approver_id":     approverID,
			"approver_name":   approverName,
			"approver_comment": comment,
			"approved_at":     now,
			"resolved_at":     now,
		}).Error
}

// Reject 拒绝审核请求（沙箱会话保留待修改）
func (s *BOMApprovalService) Reject(ctx context.Context, requestID, approverID, approverName, comment string) error {
	req, err := s.getRequest(ctx, requestID)
	if err != nil {
		return err
	}
	if req.Status != model.ApprovalStatusPending {
		return ErrApprovalNotPending
	}

	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.BOMApprovalRequest{}).Where("id = ?", requestID).
		Updates(map[string]interface{}{
			"status":          model.ApprovalStatusRejected,
			"approver_id":     approverID,
			"approver_name":   approverName,
			"approver_comment": comment,
			"resolved_at":     now,
		}).Error
}

// Cancel 取消审核请求
func (s *BOMApprovalService) Cancel(ctx context.Context, requestID, requesterID string) error {
	req, err := s.getRequest(ctx, requestID)
	if err != nil {
		return err
	}
	if req.Status != model.ApprovalStatusPending {
		return ErrApprovalNotPending
	}
	if req.RequesterID != requesterID {
		return errors.New("只能取消自己提交的审核请求")
	}
	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.BOMApprovalRequest{}).Where("id = ?", requestID).
		Updates(map[string]interface{}{
			"status":      model.ApprovalStatusCancelled,
			"resolved_at": now,
		}).Error
}

// ListApprovals 查询审核队列
func (s *BOMApprovalService) ListApprovals(ctx context.Context, status string, scope string, page, pageSize int) ([]model.BOMApprovalRequest, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	query := s.db.WithContext(ctx).Model(&model.BOMApprovalRequest{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if scope != "" {
		query = query.Where("scope = ?", scope)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var reqs []model.BOMApprovalRequest
	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&reqs).Error
	return reqs, total, err
}

// GetApproval 查询单个审核请求
func (s *BOMApprovalService) GetApproval(ctx context.Context, requestID string) (*model.BOMApprovalRequest, error) {
	return s.getRequest(ctx, requestID)
}

func (s *BOMApprovalService) getRequest(ctx context.Context, requestID string) (*model.BOMApprovalRequest, error) {
	var req model.BOMApprovalRequest
	err := s.db.WithContext(ctx).Where("id = ?", requestID).First(&req).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrApprovalNotFound
	}
	if err != nil {
		return nil, err
	}
	return &req, nil
}

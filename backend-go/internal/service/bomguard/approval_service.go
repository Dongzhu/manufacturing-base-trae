package bomguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ApprovalService 多级审批服务
type ApprovalService struct {
	db     *gorm.DB
	audit  *AuditLogService
	risk   *RiskService
	cfg    Config
}

// NewApprovalService
func NewApprovalService(db *gorm.DB, audit *AuditLogService, risk *RiskService, cfg Config) *ApprovalService {
	return &ApprovalService{db: db, audit: audit, risk: risk, cfg: cfg}
}

// CreateRequestInput
type CreateRequestInput struct {
	SessionID      string
	BOMID          string
	BOMScope       string
	Action         string
	RequesterID    string
	RequestReason  string
	LevelPasswords []string
	IP             string
}

// CreateRequestResult
type CreateRequestResult struct {
	Request        *model.BOMGuardApprovalRequest `json:"request"`
	Steps          []model.BOMGuardApprovalStep   `json:"steps"`
	RiskLevel      string                         `json:"risk_level"`
	RequiredLevels int                            `json:"required_levels"`
}

// CreateRequest
func (s *ApprovalService) CreateRequest(ctx context.Context, in CreateRequestInput) (*CreateRequestResult, error) {
	if in.SessionID == "" || in.BOMID == "" || in.Action == "" {
		return nil, errors.New("session_id, bom_id, action 必填")
	}
	if in.RequesterID == "" {
		return nil, errors.New("requester_id 必填")
	}
	riskLevel, requiredLevels := s.risk.Evaluate(in.Action, in.BOMScope)
	if len(in.LevelPasswords) != requiredLevels {
		return nil, fmt.Errorf("风险等级 %s 需要 %d 级密码,实际传入 %d", riskLevel, requiredLevels, len(in.LevelPasswords))
	}
	for i, p := range in.LevelPasswords {
		if len(p) < 4 {
			return nil, fmt.Errorf("第 %d 级密码长度不足 4 位", i+1)
		}
	}

	hashes := make([]string, requiredLevels)
	for i, p := range in.LevelPasswords {
		h, err := bcrypt.GenerateFromPassword([]byte(p), s.cfg.BcryptCost)
		if err != nil {
			return nil, fmt.Errorf("密码加密失败: %w", err)
		}
		hashes[i] = string(h)
	}
	hashJSON, _ := json.Marshal(hashes)

	now := nowUTC()
	req := &model.BOMGuardApprovalRequest{
		ID:                  string(model.NewUUID()),
		SessionID:           in.SessionID,
		BOMID:               in.BOMID,
		BOMScope:            in.BOMScope,
		Action:              in.Action,
		RiskLevel:           riskLevel,
		Status:              model.BOMGuardApprovalPending,
		RequesterID:         in.RequesterID,
		RequestReason:       in.RequestReason,
		LevelPasswordHashes: hashJSON,
		CurrentLevel:        1,
		RequiredLevels:      requiredLevels,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	steps := make([]model.BOMGuardApprovalStep, requiredLevels)
	for i := 0; i < requiredLevels; i++ {
		steps[i] = model.BOMGuardApprovalStep{
			ID:               string(model.NewUUID()),
			RequestID:        req.ID,
			Level:            i + 1,
			RoleRequired:     roleForLevel(i + 1),
			PasswordRequired: true,
			Status:           model.BOMGuardStepPending,
		}
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(req).Error; err != nil {
			return err
		}
		if err := tx.Create(&steps).Error; err != nil {
			return err
		}
		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.RequesterID,
			Action:     model.BOMGuardOpApprovalRequest,
			EntityType: "approval_request",
			EntityID:   &req.ID,
			BOMID:      &in.BOMID,
			BOMScope:   &in.BOMScope,
			Result:     model.BOMGuardResultPending,
			IP:         in.IP,
			Payload: map[string]interface{}{
				"risk_level":      riskLevel,
				"required_levels": requiredLevels,
				"reason":          in.RequestReason,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &CreateRequestResult{
		Request:        req,
		Steps:          steps,
		RiskLevel:      riskLevel,
		RequiredLevels: requiredLevels,
	}, nil
}

// SubmitStepInput
type SubmitStepInput struct {
	RequestID  string
	Level      int
	ReviewerID string
	Password   string
	Comment    string
	Approve    bool
	IP         string
}

// SubmitStepResult
type SubmitStepResult struct {
	Request        *model.BOMGuardApprovalRequest `json:"request"`
	Step           *model.BOMGuardApprovalStep    `json:"step"`
	AllApproved    bool                           `json:"all_approved"`
	NewStatus      string                         `json:"new_status"`
	RemainingSteps int                            `json:"remaining_steps"`
}

// SubmitStep
func (s *ApprovalService) SubmitStep(ctx context.Context, in SubmitStepInput) (*SubmitStepResult, error) {
	if in.RequestID == "" || in.Level < 1 {
		return nil, errors.New("request_id 和 level 必填")
	}
	if in.ReviewerID == "" {
		return nil, errors.New("reviewer_id 必填")
	}

	var req model.BOMGuardApprovalRequest
	if err := s.db.WithContext(ctx).First(&req, "id = ?", in.RequestID).Error; err != nil {
		return nil, err
	}
	if req.Status != model.BOMGuardApprovalPending && req.Status != model.BOMGuardApprovalReviewing {
		return nil, fmt.Errorf("request 当前状态 %s,不可再审批", req.Status)
	}
	if in.Level != req.CurrentLevel {
		return nil, fmt.Errorf("当前等待 %d 级审批,实际提交 %d 级", req.CurrentLevel, in.Level)
	}

	var step model.BOMGuardApprovalStep
	if err := s.db.WithContext(ctx).
		Where("request_id = ? AND level = ?", in.RequestID, in.Level).
		First(&step).Error; err != nil {
		return nil, err
	}
	if step.Status != model.BOMGuardStepPending {
		return nil, fmt.Errorf("第 %d 级已处理 (status=%s)", in.Level, step.Status)
	}

	hashes := decodeHashes(req.LevelPasswordHashes)
	if in.Level-1 >= len(hashes) {
		return nil, errors.New("密码索引越界")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashes[in.Level-1]), []byte(in.Password)); err != nil {
		_ = s.audit.Record(ctx, RecordInput{
			SessionID:  &req.SessionID,
			ActorID:    in.ReviewerID,
			Action:     model.BOMGuardOpApprovalReview,
			EntityType: "approval_step",
			EntityID:   &step.ID,
			BOMID:      &req.BOMID,
			BOMScope:   &req.BOMScope,
			Result:     model.BOMGuardResultDenied,
			ErrorMsg:   "审批密码错误",
			IP:         in.IP,
		})
		return nil, fmt.Errorf("第 %d 级密码错误", in.Level)
	}

	now := nowUTC()
	step.ReviewerID = &in.ReviewerID
	step.ReviewComment = in.Comment
	step.ReviewedAt = &now
	if in.Approve {
		step.Status = model.BOMGuardStepApproved
	} else {
		step.Status = model.BOMGuardStepRejected
	}

	newStatus := req.Status
	remaining := 0
	allApproved := false
	if !in.Approve {
		newStatus = model.BOMGuardApprovalRejected
		req.CompletedAt = &now
	} else {
		if req.CurrentLevel >= req.RequiredLevels {
			newStatus = model.BOMGuardApprovalApproved
			req.CompletedAt = &now
			allApproved = true
		} else {
			newStatus = model.BOMGuardApprovalReviewing
			req.CurrentLevel++
			remaining = req.RequiredLevels - req.CurrentLevel + 1
		}
	}
	req.Status = newStatus
	req.UpdatedAt = now

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&req).Error; err != nil {
			return err
		}
		if err := tx.Save(&step).Error; err != nil {
			return err
		}
		action := model.BOMGuardOpApprovalReview
		result := model.BOMGuardResultPending
		if in.Approve && allApproved {
			action = model.BOMGuardOpApprovalApprove
			result = model.BOMGuardResultSuccess
		}
		if !in.Approve {
			action = model.BOMGuardOpApprovalReject
			result = model.BOMGuardResultDenied
		}
		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &req.SessionID,
			ActorID:    in.ReviewerID,
			Action:     action,
			EntityType: "approval_step",
			EntityID:   &step.ID,
			BOMID:      &req.BOMID,
			BOMScope:   &req.BOMScope,
			Result:     result,
			IP:         in.IP,
			Payload: map[string]interface{}{
				"level":   in.Level,
				"approve": in.Approve,
				"comment": in.Comment,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &SubmitStepResult{
		Request:        &req,
		Step:           &step,
		AllApproved:    allApproved,
		NewStatus:      newStatus,
		RemainingSteps: remaining,
	}, nil
}

// GetStatus
func (s *ApprovalService) GetStatus(ctx context.Context, requestID string) (*model.BOMGuardApprovalRequest, []model.BOMGuardApprovalStep, error) {
	var req model.BOMGuardApprovalRequest
	if err := s.db.WithContext(ctx).First(&req, "id = ?", requestID).Error; err != nil {
		return nil, nil, err
	}
	var steps []model.BOMGuardApprovalStep
	if err := s.db.WithContext(ctx).
		Where("request_id = ?", requestID).
		Order("level ASC").
		Find(&steps).Error; err != nil {
		return nil, nil, err
	}
	return &req, steps, nil
}

// ListPending
func (s *ApprovalService) ListPending(ctx context.Context, level int, page, size int) ([]model.BOMGuardApprovalRequest, int64, error) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	q := s.db.WithContext(ctx).Model(&model.BOMGuardApprovalRequest{}).
		Where("status IN ? AND current_level = ?",
			[]string{model.BOMGuardApprovalPending, model.BOMGuardApprovalReviewing}, level)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var reqs []model.BOMGuardApprovalRequest
	err := q.Order("created_at ASC").Offset((page - 1) * size).Limit(size).Find(&reqs).Error
	return reqs, total, err
}

// ListByRequester
func (s *ApprovalService) ListByRequester(ctx context.Context, requesterID string, page, size int) ([]model.BOMGuardApprovalRequest, int64, error) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	q := s.db.WithContext(ctx).Model(&model.BOMGuardApprovalRequest{}).Where("requester_id = ?", requesterID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var reqs []model.BOMGuardApprovalRequest
	err := q.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&reqs).Error
	return reqs, total, err
}

// Cancel
func (s *ApprovalService) Cancel(ctx context.Context, requestID, actorID, ip string) error {
	now := nowUTC()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.BOMGuardApprovalRequest{}).
			Where("id = ? AND status IN ?", requestID,
				[]string{model.BOMGuardApprovalPending, model.BOMGuardApprovalReviewing}).
			Updates(map[string]interface{}{
				"status":       model.BOMGuardApprovalCanceled,
				"completed_at": now,
				"updated_at":   now,
			}).Error; err != nil {
			return err
		}
		return s.audit.RecordTx(ctx, tx, RecordInput{
			ActorID:    actorID,
			Action:     model.BOMGuardOpApprovalReject,
			EntityType: "approval_request",
			EntityID:   &requestID,
			Result:     model.BOMGuardResultDenied,
			IP:         ip,
			Payload:    map[string]string{"reason": "canceled_by_requester"},
		})
	})
	return err
}

func roleForLevel(level int) string {
	switch level {
	case 1:
		return model.BOMGuardRoleReviewer
	case 2:
		return model.BOMGuardRoleApprover
	case 3:
		return model.BOMGuardRoleAdmin
	}
	return model.BOMGuardRoleAdmin
}

func decodeHashes(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	var hs []string
	_ = json.Unmarshal(b, &hs)
	return hs
}

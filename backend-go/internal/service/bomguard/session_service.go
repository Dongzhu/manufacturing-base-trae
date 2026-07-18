package bomguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// SessionService 沙箱会话服务
type SessionService struct {
	db    *gorm.DB
	audit *AuditLogService
	cfg   Config
}

// NewSessionService
func NewSessionService(db *gorm.DB, audit *AuditLogService, cfg Config) *SessionService {
	return &SessionService{db: db, audit: audit, cfg: cfg}
}

// OpenInput
type OpenInput struct {
	UserID   string
	BOMID    string
	BOMScope string
	IP       string
}

// Open
func (s *SessionService) Open(ctx context.Context, in OpenInput) (*model.BOMGuardSandboxSession, error) {
	if in.UserID == "" || in.BOMID == "" {
		return nil, errors.New("user_id 和 bom_id 必填")
	}
	if !validScope(in.BOMScope) {
		return nil, fmt.Errorf("scope 非法: %s", in.BOMScope)
	}

	now := nowUTC()
	sess := &model.BOMGuardSandboxSession{
		ID:        string(model.NewUUID()),
		UserID:    in.UserID,
		BOMID:     in.BOMID,
		BOMScope:  in.BOMScope,
		Status:    model.BOMGuardSessionEditing,
		EditsJSON: "[]",
		CreatedAt: now,
		UpdatedAt: now,
		ExpireAt:  now.Add(time.Duration(s.cfg.SandboxSessionTTLHrs) * time.Hour),
	}
	if err := s.db.WithContext(ctx).Create(sess).Error; err != nil {
		return nil, err
	}
	_ = s.audit.Record(ctx, RecordInput{
		SessionID:  &sess.ID,
		ActorID:    in.UserID,
		Action:     model.BOMGuardOpSessionOpen,
		EntityType: "bom",
		BOMID:      &in.BOMID,
		BOMScope:   &in.BOMScope,
		Result:     model.BOMGuardResultSuccess,
		IP:         in.IP,
		Payload:    map[string]interface{}{"session_id": sess.ID, "expire_at": sess.ExpireAt},
	})
	return sess, nil
}

// Get
func (s *SessionService) Get(ctx context.Context, sessionID string) (*model.BOMGuardSandboxSession, error) {
	var sess model.BOMGuardSandboxSession
	if err := s.db.WithContext(ctx).First(&sess, "id = ?", sessionID).Error; err != nil {
		return nil, err
	}
	return &sess, nil
}

// ApplyEditInput
type ApplyEditInput struct {
	SessionID string
	Edit      model.BOMGuardEditOp
	ActorID   string
	IP        string
}

// ApplyEdit
func (s *SessionService) ApplyEdit(ctx context.Context, in ApplyEditInput) error {
	sess, err := s.Get(ctx, in.SessionID)
	if err != nil {
		return err
	}
	if sess.UserID != in.ActorID {
		return errors.New("无权修改他人 session")
	}
	if !isMutableStatus(sess.Status) {
		return fmt.Errorf("session 当前状态 %s 不可编辑", sess.Status)
	}
	if time.Now().After(sess.ExpireAt) {
		_ = s.expireSession(ctx, sess)
		return errors.New("session 已过期")
	}

	edits, err := decodeEdits(sess.EditsJSON)
	if err != nil {
		return err
	}
	edits = append(edits, in.Edit)
	encoded, _ := json.Marshal(edits)

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(edits) > s.cfg.SessionMaxImpactRows {
			return fmt.Errorf("session 影响行数 %d 超过上限 %d", len(edits), s.cfg.SessionMaxImpactRows)
		}
		if err := tx.Model(&model.BOMGuardSandboxSession{}).
			Where("id = ?", in.SessionID).
			Updates(map[string]interface{}{
				"edits_json": string(encoded),
				"updated_at": nowUTC(),
			}).Error; err != nil {
			return err
		}
		return s.audit.RecordTx(ctx, tx, RecordInput{
			SessionID:  &in.SessionID,
			ActorID:    in.ActorID,
			Action:     model.BOMGuardOpSandboxEdit,
			EntityType: in.Edit.EntityType,
			EntityID:   strPtr(in.Edit.EntityID),
			BOMID:      &sess.BOMID,
			BOMScope:   &sess.BOMScope,
			Result:     model.BOMGuardResultSuccess,
			IP:         in.IP,
			Payload:    in.Edit,
		})
	})
	return err
}

// GetEdits
func (s *SessionService) GetEdits(ctx context.Context, sessionID string) ([]model.BOMGuardEditOp, error) {
	sess, err := s.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return decodeEdits(sess.EditsJSON)
}

// Transition
func (s *SessionService) Transition(ctx context.Context, sessionID, toStatus, actorID, ip string) error {
	updates := map[string]interface{}{
		"status":     toStatus,
		"updated_at": nowUTC(),
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Model(&model.BOMGuardSandboxSession{}).
			Where("id = ?", sessionID).
			Updates(updates).Error
	})
	if err != nil {
		return err
	}
	var action string
	switch toStatus {
	case model.BOMGuardSessionBackedUp:
		action = model.BOMGuardOpBackup
	case model.BOMGuardSessionAwaitingAppr:
		action = model.BOMGuardOpApprovalRequest
	case model.BOMGuardSessionStaging, model.BOMGuardSessionStaged:
		action = model.BOMGuardOpStaging
	case model.BOMGuardSessionCommitting, model.BOMGuardSessionCommitted:
		action = model.BOMGuardOpCommit
	case model.BOMGuardSessionRolledBack:
		action = model.BOMGuardOpRollback
	case model.BOMGuardSessionExpired:
		action = model.BOMGuardOpSessionClose
	default:
		action = "session_transition"
	}
	_ = s.audit.Record(ctx, RecordInput{
		SessionID:  &sessionID,
		ActorID:    actorID,
		Action:     action,
		EntityType: "session",
		Result:     model.BOMGuardResultSuccess,
		IP:         ip,
		Payload:    map[string]string{"to_status": toStatus},
	})
	return nil
}

// AttachSnapshot
func (s *SessionService) AttachSnapshot(ctx context.Context, sessionID, snapshotID string) error {
	return s.db.WithContext(ctx).Model(&model.BOMGuardSandboxSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"base_snapshot_id": snapshotID,
			"updated_at":       nowUTC(),
		}).Error
}

// Discard
func (s *SessionService) Discard(ctx context.Context, sessionID, actorID, ip string) error {
	return s.Transition(ctx, sessionID, model.BOMGuardSessionRolledBack, actorID, ip)
}

// ExpireExpired
func (s *SessionService) ExpireExpired(ctx context.Context) (int64, error) {
	now := nowUTC()
	res := s.db.WithContext(ctx).Model(&model.BOMGuardSandboxSession{}).
		Where("status IN ? AND expire_at < ?",
			[]string{model.BOMGuardSessionEditing, model.BOMGuardSessionValidating,
				model.BOMGuardSessionBackedUp, model.BOMGuardSessionAwaitingAppr,
				model.BOMGuardSessionStaging, model.BOMGuardSessionStaged},
			now).
		Update("status", model.BOMGuardSessionExpired)
	return res.RowsAffected, res.Error
}

func (s *SessionService) expireSession(ctx context.Context, sess *model.BOMGuardSandboxSession) error {
	return s.db.WithContext(ctx).Model(&model.BOMGuardSandboxSession{}).
		Where("id = ?", sess.ID).
		Update("status", model.BOMGuardSessionExpired).Error
}

func validScope(s string) bool {
	return s == "project" || s == "batch" || s == "product"
}

func isMutableStatus(status string) bool {
	switch status {
	case model.BOMGuardSessionEditing, model.BOMGuardSessionValidating, model.BOMGuardSessionBackedUp:
		return true
	}
	return false
}

func decodeEdits(s string) ([]model.BOMGuardEditOp, error) {
	if s == "" {
		s = "[]"
	}
	var edits []model.BOMGuardEditOp
	if err := json.Unmarshal([]byte(s), &edits); err != nil {
		return nil, err
	}
	return edits, nil
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

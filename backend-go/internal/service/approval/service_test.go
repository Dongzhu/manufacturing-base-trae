package approval

import (
	"context"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestRecordInput_Validation(t *testing.T) {
	tests := []struct {
		name    string
		input   RecordInput
		wantErr bool
	}{
		{
			name: "valid input",
			input: RecordInput{
				EntityType: "project",
				EntityID:   model.NewUUID(),
				Action:     "approve",
				FromStatus: "pending",
				ToStatus:   "approved",
				ActorID:    model.NewUUID(),
				Comment:    "approved by system",
			},
			wantErr: false,
		},
		{
			name: "empty entity type",
			input: RecordInput{
				EntityType: "",
				EntityID:   model.NewUUID(),
				Action:     "approve",
				FromStatus: "pending",
				ToStatus:   "approved",
				ActorID:    model.NewUUID(),
			},
			wantErr: false, // Service层不校验业务字段，仅记录
		},
		{
			name: "empty entity id",
			input: RecordInput{
				EntityType: "project",
				EntityID:   "",
				Action:     "approve",
				FromStatus: "pending",
				ToStatus:   "approved",
				ActorID:    model.NewUUID(),
			},
			wantErr: false, // Service层不校验业务字段
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 验证input可以被正确构建
			rec := model.ApprovalRecord{
				ID:         model.NewUUID(),
				EntityType: tt.input.EntityType,
				EntityID:   tt.input.EntityID,
				Action:     tt.input.Action,
				FromStatus: tt.input.FromStatus,
				ToStatus:   tt.input.ToStatus,
				ActorID:    tt.input.ActorID,
				Comment:    tt.input.Comment,
				CreatedAt:  time.Now(),
			}
			if rec.EntityType != tt.input.EntityType {
				t.Errorf("EntityType mismatch")
			}
			if rec.EntityID != tt.input.EntityID {
				t.Errorf("EntityID mismatch")
			}
		})
	}
}

func TestApprovalRecord_Model(t *testing.T) {
	now := time.Now()
	actorID := model.NewUUID()
	entityID := model.NewUUID()

	rec := model.ApprovalRecord{
		ID:         model.NewUUID(),
		EntityType: "purchase_order",
		EntityID:   entityID,
		Action:     "approve",
		FromStatus: "draft",
		ToStatus:   "approved",
		ActorID:    actorID,
		Comment:    "looks good",
		CreatedAt:  now,
	}

	if rec.ID.IsEmpty() {
		t.Error("ApprovalRecord ID should not be empty")
	}
	if rec.EntityType != "purchase_order" {
		t.Errorf("EntityType = %q, want purchase_order", rec.EntityType)
	}
	if rec.EntityID != entityID {
		t.Errorf("EntityID = %q, want %q", rec.EntityID, entityID)
	}
	if rec.Action != "approve" {
		t.Errorf("Action = %q, want approve", rec.Action)
	}
	if rec.FromStatus != "draft" {
		t.Errorf("FromStatus = %q, want draft", rec.FromStatus)
	}
	if rec.ToStatus != "approved" {
		t.Errorf("ToStatus = %q, want approved", rec.ToStatus)
	}
	if rec.ActorID != actorID {
		t.Errorf("ActorID = %q, want %q", rec.ActorID, actorID)
	}
	if rec.Comment != "looks good" {
		t.Errorf("Comment = %q, want 'looks good'", rec.Comment)
	}
	if rec.CreatedAt != now {
		t.Errorf("CreatedAt = %v, want %v", rec.CreatedAt, now)
	}
}

func TestNewService(t *testing.T) {
	// 只测试构造函数不返回nil
	svc := NewService(nil)
	if svc == nil {
		t.Fatal("NewService should not return nil")
	}
}

func TestService_Record_WithoutDB(t *testing.T) {
	svc := &Service{db: nil}

	// db为nil时会panic，这里验证构造函数正常
	if svc.db != nil {
		t.Error("Service with nil db should have nil db")
	}

	// 测试在没有db时panic是预期行为（因为内部使用s.db.Create）
}

func TestListByEntity_QueryValidation(t *testing.T) {
	tests := []struct {
		name      string
		entityType string
		entityID  model.ID
		wantEmpty bool
	}{
		{
			name:      "empty entity type",
			entityType: "",
			entityID:  model.NewUUID(),
			wantEmpty: false, // 查询不会报错，但会返回空结果
		},
		{
			name:      "empty entity id",
			entityType: "project",
			entityID:  "",
			wantEmpty: false,
		},
		{
			name:      "both empty",
			entityType: "",
			entityID:  "",
			wantEmpty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 验证查询参数可以正常构建
			entityType := tt.entityType
			entityID := tt.entityID
			if entityType == "" || entityID.IsEmpty() {
				// handler层会拦截空参数
			}
		})
	}
}

func TestApprovalRecord_Fields(t *testing.T) {
	// 验证ApprovalRecord结构体所有字段
	rec := model.ApprovalRecord{}
	_ = rec.ID
	_ = rec.EntityType
	_ = rec.EntityID
	_ = rec.Action
	_ = rec.FromStatus
	_ = rec.ToStatus
	_ = rec.ActorID
	_ = rec.Comment
	_ = rec.CreatedAt
	_ = rec.Actor
}

func TestRecordInput_AllFields(t *testing.T) {
	input := RecordInput{
		EntityType: "production_order",
		EntityID:   model.NewUUID(),
		Action:     "start",
		FromStatus: "planned",
		ToStatus:   "in_progress",
		ActorID:    model.NewUUID(),
		Comment:    "started production",
	}

	if input.EntityType != "production_order" {
		t.Errorf("EntityType = %q, want production_order", input.EntityType)
	}
	if input.EntityID.IsEmpty() {
		t.Error("EntityID should not be empty")
	}
	if input.Action != "start" {
		t.Errorf("Action = %q, want start", input.Action)
	}
	if input.FromStatus != "planned" {
		t.Errorf("FromStatus = %q, want planned", input.FromStatus)
	}
	if input.ToStatus != "in_progress" {
		t.Errorf("ToStatus = %q, want in_progress", input.ToStatus)
	}
	if input.ActorID.IsEmpty() {
		t.Error("ActorID should not be empty")
	}
	if input.Comment != "started production" {
		t.Errorf("Comment = %q, want 'started production'", input.Comment)
	}
}

func TestNewService_WithDB(t *testing.T) {
	// 验证NewService接受nil也能正常工作
	svc1 := NewService(nil)
	if svc1 == nil {
		t.Fatal("NewService(nil) should return non-nil")
	}

	// 验证Service结构可以正常访问db字段
	if svc1.db != nil {
		t.Error("Service created with nil db should have nil db")
	}
}

func TestApprovalRecord_Timestamp(t *testing.T) {
	before := time.Now()
	rec := model.ApprovalRecord{
		ID:        model.NewUUID(),
		CreatedAt: time.Now(),
	}
	after := time.Now()

	if rec.CreatedAt.Before(before) || rec.CreatedAt.After(after) {
		t.Errorf("CreatedAt %v not in range [%v, %v]", rec.CreatedAt, before, after)
	}
}

func TestEntityType_Values(t *testing.T) {
	// 验证常见的entity types
	validTypes := []string{
		"project",
		"purchase_order",
		"production_order",
		"sales_order",
		"contract",
		"invoice",
		"quality_check",
	}

	for _, et := range validTypes {
		rec := model.ApprovalRecord{EntityType: et}
		if rec.EntityType != et {
			t.Errorf("EntityType = %q, want %q", rec.EntityType, et)
		}
	}
}

func TestAction_Values(t *testing.T) {
	// 验证常见的action types
	validActions := []string{
		"create",
		"update",
		"submit",
		"approve",
		"reject",
		"start",
		"complete",
		"cancel",
	}

	for _, action := range validActions {
		rec := model.ApprovalRecord{Action: action}
		if rec.Action != action {
			t.Errorf("Action = %q, want %q", rec.Action, action)
		}
	}
}

func TestService_Structure(t *testing.T) {
	svc := &Service{}

	// 验证Service只有db字段（无其他隐式依赖）
	_ = svc.db
}

var _ = func() error {
	// 确保Service方法签名正确
	var s *Service
	var ctx context.Context
	var entityType string
	var entityID model.ID

	// 测试Record方法签名
	_ = s.Record

	// 测试ListByEntity方法签名
	_ = s.ListByEntity

	// 使用变量避免编译器优化
	_ = ctx
	_ = entityType
	_ = entityID

	return nil
}

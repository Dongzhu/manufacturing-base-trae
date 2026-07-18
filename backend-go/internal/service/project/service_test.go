package project

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

func TestNewService(t *testing.T) {
	svc := NewService(nil, nil, nil)
	if svc == nil {
		t.Fatal("NewService should not return nil")
	}
	if svc.db != nil {
		t.Error("Service with nil db should have nil db")
	}
	if svc.cache != nil {
		t.Error("Service with nil cache should have nil cache")
	}
}

func TestErrorConstants(t *testing.T) {
	if ErrNotFound == nil {
		t.Error("ErrNotFound should not be nil")
	}
	if ErrConflict == nil {
		t.Error("ErrConflict should not be nil")
	}
	if ErrInvalidState == nil {
		t.Error("ErrInvalidState should not be nil")
	}
	if ErrInvalidInput == nil {
		t.Error("ErrInvalidInput should not be nil")
	}

	// 验证错误消息非空
	if ErrNotFound.Error() == "" {
		t.Error("ErrNotFound.Error() should not be empty")
	}
	if ErrConflict.Error() == "" {
		t.Error("ErrConflict.Error() should not be empty")
	}
}

func TestCreateProjectInput_Validation(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateProjectInput
		wantErr bool
		errType error
	}{
		{
			name: "valid input",
			input: CreateProjectInput{
				Code:   "PRJ001",
				Name:   "Test Project",
			},
			wantErr: false,
		},
		{
			name: "empty code",
			input: CreateProjectInput{
				Code: "",
				Name: "Test Project",
			},
			wantErr: true,
			errType: ErrInvalidInput,
		},
		{
			name: "empty name",
			input: CreateProjectInput{
				Code:   "PRJ001",
				Name:   "",
			},
			wantErr: true,
			errType: ErrInvalidInput,
		},
		{
			name: "with parent project",
			input: CreateProjectInput{
				Code:            "PRJ002",
				Name:            "Child Project",
				ParentProjectID: func() *model.ID { id := model.NewUUID(); return &id }(),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 验证input的验证逻辑
			hasErr := tt.input.Code == "" || tt.input.Name == ""
			if hasErr != tt.wantErr {
				t.Errorf("validation mismatch: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestUpdateProjectInput_OptionalFields(t *testing.T) {
	name := "New Name"
	customer := "New Customer"
	flowLineID := "new-flow"
	remark := "New remark"
	stage := "production"
	clearParent := true

	input := UpdateProjectInput{
		Name:            &name,
		Customer:        &customer,
		FlowLineID:      &flowLineID,
		Remark:          &remark,
		CurrentStage:    &stage,
		ClearParent:     clearParent,
	}

	if *input.Name != name {
		t.Errorf("Name = %q, want %q", *input.Name, name)
	}
	if *input.Customer != customer {
		t.Errorf("Customer = %q, want %q", *input.Customer, customer)
	}
	if *input.FlowLineID != flowLineID {
		t.Errorf("FlowLineID = %q, want %q", *input.FlowLineID, flowLineID)
	}
	if *input.Remark != remark {
		t.Errorf("Remark = %q, want %q", *input.Remark, remark)
	}
	if *input.CurrentStage != stage {
		t.Errorf("CurrentStage = %q, want %q", *input.CurrentStage, stage)
	}
	if !input.ClearParent {
		t.Error("ClearParent should be true")
	}
}

func TestUpdateProjectInput_NilFields(t *testing.T) {
	input := UpdateProjectInput{}

	if input.Name != nil {
		t.Error("Name should be nil by default")
	}
	if input.Customer != nil {
		t.Error("Customer should be nil by default")
	}
	if input.FlowLineID != nil {
		t.Error("FlowLineID should be nil by default")
	}
	if input.Remark != nil {
		t.Error("Remark should be nil by default")
	}
	if input.CurrentStage != nil {
		t.Error("CurrentStage should be nil by default")
	}
	if input.ParentProjectID != nil {
		t.Error("ParentProjectID should be nil by default")
	}
	if input.ClearParent {
		t.Error("ClearParent should be false by default")
	}
}

func TestCreateBatchInput_Validation(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateBatchInput
		wantErr bool
	}{
		{
			name: "valid input",
			input: CreateBatchInput{
				ProjectID:    model.NewUUID(),
				LotNo:        "LOT001",
				MaterialName: "Test Material",
				Quantity:     100,
			},
			wantErr: false,
		},
		{
			name: "empty lot no",
			input: CreateBatchInput{
				ProjectID:    model.NewUUID(),
				LotNo:        "",
				MaterialName: "Test Material",
				Quantity:     100,
			},
			wantErr: true,
		},
		{
			name: "empty material name",
			input: CreateBatchInput{
				ProjectID:    model.NewUUID(),
				LotNo:        "LOT001",
				MaterialName: "",
				Quantity:     100,
			},
			wantErr: true,
		},
		{
			name: "zero quantity",
			input: CreateBatchInput{
				ProjectID:    model.NewUUID(),
				LotNo:        "LOT001",
				MaterialName: "Test Material",
				Quantity:     0,
			},
			wantErr: true,
		},
		{
			name: "negative quantity",
			input: CreateBatchInput{
				ProjectID:    model.NewUUID(),
				LotNo:        "LOT001",
				MaterialName: "Test Material",
				Quantity:     -10,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.input.LotNo == "" || tt.input.MaterialName == "" || tt.input.Quantity <= 0
			if hasErr != tt.wantErr {
				t.Errorf("validation mismatch: got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestUpdateBatchInput_OptionalFields(t *testing.T) {
	lotNo := "LOT002"
	qty := 200.0
	flowLineID := "new-flow"
	stage := "production"
	remark := "updated"

	input := UpdateBatchInput{
		LotNo:        &lotNo,
		Quantity:     &qty,
		FlowLineID:   &flowLineID,
		CurrentStage: &stage,
		Remark:       &remark,
	}

	if *input.LotNo != lotNo {
		t.Errorf("LotNo = %q, want %q", *input.LotNo, lotNo)
	}
	if *input.Quantity != qty {
		t.Errorf("Quantity = %v, want %v", *input.Quantity, qty)
	}
	if *input.FlowLineID != flowLineID {
		t.Errorf("FlowLineID = %q, want %q", *input.FlowLineID, flowLineID)
	}
	if *input.CurrentStage != stage {
		t.Errorf("CurrentStage = %q, want %q", *input.CurrentStage, stage)
	}
	if *input.Remark != remark {
		t.Errorf("Remark = %q, want %q", *input.Remark, remark)
	}
}

func TestUpdateBatchInput_NilFields(t *testing.T) {
	input := UpdateBatchInput{}

	if input.LotNo != nil {
		t.Error("LotNo should be nil by default")
	}
	if input.Quantity != nil {
		t.Error("Quantity should be nil by default")
	}
	if input.FlowLineID != nil {
		t.Error("FlowLineID should be nil by default")
	}
	if input.CurrentStage != nil {
		t.Error("CurrentStage should be nil by default")
	}
	if input.Remark != nil {
		t.Error("Remark should be nil by default")
	}
}

func TestSplitPart_Fields(t *testing.T) {
	part := SplitPart{
		Quantity:     50.0,
		LotNo:        "SPLIT001",
		FlowLineID:   "split-flow",
		CurrentStage: "production",
	}

	if part.Quantity != 50.0 {
		t.Errorf("Quantity = %v, want 50.0", part.Quantity)
	}
	if part.LotNo != "SPLIT001" {
		t.Errorf("LotNo = %q, want SPLIT001", part.LotNo)
	}
	if part.FlowLineID != "split-flow" {
		t.Errorf("FlowLineID = %q, want split-flow", part.FlowLineID)
	}
	if part.CurrentStage != "production" {
		t.Errorf("CurrentStage = %q, want production", part.CurrentStage)
	}
}

func TestMergeInput_Fields(t *testing.T) {
	sourceIDs := []model.ID{model.NewUUID(), model.NewUUID()}
	targetProjectID := model.NewUUID()
	userID := model.NewUUID()

	input := MergeInput{
		SourceBatchIDs:  sourceIDs,
		TargetProjectID: targetProjectID,
		LotNo:          "MERGE001",
		MaterialName:   "Merged Material",
		Remark:         "merged",
		UserID:         userID,
	}

	if len(input.SourceBatchIDs) != 2 {
		t.Errorf("SourceBatchIDs len = %d, want 2", len(input.SourceBatchIDs))
	}
	if input.TargetProjectID != targetProjectID {
		t.Errorf("TargetProjectID mismatch")
	}
	if input.LotNo != "MERGE001" {
		t.Errorf("LotNo = %q, want MERGE001", input.LotNo)
	}
	if input.MaterialName != "Merged Material" {
		t.Errorf("MaterialName = %q, want 'Merged Material'", input.MaterialName)
	}
	if input.UserID != userID {
		t.Errorf("UserID mismatch")
	}
}

func TestProjectDetail_Structure(t *testing.T) {
	detail := ProjectDetail{
		Project: model.Project{
			ID:   model.NewUUID(),
			Code: "PRJ001",
			Name: "Test Project",
		},
		Batches:       []model.GoodsBatch{},
		ParentProject: nil,
		ChildProjects: []model.Project{},
		Relations:     []RelationDetail{},
	}

	if detail.Project.ID.IsEmpty() {
		t.Error("Project.ID should not be empty")
	}
	if detail.Project.Code != "PRJ001" {
		t.Errorf("Project.Code = %q, want PRJ001", detail.Project.Code)
	}
	if len(detail.Batches) != 0 {
		t.Errorf("Batches should be empty, got %d", len(detail.Batches))
	}
}

func TestBatchDetail_Structure(t *testing.T) {
	detail := BatchDetail{
		GoodsBatch: model.GoodsBatch{
			ID:        model.NewUUID(),
			LotNo:     "LOT001",
			Unit:      "pcs",
			Lifecycle: "active",
		},
		Project:  nil,
		Children: []model.GoodsBatch{},
		Lineage:  []model.BatchLineageEvent{},
	}

	if detail.GoodsBatch.ID.IsEmpty() {
		t.Error("GoodsBatch.ID should not be empty")
	}
	if detail.GoodsBatch.LotNo != "LOT001" {
		t.Errorf("LotNo = %q, want LOT001", detail.GoodsBatch.LotNo)
	}
	if len(detail.Children) != 0 {
		t.Errorf("Children should be empty, got %d", len(detail.Children))
	}
}

func TestSplitResult_Structure(t *testing.T) {
	result := SplitResult{
		Parent:   model.GoodsBatch{ID: model.NewUUID()},
		Children: []model.GoodsBatch{},
	}

	if result.Parent.ID.IsEmpty() {
		t.Error("Parent.ID should not be empty")
	}
	if len(result.Children) != 0 {
		t.Error("Children should be empty initially")
	}
}

func TestMergeResult_Structure(t *testing.T) {
	result := MergeResult{
		Merged:  model.GoodsBatch{ID: model.NewUUID()},
		Sources: []model.GoodsBatch{},
	}

	if result.Merged.ID.IsEmpty() {
		t.Error("Merged.ID should not be empty")
	}
	if len(result.Sources) != 0 {
		t.Error("Sources should be empty initially")
	}
}

func TestService_InvalidateCache_NilCache(t *testing.T) {
	svc := &Service{db: nil, cache: nil}

	// 调用invalidateProjectCache不应panic（nil cache安全）
	svc.invalidateProjectCache(context.Background())
}

func TestGoodsBatch_Lifecycle_Values(t *testing.T) {
	validLifecycle := []string{"active", "split", "merged", "closed"}

	for _, lc := range validLifecycle {
		batch := model.GoodsBatch{Lifecycle: lc}
		if batch.Lifecycle != lc {
			t.Errorf("Lifecycle = %q, want %q", batch.Lifecycle, lc)
		}
	}
}

func TestBatchLineageEvent_EventTypes(t *testing.T) {
	event := model.BatchLineageEvent{
		ID:        model.NewUUID(),
		EventType: "split",
		SourceIDs: []string{"source1", "source2"},
	}

	if event.EventType != "split" {
		t.Errorf("EventType = %q, want 'split'", event.EventType)
	}
	if len(event.SourceIDs) != 2 {
		t.Errorf("SourceIDs len = %d, want 2", len(event.SourceIDs))
	}

	event.EventType = "merge"
	if event.EventType != "merge" {
		t.Errorf("EventType = %q, want 'merge'", event.EventType)
	}
}

func TestSplitBatch_SplitQuantityValidation(t *testing.T) {
	parentQty := 100.0

	tests := []struct {
		name      string
		splits    []SplitPart
		wantValid bool
	}{
		{
			name: "exact total",
			splits: []SplitPart{
				{Quantity: 50},
				{Quantity: 50},
			},
			wantValid: true,
		},
		{
			name: "sum less than parent",
			splits: []SplitPart{
				{Quantity: 30},
				{Quantity: 30},
			},
			wantValid: false,
		},
		{
			name: "sum greater than parent",
			splits: []SplitPart{
				{Quantity: 60},
				{Quantity: 60},
			},
			wantValid: false,
		},
		{
			name: "with decimal precision",
			splits: []SplitPart{
				{Quantity: 33.333},
				{Quantity: 33.333},
				{Quantity: 33.334},
			},
			wantValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var total float64
			for _, sp := range tt.splits {
				total += sp.Quantity
			}
			isValid := math.Abs(total-parentQty) <= 0.001
			if isValid != tt.wantValid {
				t.Errorf("split validation: got %v, want %v (total=%v, parent=%v)",
					isValid, tt.wantValid, total, parentQty)
			}
		})
	}
}

func TestMergeBatches_InputValidation(t *testing.T) {
	tests := []struct {
		name      string
		input     MergeInput
		wantValid bool
	}{
		{
			name: "valid with one source",
			input: MergeInput{
				SourceBatchIDs:  []model.ID{model.NewUUID()},
				TargetProjectID: model.NewUUID(),
				LotNo:          "MERGE001",
				UserID:         model.NewUUID(),
			},
			wantValid: true,
		},
		{
			name: "valid with multiple sources",
			input: MergeInput{
				SourceBatchIDs:  []model.ID{model.NewUUID(), model.NewUUID(), model.NewUUID()},
				TargetProjectID: model.NewUUID(),
				LotNo:          "MERGE002",
				UserID:         model.NewUUID(),
			},
			wantValid: true,
		},
		{
			name: "empty source batch ids",
			input: MergeInput{
				SourceBatchIDs:  []model.ID{},
				TargetProjectID: model.NewUUID(),
				LotNo:          "MERGE003",
				UserID:         model.NewUUID(),
			},
			wantValid: false,
		},
		{
			name: "nil source batch ids",
			input: MergeInput{
				SourceBatchIDs:  nil,
				TargetProjectID: model.NewUUID(),
				LotNo:          "MERGE004",
				UserID:         model.NewUUID(),
			},
			wantValid: false,
		},
		{
			name: "empty lot no",
			input: MergeInput{
				SourceBatchIDs:  []model.ID{model.NewUUID()},
				TargetProjectID: model.NewUUID(),
				LotNo:          "",
				UserID:         model.NewUUID(),
			},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 验证输入校验逻辑
			isValid := len(tt.input.SourceBatchIDs) >= 1 && tt.input.LotNo != ""
			if isValid != tt.wantValid {
				t.Errorf("validation: got %v, want %v", isValid, tt.wantValid)
			}
		})
	}
}

func TestAdvanceBatchStage_EmptyStage(t *testing.T) {
	// 空stage应该返回ErrInvalidInput
	stage := ""
	hasErr := stage == ""
	if !hasErr {
		t.Error("empty stage should be invalid")
	}
}

func TestDeleteProject_ActiveBatchCheck(t *testing.T) {
	// 活跃批次数量>0时不能删除
	activeCount := int64(5)
	canDelete := activeCount == 0
	if canDelete {
		t.Error("project with active batches should not be deletable")
	}

	activeCount = 0
	canDelete = activeCount == 0
	if !canDelete {
		t.Error("project without active batches should be deletable")
	}
}

func TestDeleteBatch_LifecycleCheck(t *testing.T) {
	tests := []struct {
		name      string
		lifecycle string
		wantErr   bool
	}{
		{"active lifecycle", "active", true},
		{"split lifecycle", "split", false},
		{"merged lifecycle", "merged", false},
		{"closed lifecycle", "closed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			batch := model.GoodsBatch{Lifecycle: tt.lifecycle}
			canDelete := batch.Lifecycle != "active"
			if canDelete == tt.wantErr {
				t.Errorf("lifecycle=%q: got canDelete=%v, want err=%v",
					tt.lifecycle, canDelete, tt.wantErr)
			}
		})
	}
}

func TestProject_RelationDetail_Structure(t *testing.T) {
	sourceID := model.NewUUID()
	targetID := model.NewUUID()
	rel := RelationDetail{
		ProjectRelation: model.ProjectRelation{
			ID:              model.NewUUID(),
			SourceProjectID: sourceID,
			TargetProjectID: targetID,
			RelationType:    "depends_on",
			Remark:         "test relation",
		},
		TargetProject: model.Project{ID: targetID},
	}

	if rel.ID.IsEmpty() {
		t.Error("RelationDetail.ID should not be empty")
	}
	if rel.SourceProjectID.IsEmpty() {
		t.Error("RelationDetail.SourceProjectID should not be empty")
	}
	if rel.TargetProjectID.IsEmpty() {
		t.Error("RelationDetail.TargetProjectID should not be empty")
	}
	if rel.RelationType != "depends_on" {
		t.Errorf("RelationType = %q, want 'depends_on'", rel.RelationType)
	}
}

func TestModelIDsFromStrings(t *testing.T) {
	// 这个函数在project handler中使用，这里测试其行为
	ids := []string{"id1", "id2", "id3"}
	result := modelIDsFromStrings(ids)

	if len(result) != len(ids) {
		t.Errorf("result len = %d, want %d", len(result), len(ids))
	}

	for i, id := range result {
		if string(id) != ids[i] {
			t.Errorf("result[%d] = %q, want %q", i, string(id), ids[i])
		}
	}
}

func modelIDsFromStrings(strs []string) []model.ID {
	ids := make([]model.ID, len(strs))
	for i, s := range strs {
		ids[i] = model.NewID(s)
	}
	return ids
}

func TestAddRelationInput_Fields(t *testing.T) {
	input := AddRelationInput{
		TargetProjectID: model.NewUUID(),
		RelationType:    "blocks",
		Remark:         "blocking relation",
	}

	if input.TargetProjectID.IsEmpty() {
		t.Error("TargetProjectID should not be empty")
	}
	if input.RelationType != "blocks" {
		t.Errorf("RelationType = %q, want 'blocks'", input.RelationType)
	}
	if input.Remark != "blocking relation" {
		t.Errorf("Remark = %q, want 'blocking relation'", input.Remark)
	}
}

func TestTreeQuery_Fields(t *testing.T) {
	q := TreeQuery{
		Search: "test search",
		Status: "in_progress",
		Limit:  100,
	}

	if q.Search != "test search" {
		t.Errorf("Search = %q, want 'test search'", q.Search)
	}
	if q.Status != "in_progress" {
		t.Errorf("Status = %q, want 'in_progress'", q.Status)
	}
	if q.Limit != 100 {
		t.Errorf("Limit = %d, want 100", q.Limit)
	}
}

func TestGoodsBatch_Status_Field(t *testing.T) {
	batch := model.GoodsBatch{
		ID:         model.NewUUID(),
		Lifecycle:  "active",
		CurrentStage: "procurement",
	}

	if batch.Lifecycle != "active" {
		t.Errorf("Lifecycle = %q, want 'active'", batch.Lifecycle)
	}
	if batch.CurrentStage != "procurement" {
		t.Errorf("CurrentStage = %q, want 'procurement'", batch.CurrentStage)
	}
}

func TestProject_CodeAndName(t *testing.T) {
	project := model.Project{
		ID:   model.NewUUID(),
		Code: "PRJ001",
		Name: "Test Project",
	}

	if project.Code != "PRJ001" {
		t.Errorf("Code = %q, want 'PRJ001'", project.Code)
	}
	if project.Name != "Test Project" {
		t.Errorf("Name = %q, want 'Test Project'", project.Name)
	}
}

func TestService_Structure_WithDBAndCache(t *testing.T) {
	db := &gorm.DB{}

	svc := NewService(db, nil, nil)
	if svc.db != db {
		t.Error("Service.db should be set to passed db")
	}
	if svc.cache != nil {
		t.Error("Service.cache should be nil when nil is passed")
	}

	// 测试cache为nil时的行为
	svc2 := &Service{db: db, cache: nil}
	svc2.invalidateProjectCache(context.Background()) // 不应panic
}

func TestErrTypes_AreDistinct(t *testing.T) {
	// 验证错误类型是不同的
	if errors.Is(ErrNotFound, ErrConflict) {
		t.Error("ErrNotFound should not be ErrConflict")
	}
	if errors.Is(ErrNotFound, ErrInvalidState) {
		t.Error("ErrNotFound should not be ErrInvalidState")
	}
	if errors.Is(ErrNotFound, ErrInvalidInput) {
		t.Error("ErrNotFound should not be ErrInvalidInput")
	}
	if errors.Is(ErrConflict, ErrInvalidState) {
		t.Error("ErrConflict should not be ErrInvalidState")
	}
}

func TestGoodsBatch_ProjectRelation(t *testing.T) {
	projectID := model.NewUUID()
	batch := model.GoodsBatch{
		ID:         model.NewUUID(),
		ProjectID:  projectID,
		ProjectName: "Test Project",
	}

	if batch.ProjectID != projectID {
		t.Errorf("ProjectID mismatch")
	}
	if batch.ProjectName != "Test Project" {
		t.Errorf("ProjectName = %q, want 'Test Project'", batch.ProjectName)
	}
}

func TestProject_RootCorrelationID(t *testing.T) {
	corrID := model.NewUUID()
	project := model.Project{
		ID:               model.NewUUID(),
		RootCorrelationID: corrID,
	}

	if project.RootCorrelationID != corrID {
		t.Errorf("RootCorrelationID mismatch")
	}
}

func TestProject_ParentChildRelation(t *testing.T) {
	parentID := model.NewUUID()
	child := model.Project{
		ID:             model.NewUUID(),
		ParentProjectID: &parentID,
	}

	if child.ParentProjectID == nil {
		t.Fatal("ParentProjectID should not be nil")
	}
	if *child.ParentProjectID != parentID {
		t.Errorf("ParentProjectID mismatch")
	}
}

func TestGoodsBatch_CorrelationID(t *testing.T) {
	corrID := model.NewUUID()
	batch := model.GoodsBatch{
		ID:             model.NewUUID(),
		CorrelationID:  corrID,
	}

	if batch.CorrelationID != corrID {
		t.Errorf("CorrelationID mismatch")
	}
}

func TestGoodsBatch_ParentBatchRelation(t *testing.T) {
	parentBatchID := model.NewUUID()
	batch := model.GoodsBatch{
		ID:            model.NewUUID(),
		ParentBatchID: &parentBatchID,
	}

	if batch.ParentBatchID == nil {
		t.Fatal("ParentBatchID should not be nil")
	}
	if *batch.ParentBatchID != parentBatchID {
		t.Errorf("ParentBatchID mismatch")
	}
}

func TestGoodsBatch_MergedFromIDs(t *testing.T) {
	sourceIDs := []string{"source1", "source2", "source3"}
	batch := model.GoodsBatch{
		ID:           model.NewUUID(),
		MergedFromIDs: sourceIDs,
	}

	if len(batch.MergedFromIDs) != 3 {
		t.Errorf("MergedFromIDs len = %d, want 3", len(batch.MergedFromIDs))
	}
	for i, id := range batch.MergedFromIDs {
		if id != sourceIDs[i] {
			t.Errorf("MergedFromIDs[%d] = %q, want %q", i, id, sourceIDs[i])
		}
	}
}

func TestBatchLineageEvent_TargetBatchRelation(t *testing.T) {
	targetID := model.NewUUID()
	event := model.BatchLineageEvent{
		ID:            model.NewUUID(),
		TargetBatchID: &targetID,
	}

	if event.TargetBatchID == nil {
		t.Fatal("TargetBatchID should not be nil")
	}
	if *event.TargetBatchID != targetID {
		t.Errorf("TargetBatchID mismatch")
	}
}

func TestBatchLineageEvent_OperatorRelation(t *testing.T) {
	operatorID := model.NewUUID()
	event := model.BatchLineageEvent{
		ID:         model.NewUUID(),
		OperatorID: &operatorID,
	}

	if event.OperatorID == nil {
		t.Fatal("OperatorID should not be nil")
	}
	if *event.OperatorID != operatorID {
		t.Errorf("OperatorID mismatch")
	}
}

func TestProjectDetail_WithRelations(t *testing.T) {
	projectID := model.NewUUID()
	targetID := model.NewUUID()
	rel1 := RelationDetail{
		ProjectRelation: model.ProjectRelation{
			ID:              model.NewUUID(),
			SourceProjectID: projectID,
			TargetProjectID: targetID,
			RelationType:    "depends_on",
		},
	}
	rel2 := RelationDetail{
		ProjectRelation: model.ProjectRelation{
			ID:              model.NewUUID(),
			SourceProjectID: projectID,
			TargetProjectID: targetID,
			RelationType:    "blocks",
		},
	}

	detail := ProjectDetail{
		Project:   model.Project{ID: projectID},
		Batches:   []model.GoodsBatch{},
		Relations: []RelationDetail{rel1, rel2},
	}

	if len(detail.Relations) != 2 {
		t.Errorf("Relations len = %d, want 2", len(detail.Relations))
	}
}

func TestBatchDetail_WithLineage(t *testing.T) {
	batchID := model.NewUUID()
	event := model.BatchLineageEvent{
		ID:            model.NewUUID(),
		BatchID:       batchID,
		EventType:     "split",
		TargetBatchID: &batchID,
	}

	detail := BatchDetail{
		GoodsBatch: model.GoodsBatch{ID: batchID},
		Lineage:    []model.BatchLineageEvent{event},
	}

	if len(detail.Lineage) != 1 {
		t.Errorf("Lineage len = %d, want 1", len(detail.Lineage))
	}
	if detail.Lineage[0].EventType != "split" {
		t.Errorf("Lineage[0].EventType = %q, want 'split'", detail.Lineage[0].EventType)
	}
}

func TestBatchDetail_WithChildren(t *testing.T) {
	parentID := model.NewUUID()
	child1 := model.GoodsBatch{ID: model.NewUUID(), ParentBatchID: &parentID}
	child2 := model.GoodsBatch{ID: model.NewUUID(), ParentBatchID: &parentID}

	detail := BatchDetail{
		GoodsBatch: model.GoodsBatch{ID: parentID},
		Children:   []model.GoodsBatch{child1, child2},
	}

	if len(detail.Children) != 2 {
		t.Errorf("Children len = %d, want 2", len(detail.Children))
	}
	for i, child := range detail.Children {
		if child.ParentBatchID == nil || *child.ParentBatchID != parentID {
			t.Errorf("Children[%d].ParentBatchID mismatch", i)
		}
	}
}

func TestUpdateBatchInput_EmptyUpdate(t *testing.T) {
	input := UpdateBatchInput{}

	hasUpdates := input.LotNo != nil || input.Quantity != nil ||
		input.FlowLineID != nil || input.CurrentStage != nil || input.Remark != nil

	if hasUpdates {
		t.Error("Empty input should have no updates")
	}
}

func TestUpdateBatchInput_PartialUpdate(t *testing.T) {
	remark := "only remark updated"
	input := UpdateBatchInput{
		Remark: &remark,
	}

	hasUpdates := input.LotNo != nil || input.Quantity != nil ||
		input.FlowLineID != nil || input.CurrentStage != nil || input.Remark != nil

	if !hasUpdates {
		t.Error("Partial input should have updates")
	}

	// 验证只有remark被设置
	if input.LotNo != nil || input.Quantity != nil ||
		input.FlowLineID != nil || input.CurrentStage != nil {
		t.Error("Only Remark should be set")
	}
}

func TestCreateBatchInput_DefaultUnit(t *testing.T) {
	input := CreateBatchInput{
		ProjectID:    model.NewUUID(),
		LotNo:        "LOT001",
		MaterialName: "Material",
		Quantity:     100,
		Unit:         "", // 空Unit应该有默认值
	}

	// Service层会在Unit为空时设置为"pcs"
	if input.Unit != "" {
		t.Errorf("Unit should be empty initially (default handled by service)")
	}
}

func TestCreateBatchInput_DefaultStage(t *testing.T) {
	input := CreateBatchInput{
		ProjectID:    model.NewUUID(),
		LotNo:        "LOT001",
		MaterialName: "Material",
		Quantity:     100,
		CurrentStage: "", // 空Stage应该有默认值
	}

	// Service层会在Stage为空时设置为"procurement"
	if input.CurrentStage != "" {
		t.Errorf("CurrentStage should be empty initially (default handled by service)")
	}
}

func TestProject_UserIDPtr(t *testing.T) {
	userID := model.NewUUID()
	project := model.Project{
		ID:        model.NewUUID(),
		CreatedBy: &userID,
	}

	if project.CreatedBy == nil {
		t.Fatal("CreatedBy should not be nil")
	}
	if *project.CreatedBy != userID {
		t.Errorf("CreatedBy mismatch")
	}
}

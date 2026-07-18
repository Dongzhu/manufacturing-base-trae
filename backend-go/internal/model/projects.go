package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Project struct {
	ID                ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code              string `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name              string `gorm:"size:200;not null" json:"name"`
	CustomerID        *ID    `gorm:"type:varchar(36)" json:"customer_id,omitempty"`
	CustomerName      string `gorm:"size:200" json:"customer_name,omitempty"` // v1.7.3-phase2: 新增,与 DB schema 000005 对齐
	FlowLineID        string `gorm:"size:30;not null;default:standard" json:"flow_line_id"`
	Status            string `gorm:"size:20;not null;default:planning" json:"status"`
	CurrentStage      string `gorm:"size:30" json:"current_stage"`
	RootCorrelationID ID     `gorm:"type:varchar(36);not null" json:"root_correlation_id"`
	ParentProjectID   *ID    `gorm:"type:varchar(36)" json:"parent_project_id,omitempty"`
	Remark            string `gorm:"type:text" json:"remark,omitempty"`
	CreatedBy         *ID    `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	Base
}

func (Project) TableName() string { return "projects" }

type ProjectRelation struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	SourceProjectID ID        `gorm:"type:varchar(36);not null" json:"source_project_id"`
	TargetProjectID ID        `gorm:"type:varchar(36);not null" json:"target_project_id"`
	RelationType    string    `gorm:"size:30;not null;default:related" json:"relation_type"`
	Remark          string    `gorm:"type:text" json:"remark,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

func (ProjectRelation) TableName() string { return "project_relations" }

type GoodsBatch struct {
	ID           ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	LotNo        string `gorm:"size:50;not null" json:"lot_no"`
	ProjectID    ID     `gorm:"type:varchar(36);not null" json:"project_id"`
	ProjectName  string `gorm:"size:200;default:''" json:"project_name,omitempty"`
	MaterialID   *ID    `gorm:"type:varchar(36)" json:"material_id,omitempty"`
	MaterialName string `gorm:"size:200;not null;default:''" json:"material_name,omitempty"`
	Quantity      float64  `gorm:"type:decimal(12,3);not null;default:0" json:"quantity"`
	Unit          string   `gorm:"size:20;default:pcs" json:"unit"`
	FlowLineID    string   `gorm:"size:30;not null;default:standard" json:"flow_line_id"`
	Lifecycle     string   `gorm:"size:20;not null;default:active" json:"lifecycle"`
	CurrentStage  string   `gorm:"size:30;not null;default:procurement" json:"current_stage"`
	CorrelationID ID       `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ParentBatchID *ID      `gorm:"type:varchar(36)" json:"parent_batch_id,omitempty"`
	MergedFrom    []byte   `gorm:"type:json" json:"-"`
	MergedFromIDs []string `gorm:"-" json:"merged_from,omitempty"`
	Remark        string   `gorm:"type:text" json:"remark,omitempty"`
	Base
}

func (GoodsBatch) TableName() string { return "goods_batches" }

type BatchLineageEvent struct {
	ID            ID          `gorm:"type:varchar(36);primaryKey" json:"id"`
	BatchID       ID          `gorm:"type:varchar(36);not null" json:"batch_id"`
	Batch         *GoodsBatch `gorm:"foreignKey:BatchID" json:"batch,omitempty"`
	ParentBatchID *ID         `gorm:"type:varchar(36)" json:"parent_batch_id,omitempty"`
	TargetBatchID *ID         `gorm:"type:varchar(36)" json:"target_batch_id,omitempty"`
	SourceIDs     []string    `gorm:"-" json:"source_ids,omitempty"`
	SourceIDsRaw  []byte      `gorm:"column:source_ids;type:json" json:"-"`
	EventType     string      `gorm:"size:30;not null" json:"event_type"`
	Stage         string      `gorm:"size:30;not null" json:"stage"`
	OperatorID    *ID         `gorm:"type:varchar(36)" json:"operator_id,omitempty"`
	OperatorName  string      `gorm:"size:100" json:"operator_name,omitempty"`
	Remark        string      `gorm:"type:text" json:"remark,omitempty"`
	Extra         []byte      `gorm:"type:json" json:"extra,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
}

func (BatchLineageEvent) TableName() string { return "batch_lineage_events" }

func (e *BatchLineageEvent) BeforeSave(tx *gorm.DB) error {
	if len(e.SourceIDs) > 0 {
		data, err := json.Marshal(e.SourceIDs)
		if err != nil {
			return err
		}
		e.SourceIDsRaw = data
	} else {
		e.SourceIDsRaw = nil
	}
	return nil
}

func (e *BatchLineageEvent) AfterFind(tx *gorm.DB) error {
	if len(e.SourceIDsRaw) == 0 {
		e.SourceIDs = nil
		return nil
	}
	var ids []string
	if err := json.Unmarshal(e.SourceIDsRaw, &ids); err != nil {
		return err
	}
	e.SourceIDs = ids
	return nil
}

func (b *GoodsBatch) BeforeSave(tx *gorm.DB) error {
	if b.MergedFromIDs != nil {
		data, err := json.Marshal(b.MergedFromIDs)
		if err != nil {
			return err
		}
		b.MergedFrom = data
	}
	if b.Unit == "" {
		b.Unit = "pcs"
	}
	if b.FlowLineID == "" {
		b.FlowLineID = "standard"
	}
	if b.Lifecycle == "" {
		b.Lifecycle = "active"
	}
	if b.CurrentStage == "" {
		b.CurrentStage = "procurement"
	}
	return nil
}

func (b *GoodsBatch) AfterFind(tx *gorm.DB) error {
	if b.MergedFrom != nil {
		var ids []string
		if err := json.Unmarshal(b.MergedFrom, &ids); err != nil {
			return err
		}
		b.MergedFromIDs = ids
	}
	return nil
}

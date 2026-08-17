package model

import (
	"encoding/json"

	"gorm.io/gorm"
)

type FieldDocument struct {
	ID            ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	ModuleType    string     `gorm:"size:30;not null" json:"module_type"`
	FieldDocNo    string     `gorm:"column:field_doc_no;size:50;not null" json:"doc_no"`
	ProjectID     *ID        `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID       *ID        `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CorrelationID ID         `gorm:"type:varchar(36);not null" json:"correlation_id"`
	Status        string     `gorm:"size:20;not null;default:draft" json:"status"`
	ExtData       []byte     `gorm:"type:json" json:"-"`
	Extra         map[string]interface{} `gorm:"-" json:"ext_data,omitempty"`
	Remark        string     `gorm:"type:text" json:"remark,omitempty"`
	CreatedBy     *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	Base
}

func (FieldDocument) TableName() string { return "field_documents" }

func (d *FieldDocument) AfterFind(tx *gorm.DB) error {
	if len(d.ExtData) == 0 {
		d.Extra = map[string]interface{}{}
		return nil
	}
	return json.Unmarshal(d.ExtData, &d.Extra)
}

func (d *FieldDocument) BeforeSave(tx *gorm.DB) error {
	if d.Extra == nil {
		d.ExtData = nil
		return nil
	}
	raw, err := json.Marshal(d.Extra)
	if err != nil {
		return err
	}
	d.ExtData = raw
	return nil
}

type OutboundOrder struct {
	ID                ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	OutboundOrderNo   string     `gorm:"column:outbound_order_no;size:50;not null" json:"doc_no"`
	ProjectID         *ID        `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID           *ID        `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CorrelationID     ID         `gorm:"type:varchar(36);not null" json:"correlation_id"`
	MaterialID        ID         `gorm:"type:varchar(36);not null" json:"material_id"`
	Material          *Material  `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
	WarehouseID       ID         `gorm:"type:varchar(36);not null" json:"warehouse_id"`
	Warehouse         *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	Quantity          float64    `gorm:"type:decimal(12,3);not null" json:"quantity"`
	LotNo             string     `gorm:"size:50;not null" json:"lot_no"`
	ShipmentID        *ID        `gorm:"type:varchar(36)" json:"shipment_id,omitempty"`
	Status            string     `gorm:"size:20;not null;default:draft" json:"status"`
	Remark            string     `gorm:"type:text" json:"remark,omitempty"`
	CreatedBy         *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	Base
}

func (OutboundOrder) TableName() string { return "outbound_orders" }

// ModuleTypeFromPath 将 API 路径转为存储类型
func ModuleTypeFromPath(path string) string {
	switch path {
	case "delivery-receipts":
		return "delivery_receipt"
	case "installations":
		return "installation"
	case "acceptances":
		return "acceptance"
	case "assets":
		return "asset"
	default:
		return path
	}
}

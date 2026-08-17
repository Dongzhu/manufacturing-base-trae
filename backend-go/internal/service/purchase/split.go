package purchase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var ErrSplitInvalid = errors.New("仅已审批或已收货的采购单可拆分")
var ErrSplitQty = errors.New("拆分量必须大于 0 且小于原行项目数量")

type SplitOrderInput struct {
	OrderID        model.ID
	TargetProjectID model.ID
	TargetBatchID  *model.ID
	Items          []SplitItemInput
	Remark         string
	UserID         model.ID
}

type SplitItemInput struct {
	ItemID   model.ID `json:"item_id"`
	Quantity float64   `json:"quantity"`
}

// SplitOrder 将采购单行项目拆分到另一项目，生成子采购关联单。
func (s *Service) SplitOrder(ctx context.Context, in SplitOrderInput) (*PurchaseOrderResponse, error) {
	parent, err := s.GetOrder(ctx, in.OrderID)
	if err != nil {
		return nil, err
	}
	if parent.Status != "approved" && parent.Status != "received" && parent.Status != "shipped" {
		return nil, ErrSplitInvalid
	}
	if len(in.Items) == 0 {
		return nil, errors.New("请指定要拆分的行项目")
	}

	resolved, err := scopepkg.Resolve(ctx, s.db, &in.TargetProjectID, in.TargetBatchID)
	if err != nil {
		return nil, err
	}

	childNo, err := s.generateOrderNo(ctx)
	if err != nil {
		return nil, err
	}

	itemMap := map[model.ID]model.PurchaseOrderItem{}
	for _, it := range parent.Items {
		itemMap[it.ID] = it
	}

	var childTotal float64
	childItems := make([]model.PurchaseOrderItem, 0, len(in.Items))
	for _, sp := range in.Items {
		src, ok := itemMap[sp.ItemID]
		if !ok {
			return nil, fmt.Errorf("行项目 %s 不存在", sp.ItemID)
		}
		if sp.Quantity <= 0 || sp.Quantity >= src.Quantity {
			return nil, ErrSplitQty
		}
		amount := sp.Quantity * src.UnitPrice
		childTotal += amount
		childItems = append(childItems, model.PurchaseOrderItem{
			ID:         model.NewUUID(),
			MaterialID: src.MaterialID,
			Quantity:   sp.Quantity,
			UnitPrice:  src.UnitPrice,
			Amount:     amount,
			LotNo:      src.LotNo,
		})
	}

	parentID := parent.ID
	child := model.PurchaseOrder{
		ID:              model.NewUUID(),
		ParentOrderID:   &parentID,
		PurchaseOrderNo: childNo,
		SupplierID:      parent.SupplierID,
		CorrelationID:   resolved.CorrelationID,
		ProjectID:       resolved.ProjectID,
		BatchID:         resolved.BatchID,
		Status:          parent.Status,
		OrderDate:       time.Now(),
		TotalAmount:     childTotal,
		Currency:        parent.Currency,
		Remark:          fmt.Sprintf("拆分子单（来源 %s）%s", parent.PurchaseOrderNo, in.Remark),
		CreatedBy:       &in.UserID,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&child).Error; err != nil {
			return err
		}
		for i := range childItems {
			childItems[i].OrderID = child.ID
			if err := tx.Create(&childItems[i]).Error; err != nil {
				return err
			}
		}
		for _, sp := range in.Items {
			src := itemMap[sp.ItemID]
			newQty := src.Quantity - sp.Quantity
			newAmt := newQty * src.UnitPrice
			if err := tx.Model(&model.PurchaseOrderItem{}).Where("id = ?", sp.ItemID).
				Updates(map[string]interface{}{"quantity": newQty, "amount": newAmt}).Error; err != nil {
				return err
			}
		}
		var parentTotal float64
		tx.Model(&model.PurchaseOrderItem{}).Where("order_id = ?", parent.ID).
			Select("COALESCE(SUM(amount),0)").Scan(&parentTotal)
		if err := tx.Model(&model.PurchaseOrder{}).Where("id = ?", parent.ID).
			Update("total_amount", parentTotal).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "PURCHASE_ORDER_SPLIT",
			AggregateType: "purchase_order",
			AggregateID:   child.ID,
			CorrelationID: &resolved.CorrelationID,
			UserID:        &in.UserID,
			EventData: map[string]interface{}{
				"parent_order_no": parent.PurchaseOrderNo,
				"child_order_no":  childNo,
				"target_project":  in.TargetProjectID.String(),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidatePurchaseCache(ctx)
	return s.GetOrder(ctx, child.ID)
}

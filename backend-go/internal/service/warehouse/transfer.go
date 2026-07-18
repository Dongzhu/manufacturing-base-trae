package warehouse

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	scopepkg "github.com/manufacturing-base/backend-go/internal/pkg/scope"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var ErrTransferSameProject = errors.New("调拨源项目与目标项目不能相同")

type TransferInput struct {
	FromProjectID model.ID
	ToProjectID   model.ID
	MaterialID    model.ID
	WarehouseID   model.ID
	Quantity      float64
	LotNo         string
	Remark        string
	UserID        model.ID
}

func (s *Service) Transfer(ctx context.Context, in TransferInput) (*model.TransferOrder, error) {
	if in.Quantity <= 0 {
		return nil, errors.New("调拨数量必须大于 0")
	}
	if in.FromProjectID == in.ToProjectID {
		return nil, ErrTransferSameProject
	}
	lotNo := in.LotNo
	if lotNo == "" {
		lotNo = "DEFAULT"
	}

	fromResolved, err := scopepkg.Resolve(ctx, s.db, &in.FromProjectID, nil)
	if err != nil {
		return nil, fmt.Errorf("源项目不存在: %w", err)
	}
	toResolved, err := scopepkg.Resolve(ctx, s.db, &in.ToProjectID, nil)
	if err != nil {
		return nil, fmt.Errorf("目标项目不存在: %w", err)
	}

	transferNo, err := docno.Sequential(ctx, s.db, "TF", &model.TransferOrder{}, "transfer_no")
	if err != nil {
		transferNo = fmt.Sprintf("TF%s%04d", time.Now().Format("20060102"), time.Now().Unix()%10000)
	}

	transfer := model.TransferOrder{
		ID:            model.NewUUID(),
		TransferNo:    transferNo,
		FromProjectID: in.FromProjectID,
		ToProjectID:   in.ToProjectID,
		MaterialID:    in.MaterialID,
		WarehouseID:   in.WarehouseID,
		Quantity:      in.Quantity,
		LotNo:         lotNo,
		Status:        "completed",
		Remark:        in.Remark,
		CreatedBy:     &in.UserID,
		CreatedAt:     time.Now(),
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		svc := &Service{db: tx, trace: s.trace, cache: nil}
		if _, err := svc.Issue(ctx, StockMovementInput{
			MaterialID:  in.MaterialID,
			WarehouseID: in.WarehouseID,
			LotNo:       lotNo,
			Quantity:    in.Quantity,
			SourceType:  "transfer_order",
			ReferenceNo: transferNo,
			ProjectID:   &in.FromProjectID,
			UserID:      in.UserID,
		}); err != nil {
			return fmt.Errorf("调拨出库失败: %w", err)
		}
		if _, err := svc.Receipt(ctx, StockMovementInput{
			MaterialID:  in.MaterialID,
			WarehouseID: in.WarehouseID,
			LotNo:       lotNo,
			Quantity:    in.Quantity,
			SourceType:  "transfer_order",
			ReferenceNo: transferNo,
			ProjectID:   &in.ToProjectID,
			UserID:      in.UserID,
		}); err != nil {
			return err
		}
		if err := tx.Create(&transfer).Error; err != nil {
			return err
		}
		return s.trace.Record(ctx, trace.RecordInput{
			EventType:     "INVENTORY_TRANSFER",
			AggregateType: "transfer_order",
			AggregateID:   transfer.ID,
			CorrelationID: &fromResolved.CorrelationID,
			UserID:        &in.UserID,
			EventData: map[string]interface{}{
				"transfer_no":     transferNo,
				"from_project_id": in.FromProjectID.String(),
				"to_project_id":   in.ToProjectID.String(),
				"quantity":        in.Quantity,
				"to_correlation":  toResolved.CorrelationID.String(),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	s.invalidateWarehouseCache(ctx)
	return &transfer, nil
}

func (s *Service) ListTransfers(ctx context.Context, projectID string) ([]model.TransferOrder, error) {
	dbq := s.db.WithContext(ctx).Model(&model.TransferOrder{}).
		Preload("Material").Preload("Warehouse")
	if projectID != "" {
		dbq = dbq.Where("from_project_id = ? OR to_project_id = ?", projectID, projectID)
	}
	var items []model.TransferOrder
	err := dbq.Order("created_at DESC").Limit(100).Find(&items).Error
	return items, err
}

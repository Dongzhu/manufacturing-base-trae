package scope

import (
	"context"
	"errors"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("项目或批次不存在")

// Resolved 创建业务单据时解析出的追溯上下文。
type Resolved struct {
	CorrelationID model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
}

func Resolve(ctx context.Context, db *gorm.DB, projectID, batchID *model.ID) (Resolved, error) {
	if batchID != nil && !batchID.IsEmpty() {
		var batch model.GoodsBatch
		if err := db.WithContext(ctx).First(&batch, "id = ?", *batchID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return Resolved{}, ErrNotFound
			}
			return Resolved{}, err
		}
		pid := batch.ProjectID
		bid := batch.ID
		return Resolved{
			CorrelationID: batch.CorrelationID,
			ProjectID:     &pid,
			BatchID:       &bid,
		}, nil
	}
	if projectID != nil && !projectID.IsEmpty() {
		var p model.Project
		if err := db.WithContext(ctx).First(&p, "id = ?", *projectID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return Resolved{}, ErrNotFound
			}
			return Resolved{}, err
		}
		pid := p.ID
		return Resolved{
			CorrelationID: p.RootCorrelationID,
			ProjectID:     &pid,
		}, nil
	}
	return Resolved{CorrelationID: model.NewUUID()}, nil
}

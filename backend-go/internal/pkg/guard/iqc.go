package guard

import (
	"context"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// ErrIQCBlocked 来料检验未通过，已阻断工序流转。
var ErrIQCBlocked = errors.New("该批次来料检验不合格，已阻断工序流转。请前往【质量检验】处理不合格品后重试，或联系质检员进行特采评估。")

// ErrIQCPending 来料检验尚未完成。
var ErrIQCPending = errors.New("来料检验尚未完成，无法进入生产制造环节。请前往【质量检验 → 检验记录】完成来料检验（IQC）后再创建生产工单。")

// CheckProductionAllowed 校验批次是否已通过 IQC，阻断不合格来料流入生产。
func CheckProductionAllowed(ctx context.Context, db *gorm.DB, batchID *model.ID) error {
	if batchID == nil || batchID.IsEmpty() {
		return nil
	}
	var batch model.GoodsBatch
	if err := db.WithContext(ctx).Select("flow_line_id", "current_stage").First(&batch, "id = ?", *batchID).Error; err != nil {
		return err
	}
	if batch.FlowLineID == "direct-ship" || batch.FlowLineID == "service-only" {
		return nil
	}

	var passCount, failCount int64
	dbq := db.WithContext(ctx).Model(&model.QualityInspection{}).
		Where("batch_id = ? AND inspection_type = ?", *batchID, "IQC")
	dbq.Where("result = ?", "pass").Count(&passCount)
	dbq2 := db.WithContext(ctx).Model(&model.QualityInspection{}).
		Where("batch_id = ? AND inspection_type = ? AND result = ?", *batchID, "IQC", "fail")
	dbq2.Count(&failCount)

	if passCount > 0 {
		return nil
	}
	if failCount > 0 {
		return ErrIQCBlocked
	}
	if batch.CurrentStage == "production" || batch.CurrentStage == "quality_incoming" ||
		batch.CurrentStage == "quality_final" || batch.CurrentStage == "outbound" || batch.CurrentStage == "shipping" {
		return nil
	}
	return ErrIQCPending
}

// FriendlyIQCError 返回带引导文案的错误信息。
func FriendlyIQCError(err error) string {
	if errors.Is(err, ErrIQCBlocked) {
		return err.Error()
	}
	if errors.Is(err, ErrIQCPending) {
		return err.Error()
	}
	return fmt.Sprintf("%v", err)
}

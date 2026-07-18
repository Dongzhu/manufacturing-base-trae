package quality

import (
	"context"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// WorkflowHook 质检提交后触发的跨模块联动（由 workflow 实现，避免循环依赖）
type WorkflowHook interface {
	OnInspectionPassed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error
	OnInspectionFailed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error
}

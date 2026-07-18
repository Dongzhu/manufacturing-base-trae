package scope

import (
	"context"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// ResolveLegacy 兼容仍使用 uuid.UUID 的调用方。
func ResolveLegacy(ctx context.Context, db *gorm.DB, projectID, batchID *uuid.UUID) (Resolved, error) {
	return Resolve(ctx, db, model.IDPtrFromUUID(projectID), model.IDPtrFromUUID(batchID))
}

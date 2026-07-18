package production

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrScopePasswordNotSet = errors.New("该作用域未设置操作密码")

// BOMScopePasswordService 作用域操作密码服务（二次防篡改）
// 按 BOM 作用域（project/batch/product）+ 实体ID 设置独立密码
type BOMScopePasswordService struct {
	db *gorm.DB
}

func NewBOMScopePasswordService(db *gorm.DB) *BOMScopePasswordService {
	return &BOMScopePasswordService{db: db}
}

// SetScopePassword 设置作用域操作密码（bcrypt 哈希存储）
func (s *BOMScopePasswordService) SetScopePassword(ctx context.Context, scope, scopeRefID, password, userID string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var existing model.BOMScopePassword
	err = s.db.WithContext(ctx).Where("scope = ? AND scope_ref_id = ?", scope, scopeRefID).First(&existing).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		record := model.BOMScopePassword{
			ID:           uuid.NewString(),
			Scope:        scope,
			ScopeRefID:   scopeRefID,
			PasswordHash: string(hash),
			SetBy:        userID,
			SetAt:        now,
			IsActive:     true,
		}
		return s.db.WithContext(ctx).Create(&record).Error
	}
	if err != nil {
		return err
	}

	existing.PasswordHash = string(hash)
	existing.UpdatedBy = &userID
	existing.UpdatedAt = &now
	existing.LastVerifiedAt = &now
	existing.LastVerifiedBy = &userID
	return s.db.WithContext(ctx).Save(&existing).Error
}

// VerifyScopePassword 校验作用域操作密码
func (s *BOMScopePasswordService) VerifyScopePassword(ctx context.Context, scope, scopeRefID, password string) error {
	var record model.BOMScopePassword
	err := s.db.WithContext(ctx).Where("scope = ? AND scope_ref_id = ? AND is_active = 1", scope, scopeRefID).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrScopePasswordNotSet
	}
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(record.PasswordHash), []byte(password)); err != nil {
		return errors.New("作用域操作密码错误")
	}

	now := time.Now()
	s.db.WithContext(ctx).Model(&model.BOMScopePassword{}).
		Where("id = ?", record.ID).
		Updates(map[string]interface{}{"last_verified_at": now, "last_verified_by": scopeRefID})
	return nil
}

// HasScopePassword 检查作用域是否已设置密码
func (s *BOMScopePasswordService) HasScopePassword(ctx context.Context, scope, scopeRefID string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.BOMScopePassword{}).
		Where("scope = ? AND scope_ref_id = ? AND is_active = 1", scope, scopeRefID).
		Count(&count).Error
	return count > 0, err
}

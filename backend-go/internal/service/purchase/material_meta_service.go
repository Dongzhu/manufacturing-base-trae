package purchase

import (
	"context"
	"errors"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// MaterialMetaService 物料元数据服务：分类、最近使用、收藏
type MaterialMetaService struct {
	db *gorm.DB
}

func NewMaterialMetaService(db *gorm.DB) *MaterialMetaService {
	return &MaterialMetaService{db: db}
}

// CategoryStat 分类统计
type CategoryStat struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// ListCategories 聚合物料分类
func (s *MaterialMetaService) ListCategories(ctx context.Context) ([]CategoryStat, error) {
	var stats []CategoryStat
	err := s.db.WithContext(ctx).
		Model(&model.Material{}).
		Select("category, COUNT(*) AS count").
		Where("category <> ''").
		Group("category").
		Order("count DESC").
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// RecordRecent 记录最近使用（去重 + 保留 20 条）
func (s *MaterialMetaService) RecordRecent(ctx context.Context, userID, materialID model.ID) error {
	if userID == "" || materialID == "" {
		return errors.New("user_id/material_id 不能为空")
	}
	// 1) 查找是否已有
	var existing model.MaterialRecent
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND material_id = ?", userID, materialID).
		First(&existing).Error
	if err == nil {
		// 已存在，更新 used_at
		existing.UsedAt = time.Now()
		return s.db.WithContext(ctx).Save(&existing).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	// 2) 新建
	r := &model.MaterialRecent{
		ID:         model.NewUUID(),
		UserID:     userID,
		MaterialID: materialID,
		UsedAt:     time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(r).Error; err != nil {
		return err
	}
	// 3) 保留最近 20 条，超出删除
	var count int64
	s.db.WithContext(ctx).Model(&model.MaterialRecent{}).Where("user_id = ?", userID).Count(&count)
	if count > 20 {
		// 删除最旧的 N 条
		var olds []model.MaterialRecent
		s.db.WithContext(ctx).
			Where("user_id = ?", userID).
			Order("used_at ASC").
			Limit(int(count) - 20).
			Find(&olds)
		if len(olds) > 0 {
			ids := make([]model.ID, 0, len(olds))
			for _, o := range olds {
				ids = append(ids, o.ID)
			}
			s.db.WithContext(ctx).Where("id IN ?", ids).Delete(&model.MaterialRecent{})
		}
	}
	return nil
}

// ListRecent 列出用户最近使用物料（联表返回完整 Material）
func (s *MaterialMetaService) ListRecent(ctx context.Context, userID model.ID, limit int) ([]model.Material, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var mats []model.Material
	err := s.db.WithContext(ctx).
		Table("materials m").
		Select("m.*").
		Joins("INNER JOIN material_recents r ON r.material_id = m.id").
		Where("r.user_id = ?", userID).
		Order("r.used_at DESC").
		Limit(limit).
		Scan(&mats).Error
	if err != nil {
		return nil, err
	}
	return mats, nil
}

// AddFavorite 添加收藏
func (s *MaterialMetaService) AddFavorite(ctx context.Context, userID, materialID model.ID) error {
	if userID == "" || materialID == "" {
		return errors.New("user_id/material_id 不能为空")
	}
	// 检查是否已存在
	var existing model.MaterialFavorite
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND material_id = ?", userID, materialID).
		First(&existing).Error
	if err == nil {
		return nil // 已收藏
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	fav := &model.MaterialFavorite{
		ID:         model.NewUUID(),
		UserID:     userID,
		MaterialID: materialID,
	}
	return s.db.WithContext(ctx).Create(fav).Error
}

// RemoveFavorite 取消收藏
func (s *MaterialMetaService) RemoveFavorite(ctx context.Context, userID, materialID model.ID) error {
	return s.db.WithContext(ctx).
		Where("user_id = ? AND material_id = ?", userID, materialID).
		Delete(&model.MaterialFavorite{}).Error
}

// ListFavorites 列出用户收藏物料
func (s *MaterialMetaService) ListFavorites(ctx context.Context, userID model.ID) ([]model.Material, error) {
	var mats []model.Material
	err := s.db.WithContext(ctx).
		Table("materials m").
		Select("m.*").
		Joins("INNER JOIN material_favorites f ON f.material_id = m.id").
		Where("f.user_id = ?", userID).
		Order("f.created_at DESC").
		Scan(&mats).Error
	if err != nil {
		return nil, err
	}
	return mats, nil
}

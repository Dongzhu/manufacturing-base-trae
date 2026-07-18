package project

import (
	"context"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"gorm.io/gorm"
)

type RelationDetail struct {
	model.ProjectRelation
	TargetProject model.Project `json:"target_project"`
}

func (s *Service) ListProjectRelations(ctx context.Context, projectID model.ID) ([]RelationDetail, error) {
	var rels []model.ProjectRelation
	if err := s.db.WithContext(ctx).
		Where("source_project_id = ?", projectID).
		Order("created_at DESC").
		Find(&rels).Error; err != nil {
		return nil, err
	}
	if len(rels) == 0 {
		return nil, nil
	}
	targetIDs := make([]model.ID, 0, len(rels))
	for _, r := range rels {
		targetIDs = append(targetIDs, r.TargetProjectID)
	}
	var targets []model.Project
	if err := s.db.WithContext(ctx).Where("id IN ?", targetIDs).Find(&targets).Error; err != nil {
		return nil, err
	}
	targetMap := map[model.ID]model.Project{}
	for _, t := range targets {
		targetMap[t.ID] = t
	}
	out := make([]RelationDetail, 0, len(rels))
	for _, r := range rels {
		t, ok := targetMap[r.TargetProjectID]
		if !ok {
			continue
		}
		out = append(out, RelationDetail{ProjectRelation: r, TargetProject: t})
	}
	return out, nil
}

type AddRelationInput struct {
	TargetProjectID model.ID
	RelationType    string
	Remark          string
}

func (s *Service) AddProjectRelation(ctx context.Context, projectID model.ID, in AddRelationInput) (*RelationDetail, error) {
	if in.TargetProjectID.IsEmpty() {
		return nil, ErrInvalidInput
	}
	if projectID == in.TargetProjectID {
		return nil, fmt.Errorf("%w: 不能关联自身", ErrInvalidInput)
	}
	relType := in.RelationType
	if relType == "" {
		relType = "related"
	}
	var source, target model.Project
	if err := s.db.WithContext(ctx).First(&source, "id = ?", projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := s.db.WithContext(ctx).First(&target, "id = ?", in.TargetProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var dup int64
	if err := s.db.WithContext(ctx).Model(&model.ProjectRelation{}).
		Where("source_project_id = ? AND target_project_id = ? AND relation_type = ?",
			projectID, in.TargetProjectID, relType).
		Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, fmt.Errorf("%w: 关联关系已存在", ErrConflict)
	}
	rel := model.ProjectRelation{
		ID:              model.NewID(idgen.GenerateByModule("project_relation")),
		SourceProjectID: projectID,
		TargetProjectID: in.TargetProjectID,
		RelationType:    relType,
		Remark:          in.Remark,
	}
	if err := s.db.WithContext(ctx).Create(&rel).Error; err != nil {
		return nil, err
	}
	s.invalidateProjectCache(ctx)
	return &RelationDetail{ProjectRelation: rel, TargetProject: target}, nil
}

func (s *Service) DeleteProjectRelation(ctx context.Context, projectID, relID model.ID) error {
	res := s.db.WithContext(ctx).
		Where("id = ? AND source_project_id = ?", relID, projectID).
		Delete(&model.ProjectRelation{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidateProjectCache(ctx)
	return nil
}

func (s *Service) validateParentProject(ctx context.Context, projectID, parentID model.ID) error {
	if parentID.IsEmpty() {
		return nil
	}
	if projectID == parentID {
		return fmt.Errorf("%w: 不能将自身设为父项目", ErrInvalidInput)
	}
	var parent model.Project
	if err := s.db.WithContext(ctx).First(&parent, "id = ?", parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	current := parentID
	for i := 0; i < 32; i++ {
		if current == projectID {
			return fmt.Errorf("%w: 父项目设置将产生循环引用", ErrInvalidInput)
		}
		var p model.Project
		if err := s.db.WithContext(ctx).Select("id", "parent_project_id").First(&p, "id = ?", current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				break
			}
			return err
		}
		if p.ParentProjectID == nil {
			break
		}
		current = *p.ParentProjectID
	}
	return nil
}

func (s *Service) loadParentProject(ctx context.Context, parentID *model.ID) (*model.Project, error) {
	if parentID == nil {
		return nil, nil
	}
	var p model.Project
	if err := s.db.WithContext(ctx).First(&p, "id = ?", *parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (s *Service) loadChildProjects(ctx context.Context, projectID model.ID) ([]model.Project, error) {
	var children []model.Project
	if err := s.db.WithContext(ctx).
		Where("parent_project_id = ?", projectID).
		Order("code ASC").
		Find(&children).Error; err != nil {
		return nil, err
	}
	return children, nil
}

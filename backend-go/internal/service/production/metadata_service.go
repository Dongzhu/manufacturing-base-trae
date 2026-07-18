// Package production 提供 BOM Studio v4.3 元数据（subsystem / process-route）独立 CRUD 服务
package production

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// =============================================================================
// v4.3 BOM 元数据服务（子系统 / 工序 独立 CRUD）
// =============================================================================

// MetadataService 元数据服务（不绑定 BOM 的子系统/工艺库）
type MetadataService struct {
	db *gorm.DB
}

// NewMetadataService 构造函数
func NewMetadataService(db *gorm.DB) *MetadataService {
	return &MetadataService{db: db}
}

// --------------------------------------------------------------------
// 子系统（Subsystem）
// --------------------------------------------------------------------

// SubsystemCreateInput 创建子系统入参
type SubsystemCreateInput struct {
	BOMID     *string // 可选：直接挂到某个 BOM（空字符串/空 = 独立库）
	Code      string
	Name      string
	SortOrder int
	Remark    string
}

// SubsystemUpdateInput 更新子系统入参
type SubsystemUpdateInput struct {
	Code      *string
	Name      *string
	SortOrder *int
	Remark    *string
}

// ListSubsystems 列出子系统（可按 bom_id 过滤）
func (s *MetadataService) ListSubsystems(ctx context.Context, bomID *string) ([]model.BOMSubsystem, error) {
	var subs []model.BOMSubsystem
	q := s.db.WithContext(ctx).Model(&model.BOMSubsystem{}).Order("sort_order ASC, code ASC")
	if bomID != nil && *bomID != "" {
		q = q.Where("bom_id = ?", *bomID)
	}
	if err := q.Find(&subs).Error; err != nil {
		return nil, err
	}
	return subs, nil
}

// GetSubsystem 按 ID 获取
func (s *MetadataService) GetSubsystem(ctx context.Context, id string) (*model.BOMSubsystem, error) {
	var sub model.BOMSubsystem
	if err := s.db.WithContext(ctx).First(&sub, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sub, nil
}

// CreateSubsystem 创建子系统
func (s *MetadataService) CreateSubsystem(ctx context.Context, in SubsystemCreateInput) (*model.BOMSubsystem, error) {
	if strings.TrimSpace(in.Code) == "" {
		return nil, fmt.Errorf("subsystem code is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("subsystem name is required")
	}
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))

	// 唯一性检查（同一 BOM 内 code 唯一）
	q := s.db.WithContext(ctx).Model(&model.BOMSubsystem{}).Where("code = ?", in.Code)
	if in.BOMID != nil && *in.BOMID != "" {
		q = q.Where("bom_id = ?", *in.BOMID)
	}
	var existing model.BOMSubsystem
	if err := q.First(&existing).Error; err == nil {
		return nil, fmt.Errorf("subsystem code %q already exists in this BOM", in.Code)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	sub := model.BOMSubsystem{
		ID:        model.ID(uuid.NewString()),
		Code:      in.Code,
		Name:      in.Name,
		SortOrder: in.SortOrder,
		Remark:    in.Remark,
	}
	if in.BOMID != nil && *in.BOMID != "" {
		sub.BOMID = model.ID(*in.BOMID)
	} else {
		// 独立库子系统：用零值占位 BOMID（NULL 不允许，先用 'LIB' 占位）
		// 注：实际项目中可拆分为 bom_subsystem_templates 表
		sub.BOMID = model.ID("LIB")
	}
	if err := s.db.WithContext(ctx).Create(&sub).Error; err != nil {
		return nil, err
	}
	return &sub, nil
}

// UpdateSubsystem 更新子系统
func (s *MetadataService) UpdateSubsystem(ctx context.Context, id string, in SubsystemUpdateInput) (*model.BOMSubsystem, error) {
	var sub model.BOMSubsystem
	if err := s.db.WithContext(ctx).First(&sub, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	updates := map[string]interface{}{}
	if in.Code != nil {
		c := strings.ToUpper(strings.TrimSpace(*in.Code))
		if c == "" {
			return nil, fmt.Errorf("code cannot be empty")
		}
		updates["code"] = c
	}
	if in.Name != nil {
		updates["name"] = *in.Name
	}
	if in.SortOrder != nil {
		updates["sort_order"] = *in.SortOrder
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if len(updates) == 0 {
		return &sub, nil
	}
	updates["lock_version"] = sub.LockVersion + 1
	if err := s.db.WithContext(ctx).Model(&sub).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &sub, nil
}

// DeleteSubsystem 删除子系统（若有 BOM 引用则返回错误）
func (s *MetadataService) DeleteSubsystem(ctx context.Context, id string) error {
	// 1. 检查 bom_items 是否引用
	var refCount int64
	if err := s.db.WithContext(ctx).Model(&model.BOMItem{}).Where("subsystem_id = ?", id).Count(&refCount).Error; err != nil {
		return err
	}
	if refCount > 0 {
		return fmt.Errorf("cannot delete: subsystem is referenced by %d BOM item(s)", refCount)
	}
	// 2. 删除自身
	res := s.db.WithContext(ctx).Delete(&model.BOMSubsystem{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// --------------------------------------------------------------------
// 工艺路线（ProcessRoute）
// --------------------------------------------------------------------

// ProcessRouteInput 创建/更新工序入参
type ProcessRouteInput struct {
	Code         string
	Name         string
	ParentCode   string
	SortOrder    int
	Workstation  string
	SetupMinutes float64
	RunMinutes   float64
	Description  string
}

// ProcessRouteNode 树形结构（parent_code 关联）
type ProcessRouteNode struct {
	model.BOMProcessRoute
	Children []ProcessRouteNode `json:"children"`
}

// ListProcessRoutes 列出工序（默认按 sort_order 排序）
func (s *MetadataService) ListProcessRoutes(ctx context.Context) ([]model.BOMProcessRoute, error) {
	var routes []model.BOMProcessRoute
	if err := s.db.WithContext(ctx).Order("sort_order ASC, code ASC").Find(&routes).Error; err != nil {
		return nil, err
	}
	return routes, nil
}

// ListProcessRoutesTree 列出工序并组装为树形
func (s *MetadataService) ListProcessRoutesTree(ctx context.Context) ([]ProcessRouteNode, error) {
	all, err := s.ListProcessRoutes(ctx)
	if err != nil {
		return nil, err
	}
	// 索引 + 构建
	idx := make(map[string]*ProcessRouteNode, len(all))
	for i := range all {
		idx[all[i].Code] = &ProcessRouteNode{BOMProcessRoute: all[i], Children: []ProcessRouteNode{}}
	}
	roots := make([]*ProcessRouteNode, 0)
	for i := range all {
		node := idx[all[i].Code]
		if all[i].ParentCode == "" {
			roots = append(roots, node)
		} else if parent, ok := idx[all[i].ParentCode]; ok {
			parent.Children = append(parent.Children, *node)
		} else {
			// parent 找不到也作为根
			roots = append(roots, node)
		}
	}
	// 最后一次性拷贝出根节点（此时 Children 已被填充）
	out := make([]ProcessRouteNode, 0, len(roots))
	for _, r := range roots {
		out = append(out, *r)
	}
	return out, nil
}

// GetProcessRoute 按 ID 获取
func (s *MetadataService) GetProcessRoute(ctx context.Context, id string) (*model.BOMProcessRoute, error) {
	var pr model.BOMProcessRoute
	if err := s.db.WithContext(ctx).First(&pr, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &pr, nil
}

// CreateProcessRoute 创建工序
func (s *MetadataService) CreateProcessRoute(ctx context.Context, in ProcessRouteInput) (*model.BOMProcessRoute, error) {
	if strings.TrimSpace(in.Code) == "" {
		return nil, fmt.Errorf("process route code is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("process route name is required")
	}
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.ParentCode = strings.ToUpper(strings.TrimSpace(in.ParentCode))

	// 唯一性
	var existing model.BOMProcessRoute
	if err := s.db.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error; err == nil {
		return nil, fmt.Errorf("process route code %q already exists", in.Code)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	pr := model.BOMProcessRoute{
		ID:           model.ID(uuid.NewString()),
		Code:         in.Code,
		Name:         in.Name,
		ParentCode:   in.ParentCode,
		SortOrder:    in.SortOrder,
		Workstation:  in.Workstation,
		SetupMinutes: in.SetupMinutes,
		RunMinutes:   in.RunMinutes,
		Description:  in.Description,
	}
	if err := s.db.WithContext(ctx).Create(&pr).Error; err != nil {
		return nil, err
	}
	return &pr, nil
}

// UpdateProcessRoute 更新工序
func (s *MetadataService) UpdateProcessRoute(ctx context.Context, id string, in ProcessRouteInput) (*model.BOMProcessRoute, error) {
	var pr model.BOMProcessRoute
	if err := s.db.WithContext(ctx).First(&pr, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if in.Code != "" {
		pr.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	}
	if in.Name != "" {
		pr.Name = in.Name
	}
	pr.ParentCode = strings.ToUpper(strings.TrimSpace(in.ParentCode))
	pr.SortOrder = in.SortOrder
	pr.Workstation = in.Workstation
	pr.SetupMinutes = in.SetupMinutes
	pr.RunMinutes = in.RunMinutes
	pr.Description = in.Description
	pr.LockVersion = pr.LockVersion + 1
	if err := s.db.WithContext(ctx).Save(&pr).Error; err != nil {
		return nil, err
	}
	return &pr, nil
}

// DeleteProcessRoute 删除工序（若有子工序则阻止）
func (s *MetadataService) DeleteProcessRoute(ctx context.Context, id string) error {
	var pr model.BOMProcessRoute
	if err := s.db.WithContext(ctx).First(&pr, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	// 检查子工序
	var childCount int64
	if err := s.db.WithContext(ctx).Model(&model.BOMProcessRoute{}).Where("parent_code = ?", pr.Code).Count(&childCount).Error; err != nil {
		return err
	}
	if childCount > 0 {
		return fmt.Errorf("cannot delete: process route has %d child process(es)", childCount)
	}
	res := s.db.WithContext(ctx).Delete(&model.BOMProcessRoute{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

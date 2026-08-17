package configservice

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
)

// ConfigService 配置服务 - 从数据库读取系统配置并缓存
type ConfigService struct {
	db     *gorm.DB
	cache  sync.Map // 内存缓存
	stopCh chan struct{}
	stopOnce sync.Once
}

var (
	configServiceInstance *ConfigService
	configServiceOnce     sync.Once
)

// GetConfigService 获取配置服务单例
func GetConfigService(db *gorm.DB) *ConfigService {
	configServiceOnce.Do(func() {
		configServiceInstance = &ConfigService{
			db:     db,
			stopCh: make(chan struct{}),
		}
		// 初始化时加载所有配置
		configServiceInstance.loadAllConfigs(context.Background())
	})
	return configServiceInstance
}

// loadAllConfigs 加载所有配置到缓存
func (s *ConfigService) loadAllConfigs(ctx context.Context) {
	s.loadNavigationMenus(ctx)
	s.loadFieldModules(ctx)
	s.loadProcessFlows(ctx)
	s.loadDashboardWidgets(ctx)
	s.loadStateMachineConfigs(ctx)
}

// ========== 导航菜单 ==========

// GetNavigationMenus 获取导航菜单树
func (s *ConfigService) GetNavigationMenus(ctx context.Context) ([]model.NavigationMenu, error) {
	// 先从缓存读取
	if cached, ok := s.cache.Load(cachekeys.NavMenus); ok {
		return cached.([]model.NavigationMenu), nil
	}

	// 从数据库读取
	menus, err := s.loadNavigationMenus(ctx)
	if err != nil {
		return nil, err
	}
	return menus, nil
}

func (s *ConfigService) loadNavigationMenus(ctx context.Context) ([]model.NavigationMenu, error) {
	var menus []model.NavigationMenu
	err := s.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("sort_order ASC").
		Find(&menus).Error
	if err != nil {
		return nil, fmt.Errorf("加载导航菜单失败: %w", err)
	}

	// 构建树形结构
	menuTree := s.buildMenuTree(menus, nil)
	s.cache.Store(cachekeys.NavMenus, menuTree)
	return menuTree, nil
}

func (s *ConfigService) buildMenuTree(menus []model.NavigationMenu, parentID *string) []model.NavigationMenu {
	var result []model.NavigationMenu
	for _, menu := range menus {
		var menuParentID string
		if menu.ParentID != nil {
			menuParentID = menu.ParentID.String()
		}

		var targetParentID string
		if parentID != nil {
			targetParentID = *parentID
		}

		if menuParentID == targetParentID {
			// 找到子菜单
			childParentID := menu.ID.String()
			menu.Children = s.buildMenuTree(menus, &childParentID)
			result = append(result, menu)
		}
	}
	return result
}

// ========== 字段模块 ==========

// GetFieldModules 获取所有字段模块配置
func (s *ConfigService) GetFieldModules(ctx context.Context) ([]model.FieldModule, error) {
	if cached, ok := s.cache.Load(cachekeys.FieldModules); ok {
		return cached.([]model.FieldModule), nil
	}

	var modules []model.FieldModule
	err := s.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("sort_order ASC").
		Find(&modules).Error
	if err != nil {
		return nil, fmt.Errorf("加载字段模块失败: %w", err)
	}

	s.cache.Store(cachekeys.FieldModules, modules)
	return modules, nil
}

// GetFieldModuleByKey 根据key获取字段模块
func (s *ConfigService) GetFieldModuleByKey(ctx context.Context, key string) (*model.FieldModule, error) {
	modules, err := s.GetFieldModules(ctx)
	if err != nil {
		return nil, err
	}

	for _, m := range modules {
		if m.ModuleKey == key {
			return &m, nil
		}
	}
	return nil, fmt.Errorf("字段模块 %s 不存在", key)
}

// ========== 实体能力 ==========

// GetEntityCapabilities 获取实体能力配置
func (s *ConfigService) GetEntityCapabilities(ctx context.Context, entityType string) ([]model.EntityCapability, error) {
	cacheKey := fmt.Sprintf("%s:%s", cachekeys.EntityCapabilities, entityType)
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.([]model.EntityCapability), nil
	}

	var capabilities []model.EntityCapability
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_active = ?", entityType, true).
		Order("sort_order ASC").
		Find(&capabilities).Error
	if err != nil {
		return nil, fmt.Errorf("加载实体能力失败: %w", err)
	}

	s.cache.Store(cacheKey, capabilities)
	return capabilities, nil
}

// ========== 实体链接 ==========

// GetEntityLinks 获取实体链接配置
func (s *ConfigService) GetEntityLinks(ctx context.Context, entityType string) ([]model.EntityLink, error) {
	cacheKey := fmt.Sprintf("%s:%s", cachekeys.EntityLinks, entityType)
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.([]model.EntityLink), nil
	}

	var links []model.EntityLink
	err := s.db.WithContext(ctx).
		Where("source_entity_type = ? AND is_active = ?", entityType, true).
		Order("display_order ASC").
		Find(&links).Error
	if err != nil {
		return nil, fmt.Errorf("加载实体链接失败: %w", err)
	}

	s.cache.Store(cacheKey, links)
	return links, nil
}

// ========== 流程配置 ==========

// GetProcessFlows 获取流程配置
func (s *ConfigService) GetProcessFlows(ctx context.Context) ([]model.ProcessFlow, error) {
	if cached, ok := s.cache.Load(cachekeys.ProcessFlows); ok {
		return cached.([]model.ProcessFlow), nil
	}

	var flows []model.ProcessFlow
	err := s.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("is_default DESC, created_at ASC").
		Find(&flows).Error
	if err != nil {
		return nil, fmt.Errorf("加载流程配置失败: %w", err)
	}

	s.cache.Store(cachekeys.ProcessFlows, flows)
	return flows, nil
}

// GetDefaultProcessFlow 获取默认流程
func (s *ConfigService) GetDefaultProcessFlow(ctx context.Context) (*model.ProcessFlow, error) {
	flows, err := s.GetProcessFlows(ctx)
	if err != nil {
		return nil, err
	}

	for _, f := range flows {
		if f.IsDefault {
			return &f, nil
		}
	}

	// 返回第一个
	if len(flows) > 0 {
		return &flows[0], nil
	}

	return nil, fmt.Errorf("没有可用的流程配置")
}

// ========== 显示标签 ==========

// GetDisplayLabels 获取显示标签配置
func (s *ConfigService) GetDisplayLabels(ctx context.Context, entityType string) ([]model.DisplayLabel, error) {
	cacheKey := fmt.Sprintf("%s:%s", cachekeys.DisplayLabels, entityType)
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.([]model.DisplayLabel), nil
	}

	var labels []model.DisplayLabel
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_active = ?", entityType, true).
		Order("display_order ASC").
		Find(&labels).Error
	if err != nil {
		return nil, fmt.Errorf("加载显示标签失败: %w", err)
	}

	s.cache.Store(cacheKey, labels)
	return labels, nil
}

// ========== 导入导出模板 ==========

// GetImportExportTemplates 获取导入导出模板
func (s *ConfigService) GetImportExportTemplates(ctx context.Context, entityType string) ([]model.ImportExportTemplate, error) {
	cacheKey := fmt.Sprintf("%s:%s", cachekeys.ImportExportTemplates, entityType)
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.([]model.ImportExportTemplate), nil
	}

	var templates []model.ImportExportTemplate
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_active = ?", entityType, true).
		Order("is_default DESC, created_at ASC").
		Find(&templates).Error
	if err != nil {
		return nil, fmt.Errorf("加载导入导出模板失败: %w", err)
	}

	s.cache.Store(cacheKey, templates)
	return templates, nil
}

// ========== 仪表盘组件 ==========

// GetDashboardWidgets 获取仪表盘组件配置
func (s *ConfigService) GetDashboardWidgets(ctx context.Context) ([]model.DashboardWidget, error) {
	if cached, ok := s.cache.Load(cachekeys.DashboardWidgets); ok {
		return cached.([]model.DashboardWidget), nil
	}

	var widgets []model.DashboardWidget
	err := s.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("sort_order ASC").
		Find(&widgets).Error
	if err != nil {
		return nil, fmt.Errorf("加载仪表盘组件失败: %w", err)
	}

	s.cache.Store(cachekeys.DashboardWidgets, widgets)
	return widgets, nil
}

// ========== 状态机配置 ==========

// GetStateMachineConfig 获取状态机配置
func (s *ConfigService) GetStateMachineConfig(ctx context.Context, entityType string) (*model.StateMachineConfig, error) {
	cacheKey := fmt.Sprintf("%s:%s", cachekeys.StateMachineConfigs, entityType)
	if cached, ok := s.cache.Load(cacheKey); ok {
		return cached.(*model.StateMachineConfig), nil
	}

	var config model.StateMachineConfig
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_active = ?", entityType, true).
		First(&config).Error
	if err != nil {
		return nil, fmt.Errorf("加载状态机配置失败: %w", err)
	}

	s.cache.Store(cacheKey, &config)
	return &config, nil
}

// CanTransition 检查状态转换是否允许
func (s *ConfigService) CanTransition(ctx context.Context, entityType, fromState, toState string) (bool, error) {
	config, err := s.GetStateMachineConfig(ctx, entityType)
	if err != nil {
		return false, err
	}

	var transitions map[string][]string
	if err := json.Unmarshal([]byte(config.Transitions), &transitions); err != nil {
		return false, fmt.Errorf("解析状态转换配置失败: %w", err)
	}

	allowedStates, ok := transitions[fromState]
	if !ok {
		return false, nil
	}

	for _, s := range allowedStates {
		if s == toState {
			return true, nil
		}
	}

	return false, nil
}

// ========== 缓存刷新 ==========

// RefreshCache 刷新所有缓存
func (s *ConfigService) RefreshCache(ctx context.Context) error {
	s.cache.Clear()
	s.loadAllConfigs(ctx)
	return nil
}

// RefreshNavigationMenus 刷新导航菜单缓存
func (s *ConfigService) RefreshNavigationMenus(ctx context.Context) error {
	s.cache.Delete(cachekeys.NavMenus)
	_, err := s.loadNavigationMenus(ctx)
	return err
}

// StartCacheRefresh 启动定时刷新缓存
func (s *ConfigService) StartCacheRefresh(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				s.RefreshCache(ctx)
				cancel()
			case <-s.stopCh:
				return
			}
		}
	}()
}

// Close 停止定时缓存刷新 goroutine，可安全调用多次
func (s *ConfigService) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

// ========== 各模块 loader（启动时预加载常用配置） ==========

func (s *ConfigService) loadFieldModules(ctx context.Context) {
	modules, err := s.GetFieldModules(ctx)
	if err != nil {
		return
	}
	_ = modules
}

func (s *ConfigService) loadEntityCapabilities(ctx context.Context) {
	// 按 entity_type 懒加载，启动时不预加载
	_ = ctx
}

func (s *ConfigService) loadEntityLinks(ctx context.Context) {
	// 按 entity_type 懒加载，启动时不预加载
	_ = ctx
}

func (s *ConfigService) loadProcessFlows(ctx context.Context) {
	flows, err := s.GetProcessFlows(ctx)
	if err != nil {
		return
	}
	_ = flows
}

func (s *ConfigService) loadDisplayLabels(ctx context.Context) {
	// 按 entity_type 懒加载
	_ = ctx
}

func (s *ConfigService) loadImportExportTemplates(ctx context.Context) {
	// 按 entity_type 懒加载
	_ = ctx
}

func (s *ConfigService) loadDashboardWidgets(ctx context.Context) {
	widgets, err := s.GetDashboardWidgets(ctx)
	if err != nil {
		return
	}
	_ = widgets
}

func (s *ConfigService) loadStateMachineConfigs(ctx context.Context) {
	entityTypes := []string{"purchase_order", "production_order", "sales_order", "shipment", "contract"}
	for _, et := range entityTypes {
		if _, err := s.GetStateMachineConfig(ctx, et); err != nil {
			continue
		}
	}
}

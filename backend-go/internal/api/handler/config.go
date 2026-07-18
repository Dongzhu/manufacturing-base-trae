package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	configservice "github.com/manufacturing-base/backend-go/internal/service/config"
)

type ConfigHandler struct {
	configService *configservice.ConfigService
}

func NewConfigHandler(cs *configservice.ConfigService) *ConfigHandler {
	return &ConfigHandler{configService: cs}
}

func (h *ConfigHandler) GetNavigationMenus(c *gin.Context) {
	menus, err := h.configService.GetNavigationMenus(c.Request.Context())
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, menus)
}

func (h *ConfigHandler) GetFieldModules(c *gin.Context) {
	modules, err := h.configService.GetFieldModules(c.Request.Context())
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, modules)
}

func (h *ConfigHandler) GetEntityCapabilities(c *gin.Context) {
	entityType := c.Query("entity_type")
	if entityType == "" {
		response.Error(c, 400, 400, "entity_type 参数必填")
		return
	}
	caps, err := h.configService.GetEntityCapabilities(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, caps)
}

func (h *ConfigHandler) GetEntityLinks(c *gin.Context) {
	entityType := c.Query("entity_type")
	if entityType == "" {
		response.Error(c, 400, 400, "entity_type 参数必填")
		return
	}
	links, err := h.configService.GetEntityLinks(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, links)
}

func (h *ConfigHandler) GetProcessFlows(c *gin.Context) {
	flows, err := h.configService.GetProcessFlows(c.Request.Context())
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, flows)
}

func (h *ConfigHandler) GetDisplayLabels(c *gin.Context) {
	entityType := c.Query("entity_type")
	if entityType == "" {
		response.Error(c, 400, 400, "entity_type 参数必填")
		return
	}
	labels, err := h.configService.GetDisplayLabels(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, labels)
}

func (h *ConfigHandler) GetImportExportTemplates(c *gin.Context) {
	entityType := c.Query("entity_type")
	if entityType == "" {
		response.Error(c, 400, 400, "entity_type 参数必填")
		return
	}
	templates, err := h.configService.GetImportExportTemplates(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, templates)
}

func (h *ConfigHandler) GetDashboardWidgets(c *gin.Context) {
	widgets, err := h.configService.GetDashboardWidgets(c.Request.Context())
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, widgets)
}

func (h *ConfigHandler) GetStateMachineConfig(c *gin.Context) {
	entityType := c.Query("entity_type")
	if entityType == "" {
		response.Error(c, 400, 400, "entity_type 参数必填")
		return
	}
	smConfig, err := h.configService.GetStateMachineConfig(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, smConfig)
}

func (h *ConfigHandler) RefreshConfigCache(c *gin.Context) {
	err := h.configService.RefreshCache(c.Request.Context())
	if err != nil {
		response.Error(c, 500, 500, err.Error())
		return
	}
	response.OK(c, map[string]string{"message": "配置缓存已刷新"})
}

func (h *ConfigHandler) GetAllConfigs(c *gin.Context) {
	ctx := c.Request.Context()
	result := make(map[string]interface{})

	menus, _ := h.configService.GetNavigationMenus(ctx)
	result["navigation"] = menus

	modules, _ := h.configService.GetFieldModules(ctx)
	result["fieldModules"] = modules

	flows, _ := h.configService.GetProcessFlows(ctx)
	result["processFlows"] = flows

	widgets, _ := h.configService.GetDashboardWidgets(ctx)
	result["dashboardWidgets"] = widgets

	entityTypes := []string{
		"purchase_order", "production_order", "sales_order",
		"project", "contract", "shipment", "quality_inspection",
	}

	capabilities := make(map[string]interface{})
	links := make(map[string]interface{})
	labels := make(map[string]interface{})
	stateMachines := make(map[string]interface{})

	for _, et := range entityTypes {
		caps, _ := h.configService.GetEntityCapabilities(ctx, et)
		capabilities[et] = caps

		lnks, _ := h.configService.GetEntityLinks(ctx, et)
		links[et] = lnks

		lbls, _ := h.configService.GetDisplayLabels(ctx, et)
		labels[et] = lbls

		sm, _ := h.configService.GetStateMachineConfig(ctx, et)
		stateMachines[et] = sm
	}

	result["capabilities"] = capabilities
	result["links"] = links
	result["labels"] = labels
	result["stateMachines"] = stateMachines
	response.OK(c, result)
}

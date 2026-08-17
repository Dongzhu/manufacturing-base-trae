package router

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/handler"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/ratelimit"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"github.com/manufacturing-base/backend-go/internal/pkg/sandbox"
	"github.com/manufacturing-base/backend-go/internal/pkg/stateguard"
	"go.uber.org/zap"
	approvalsvc "github.com/manufacturing-base/backend-go/internal/service/approval"
	auditlogsvc "github.com/manufacturing-base/backend-go/internal/service/auditlog"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
	"github.com/manufacturing-base/backend-go/internal/service/bom_visual"
	bomguardsvc "github.com/manufacturing-base/backend-go/internal/service/bomguard"
	configsvc "github.com/manufacturing-base/backend-go/internal/service/config"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
	contractextsvc "github.com/manufacturing-base/backend-go/internal/service/contractextension"
	dashboardsvc "github.com/manufacturing-base/backend-go/internal/service/dashboard"
	dataintegritysvc "github.com/manufacturing-base/backend-go/internal/service/dataintegrity"
	dataiosvc "github.com/manufacturing-base/backend-go/internal/service/dataio"
	docsvc "github.com/manufacturing-base/backend-go/internal/service/document"
	eqsvc "github.com/manufacturing-base/backend-go/internal/service/equipment"
	fieldsvc "github.com/manufacturing-base/backend-go/internal/service/field"
	finsvc "github.com/manufacturing-base/backend-go/internal/service/finance"
	invoicedesignsvc "github.com/manufacturing-base/backend-go/internal/service/invoicedesign"
	linkagesvc "github.com/manufacturing-base/backend-go/internal/service/linkage"
	logsvc "github.com/manufacturing-base/backend-go/internal/service/logistics"
	modelsrc "github.com/manufacturing-base/backend-go/internal/service/model_source"
	ocrsvc "github.com/manufacturing-base/backend-go/internal/service/ocr"
	procsvc "github.com/manufacturing-base/backend-go/internal/service/process"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	projsvc "github.com/manufacturing-base/backend-go/internal/service/project"
	purchsvc "github.com/manufacturing-base/backend-go/internal/service/purchase"
	qualsvc "github.com/manufacturing-base/backend-go/internal/service/quality"
	refsvc "github.com/manufacturing-base/backend-go/internal/service/references"
	reportsvc "github.com/manufacturing-base/backend-go/internal/service/report"
	searchsvc "github.com/manufacturing-base/backend-go/internal/service/search"
	settingssvc "github.com/manufacturing-base/backend-go/internal/service/settings"
	sigsvc "github.com/manufacturing-base/backend-go/internal/service/signature"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
	tracesvc "github.com/manufacturing-base/backend-go/internal/service/trace"
	whsvc "github.com/manufacturing-base/backend-go/internal/service/warehouse"
	wmsmessvc "github.com/manufacturing-base/backend-go/internal/service/wmsmes"
	"github.com/manufacturing-base/backend-go/internal/service/workflow"
	"gorm.io/gorm"
)

type Deps struct {
	Config config.Config
	DB     *gorm.DB
	Cache  *cache.Cache
	Logger *zap.Logger // optional; if nil, defaults to zap.NewNop()
}

// shutdownHooks 存储需要在服务关闭时执行的清理函数（如停止 goroutine）
var shutdownHooks []func()

// Shutdown 执行所有已注册的清理钩子，停止后台 goroutine 防止泄漏
func Shutdown() {
	for _, hook := range shutdownHooks {
		hook()
	}
	shutdownHooks = nil
}

// isDebugRoutesEnabled 安全检查：调试路由仅在完全受控的开发环境启用
// 必须同时满足以下条件：
// 1. GIN_MODE=debug（非生产模式）
// 2. ENABLE_DEBUG_ROUTES=1（显式启用）
// 3. 不在生产构建中（通过 GIN_MODE 检测）
func isDebugRoutesEnabled() bool {
	// 生产模式严格禁用
	if gin.Mode() == gin.ReleaseMode {
		return false
	}
	// 必须显式启用
	if os.Getenv("ENABLE_DEBUG_ROUTES") != "1" {
		return false
	}
	// 额外的安全检查：确保不是通过环境变量注入的恶意构建
	ginMode := strings.ToLower(os.Getenv("GIN_MODE"))
	if ginMode != "debug" && ginMode != "development" && ginMode != "test" {
		return false
	}
	return true
}

func New(deps Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	r := gin.New()

	// 创建速率限制器并保存引用，以便 Shutdown 时停止其后台 goroutine
	rateLimiter := middleware.NewRateLimiter(deps.Config.RateLimitMax, deps.Config.RateLimitWindow)
	shutdownHooks = append(shutdownHooks, func() { rateLimiter.Stop() })

	// 创建登录专用限速器（防暴力破解）
	loginRateLimiter := ratelimit.NewLoginRateLimiter()

	r.Use(gin.Recovery(), middleware.CORS(), middleware.CSRFProtection(), middleware.Trace(), middleware.SecurityHeaders(), middleware.InputValidation(), middleware.Timeout(nil), rateLimiter.Handler())

	expire, _ := time.ParseDuration(deps.Config.JWTExpire)
	if expire == 0 {
		expire = 24 * time.Hour
	}
	jwt := jwtmgr.NewManager(deps.Config.JWTSecret, expire)
	
	// 初始化JWT吊销存储（支持Redis或内存）
	var revocationStore jwtmgr.RevocationStore
	if deps.Config.RedisAddr != "" {
		store, err := jwtmgr.NewRedisRevocationStore(deps.Config.RedisAddr, deps.Config.RedisPassword)
		if err != nil {
			deps.Logger.Warn("JWT revocation: Redis connection failed, falling back to in-memory store")
			revocationStore = jwtmgr.NewInMemoryRevocationStore()
		} else {
			revocationStore = store
			deps.Logger.Info("JWT revocation: using Redis storage")
		}
	} else {
		revocationStore = jwtmgr.NewInMemoryRevocationStore()
		deps.Logger.Info("JWT revocation: using in-memory storage (single instance mode)")
	}
	jwt.SetRevocationStore(revocationStore)
	traceSvc := tracesvc.NewService(deps.DB)
	storageSvc, err := storagesvc.NewService(deps.Config)
	if err != nil {
		storageSvc = storagesvc.NewLocalOnlyService(deps.Config.StoragePath)
	}
	docSvc := docsvc.NewService(deps.DB, storageSvc)
	tmplSvc := tmplsvc.NewService(deps.DB)
	appCache := deps.Cache
	if appCache == nil {
		appCache = cache.New(deps.Config.RedisAddr, deps.Config.RedisPassword)
	}
	// 模型库来源适配器工厂 + 本地默认实现
	modelSourceFactory := modelsrc.Default()
	modelSourceFactory.MustRegister(modelsrc.NewLocalAdapter("./storage/model_library"))
	projSvc := projsvc.NewService(deps.DB, traceSvc, appCache)
	qualSvc := qualsvc.NewService(deps.DB, traceSvc, appCache)
	ocrSvc := ocrsvc.NewService(deps.Config.PythonOCRURL)
	settingsSvc := settingssvc.NewService(deps.DB)
	sigSvc := sigsvc.NewService(deps.DB)
	reportSvc := reportsvc.NewService(deps.DB, qualSvc, tmplSvc, docSvc, ocrSvc, sigSvc, settingsSvc)
	whSvc := whsvc.NewService(deps.DB, traceSvc, appCache)
	wfSvc := workflow.NewService(deps.DB, whSvc, qualSvc, traceSvc, projSvc)
	qualSvc.SetWorkflow(wfSvc)
	dataioSvc := dataiosvc.NewService(deps.DB)

	authSvc := authsvc.NewService(deps.DB, jwt, loginRateLimiter)
	oauthSvc := authsvc.NewOAuthService(deps.DB, jwt)
	oauthH := handler.NewOAuthHandler(oauthSvc)
	approvalSvc := approvalsvc.NewService(deps.DB)
	contractSvc := contractsvc.NewService(deps.DB, traceSvc, appCache)
	// M5: 注入电子签署服务商适配器（自建 SM2 模拟实现，生产环境替换为 e签宝/法大大/CFCA）
	contractSvc.SetSignAdapter(contractsvc.NewSelfBuiltSignAdapter())
	// M6: 注入 OCR 服务（用于纸质合同扫描识别）
	contractSvc.SetOCRService(ocrSvc)
	purchSvc := purchsvc.NewService(deps.DB, traceSvc, wfSvc, appCache, approvalSvc)
	purchSvc.SetContractService(contractSvc)
	prodSvc := prodsvc.NewService(deps.DB, traceSvc, wfSvc, appCache, approvalSvc)
	// v4.3: 元数据服务（子系统/工序独立 CRUD）
	metadataSvc := prodsvc.NewMetadataService(deps.DB)
	handler.SetProductionMetadataService(metadataSvc)
	// v4.4: BOM 工时统计服务
	workHoursSvc := prodsvc.NewWorkHoursService(deps.DB)
	handler.SetProductionWorkHoursService(workHoursSvc)

	// v3.2 BOM 数据安全编辑与数据保护机制 (2026-07-09)
	bomguardCfg := bomguardsvc.LoadConfig()
	bomguardsvc.SetEnvLookup(os.LookupEnv)
	bomSandboxCli := sandbox.Default()
	if err := bomSandboxCli.Init(deps.DB); err != nil {
		// 不阻塞启动,只在调用 guard 端点时再报
		deps.Logger.Warn("bomguard sandbox init", zap.Error(err))
	}
	bomAuditSvc := bomguardsvc.NewAuditLogService(deps.DB)
	bomRiskSvc := bomguardsvc.NewRiskService(deps.DB)
	_ = bomRiskSvc.LoadFromDB(context.Background())
	bomBackupSvc := bomguardsvc.NewBackupService(deps.DB, bomAuditSvc, bomguardCfg)
	bomSessionSvc := bomguardsvc.NewSessionService(deps.DB, bomAuditSvc, bomguardCfg)
	bomApprovalSvc := bomguardsvc.NewApprovalService(deps.DB, bomAuditSvc, bomRiskSvc, bomguardCfg)
	bomStagingSvc := bomguardsvc.NewStagingService(deps.DB, bomSandboxCli, bomAuditSvc)
	bomCommitSvc := bomguardsvc.NewCommitService(deps.DB, bomSessionSvc, bomBackupSvc, bomAuditSvc, bomApprovalSvc)
	bomRollbackSvc := bomguardsvc.NewRollbackService(deps.DB, bomSessionSvc, bomBackupSvc, bomAuditSvc)
	bomGuardHandler := handler.NewBOMGuardHandler(
		deps.DB, bomSessionSvc, bomBackupSvc, bomRiskSvc, bomApprovalSvc,
		bomStagingSvc, bomCommitSvc, bomRollbackSvc, bomAuditSvc, bomSandboxCli,
	)
	// v3.2 直接审批服务 + handler(轻量级审批通路,无需沙箱会话)
	bomDirectApprovalSvc := bomguardsvc.NewDirectApprovalService(deps.DB, bomApprovalSvc, bomAuditSvc)
	bomGuardDirectHandler := handler.NewBOMGuardDirectHandler(bomDirectApprovalSvc)
	// v3.2 BOM 写保护中间件:自动快照+审计,挂载到 sensitive 组(密码校验之后)
	bomWriteProtect := middleware.NewBOMWriteProtect(bomBackupSvc, bomAuditSvc, deps.DB)

	// 全系统审计日志中间件 + 服务 + handler(覆盖所有写操作)
	auditLogSvc := auditlogsvc.NewService(deps.DB)
	// 注册优雅关闭钩子: 服务关闭时排空异步审计队列, 避免日志丢失
	shutdownHooks = append(shutdownHooks, func() { auditLogSvc.Close() })
	auditLogMw := middleware.NewAuditLog(deps.DB, middleware.AuditLogConfig{
		SkippedPathPrefixes: []string{
			"/api/v1/bom-guard/operations/logs", // 自身审计日志读取不重复记录
			"/api/v1/audit-logs",                // 审计日志查询本身不记录
		},
	})
	// 通用数据快照服务(支持非 BOM 实体的操作前全表快照)
	snapshotSvc := auditlogsvc.NewSnapshotService(deps.DB, 7)
	auditLogH := handler.NewAuditLogHandlerWithSnapshot(auditLogSvc, snapshotSvc)
	_ = auditLogMw // 当前挂在 authed 组后启用
	logSvc := logsvc.NewService(deps.DB, traceSvc, wfSvc, appCache, approvalSvc)
	logSvc.SetContractService(contractSvc)
	finSvc := finsvc.NewService(deps.DB, traceSvc, appCache)
	finSvc.SetContractService(contractSvc)
	finSvc.SetOCRSpecService(ocrSvc)
	dashSvc := dashboardsvc.NewService(deps.DB, appCache)

	// 发票设计模块服务
	invoiceTemplateSvc := invoicedesignsvc.NewTemplateService(deps.DB, appCache)
	invoiceDesignSvc := invoicedesignsvc.NewDesignService(deps.DB, appCache, invoiceTemplateSvc)
	// 合同扩展模块服务
	contractTemplateSvc := contractextsvc.NewTemplateService(deps.DB, appCache, contractSvc)
	contractVersionSvc := contractextsvc.NewVersionService(deps.DB, appCache, contractSvc)
	contractClauseSvc := contractextsvc.NewClauseService(deps.DB, appCache, contractSvc)
	contractOriginalSvc := contractextsvc.NewOriginalService(deps.DB, appCache, contractSvc)
	// M7+: 注入 OCR 服务和存储后端，修复扩展模块 OCR 集成失败
	contractOriginalSvc.SetOCRService(ocrSvc)
	contractOriginalSvc.SetStorageBackend(storageSvc)
	contractFlowSvc := contractextsvc.NewApprovalFlowService(deps.DB, appCache, contractSvc)

	health := handler.NewHealthHandler(deps.DB, appCache)
	auth := handler.NewAuthHandler(authSvc)
	settings := handler.NewSettingsHandler(settingsSvc)
	dashboard := handler.NewDashboardHandler(dashSvc)
	purchase := handler.NewPurchaseHandler(purchSvc, reportSvc)
	production := handler.NewProductionHandler(prodSvc)
	production.SetDB(deps.DB)
	// P1.3-A: 注入可视化服务到 ProductionHandler（用于关系图/拆解图/seed）
	bomvisSvc := bomvisual.NewService(deps.DB)
	production.SetBOMVisualService(bomvisSvc)
	// BOM 安全管线 handler（沙箱/密码/备份/审核）
	bomSafetyHandler := handler.NewBOMSafetyHandler(
		prodSvc.GetSandbox(), prodSvc.GetBackup(),
		prodSvc.GetApprovalQueue(), prodSvc.GetScopePassword(),
	)
	quality := handler.NewQualityHandler(qualSvc, reportSvc)
	warehouse := handler.NewWarehouseHandler(whSvc)
	logistics := handler.NewLogisticsHandler(logSvc, reportSvc)
	salesOverview := handler.NewSalesOverviewHandler()
	finance := handler.NewFinanceHandler(finSvc)
	contracts := handler.NewContractHandler(contractSvc)
	// 发票设计模块处理器
	invoiceDesign := handler.NewInvoiceDesignHandler(invoiceTemplateSvc, invoiceDesignSvc)
	// 合同扩展模块处理器
	contractExt := handler.NewContractExtensionHandler(contractTemplateSvc, contractVersionSvc, contractClauseSvc, contractOriginalSvc, contractFlowSvc)
	traceability := handler.NewTraceabilityHandler(wfSvc, linkagesvc.NewService(deps.DB), traceSvc)
	dataio := handler.NewDataIOHandler(dataioSvc)

	files := handler.NewFilesHandler(docSvc, ocrSvc)
	modelAssetH := handler.NewModelAssetHandler(deps.DB, storageSvc, modelSourceFactory)
	bomItemModelH := handler.NewBOMItemModelHandler(deps.DB)

	// 模型格式转换处理器 (U3D/STEP/IGES → glTF/GLB)
	modelConvertH := handler.NewModelConvertHandler(&deps.Config, zap.NewNop())

	templates := handler.NewTemplateHandler(tmplSvc)
	capabilities := handler.NewCapabilityHandler()
	approvals := handler.NewApprovalHandler(approvalSvc)
	// 业务-模板绑定(深化)
	bindingSvc := tmplsvc.NewBindingService(deps.DB)
	entityTypeSvc := tmplsvc.NewEntityTypeService(deps.DB)
	dataLoader := tmplsvc.NewDataLoader(deps.DB)
	bindingRender := tmplsvc.NewBindingRender(deps.DB, bindingSvc, dataLoader, tmplSvc)
	bindings := handler.NewBindingHandler(bindingSvc, entityTypeSvc, bindingRender)
	projects := handler.NewProjectHandler(projSvc)
	fieldSvc := fieldsvc.NewService(deps.DB, projSvc, wfSvc, appCache)
	fieldSvc.SetContractService(contractSvc)
	field := handler.NewFieldHandler(fieldSvc, reportSvc)
	refs := handler.NewReferencesHandler(refsvc.NewService(deps.DB))

	batch := handler.NewBatchHandler(purchSvc, prodSvc, qualSvc, logSvc, finSvc, whSvc)
	recycle := handler.NewRecycleHandler(deps.DB)
	signature := handler.NewSignatureHandler(sigSvc)

	// 设备与工艺服务(覆盖率提升)
	equipmentSvc := eqsvc.NewService(deps.DB)
	equipmentH := handler.NewEquipmentHandler(equipmentSvc)
	processSvc := procsvc.NewService(deps.DB)
	processH := handler.NewProcessHandler(processSvc)

	// 全局聚合搜索服务
	searchSvc := searchsvc.NewService(deps.DB)
	search := handler.NewSearchHandler(searchSvc)

	// 数据完整性校验服务
	dataIntegritySvc := dataintegritysvc.NewService(deps.DB)
	dataIntegrity := handler.NewDataIntegrityHandler(dataIntegritySvc)

	// 配置服务 - 从数据库读取系统配置
	configService := configsvc.GetConfigService(deps.DB)
	shutdownHooks = append(shutdownHooks, func() { configService.Close() })
	configHandler := handler.NewConfigHandler(configService)
	stateGuard := stateguard.New(configService)
	purchSvc.SetStateGuard(stateGuard)
	prodSvc.SetStateGuard(stateGuard)
	logSvc.SetStateGuard(stateGuard)

	r.GET("/health", health.Get)
	handler.RegisterSwaggerRoutes(r)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", health.Get)
		// 调试路由：仅在开发构建时启用（需要同时设置 ENABLE_DEBUG_ROUTES=1 和 GIN_MODE=debug）
		// 生产环境自动禁用，无法通过环境变量绕过
		if isDebugRoutesEnabled() {
			dbg := handler.NewDebugHandler(deps.DB)
			v1.GET("/debug/user", dbg.CheckUser)
			v1.POST("/debug/login", dbg.TestLogin)
			v1.POST("/debug/password", dbg.TestPassword)
			// 高危：set-password 端点仅在完全受控的开发环境启用
			v1.POST("/debug/set-password", dbg.SetPassword)
		}
		v1.POST("/auth/login", auth.Login)
		v1.POST("/auth/refresh", auth.Refresh)

		authed := v1.Group("")
		authed.Use(middleware.Auth(jwt))
		// 全系统审计日志中间件: 拦截所有写操作(POST/PUT/PATCH/DELETE)
		// 记录到 audit_logs 表, 用于变更追踪与合规审计
		authed.Use(auditLogMw.Middleware())
		{
			authed.GET("/auth/me", auth.Me)
			authed.POST("/auth/logout", auth.Logout)
			authed.GET("/auth/users", auth.ListUsers)
			authed.GET("/auth/roles", auth.ListRoles)
			authed.PUT("/auth/roles/:id", middleware.RequirePermission(authSvc, "system:admin"), auth.UpdateRole)
			authed.DELETE("/auth/roles/:id", middleware.RequirePermission(authSvc, "system:admin"), auth.DeleteRole)
			authed.POST("/auth/users", middleware.RequirePermission(authSvc, "system:admin"), auth.CreateUser)
			authed.PUT("/auth/users/:id", middleware.RequirePermission(authSvc, "system:admin"), auth.UpdateUser)
			// v4.4 二层防篡改操作密码：设置/修改/验证/状态查询
			authed.PUT("/auth/operation-password", auth.SetOperationPassword)
			authed.POST("/auth/operation-password/verify", auth.VerifyOperationPassword)
			authed.GET("/auth/operation-password/status", auth.GetOperationPasswordStatus)
			authed.GET("/settings", settings.List)
			authed.PUT("/settings", middleware.RequirePermission(authSvc, "system:admin"), settings.UpdateBatch)

			// 配置API - 从数据库读取系统配置（导航菜单、字段模块、能力等）
			cfg := authed.Group("/config")
			{
				cfg.GET("/all", configHandler.GetAllConfigs)
				cfg.GET("/navigation", configHandler.GetNavigationMenus)
				cfg.GET("/field-modules", configHandler.GetFieldModules)
				cfg.GET("/capabilities", configHandler.GetEntityCapabilities)
				cfg.GET("/links", configHandler.GetEntityLinks)
				cfg.GET("/process-flows", configHandler.GetProcessFlows)
				cfg.GET("/labels", configHandler.GetDisplayLabels)
				cfg.GET("/templates", configHandler.GetImportExportTemplates)
				cfg.GET("/dashboard-widgets", configHandler.GetDashboardWidgets)
				cfg.GET("/state-machine", configHandler.GetStateMachineConfig)
				cfg.POST("/refresh", middleware.RequirePermission(authSvc, "system:admin"), configHandler.RefreshConfigCache)
			}

authed.GET("/dashboard/summary", dashboard.GetSummary)
	authed.GET("/traceability/graph", traceability.GetGraph)
	authed.GET("/traceability/links", traceability.GetLinks)
	authed.GET("/traceability/timeline", traceability.GetTimeline)
	authed.GET("/capabilities/entities", capabilities.ListEntities)
	authed.GET("/capabilities/entities/:key", capabilities.GetEntity)

	// =============== OAuth2.0 / SSO 单点登录 ===============
	oauth := v1.Group("/auth")
	{
		oauth.GET("/oauth/:code/authorize", oauthH.Authorize)
		oauth.GET("/oauth/:code/callback", oauthH.Callback)
		oauth.GET("/sso/:name/login", oauthH.SAMLAuthnRequest)
		oauth.POST("/sso/:name/acs", oauthH.SAMLAcs)
	}
	// 已登录 OAuth/SSO 管理
	authedOAuth := authed.Group("/auth/oauth")
	{
		authedOAuth.GET("/bindings", oauthH.ListMyBindings)
		authedOAuth.DELETE("/bindings/:code", oauthH.Unbind)
		authedOAuth.GET("/providers", oauthH.ListProviders)
		authedOAuth.GET("/providers/:code", oauthH.GetProvider)
		authedOAuth.POST("/providers", middleware.RequirePermission(authSvc, "system:admin"), oauthH.CreateProvider)
		authedOAuth.PUT("/providers/:id", middleware.RequirePermission(authSvc, "system:admin"), oauthH.UpdateProvider)
		authedOAuth.DELETE("/providers/:id", middleware.RequirePermission(authSvc, "system:admin"), oauthH.DeleteProvider)
		authedOAuth.GET("/sso-configs", oauthH.ListSSOConfigs)
		authedOAuth.POST("/sso-configs", middleware.RequirePermission(authSvc, "system:admin"), oauthH.CreateSSOConfig)
		authedOAuth.DELETE("/sso-configs/:id", middleware.RequirePermission(authSvc, "system:admin"), oauthH.DeleteSSOConfig)
	}

			// 全局聚合搜索（顶栏搜索框 / 跨业务搜索）
			//   GET /api/v1/search/global  - 分组返回 + 扁平 items（用于完整结果模态）
			//   GET /api/v1/search/quick   - 仅扁平 items（用于顶栏快搜下拉）
			authed.GET("/search/global", search.Global)
			authed.GET("/search/quick", search.Quick)

			// 数据完整性校验
			di := authed.Group("/data-integrity")
			di.Use(middleware.RequirePermission(authSvc, "system:admin"))
			{
				di.GET("/check-all", dataIntegrity.CheckAll)
				di.GET("/project-batch", dataIntegrity.CheckProjectBatch)
				di.GET("/production", dataIntegrity.CheckProduction)
				di.GET("/purchase", dataIntegrity.CheckPurchase)
				di.GET("/quality", dataIntegrity.CheckQuality)
				di.GET("/inventory", dataIntegrity.CheckInventory)
				di.GET("/trace", dataIntegrity.CheckTrace)
				di.GET("/orphans", dataIntegrity.CheckOrphans)
			}

			// 通用审计日志查询(system:admin 限定)
			auditGrp := authed.Group("/audit-logs")
			auditGrp.Use(middleware.RequirePermission(authSvc, "system:admin"))
			{
				auditGrp.GET("", auditLogH.List)
				auditGrp.GET("/stats", auditLogH.Stats)
				auditGrp.GET("/:id", auditLogH.Get)
				auditGrp.DELETE("/cleanup", auditLogH.Cleanup)
				// 通用数据快照: 操作前全表快照与回滚(system:admin 限定)
				auditGrp.POST("/snapshots", auditLogH.CreateSnapshot)
				auditGrp.GET("/snapshots", auditLogH.ListSnapshots)
				auditGrp.POST("/snapshots/:id/restore", auditLogH.RestoreSnapshot)
			}

			authed.GET("/approvals", approvals.ListByEntity)

			authed.GET("/data/entities", dataio.ListEntities)
			authed.GET("/data/export/:entity", dataio.Export)
			authed.GET("/data/export/:entity/template", dataio.DownloadTemplate)
			authed.POST("/data/import/:entity", dataio.Import)
			authed.GET("/data/batch/export/:entity", dataio.BatchExport)
			authed.POST("/data/batch/import/:entity", dataio.BatchImport)
			authed.POST("/data/batch/operate/:entity", dataio.BatchOperate)

			authed.POST("/batch/:entity/:action", batch.BatchAction)

			authed.GET("/recycle/bin", recycle.ListDeleted)
			authed.POST("/recycle/restore", recycle.Restore)

			authed.POST("/files/upload", files.Upload)
			authed.GET("/files", files.List)
			authed.GET("/files/:id/download", files.Download)
			authed.POST("/ocr/extract", files.OCRExtract)
			// ─── v1.7 BOM 模型库 + 3D 编辑器 ─────────────────────
			mdl := authed.Group("/model-assets")
			mdl.Use(middleware.RequireModule(authSvc, "model-library"))
			{
				mdl.GET("", modelAssetH.List)
				mdl.GET("/:id", modelAssetH.Get)
				mdl.GET("/:id/file", modelAssetH.DownloadFile)
				mdl.GET("/:id/preview", modelAssetH.Preview)
				mdl.GET("/local/:sourceId/file", modelAssetH.DownloadLocalFile)
			}
			// 写操作进 sensitive 子组
			mdlAuth := authed.Group("/model-assets")
			mdlAuth.Use(middleware.RequireOperationPassword(authSvc, deps.DB))
			{
				mdlAuth.POST("", modelAssetH.Create)
				mdlAuth.PUT("/:id", modelAssetH.Update)
				mdlAuth.DELETE("/:id", modelAssetH.Delete)
				mdlAuth.POST("/:id/versions", modelAssetH.UploadVersion)
			}
			// 适配器源
			authed.GET("/model-sources", modelAssetH.ListSources)
			authed.POST("/model-sources/search", modelAssetH.SearchSources)
			authed.GET("/model-sources/health", modelAssetH.HealthSources)
			// BOM 物料 <-> 模型资产绑定
			authed.GET("/bom/:bomId/item-models", bomItemModelH.ListByBOM)
			authed.GET("/bom-items/:itemId/model", bomItemModelH.Get)
			bim := authed.Group("/bom-items/:itemId/model")
			bim.Use(middleware.RequireOperationPassword(authSvc, deps.DB))
			{
				bim.PUT("", bomItemModelH.Bind)
				bim.PUT("/transform", bomItemModelH.UpdateTransform)
				bim.DELETE("", bomItemModelH.Unbind)
			}

			// 模型格式转换 (U3D/STEP/IGES → glTF/GLB)
			authed.POST("/models/convert", modelConvertH.Convert)
			authed.GET("/files/converted/:fileId", modelConvertH.DownloadConverted)

			tmpl := authed.Group("/templates")
			tmpl.Use(middleware.RequireModule(authSvc, "templates"))
			{
				tmpl.GET("", templates.List)
				tmpl.GET("/:id", templates.Get)
				tmpl.POST("", templates.Create)
				tmpl.PUT("/:id", templates.Update)
				tmpl.DELETE("/:id", templates.Delete)
				tmpl.POST("/render", templates.Render)
				tmpl.POST("/render-advanced", templates.RenderAdvanced)
				// 模板生命周期(深化)
				tmpl.POST("/:id/clone", templates.Clone)
				tmpl.POST("/:id/publish", templates.Publish)
				tmpl.POST("/:id/deprecate", templates.Deprecate)
				tmpl.POST("/:id/archive", templates.Archive)
				// 模板版本管理(深化)
				tmpl.GET("/:id/versions", templates.ListVersions)
				tmpl.GET("/:id/versions/:version", templates.GetVersion)
				tmpl.POST("/:id/versions/:version/rollback", templates.Rollback)
			}

			// ─── 业务-模板绑定(深化) ─────────────────────
			// 实体类型字典
			entgrp := authed.Group("/entity-types")
			{
				entgrp.GET("", bindings.ListEntityTypes)
				entgrp.POST("", bindings.CreateEntityType)
				entgrp.GET("/:key", bindings.GetEntityType)
				entgrp.PUT("/:key", bindings.UpdateEntityType)
				entgrp.DELETE("/:key", bindings.DeleteEntityType)
			}
			// 模板绑定规则
			bdgrp := authed.Group("/template-bindings")
			{
				bdgrp.GET("", bindings.ListBindings)
				bdgrp.POST("", bindings.CreateBinding)
				bdgrp.GET("/:id", bindings.GetBinding)
				bdgrp.PUT("/:id", bindings.UpdateBinding)
				bdgrp.DELETE("/:id", bindings.DeleteBinding)
				// 业务调用: 解析/预览/生成
				bdgrp.POST("/resolve", bindings.ResolveBinding)
				bdgrp.POST("/preview", bindings.PreviewByBinding)
				bdgrp.POST("/generate", bindings.GenerateByBinding)
				// 报告历史
				bdgrp.GET("/reports/list", bindings.ListReports)
			}

			// ─── v1.7 模板样例工作台 ─────────────────────
			sampleSvc := tmplsvc.NewSampleService(deps.DB)
			sampleH := handler.NewSampleHandler(sampleSvc)
			sampleGrp := authed.Group("/template-samples")
			sampleGrp.Use(middleware.RequireModule(authSvc, "templates"))
			{
				// 样例 CRUD
				sampleGrp.GET("", sampleH.List)
				sampleGrp.GET("/:id", sampleH.Get)
				sampleGrp.POST("", sampleH.Create)
				sampleGrp.PUT("/:id", sampleH.Update)
				sampleGrp.POST("/:id/micro-adjust", sampleH.MicroAdjust)
				sampleGrp.DELETE("/:id", sampleH.Delete)
				sampleGrp.POST("/:id/clone", sampleH.Clone)
				sampleGrp.POST("/:id/publish", sampleH.Publish)
				sampleGrp.POST("/:id/archive", sampleH.Archive)
				// 字段
				sampleGrp.GET("/:id/fields", sampleH.ListFields)
				sampleGrp.POST("/:id/fields", sampleH.AddField)
				sampleGrp.PUT("/:id/fields/:field_id", sampleH.UpdateField)
				sampleGrp.DELETE("/:id/fields/:field_id", sampleH.DeleteField)
				// 绑定
				sampleGrp.GET("/:id/bindings", sampleH.ListBindings)
				sampleGrp.POST("/:id/resolve", sampleH.ResolveBindings)
				// 预览
				sampleGrp.GET("/:id/preview", sampleH.Preview)
				// 历史
				sampleGrp.GET("/:id/revisions", sampleH.ListRevisions)
				sampleGrp.GET("/:id/revisions/:revision", sampleH.GetRevision)
				sampleGrp.POST("/:id/revisions/:revision/rollback", sampleH.Rollback)
			}
			// 数据源管理(独立)
			dsGrp := authed.Group("/template-data-sources")
			dsGrp.Use(middleware.RequireModule(authSvc, "templates"))
			{
				dsGrp.GET("", sampleH.ListDataSources)
				dsGrp.POST("", sampleH.CreateDataSource)
				dsGrp.PUT("/:id", sampleH.UpdateDataSource)
				dsGrp.DELETE("/:id", sampleH.DeleteDataSource)
				dsGrp.POST("/:id/preview", sampleH.PreviewDataSource)
			}

			prj := authed.Group("/projects")
			prj.Use(middleware.RequireModule(authSvc, "projects"))
			{
				prj.GET("", projects.ListProjects)
				prj.GET("/tree", projects.GetProjectTree)
				prj.GET("/search", projects.SearchScope)
				prj.POST("", projects.CreateProject)
				prj.GET("/batches", projects.ListBatches)
				prj.POST("/batches", projects.CreateBatch)
				prj.POST("/batches/merge", projects.MergeBatches)
				prj.GET("/batches/:id", projects.GetBatch)
				prj.PUT("/batches/:id", projects.UpdateBatch)
				prj.DELETE("/batches/:id", projects.DeleteBatch)
				prj.POST("/batches/:id/split", projects.SplitBatch)
				prj.POST("/batches/:id/advance", projects.AdvanceBatch)
				prj.GET("/:id/relations", projects.ListProjectRelations)
				prj.POST("/:id/relations", projects.AddProjectRelation)
				prj.DELETE("/:id/relations/:relId", projects.DeleteProjectRelation)
				prj.GET("/:id", projects.GetProject)
				prj.PUT("/:id", projects.UpdateProject)
				prj.DELETE("/:id", projects.DeleteProject)
			}

			p := authed.Group("/purchase")
			p.Use(middleware.RequireModule(authSvc, "purchase"))
			{
				p.GET("/suppliers", purchase.ListSuppliers)
				p.POST("/suppliers", purchase.CreateSupplier)
				p.GET("/suppliers/:id/references", refs.SupplierReferences)
				p.GET("/suppliers/:id", purchase.GetSupplier)
				p.PUT("/suppliers/:id", purchase.UpdateSupplier)
				p.DELETE("/suppliers/:id", purchase.DeleteSupplier)
				p.GET("/materials", purchase.ListMaterials)
				p.POST("/materials", purchase.CreateMaterial)
				// 静态路径必须在 :id 之前注册，避免被参数化路由吞掉
				p.GET("/materials/categories", purchase.ListMaterialCategories)
				p.GET("/materials/recents", purchase.ListRecentMaterials)
				p.POST("/materials/recents", purchase.RecordRecentMaterial)
				p.GET("/materials/favorites", purchase.ListFavoriteMaterials)
				p.POST("/materials/favorites", purchase.AddFavoriteMaterial)
				p.DELETE("/materials/favorites/:materialId", purchase.RemoveFavoriteMaterial)
				p.GET("/materials/:id/references", refs.MaterialReferences)
				p.GET("/materials/:id", purchase.GetMaterial)
				p.PUT("/materials/:id", purchase.UpdateMaterial)
				p.DELETE("/materials/:id", purchase.DeleteMaterial)
				p.GET("/orders", purchase.ListOrders)
				p.POST("/orders", purchase.CreateOrder)
				p.GET("/orders/:id", purchase.GetOrder)
				p.PUT("/orders/:id", purchase.UpdateOrder)
				p.DELETE("/orders/:id", purchase.DeleteOrder)
				p.POST("/orders/:id/revise", purchase.ReviseOrder)
				p.POST("/orders/:id/split", purchase.SplitOrder)
				p.GET("/orders/:id/preview-report", purchase.PreviewPurchaseReport)
				p.POST("/orders/:id/generate-report", purchase.GeneratePurchaseReport)
				p.GET("/orders/:id/trace", purchase.GetOrderTrace)
				p.POST("/orders/:id/receive", purchase.BatchReceiveItems)
				p.POST("/orders/:id/:action", middleware.RequireWorkflowAction(authSvc, "purchase", "action"), purchase.OrderAction)
				// 订单明细独立 CRUD
				p.GET("/orders/:id/items", purchase.ListOrderItems)
				p.GET("/order-items/:itemId", purchase.GetOrderItem)
				p.POST("/order-items", purchase.CreateOrderItem)
				p.PUT("/order-items/:itemId", purchase.UpdateOrderItem)
				p.DELETE("/order-items/:itemId", purchase.DeleteOrderItem)
			}

			pr := authed.Group("/production")
			pr.Use(middleware.RequireModule(authSvc, "production"))
			{
				pr.GET("/products", production.ListProducts)
				pr.POST("/products", production.CreateProduct)
				pr.GET("/products/:id/boms", production.ListBOMs)
				pr.GET("/products/:id", production.GetProduct)
				pr.PUT("/products/:id", production.UpdateProduct)
				pr.DELETE("/products/:id", production.DeleteProduct)
				// v4.3 子系统元数据（静态路径优先于 :id）
				pr.GET("/subsystems", handler.ListSubsystems)
				pr.POST("/subsystems", handler.CreateSubsystem)
				pr.GET("/subsystems/:id", handler.GetSubsystem)
				pr.PUT("/subsystems/:id", handler.UpdateSubsystem)
				pr.DELETE("/subsystems/:id", handler.DeleteSubsystem)
				// v4.3 工艺路线（独立 CRUD）
				pr.GET("/process-routes", handler.ListProcessRoutes)
				pr.POST("/process-routes", handler.CreateProcessRoute)
				pr.GET("/process-routes/:id", handler.GetProcessRoute)
				pr.PUT("/process-routes/:id", handler.UpdateProcessRoute)
				pr.DELETE("/process-routes/:id", handler.DeleteProcessRoute)
				pr.GET("/boms", production.ListAllBOMs)
				pr.POST("/boms", production.CreateBOM)
				pr.GET("/boms/:id", production.GetBOM)
				pr.PUT("/boms/:id", production.UpdateBOM)
				pr.DELETE("/boms/:id", production.DeleteBOM)
				pr.POST("/boms/:id/activate", production.ActivateBOM)
				pr.GET("/boms/:id/tree", production.GetBOMTree)
				pr.GET("/boms/:id/diff", production.DiffBOM)
				pr.POST("/boms/:id/copy", production.CopyBOM)
				pr.GET("/boms/:id/snapshot", production.SnapshotBOM)
				pr.GET("/boms/:id/total-qty", production.GetBOMTotalQty)
				// v4.4 BOM 工时统计
				pr.GET("/boms/:id/work-hours", handler.GetBOMWorkHours)
				pr.GET("/orders", production.ListOrders)
				pr.POST("/orders", production.CreateOrder)
				pr.GET("/orders/:id", production.GetOrder)
				pr.PUT("/orders/:id", production.UpdateOrder)
				pr.DELETE("/orders/:id", production.DeleteOrder)
				pr.POST("/orders/:id/revise", production.ReviseOrder)
				pr.POST("/orders/:id/report", production.ReportWork)
				pr.POST("/orders/:id/:action", middleware.RequireWorkflowAction(authSvc, "production", "action"), production.OrderAction)

				// v8.x 报工记录 REST API
				pr.GET("/work-reports", production.ListWorkReports)
				pr.POST("/work-reports", production.CreateWorkReport)
				pr.GET("/work-reports/:id", production.GetWorkReport)
			}

			// ─── 三级BOM管理（项目级/批次级/产品级） ─────────────────────
			bomScope := authed.Group("/bom-scope")
			bomScope.Use(middleware.RequireModule(authSvc, "production"))
			bomScope.Use(middleware.RequireBOMGuardApproval(deps.DB))
			{
				// 项目级BOM
				bomScope.GET("/project/:projectId", production.ListProjectBOMs)
				// v4.3: 项目 BOM 树（必须放在 :bomId 之前注册，静态路径优先）
				bomScope.GET("/project/:projectId/tree", production.GetProjectBOMsTree)
				bomScope.GET("/project/:projectId/:bomId", production.GetProjectBOM)

				// v4.3: 项目下拉选项（轻量级列表，供前端切换项目使用）
				bomScope.GET("/projects/options", production.ListProjectOptions)

				// 批次级BOM
				bomScope.GET("/batch/:batchId", production.ListBatchBOMs)
				bomScope.GET("/batch/:batchId/:bomId", production.GetBatchBOM)

				// 产品级BOM
				bomScope.GET("/product/:productId", production.ListProductBOMs)
				bomScope.GET("/product/:productId/:bomId", production.GetProductBOM)

				// BOM继承与组装（查询接口）
				bomScope.GET("/inherit/children/:parentBomId", production.ListChildBOMs)
				bomScope.GET("/inherit/parent/:childBomId", production.GetParentBOM)
				bomScope.GET("/assemble/components/:assemblyBomId", production.ListComponentBOMs)
				bomScope.GET("/override/:bomId", production.ListBOMOverrides)

				// BOM展开（合并继承+覆盖后的完整BOM）
				bomScope.GET("/expand/:bomId", production.ExpandBOM)

				// v4.6: BOM物料项递归树（子系统→组件→零配件完整层级）
				bomScope.GET("/:bomId/item-tree", production.GetBOMItemTree)

				// v4.7: BOM工艺路线（基于BOMItem工序阶段聚合）
				bomScope.GET("/process-route/:bomId", production.GetBOMProcessRoute)

				// v4.7: per-BOM 工艺步骤 CRUD（前端添加工序/编辑/删除/重排真实落库）
				bomScope.GET("/process-steps/:bomId", production.ListBOMProcessSteps)
				bomScope.POST("/process-steps/:bomId", production.CreateBOMProcessStep)
				bomScope.PUT("/process-steps/:bomId/:stepId", production.UpdateBOMProcessStep)
				bomScope.DELETE("/process-steps/:bomId/:stepId", production.DeleteBOMProcessStep)
				bomScope.POST("/process-steps/:bomId/reorder", production.ReorderBOMProcessSteps)

				// v4.7: 3D 编辑器场景状态持久化（每个 BOM 独立保存 3D 场景）
				bomScope.GET("/3d-editor-state/:bomId", production.GetBOM3DEditorState)
				bomScope.PUT("/3d-editor-state/:bomId", production.SaveBOM3DEditorState)

				// v2.1 P2: 乐观锁 + 冲突检测
				bomScope.GET("/:bomId/lock", production.GetBOMLock)
				bomScope.POST("/:bomId/conflict/check", production.CheckBOMConflict)

				// v2.1 P2: 撤销/重做（查询 undo-stack 无需密码，undo/redo 写入需密码）
				bomScope.GET("/:bomId/undo-stack", production.GetUndoStack)

				// 三级BOM V2 增强：批量操作、校验、同步、组态、优化建议
				bomScope.GET("/validate/:bomId", production.ValidateBOM)
				bomScope.GET("/consistency/:bomId", production.CrossLevelConsistency)
				bomScope.GET("/search", production.GlobalSearch)
				bomScope.GET("/sync-rules", production.ListSyncRules)
				bomScope.GET("/notifications", production.ListChangeNotifications)
				bomScope.GET("/config-templates", production.ListConfigTemplates)
				bomScope.GET("/config-templates/:id", production.GetConfigTemplate)
				bomScope.POST("/config-templates/preview", production.PreviewConfigTemplate)
				bomScope.GET("/optimize/:bomId", production.SuggestBOMOptimizations)

				// v3.1 版本控制 / 替代件 / 关系管理（查询接口）
				bomScope.GET("/versions/:bomId", production.ListBOMVersions)
				bomScope.POST("/versions/diff", production.CompareBOMVersions)
				bomScope.GET("/items/:itemId/substitutes", production.ListItemSubstitutes)
				bomScope.GET("/substitutes/suggest/:materialId", production.SuggestSubstitutes)
				bomScope.GET("/relations/:bomId", production.ListBOMRelations)

				// v3.1 Keyset 分页（性能优化）
				bomScope.GET("/items-keyset", production.ListBOMItemsKeyset)

				// 审计日志（查询接口）
				bomScope.GET("/audit-logs", production.ListBOMAuditLogs)

				// 数据溯源
				bomScope.GET("/lineage/:bomId", production.TraceBOMLineage)
				bomScope.GET("/lineage/:bomId/context", production.GetBOMContext)

				// BOM导出
				bomScope.GET("/export/:bomId", production.ExportBOMToExcel)

				// P1.3-B: 可视化与种子数据（只读 + 一键导入）
				bomScope.GET("/projects/:projectId/relationship-graph", production.GetProjectRelationshipGraph)
				bomScope.GET("/canvas-graph/:bomId", production.GetCanvasGraph)
				bomScope.GET("/exploded-parts/:bomId", production.GetExplodedParts)
				bomScope.POST("/seed-demo-data", middleware.RequirePermission(authSvc, "system:admin"), production.SeedDemoData)

				// ─── 敏感操作子组：二层防篡改操作密码校验 + 写保护(自动快照+审计) ──
				// 覆盖：BOM 写回/删除/拆解/继承/组装/覆盖/批量项/回滚/审计恢复/导入/批量操作
				// 中间件链: RequireOperationPassword(二级密码) → BOMWriteProtect(快照+审计) → handler
				sensitive := bomScope.Group("")
				sensitive.Use(middleware.RequireOperationPassword(authSvc, deps.DB))
				sensitive.Use(bomWriteProtect.Middleware())
				{
					// 项目级BOM 写回/删除/创建
					sensitive.POST("/project/:projectId", production.CreateProjectBOM)
					sensitive.PUT("/project/:projectId/:bomId", production.UpdateProjectBOM)
					sensitive.DELETE("/project/:projectId/:bomId", production.DeleteProjectBOM)

					// 批次级BOM 写回/删除/创建（含拆解）
					sensitive.POST("/batch/:batchId", production.CreateBatchBOM)
					sensitive.PUT("/batch/:batchId/:bomId", production.UpdateBatchBOM)
					sensitive.DELETE("/batch/:batchId/:bomId", production.DeleteBatchBOM)

					// 产品级BOM 创建/更新/删除（含拆解）
					sensitive.POST("/product/:productId", production.CreateProductBOM)
					sensitive.PUT("/product/:productId/:bomId", production.UpdateProductBOM)
					sensitive.DELETE("/product/:productId/:bomId", production.DeleteProductBOM)

					// BOM继承与组装（写入）
					sensitive.POST("/inherit", production.CreateBOMInheritance)
					sensitive.DELETE("/inherit/:id", production.DeleteBOMInheritance)
					sensitive.POST("/assemble", production.CreateBOMAssembly)
					sensitive.DELETE("/assemble/:id", production.DeleteBOMAssembly)

					// BOM覆盖管理（写入）
					sensitive.POST("/override", production.CreateBOMOverride)
					sensitive.PUT("/override/:id", production.UpdateBOMOverride)
					sensitive.DELETE("/override/:id", production.DeleteBOMOverride)

					// 撤销/重做（写入）
					sensitive.POST("/:bomId/undo", production.UndoBOMEdit)
					sensitive.POST("/:bomId/redo", production.RedoBOMEdit)

					// 另存为模板（按 scope 分发）
					sensitive.POST("/project/:projectId/:bomId/save-as-template", production.SaveProjectBOMAsTemplate)
					sensitive.POST("/batch/:batchId/:bomId/save-as-template", production.SaveBatchBOMAsTemplate)
					sensitive.POST("/product/:productId/:bomId/save-as-template", production.SaveProductBOMAsTemplate)

					// 批量操作物料项
					sensitive.POST("/items/batch-create", production.BatchCreateBOMItems)
					sensitive.POST("/items/batch-update", production.BatchUpdateBOMItems)
					sensitive.POST("/items/batch-delete", production.BatchDeleteBOMItems)

					// 同步规则/通知确认
					sensitive.POST("/sync-rules", production.CreateSyncRule)
					sensitive.POST("/sync-rules/:id/execute", production.ExecuteSyncRule)
					sensitive.POST("/notifications/:id/ack", production.AckNotification)

					// 配置模板（写入）
					sensitive.POST("/config-templates", production.CreateConfigTemplate)
					sensitive.POST("/config-templates/:id/apply", production.ApplyConfigTemplate)

					// 版本控制（写入）
					sensitive.POST("/versions/:bomId/snapshot", production.CreateBOMSnapshot)
					sensitive.POST("/versions/rollback", production.RollbackBOMVersion)

					// 替代件（写入）
					sensitive.POST("/items/:itemId/substitutes", production.AddItemSubstitute)
					sensitive.DELETE("/substitutes/:id", production.RemoveItemSubstitute)

					// 审计日志恢复
					sensitive.POST("/audit-logs/restore", production.RestoreFromAudit)

					// BOM导入
					sensitive.POST("/import/:bomId", production.ImportBOMFromFile)

					// 批量操作
					sensitive.POST("/batch/status", production.BatchUpdateBOMStatus)
					sensitive.POST("/batch/delete", production.BatchDeleteBOMs)
					sensitive.POST("/batch/clone", production.BatchCloneBOMs)
				}

				// ─── BOM 安全管线：沙箱/密码/备份/审核 ─────────────────────
				// 无密码组（登录即可，编辑期间读写走沙箱镜像表）
				bomScope.POST("/sandbox/session/:bomId", bomSafetyHandler.CreateSandboxSession)
				bomScope.GET("/sandbox/:sessionId", bomSafetyHandler.GetSandboxData)
				bomScope.PUT("/sandbox/:sessionId/items/:itemId", bomSafetyHandler.UpdateSandboxItem)
				bomScope.DELETE("/sandbox/:sessionId/items/:itemId", bomSafetyHandler.DeleteSandboxItem)
				bomScope.POST("/sandbox/:sessionId/discard", bomSafetyHandler.DiscardSandbox)
				bomScope.POST("/scope-passwords/verify", bomSafetyHandler.VerifyScopePassword)
				bomScope.GET("/scope-passwords/status", bomSafetyHandler.GetScopePasswordStatus)
				bomScope.GET("/backups/:bomId", bomSafetyHandler.ListBackups)
				bomScope.GET("/approvals", bomSafetyHandler.ListApprovals)
				bomScope.POST("/approvals/submit", bomSafetyHandler.SubmitApproval)

				// 敏感组（用户级操作密码）：commit/rollback/set-password/approve/reject
				sensitive.POST("/sandbox/:sessionId/commit", bomSafetyHandler.CommitSandbox)
				sensitive.POST("/backups/rollback/:operationId", bomSafetyHandler.RollbackOperation)
				sensitive.POST("/scope-passwords", bomSafetyHandler.SetScopePassword)
				sensitive.POST("/approvals/:id/approve", bomSafetyHandler.ApproveRequest)
				sensitive.POST("/approvals/:id/reject", bomSafetyHandler.RejectRequest)
			}

			// ─── BOM 数据安全编辑与数据保护机制 (v3.2) ───────────────
			// 8 层防护链:沙箱 → 校验 → 备份 → 权限 → 多级审核 → staging → commit → 回滚
			bg := authed.Group("/bom-guard")
			bg.Use(middleware.RequireModule(authSvc, "production"))
			{
				// 风险规则查询
				bg.GET("/risk-rules", bomGuardHandler.ListRiskRules)

				// 会话生命周期
				bg.POST("/operations/session/open", bomGuardHandler.OpenSession)
				bg.GET("/operations/session/:id", bomGuardHandler.GetSession)
				bg.POST("/operations/session/:id/edit", bomGuardHandler.ApplyEdit)
				bg.POST("/operations/session/:id/validate", bomGuardHandler.ValidateSession)
				bg.POST("/operations/session/:id/backup", bomGuardHandler.CreateBackup)
				bg.POST("/operations/session/:id/permission-check", bomGuardHandler.PermissionCheck)

				// 多级审批
				bg.POST("/operations/session/:id/approval-request", bomGuardHandler.ApprovalRequest)
				bg.POST("/operations/approval/:reqId/step", bomGuardHandler.ApprovalStep)
				bg.GET("/operations/approval/:reqId", bomGuardHandler.ApprovalStatus)
				bg.GET("/operations/approval/pending", bomGuardHandler.ApprovalListPending)
				bg.GET("/operations/approval/mine", bomGuardHandler.ApprovalListMine)

				// 测试库验证 + 持久化
				bg.POST("/operations/session/:id/staging", bomGuardHandler.PushStaging)
				bg.GET("/operations/session/:id/staging-report", bomGuardHandler.StagingReport)
				bg.POST("/operations/session/:id/commit", bomGuardHandler.Commit)

				// 回滚
				bg.POST("/operations/session/:id/rollback", bomGuardHandler.Rollback)
				bg.POST("/operations/rollback/snapshot/:id", bomGuardHandler.RollbackToSnapshot)

				// 快照列表 / 操作日志
				bg.GET("/operations/snapshots", bomGuardHandler.ListSnapshots)
				bg.GET("/operations/logs", bomGuardHandler.ListLogs)

			// Admin(system:admin 权限)
			admin := bg.Group("/admin")
			admin.Use(middleware.RequirePermission(authSvc, "system:admin"))
			{
				admin.GET("/sandbox-stats", bomGuardHandler.SandboxStats)
				admin.POST("/sandbox-rebuild", bomGuardHandler.RebuildSandbox)
			}

			// ─── 直接审批(轻量级通路,无需沙箱会话) ──────────────────
			direct := bg.Group("/direct-approvals")
			{
				direct.POST("", bomGuardDirectHandler.CreateDirectApproval)
				direct.GET("", bomGuardDirectHandler.ListDirectApprovals)
				direct.GET("/:id", bomGuardDirectHandler.GetStatus)
				direct.POST("/:id/steps/:level", bomGuardDirectHandler.SubmitStep)
				direct.POST("/:id/cancel", bomGuardDirectHandler.CancelDirectApproval)
			}
		}

			q := authed.Group("/quality")
			q.Use(middleware.RequireModule(authSvc, "quality"))
			{
				q.GET("/templates", quality.ListTemplates)
				q.GET("/templates/:id", quality.GetTemplate)
				q.POST("/templates", quality.CreateTemplate)
				q.PUT("/templates/:id", quality.UpdateTemplate)
				q.DELETE("/templates/:id", quality.DeleteTemplate)
				q.POST("/templates/:id/clone", quality.CloneTemplate)
				q.POST("/templates/:id/toggle-active", quality.ToggleTemplateActive)
				// 模板批量启停(深化)
				q.POST("/templates/batch-active", quality.BatchUpdateTemplateActive)
				q.GET("/inspections", quality.ListInspections)
				q.POST("/inspections/batch-generate-reports", quality.BatchGenerateReports)
				q.POST("/inspections/batch-export-reports", quality.BatchExportReports)
				q.POST("/inspections", quality.CreateInspection)
				q.GET("/inspections/:id", quality.GetInspection)
				q.PUT("/inspections/:id", quality.UpdateInspection)
				q.DELETE("/inspections/:id", quality.DeleteInspection)
				q.POST("/inspections/:id/revise", quality.ReviseInspection)
				q.POST("/inspections/:id/submit", middleware.RequireApproveOrWrite(authSvc, "quality"), quality.SubmitInspection)
				q.POST("/inspections/:id/generate-report", quality.GenerateReport)
				q.GET("/inspections/:id/preview-report", quality.PreviewReport)
				// 高级渲染下载：支持 ?format=pdf|docx|xlsx|html
				q.POST("/reports/:id/render", quality.RenderReportDownload)
			}

w := authed.Group("/warehouse")
	w.Use(middleware.RequireModule(authSvc, "warehouse"))
	{
		w.GET("/warehouses", warehouse.ListWarehouses)
		w.POST("/warehouses", warehouse.CreateWarehouse)             // v1.7.3-phase2: 补全
		w.GET("/warehouses/:id", warehouse.GetWarehouse)            // v1.7.3-phase2: 补全
		w.PUT("/warehouses/:id", warehouse.UpdateWarehouse)          // v1.7.3-phase2: 补全
		w.DELETE("/warehouses/:id", warehouse.DeleteWarehouse)      // v1.7.3-phase2: 补全
		w.GET("/inventory", warehouse.ListInventory)
		w.GET("/inventory/stats", warehouse.InventoryStats)
		w.GET("/inventory/:id", warehouse.GetInventoryItem)
		w.PUT("/inventory/:id", warehouse.UpdateInventoryItem)
		w.POST("/inventory/:id/adjust", warehouse.AdjustInventory)
		w.DELETE("/inventory/:id", warehouse.DeleteInventoryItem)
		w.GET("/transactions", warehouse.ListTransactions)
		w.GET("/transactions/:id", warehouse.GetTransaction)
		w.GET("/transactions/material/:id", warehouse.ListTransactionsByMaterial)
		w.POST("/receipt", warehouse.Receipt)
		w.POST("/issue", warehouse.Issue)
		w.POST("/transfer", warehouse.Transfer)
		w.GET("/transfers", warehouse.ListTransfers)
		w.GET("/outbound", field.ListOutbound)
		w.POST("/outbound", field.CreateOutbound)
		w.GET("/outbound/:id", field.GetOutbound)
		w.PUT("/outbound/:id", field.UpdateOutbound)
		w.DELETE("/outbound/:id", field.DeleteOutbound)
		w.POST("/outbound/:id/confirm", middleware.RequireApproveOrWrite(authSvc, "warehouse"), field.ConfirmOutbound)
		w.POST("/outbound/:id/revise", field.ReviseOutbound)
	}

	// =============== 设备管理(覆盖率提升) ===============
	eq := authed.Group("/equipment")
	eq.Use(middleware.RequireModule(authSvc, "production"))
	{
		eq.GET("", equipmentH.ListEquipment)
		eq.GET("/stats", equipmentH.Stats)
		eq.GET("/:id", equipmentH.GetEquipment)
		eq.POST("", equipmentH.CreateEquipment)
		eq.PUT("/:id", equipmentH.UpdateEquipment)
		eq.DELETE("/:id", equipmentH.DeleteEquipment)
		eq.POST("/:id/status", equipmentH.UpdateEquipmentStatus)
		eq.GET("/:id/status-history", equipmentH.GetStatusHistory)
		// 维护日志
		eq.GET("/:id/maintenance", equipmentH.ListMaintenanceLogs)
		eq.POST("/:id/maintenance", equipmentH.CreateMaintenanceLog)
		eq.POST("/maintenance/:id/complete", equipmentH.CompleteMaintenanceLog)
	}

	// =============== 工艺管理(覆盖率提升) ===============
	proc := authed.Group("/processes")
	proc.Use(middleware.RequireModule(authSvc, "production"))
	{
		proc.GET("", processH.ListProcesses)
		proc.GET("/stats", processH.Stats)
		proc.GET("/:id", processH.GetProcess)
		proc.POST("", processH.CreateProcess)
		proc.PUT("/:id", processH.UpdateProcess)
		proc.DELETE("/:id", processH.DeleteProcess)
		proc.POST("/:id/clone", processH.CloneProcess)
		// 工序步骤
		proc.GET("/steps", processH.ListSteps)
		proc.GET("/steps/:id", processH.GetStep)
		proc.POST("/steps", processH.CreateStep)
		proc.PUT("/steps/:id", processH.UpdateStep)
		proc.DELETE("/steps/:id", processH.DeleteStep)
		proc.POST("/steps/:id/status", processH.UpdateStepStatus)
		proc.POST("/steps/reorder", processH.ReorderSteps)
	}

			fld := authed.Group("/field")
			fld.Use(middleware.RequireModule(authSvc, "field"))
			{
				fld.GET("/:module", field.ListDocuments)
				fld.POST("/:module", field.CreateDocument)
				fld.GET("/:module/:id", field.GetDocument)
				fld.PUT("/:module/:id", field.UpdateDocument)
				fld.DELETE("/:module/:id", field.DeleteDocument)
				fld.POST("/:module/:id/confirm", middleware.RequireApproveOrWrite(authSvc, "field"), field.ConfirmDocument)
				fld.POST("/:module/:id/revise", field.ReviseDocument)
				fld.GET("/acceptances/:id/preview-report", field.PreviewAcceptanceReport)
				fld.POST("/acceptances/:id/generate-report", field.GenerateAcceptanceReport)
			}

			l := authed.Group("/logistics")
			l.Use(middleware.RequireModule(authSvc, "logistics"))
			{
				l.GET("/customers", logistics.ListCustomers)
				l.POST("/customers", logistics.CreateCustomer)
				l.GET("/customers/:id/references", refs.CustomerReferences)
				l.GET("/customers/:id", logistics.GetCustomer)
				l.PUT("/customers/:id", logistics.UpdateCustomer)
				l.DELETE("/customers/:id", logistics.DeleteCustomer)
				l.GET("/sales-orders", logistics.ListSalesOrders)
				l.POST("/sales-orders", logistics.CreateSalesOrder)
				l.GET("/sales-orders/:id", logistics.GetSalesOrder)
				l.PUT("/sales-orders/:id", logistics.UpdateSalesOrder)
				l.DELETE("/sales-orders/:id", logistics.DeleteSalesOrder)
				l.POST("/sales-orders/:id/:action", middleware.RequireWorkflowAction(authSvc, "logistics", "action"), logistics.SalesOrderAction)
				// 阶段 2 设计系统样板页 — 销售总览看板聚合端点
				authed.GET("/salesoverview", salesOverview.Get)
				l.GET("/receipts", logistics.ListDeliveryReceipts)
				l.GET("/receipts/:id", logistics.GetDeliveryReceipt)
				l.POST("/receipts/:id/void", middleware.RequireApproveOrWrite(authSvc, "logistics"), logistics.VoidDeliveryReceipt)
				l.GET("/shipments", logistics.ListShipments)
				l.POST("/shipments", logistics.CreateShipment)
				l.GET("/shipments/:id", logistics.GetShipment)
				l.PUT("/shipments/:id", logistics.UpdateShipment)
				l.DELETE("/shipments/:id", logistics.DeleteShipment)
				l.POST("/shipments/:id/revise", logistics.ReviseShipment)
				l.GET("/shipments/:id/preview-report", logistics.PreviewShipmentReport)
				l.POST("/shipments/:id/generate-report", logistics.GenerateShipmentReport)
				l.POST("/shipments/:id/confirm", middleware.RequireApproveOrWrite(authSvc, "logistics"), logistics.ConfirmDelivery)
				l.POST("/shipments/:id/:action", middleware.RequireWorkflowAction(authSvc, "logistics", "action"), logistics.ShipmentAction)
			}

			f := authed.Group("/finance")
			f.Use(middleware.RequireModule(authSvc, "finance"))
			{
				f.GET("/invoices", finance.ListInvoices)
				f.POST("/invoices", finance.CreateInvoice)
				f.GET("/invoices/:id", finance.GetInvoice)
				f.GET("/invoices/:id/detail", finance.GetInvoiceDetail)
				f.PUT("/invoices/:id", finance.UpdateInvoice)
				f.DELETE("/invoices/:id", finance.DeleteInvoice)
				f.POST("/invoices/:id/send", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SendInvoice)
				f.POST("/invoices/:id/pay", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.RecordPayment)
				// 数电票扩展：开票/红冲/验真/明细/附件
				f.POST("/invoices/:id/issue", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.IssueInvoice)
				// 明细行
				f.GET("/invoices/:id/items", finance.ListInvoiceItems)
				f.POST("/invoices/:id/items", finance.AddInvoiceItem)
				f.PUT("/invoices/:id/items/:item_id", finance.UpdateInvoiceItem)
				f.DELETE("/invoices/:id/items/:item_id", finance.DeleteInvoiceItem)
				// 红字发票
				f.GET("/red-letters", finance.ListRedLetters)
				f.POST("/red-letters", finance.CreateRedLetter)
				f.POST("/red-letters/:id/submit", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SubmitRedLetter)
				f.POST("/red-letters/:id/issue", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.IssueRedInvoice)
				// 验真
				f.POST("/invoices/:id/verify", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.VerifyInvoice)
				f.GET("/invoices/:id/verifications", finance.ListVerifications)
				// 附件
				f.GET("/invoices/:id/attachments", finance.ListAttachments)
				f.POST("/invoices/:id/attachments", finance.AddAttachment)
				f.DELETE("/invoices/:id/attachments/:attachment_id", finance.DeleteAttachment)
				f.POST("/attachments/:attachment_id/archive", finance.ArchiveAttachment)
				// M3：进项收票 + OCR + 勾选认证
				f.POST("/purchase-invoices", finance.ReceivePurchaseInvoice)
				f.GET("/purchase-invoices", finance.ListPurchaseInvoices)
				f.GET("/purchase-invoices/:id", finance.GetPurchaseInvoice)
				f.PUT("/purchase-invoices/:id", finance.UpdatePurchaseInvoice)
				f.DELETE("/purchase-invoices/:id", finance.DeletePurchaseInvoice)
				f.POST("/purchase-invoices/ocr", finance.OCRInvoice)
				f.GET("/invoices/:id/ocr-results", finance.ListOCRResults)
				f.POST("/invoices/:id/select", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SelectForCertification)
				f.POST("/invoices/:id/certify", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.CertifyInvoice)
				f.POST("/invoices/:id/revoke-cert", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.RevokeCertification)
				f.GET("/certifications", finance.ListCertifications)
				f.GET("/invoices/:id/certification", finance.GetCertification)
				f.GET("/certifications/stats", finance.GetCertificationStats)
				// M4：外币发票 + 海关缴款书
				f.POST("/foreign-invoices", finance.CreateForeignInvoice)
				f.POST("/customs-payments", finance.CreateCustomsPayment)
				f.GET("/customs-payments", finance.ListCustomsPayments)
				f.GET("/customs-payments/:id", finance.GetCustomsPayment)
				f.POST("/customs-payments/:id/pay", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.CertifyCustomsPayment)
				f.POST("/customs-payments/:id/certify", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.CertifyCustomsPayment)
				f.POST("/customs-payments/:id/revoke", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.RevokeCustomsPayment)
				f.GET("/customs-payments/stats", finance.GetCustomsPaymentStats)
				f.GET("/payments", finance.ListPayments)

				// 收付款单据（资金核算）
				f.GET("/cash-receipts", finance.ListCashReceipts)
				f.POST("/cash-receipts", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.CreateCashReceipt)
				f.GET("/cash-receipts/:id", finance.GetCashReceipt)
				f.PUT("/cash-receipts/:id", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.UpdateCashReceipt)
				f.DELETE("/cash-receipts/:id", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.DeleteCashReceipt)
				f.POST("/cash-receipts/:id/submit", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SubmitCashReceipt)
				f.POST("/cash-receipts/:id/approve", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.ApproveCashReceipt)
				f.POST("/cash-receipts/:id/reject", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.RejectCashReceipt)
				f.POST("/cash-receipts/:id/post", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.PostCashReceipt)
				f.POST("/cash-receipts/:id/void", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.VoidCashReceipt)
				f.GET("/cash-receipts/stats/summary", finance.GetCashReceiptStats)
				// 核销 API
				f.GET("/cash-receipts/:id/write-offs", finance.ListCashReceiptWriteOffs)
				f.POST("/cash-receipts/:id/write-offs", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.CreateCashReceiptWriteOff)

				// 货物结算
				f.GET("/goods-settlements", finance.ListGoodsSettlements)
				f.GET("/goods-settlements/:id", finance.GetGoodsSettlement)
				f.POST("/goods-settlements", finance.CreateGoodsSettlement)
				f.PUT("/goods-settlements/:id", finance.UpdateGoodsSettlement)
				f.DELETE("/goods-settlements/:id", finance.DeleteGoodsSettlement)
				f.POST("/goods-settlements/:id/settle", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SettleGoodsSettlement)

				// 项目结算
				f.GET("/project-settlements", finance.ListProjectSettlements)
				f.GET("/project-settlements/:id", finance.GetProjectSettlement)
				f.POST("/project-settlements", finance.CreateProjectSettlement)
				f.PUT("/project-settlements/:id", finance.UpdateProjectSettlement)
				f.DELETE("/project-settlements/:id", finance.DeleteProjectSettlement)
				f.POST("/project-settlements/:id/settle", middleware.RequireApproveOrWrite(authSvc, "finance"), finance.SettleProjectSettlement)
			}

			ct := authed.Group("/contracts")
			ct.Use(middleware.RequireModule(authSvc, "finance"))
			{
				ct.GET("", contracts.List)
				ct.GET("/summary", contracts.Summary)
				ct.POST("", contracts.Create)
				ct.GET("/:id", contracts.Get)
				ct.PUT("/:id", contracts.Update)
				ct.DELETE("/:id", contracts.Delete)
				ct.POST("/:id/:action", middleware.RequireWorkflowAction(authSvc, "finance", "action"), contracts.Action)

				// M5: 合同详情（含签约方/标的/签署记录）
				ct.GET("/:id/detail", contracts.GetDetail)
				// M5: 合同正文编辑
				ct.PUT("/:id/body", contracts.UpdateBody)
				// M5: 合同签约方 CRUD
				ct.GET("/:id/parties", contracts.ListParties)
				ct.POST("/:id/parties/new", contracts.AddParty)
				ct.PUT("/:id/parties/:party_id", contracts.UpdateParty)
				ct.DELETE("/:id/parties/:party_id", contracts.DeleteParty)
				// M5: 合同标的清单 CRUD
				ct.GET("/:id/items", contracts.ListItems)
				ct.POST("/:id/items/new", contracts.AddItem)
				ct.PUT("/:id/items/:item_id", contracts.UpdateItem)
				ct.DELETE("/:id/items/:item_id", contracts.DeleteItem)
				// M5: 合同电子签署
				ct.POST("/:id/sign/start", middleware.RequireApproveOrWrite(authSvc, "finance"), contracts.StartSign)
				ct.GET("/:id/sign/status", contracts.GetSignStatus)
				ct.POST("/:id/sign/finish", middleware.RequireApproveOrWrite(authSvc, "finance"), contracts.FinishSign)
				ct.GET("/:id/signatures", contracts.ListSignatures)
				// M6: 纸质合同扫描 + OCR 结构化
				ct.POST("/:id/scan-upload", contracts.ScanUpload)
				ct.GET("/:id/ocr-results", contracts.ListOCRResults)
				ct.GET("/:id/ocr-results/:ocr_id", contracts.GetOCRResult)
				ct.POST("/:id/ocr-results/:ocr_id/apply", middleware.RequireApproveOrWrite(authSvc, "finance"), contracts.ApplyOCRResult)
				// M7: 合同归档 + 电子档案（单合同归档操作）
				ct.POST("/:id/archive", middleware.RequireApproveOrWrite(authSvc, "finance"), contracts.ArchiveContract)
				ct.GET("/:id/archive", contracts.GetContractArchive)
			}

			// M7: 合同归档管理（独立路由组，避免与 /:id 冲突）
			contractArchives := authed.Group("/contract-archives")
			contractArchives.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractArchives.GET("", contracts.ListArchives)
				contractArchives.GET("/stats", contracts.GetArchiveStats)
				contractArchives.POST("/:archive_id/destroy", middleware.RequireApproveOrWrite(authSvc, "finance"), contracts.DestroyArchive)
			}

			// 发票设计模块API
			invoiceTmpl := authed.Group("/invoice-templates")
			invoiceTmpl.Use(middleware.RequireModule(authSvc, "finance"))
			{
				invoiceTmpl.GET("", invoiceDesign.ListTemplates)
				invoiceTmpl.GET("/:id", invoiceDesign.GetTemplate)
				invoiceTmpl.POST("", invoiceDesign.CreateTemplate)
				invoiceTmpl.PUT("/:id", invoiceDesign.UpdateTemplate)
				invoiceTmpl.DELETE("/:id", invoiceDesign.DeleteTemplate)
			}

			invoiceDesigns := authed.Group("/invoice-designs")
			invoiceDesigns.Use(middleware.RequireModule(authSvc, "finance"))
			{
				invoiceDesigns.GET("", invoiceDesign.ListDesigns)
				invoiceDesigns.GET("/:id", invoiceDesign.GetDesign)
				invoiceDesigns.POST("", invoiceDesign.CreateDesign)
				invoiceDesigns.PUT("/:id", invoiceDesign.UpdateDesign)
				invoiceDesigns.POST("/:id/approve", invoiceDesign.ApproveDesign)
				invoiceDesigns.POST("/:id/archive", invoiceDesign.ArchiveDesign)
				invoiceDesigns.DELETE("/:id", invoiceDesign.DeleteDesign)
			}

			// 合同扩展模块API
			contractTmpl := authed.Group("/contract-templates")
			contractTmpl.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractTmpl.GET("", contractExt.ListTemplates)
				// M5: 活跃模板列表（必须在 /:id 之前注册）
				contractTmpl.GET("/active", contracts.ListActiveTemplates)
				contractTmpl.GET("/:id", contractExt.GetTemplate)
				contractTmpl.POST("", contractExt.CreateTemplate)
				contractTmpl.PUT("/:id", contractExt.UpdateTemplate)
				contractTmpl.POST("/:id/approve", contractExt.ApproveTemplate)
				contractTmpl.DELETE("/:id", contractExt.DeleteTemplate)
				contractTmpl.POST("/:id/generate", contractExt.GenerateContractFromTemplate)

				// M5: 模板变量字典
				contractTmpl.GET("/:id/vars", contracts.ListTemplateVars)
				contractTmpl.POST("/:id/vars/new", contracts.AddTemplateVar)
				contractTmpl.DELETE("/:id/vars/:var_id", contracts.DeleteTemplateVar)
				contractTmpl.PUT("/:id/vars", contracts.UpdateTemplateVars)
				// M5: 模板发布/废弃
				contractTmpl.POST("/:id/publish", contracts.PublishTemplate)
				contractTmpl.POST("/:id/deprecate", contracts.DeprecateTemplate)
				// M5: 模板渲染
				contractTmpl.POST("/:id/render", contracts.RenderTemplate)
				// M5: 从模板创建合同
				contractTmpl.POST("/:id/create-contract", contracts.CreateFromTemplate)
			}

			contractVersions := authed.Group("/contract-versions")
			contractVersions.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractVersions.GET("", contractExt.ListVersions)
				contractVersions.GET("/:contract_id/current", contractExt.GetCurrentVersion)
				contractVersions.POST("", contractExt.CreateVersion)
			}

			contractClauses := authed.Group("/contract-clauses")
			contractClauses.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractClauses.GET("", contractExt.ListClauses)
				contractClauses.GET("/:id", contractExt.GetClause)
				contractClauses.POST("", contractExt.CreateClause)
				contractClauses.PUT("/:id", contractExt.UpdateClause)
				contractClauses.POST("/:id/approve", contractExt.ApproveClause)
			}

			contractOriginals := authed.Group("/contract-originals")
			contractOriginals.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractOriginals.GET("", contractExt.ListOriginals)
				contractOriginals.GET("/:id", contractExt.GetOriginal)
				contractOriginals.POST("", contractExt.CreateOriginal)
				contractOriginals.POST("/:id/archive", contractExt.ArchiveOriginal)
			}

			contractFlows := authed.Group("/contract-flows")
			contractFlows.Use(middleware.RequireModule(authSvc, "finance"))
			{
				contractFlows.POST("", contractExt.CreateFlow)
				contractFlows.POST("/:id/process-step", contractExt.ProcessStep)
			}
		}

		// 签名/印章管理
	sig := authed.Group("/signatures")
	{
		sig.GET("/seals", signature.ListSeals)
		sig.GET("/seals/default", signature.GetDefaultSeal)
		sig.GET("/seals/:id", signature.GetSeal)
		sig.POST("/seals", signature.CreateSeal)
		sig.PUT("/seals/:id", signature.UpdateSeal)
		sig.DELETE("/seals/:id", signature.DeleteSeal)
		sig.PUT("/seals/:id/default", signature.SetDefaultSeal)
		sig.GET("/seals/:id/image", signature.GetSealImage)

		sig.GET("/signatures", signature.ListSignatures)
		sig.GET("/signatures/:id", signature.GetSignature)
		sig.POST("/signatures", signature.CreateSignature)
		sig.DELETE("/signatures/:id", signature.DeleteSignature)
		sig.PUT("/signatures/:id/default", signature.SetDefaultSignature)

		sig.GET("/positions", signature.ListPositions)
		sig.POST("/positions", signature.UpsertPosition)
		sig.DELETE("/positions/:id", signature.DeletePosition)
	}

	// v4.0: WMS/MES生产执行引擎（SN管理/扫码过站/防跳站/产线看板）
	wmsmesEngine := wmsmessvc.NewEngine(deps.DB)
	if err := wmsmesEngine.LoadAdapter(); err != nil {
		deps.Logger.Warn("wmsmes adapter load (run migration first)", zap.Error(err))
	}
	wmsmesHandler := handler.NewWMSMESHandler(wmsmesEngine)
	mes := authed.Group("/mes")
	mes.Use(middleware.RequireModule(authSvc, "production"))
	{
		mes.POST("/adapter/init", wmsmesHandler.InitAdapter)
		mes.GET("/operations", wmsmesHandler.ListOperations)
		mes.GET("/defect-codes", wmsmesHandler.ListDefectCodes)
		mes.POST("/sn/generate", wmsmesHandler.GenerateSNs)
		mes.GET("/sn", wmsmesHandler.ListSNs)
		mes.GET("/sn/:sn", wmsmesHandler.GetSN)
		mes.GET("/sn/:sn/trace", wmsmesHandler.GetSNTrace)
		mes.POST("/scan-pass", wmsmesHandler.ScanPass)
		mes.GET("/pass-records", wmsmesHandler.GetPassRecords)
		mes.GET("/production-lines", wmsmesHandler.ListProductionLines)
		mes.GET("/workstations", wmsmesHandler.ListWorkstations)
		mes.GET("/dashboard", wmsmesHandler.GetDashboardStats)
		mes.GET("/stats", wmsmesHandler.GetProductionStats)

		mes.POST("/test-logs", wmsmesHandler.CreateTestLog)
		mes.GET("/test-logs", wmsmesHandler.ListTestLogs)
		mes.GET("/test-logs/:id", wmsmesHandler.GetTestLog)

		mes.POST("/feeder-configs", wmsmesHandler.UpsertFeederConfig)
		mes.GET("/feeder-configs", wmsmesHandler.ListFeederConfigs)
		mes.GET("/feeder/verify", wmsmesHandler.VerifyFeeding)
		mes.POST("/feeding", wmsmesHandler.RecordFeeding)
		mes.GET("/feeding-records", wmsmesHandler.ListFeedingRecords)

		mes.POST("/equipment/data", wmsmesHandler.RecordEquipmentData)
		mes.GET("/equipment/records", wmsmesHandler.ListEquipmentRecords)
		mes.GET("/equipment/:equipmentId/status", wmsmesHandler.GetEquipmentStatus)
	}
	}

	return r
}

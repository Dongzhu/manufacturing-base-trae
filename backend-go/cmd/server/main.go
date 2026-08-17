package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/api/router"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

// migrateModels 列出所有需要 AutoMigrate 的模型。
// 生产环境应使用 cmd/migrate 显式迁移；AutoMigrate 仅作为开发便利开关。
func migrateModels() []interface{} {
	return []interface{}{
		&model.Organization{},
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Supplier{},
		&model.Material{},
		&model.MaterialFavorite{},
		&model.MaterialRecent{},
		&model.Product{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.ProductionOrder{},
		&model.WorkReport{},
		&model.Warehouse{},
		&model.Inventory{},
		&model.InventoryTransaction{},
		&model.TransferOrder{},
		&model.Customer{},
		&model.SalesOrder{},
		&model.SalesOrderItem{},
		&model.Shipment{},
		&model.ShipmentTrack{},
		&model.DeliveryConfirmation{},
		&model.DeliveryReceipt{},
		&model.Invoice{},
		&model.InvoiceItem{},
		&model.InvoiceRedLetter{},
		&model.InvoiceVerification{},
		&model.InvoiceAttachment{},
		&model.InvoiceCertification{},
		&model.InvoiceOCRResult{},
		&model.CustomsPaymentCertificate{},
		&model.Payment{},
		&model.CashReceipt{},
		&model.CashReceiptWriteOff{},
		&model.CashReceiptSummary{},
		&model.GoodsSettlement{},
		&model.ProjectSettlement{},
		&model.Project{},
		&model.ProjectRelation{},
		&model.GoodsBatch{},
		&model.FieldDocument{},
		&model.OutboundOrder{},
		&model.TraceabilityEvent{},
		&model.SchemaMigration{},
		&model.BOM{},
		&model.BOMItem{},
		&model.BOMSubsystem{},
		&model.BOMProcessRoute{}, // v4.3
		&model.BOMItemSubstitute{},
		&model.BOMItemProcess{},
		&model.BOMVersion{},
		&model.BOMInheritance{},
		&model.BOMAssembly{},
		&model.BOMOverride{},
		&model.BOMSyncRule{},
		&model.BOMChangeNotification{},
		&model.BOMConfigTemplate{},
		&model.BOMConfigRule{},
		&model.BOMBatchOperation{},
		// BOM Studio v4.7: per-BOM 工艺步骤与3D编辑器场景状态
		&model.BOMProcessStep{},
		&model.BOM3DEditorState{},
		// BOM 安全管线模型（沙箱会话/作用域密码/操作前备份/审核队列）
		&model.BOMSandboxSession{},
		&model.BOMScopePassword{},
		&model.BOMOperationBackup{},
		&model.BOMApprovalRequest{},
		// BOM 数据安全编辑与数据保护机制 v3.2 — 新版模型(bom_guard_ 前缀)
		// 与上方 v2 版本(bom_safety.go, bom_sandbox_* 表)并存,本版用 bom_guard_* 表
		&model.BOMGuardPreSnapshot{},
		&model.BOMGuardOperationLog{},
		&model.BOMGuardApprovalRequest{},
		&model.BOMGuardApprovalStep{},
		&model.BOMGuardSandboxSession{},
		&model.BOMGuardRiskRule{},
		&model.QualityTemplate{},
		&model.QualityInspection{},
		&model.BatchLineageEvent{},
		&model.ApprovalRecord{},
		&model.SystemSetting{},
		&model.Contract{},
		&model.ContractParty{},
		&model.ContractItem{},
		&model.ContractSignature{},
		&model.ContractOCRResult{},
		&model.ContractTemplate{},
		&model.ContractVersion{},
		&model.ContractOriginal{},
		&model.ContractClauseLibrary{},
		&model.ContractApprovalFlow{},
		&model.CustomTemplate{},
		&model.TemplateBinding{},
		&model.EntityType{},
		&model.ReportTemplateSample{},
		&model.ReportTemplateField{},
		&model.ReportSampleRevision{},
		&model.ReportFieldDataSource{},
		&model.DocumentFile{},
		&model.Seal{},
		&model.Signature{},
		&model.SignaturePosition{},
		&model.InvoiceTemplate{},
		&model.InvoiceDesign{},
		// 配置表
		&model.NavigationMenu{},
		&model.FieldModule{},
		&model.EntityCapability{},
		&model.EntityLink{},
		&model.ProcessFlow{},
		&model.DisplayLabel{},
		&model.ImportExportTemplate{},
		&model.DashboardWidget{},
		&model.StateMachineConfig{},
		// 通用审计日志(全系统 CRUD 变更追踪)
		&model.AuditLog{},
	}
}

// shouldAutoMigrate 判断是否执行 AutoMigrate。
// 优先级: --auto-migrate flag > AUTO_MIGRATE 环境变量 > 默认关闭。
// 生产环境应通过 cmd/migrate 显式管理 schema，避免启动时意外变更。
func shouldAutoMigrate(flagValue bool) bool {
	if flagValue {
		return true
	}
	v := strings.ToLower(strings.TrimSpace(os.Getenv("AUTO_MIGRATE")))
	return v == "1" || v == "true" || v == "yes"
}

func main() {
	autoMigrateFlag := flag.Bool("auto-migrate", false, "启动时执行 AutoMigrate（默认关闭，开发环境可用）")
	flag.Parse()

	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v\n请先运行: go run ./cmd/migrate up\n并确保 MySQL 已启动", err)
	}

	// 验证数据库连接健康
	if sqlDB, err := database.DB(); err == nil {
		if err := sqlDB.Ping(); err != nil {
			log.Fatalf("数据库 ping 失败: %v", err)
		}
		log.Println("数据库连接健康检查通过")
	}

	if shouldAutoMigrate(*autoMigrateFlag) {
		log.Println("AutoMigrate 已启用，正在检查并更新数据库表结构...")
		for _, m := range migrateModels() {
			if err := database.AutoMigrate(m); err != nil {
				log.Printf("表迁移 %T 警告: %v", m, err)
			}
		}
		log.Println("数据库表结构检查完成")
	} else {
		log.Println("AutoMigrate 已跳过（默认关闭）。如需开发环境自动迁移：传入 --auto-migrate 或设置 AUTO_MIGRATE=1；生产环境请使用 cmd/migrate")
	}

	cacheLayer := cache.New(cfg.RedisAddr, cfg.RedisPassword)

	r := router.New(router.Deps{Config: cfg, DB: database, Cache: cacheLayer})

	addr := ":" + cfg.ServerPort
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 启动服务 - 添加 panic 恢复防止服务意外崩溃
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("服务启动 goroutine panic 恢复: %v", r)
				log.Println("请检查配置并重新启动服务")
			}
		}()

		log.Printf("智造系统 Go 服务启动于 http://localhost%s", addr)
		
		// 检查是否启用HTTPS
		certFile := os.Getenv("TLS_CERT_FILE")
		keyFile := os.Getenv("TLS_KEY_FILE")
		
		if certFile != "" && keyFile != "" {
			// HTTPS模式
			log.Printf("启用HTTPS: cert=%s, key=%s", certFile, keyFile)
			if err := srv.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTPS服务启动失败: %v", err)
			}
		} else {
			// HTTP模式 - 仅允许开发环境
			if gin.Mode() == gin.ReleaseMode {
				log.Println("警告: 生产环境未启用HTTPS，建议配置 TLS_CERT_FILE 和 TLS_KEY_FILE 环境变量")
			}
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("服务启动失败: %v", err)
			}
		}
	}()

	// 等待中断信号优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务...")

	// 停止后台 goroutine（速率限制器清理等）
	router.Shutdown()

	// 5 秒超时强制关闭 HTTP 服务
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("服务关闭异常: %v", err)
	}
	log.Println("服务已停止")
}

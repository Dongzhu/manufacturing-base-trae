package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()

	log.Println("=== Seeding field documents for all 4 modules ===")

	var projects []model.Project
	if err := database.WithContext(ctx).Find(&projects).Error; err != nil {
		log.Fatalf("Failed to query projects: %v", err)
	}
	if len(projects) == 0 {
		log.Fatal("No projects found, please seed projects first")
	}

	log.Printf("Found %d projects", len(projects))

	userID := model.NewID("USER-ADMIN")

	createDeliveryReceipts(ctx, database, projects, userID)
	createInstallations(ctx, database, projects, userID)
	createAcceptances(ctx, database, projects, userID)
	createAssets(ctx, database, projects, userID)

	log.Println("=== Field document seeding completed ===")
}

func createDeliveryReceipts(ctx context.Context, database *gorm.DB, projects []model.Project, userID model.ID) {
	log.Println("--- Creating delivery receipts (交付签收) ---")
	moduleType := "delivery_receipt"
	statuses := []string{"draft", "planned", "pending", "received"}
	signers := []string{"张三", "李四", "王五", "赵六", "钱七"}
	shipmentNos := []string{"SH-2026-001", "SH-2026-002", "SH-2026-003", "SH-2026-004", "SH-2026-005", "SH-2026-006"}

	for i := 0; i < 8; i++ {
		project := projects[i%len(projects)]
		statusIdx := i % len(statuses)
		status := statuses[statusIdx]
		docNo := fmt.Sprintf("DR-2026-%03d", i+1)

		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
			log.Printf("  %s already exists, skipping", docNo)
			continue
		}

		qty := 10 + i*5
		extra := map[string]interface{}{
			"shipment_no":  shipmentNos[i%len(shipmentNos)],
			"signer_name":  signers[i%len(signers)],
			"received_qty": qty,
			"discrepancy":  "",
		}
		if status == "received" {
			extra["discrepancy"] = "无差异，全部完好"
		}

		extData, _ := json.Marshal(extra)
		corrID := model.NewID(fmt.Sprintf("CORR-DR-%03d", i+1))
		doc := model.FieldDocument{
			ID:            model.NewID(idgen.GenerateByModule("field_document")),
			ModuleType:    moduleType,
			FieldDocNo:    docNo,
			ProjectID:     &project.ID,
			CorrelationID: corrID,
			Status:        status,
			Remark:        fmt.Sprintf("项目 %s 货物交付签收单", project.Name),
			ExtData:       extData,
			CreatedBy:     &userID,
			Base: model.Base{
				CreatedAt: time.Now().Add(-time.Duration(7-i) * 24 * time.Hour),
				UpdatedAt: time.Now().Add(-time.Duration(7-i) * 24 * time.Hour),
			},
		}

		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("  Failed to create %s: %v", docNo, err)
		} else {
			log.Printf("  Created: %s (status: %s)", docNo, status)
		}
	}
}

func createInstallations(ctx context.Context, database *gorm.DB, projects []model.Project, userID model.ID) {
	log.Println("--- Creating installations (安装调试) ---")
	moduleType := "installation"
	statuses := []string{"draft", "planned", "in_progress", "completed"}
	technicians := []string{"工程师A", "工程师B", "工程师C", "工程师D"}
	locations := []string{"中控室", "生产车间A", "仓库B", "机房1", "监控中心"}

	for i := 0; i < 8; i++ {
		project := projects[i%len(projects)]
		statusIdx := i % len(statuses)
		status := statuses[statusIdx]
		docNo := fmt.Sprintf("INST-2026-%03d", i+1)

		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
			log.Printf("  %s already exists, skipping", docNo)
			continue
		}

		extra := map[string]interface{}{
			"technician":   technicians[i%len(technicians)],
			"location":     locations[i%len(locations)],
			"debug_result": "",
		}
		if status == "completed" {
			extra["debug_result"] = "安装调试完成，设备运行正常"
		} else if status == "in_progress" {
			extra["debug_result"] = "正在进行设备安装"
		}

		extData, _ := json.Marshal(extra)
		corrID := model.NewID(fmt.Sprintf("CORR-INST-%03d", i+1))
		doc := model.FieldDocument{
			ID:            model.NewID(idgen.GenerateByModule("field_document")),
			ModuleType:    moduleType,
			FieldDocNo:    docNo,
			ProjectID:     &project.ID,
			CorrelationID: corrID,
			Status:        status,
			Remark:        fmt.Sprintf("项目 %s 设备安装调试记录", project.Name),
			ExtData:       extData,
			CreatedBy:     &userID,
			Base: model.Base{
				CreatedAt: time.Now().Add(-time.Duration(6-i) * 24 * time.Hour),
				UpdatedAt: time.Now().Add(-time.Duration(6-i) * 24 * time.Hour),
			},
		}

		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("  Failed to create %s: %v", docNo, err)
		} else {
			log.Printf("  Created: %s (status: %s)", docNo, status)
		}
	}
}

func createAcceptances(ctx context.Context, database *gorm.DB, projects []model.Project, userID model.ID) {
	log.Println("--- Creating acceptances (验收上线) ---")
	moduleType := "acceptance"
	statuses := []string{"draft", "pending", "in_progress", "accepted"}
	signoffs := []string{"验收组张工", "客户代表李总", "监理王工", "项目经理赵总"}
	scores := []int{85, 90, 92, 88, 95, 87}

	for i := 0; i < 8; i++ {
		project := projects[i%len(projects)]
		statusIdx := i % len(statuses)
		status := statuses[statusIdx]
		docNo := fmt.Sprintf("ACC-2026-%03d", i+1)

		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
			log.Printf("  %s already exists, skipping", docNo)
			continue
		}

		goLiveDate := ""
		if status == "accepted" {
			goLiveDate = time.Now().Add(-time.Duration(2-i%3) * 24 * time.Hour).Format("2006-01-02")
		}
		extra := map[string]interface{}{
			"signoff_by":       signoffs[i%len(signoffs)],
			"acceptance_score": scores[i%len(scores)],
			"go_live_date":     goLiveDate,
		}

		extData, _ := json.Marshal(extra)
		corrID := model.NewID(fmt.Sprintf("CORR-ACC-%03d", i+1))
		doc := model.FieldDocument{
			ID:            model.NewID(idgen.GenerateByModule("field_document")),
			ModuleType:    moduleType,
			FieldDocNo:    docNo,
			ProjectID:     &project.ID,
			CorrelationID: corrID,
			Status:        status,
			Remark:        fmt.Sprintf("项目 %s 验收上线报告", project.Name),
			ExtData:       extData,
			CreatedBy:     &userID,
			Base: model.Base{
				CreatedAt: time.Now().Add(-time.Duration(5-i) * 24 * time.Hour),
				UpdatedAt: time.Now().Add(-time.Duration(5-i) * 24 * time.Hour),
			},
		}

		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("  Failed to create %s: %v", docNo, err)
		} else {
			log.Printf("  Created: %s (status: %s)", docNo, status)
		}
	}
}

func createAssets(ctx context.Context, database *gorm.DB, projects []model.Project, userID model.ID) {
	log.Println("--- Creating assets (资产管理) ---")
	moduleType := "asset"
	statuses := []string{"draft", "pending", "active"}
	assetNames := []string{
		"CNC数控加工中心",
		"三坐标测量仪",
		"自动化组装生产线",
		"激光切割机",
		"工业机器人手臂",
		"智能仓储系统",
		"视频监控摄像头",
		"服务器机柜",
	}
	assetValues := []float64{580000, 320000, 1250000, 450000, 280000, 680000, 3500, 85000}
	deprYears := []int{10, 8, 15, 8, 10, 12, 5, 8}

	for i := 0; i < 8; i++ {
		project := projects[i%len(projects)]
		statusIdx := i % len(statuses)
		status := statuses[statusIdx]
		docNo := fmt.Sprintf("ASSET-2026-%03d", i+1)

		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
			log.Printf("  %s already exists, skipping", docNo)
			continue
		}

		extra := map[string]interface{}{
			"asset_name":         assetNames[i%len(assetNames)],
			"asset_value":        assetValues[i%len(assetValues)],
			"depreciation_years": deprYears[i%len(deprYears)],
		}

		extData, _ := json.Marshal(extra)
		corrID := model.NewID(fmt.Sprintf("CORR-ASSET-%03d", i+1))
		doc := model.FieldDocument{
			ID:            model.NewID(idgen.GenerateByModule("field_document")),
			ModuleType:    moduleType,
			FieldDocNo:    docNo,
			ProjectID:     &project.ID,
			CorrelationID: corrID,
			Status:        status,
			Remark:        fmt.Sprintf("项目 %s 固定资产登记卡 - %s", project.Name, assetNames[i%len(assetNames)]),
			ExtData:       extData,
			CreatedBy:     &userID,
			Base: model.Base{
				CreatedAt: time.Now().Add(-time.Duration(4-i) * 24 * time.Hour),
				UpdatedAt: time.Now().Add(-time.Duration(4-i) * 24 * time.Hour),
			},
		}

		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("  Failed to create %s: %v", docNo, err)
		} else {
			log.Printf("  Created: %s (status: %s, name: %s)", docNo, status, extra["asset_name"])
		}
	}
}

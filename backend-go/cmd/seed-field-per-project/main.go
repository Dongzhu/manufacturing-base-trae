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
)

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()

	log.Println("=== Seeding field data per project/batch ===")

	var projects []model.Project
	if err := database.WithContext(ctx).Find(&projects).Error; err != nil {
		log.Fatalf("Failed to query projects: %v", err)
	}
	log.Printf("Found %d projects", len(projects))

	var batches []model.GoodsBatch
	if err := database.WithContext(ctx).Find(&batches).Error; err != nil {
		log.Fatalf("Failed to query batches: %v", err)
	}
	log.Printf("Found %d batches", len(batches))

	userID := model.NewID("USER-ADMIN")

	modules := []struct {
		moduleType string
		statuses   []string
		namePrefix string
	}{
		{"delivery_receipt", []string{"draft", "planned", "pending", "received"}, "DR-PRJ"},
		{"installation", []string{"draft", "planned", "in_progress", "completed"}, "INST-PRJ"},
		{"acceptance", []string{"draft", "pending", "in_progress", "accepted"}, "ACC-PRJ"},
		{"asset", []string{"draft", "pending", "active"}, "ASSET-PRJ"},
	}

	// 为每个项目创建四个工序的数据
	log.Println("\n--- Creating field documents per project ---")
	for _, proj := range projects {
		projID := proj.ID
		for _, mod := range modules {
			existingCount := int64(0)
			database.WithContext(ctx).Model(&model.FieldDocument{}).
				Where("module_type = ? AND project_id = ?", mod.moduleType, projID).
				Count(&existingCount)
			if existingCount > 0 {
				log.Printf("  Project %s: %s already has %d records, skipping", proj.Code, mod.moduleType, existingCount)
				continue
			}

			status := mod.statuses[0]
			docNo := fmt.Sprintf("%s-%s-%03d", mod.namePrefix, proj.Code, 1)
			extra := getModuleExtra(mod.moduleType, proj.Name)
			extData, _ := json.Marshal(extra)
			corrID := model.NewID(fmt.Sprintf("CORR-%s-%s", mod.namePrefix, proj.Code))

			doc := model.FieldDocument{
				ID:            model.NewID(idgen.GenerateByModule("field_document")),
				ModuleType:    mod.moduleType,
				FieldDocNo:    docNo,
				ProjectID:     &projID,
				CorrelationID: corrID,
				Status:        status,
				Remark:        fmt.Sprintf("%s - %s", proj.Name, getModuleRemark(mod.moduleType)),
				ExtData:       extData,
				CreatedBy:     &userID,
				Base: model.Base{
					CreatedAt: time.Now().Add(-time.Duration(24) * time.Hour),
					UpdatedAt: time.Now().Add(-time.Duration(24) * time.Hour),
				},
			}
			if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
				log.Printf("  Failed to create %s for project %s: %v", mod.moduleType, proj.Code, err)
			} else {
				log.Printf("  Created %s for project %s: %s", mod.moduleType, proj.Code, docNo)
			}
		}
	}

	// 为每个批次创建四个工序的数据（关联批次ID）
	log.Println("\n--- Creating field documents per batch ---")
	for _, batch := range batches {
		batchID := batch.ID
		projID := batch.ProjectID
		for _, mod := range modules {
			existingCount := int64(0)
			database.WithContext(ctx).Model(&model.FieldDocument{}).
				Where("module_type = ? AND batch_id = ?", mod.moduleType, batchID).
				Count(&existingCount)
			if existingCount > 0 {
				log.Printf("  Batch %s: %s already has %d records, skipping", batch.LotNo, mod.moduleType, existingCount)
				continue
			}

			status := mod.statuses[len(mod.statuses)-1]
			docNo := fmt.Sprintf("%s-BAT-%s-001", mod.namePrefix, batch.LotNo)
			extra := getModuleExtra(mod.moduleType, batch.MaterialName)
			extData, _ := json.Marshal(extra)
			corrID := batch.CorrelationID
			if corrID == "" {
				corrID = model.NewID(fmt.Sprintf("CORR-BAT-%s-%s", mod.namePrefix, batch.LotNo))
			}

			doc := model.FieldDocument{
				ID:            model.NewID(idgen.GenerateByModule("field_document")),
				ModuleType:    mod.moduleType,
				FieldDocNo:    docNo,
				ProjectID:     &projID,
				BatchID:       &batchID,
				CorrelationID: corrID,
				Status:        status,
				Remark:        fmt.Sprintf("批次 %s %s - %s", batch.LotNo, getModuleRemark(mod.moduleType), batch.MaterialName),
				ExtData:       extData,
				CreatedBy:     &userID,
				Base: model.Base{
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				},
			}
			if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
				log.Printf("  Failed to create %s for batch %s: %v", mod.moduleType, batch.LotNo, err)
			} else {
				log.Printf("  Created %s for batch %s: %s", mod.moduleType, batch.LotNo, docNo)
			}
		}
	}

	// 统计最终数据分布
	log.Println("\n=== Final data distribution ===")
	var total int64
	database.Model(&model.FieldDocument{}).Count(&total)
	log.Printf("Total field_documents: %d", total)

	for _, mod := range modules {
		var count int64
		database.Model(&model.FieldDocument{}).Where("module_type = ?", mod.moduleType).Count(&count)
		log.Printf("  %s: %d records", mod.moduleType, count)
	}

	log.Println("=== Seeding completed ===")
}

func getModuleRemark(moduleType string) string {
	switch moduleType {
	case "delivery_receipt":
		return "货物交付签收单"
	case "installation":
		return "设备安装调试记录"
	case "acceptance":
		return "验收上线报告"
	case "asset":
		return "固定资产登记卡"
	default:
		return "现场记录"
	}
}

func getModuleExtra(moduleType string, name string) map[string]interface{} {
	switch moduleType {
	case "delivery_receipt":
		return map[string]interface{}{
			"shipment_no":  fmt.Sprintf("SH-AUTO-%d", time.Now().Unix()%1000),
			"signer_name":  "现场签收人",
			"received_qty": 1,
			"discrepancy":  "无差异",
		}
	case "installation":
		return map[string]interface{}{
			"technician":   "安装工程师",
			"location":     "项目现场",
			"debug_result": "安装调试完成",
		}
	case "acceptance":
		return map[string]interface{}{
			"signoff_by":       "验收组",
			"acceptance_score": 90,
			"go_live_date":     time.Now().Format("2006-01-02"),
		}
	case "asset":
		return map[string]interface{}{
			"asset_name":         name,
			"asset_value":        100000.00,
			"depreciation_years": 10,
		}
	default:
		return map[string]interface{}{}
	}
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	ctx := context.Background()

	log.Println("=== 开始插入交付签收数据 (field_documents, module=delivery) ===")

	var projects []model.Project
	if err := database.WithContext(ctx).Find(&projects).Error; err != nil {
		log.Fatalf("查询项目失败: %v", err)
	}
	if len(projects) == 0 {
		log.Fatal("没有找到项目数据，请先 seed 项目")
	}
	log.Printf("找到 %d 个项目", len(projects))

	var batches []model.GoodsBatch
	if err := database.WithContext(ctx).Find(&batches).Error; err != nil {
		log.Fatalf("查询批次失败: %v", err)
	}
	log.Printf("找到 %d 个批次", len(batches))

	var users []model.User
	if err := database.WithContext(ctx).Find(&users).Error; err != nil {
		log.Fatalf("查询用户失败: %v", err)
	}
	var userID *model.ID
	if len(users) > 0 {
		uid := users[0].ID
		userID = &uid
	}

	insertCount := 0
	skipCount := 0
	failCount := 0

	targetCount := 100
	statuses := []string{"draft", "pending", "in_transit", "delivered", "received", "confirmed", "rejected"}
	signers := []string{"张三", "李四", "王五", "赵六", "钱七", "孙八", "周九", "吴十", "郑工", "冯工"}
	transportMethods := []string{"公路运输", "铁路运输", "专车配送", "快递", "空运", "自提"}
	packageTypes := []string{"木箱", "纸箱", "托盘", "裸装", "集装箱", "铁箱"}
	checkResults := []string{"外观完好", "数量正确", "规格正确", "全部合格", "轻微破损", "标签清晰", "包装完好", "无异常"}
	locations := []string{
		"项目现场A区", "项目现场B区", "仓库1号", "仓库2号", "中控室",
		"配电房", "变电站", "施工区域", "临时仓库", "指定地点",
	}
	weatherConditions := []string{"晴", "多云", "阴", "小雨", "晴热", "多云转晴"}
	deliveryItems := []string{
		"断路器", "变压器", "隔离开关", "互感器", "避雷器",
		"开关柜", "电缆", "母线", "绝缘子", "金具",
		"配电箱", "铁塔构件", "监测装置", "传感器", "控制器",
		"UPS电源", "直流屏", "电容器", "电抗器", "SVG装置",
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < targetCount; i++ {
		docNo := fmt.Sprintf("DLV-2026-%04d", i+1)

		// 幂等检查：通过 field_doc_no 去重
		var existing model.FieldDocument
		if err := database.WithContext(ctx).Where("field_doc_no = ?", docNo).First(&existing).Error; err == nil {
			skipCount++
			continue
		}

		// 关联项目
		project := projects[i%len(projects)]
		projectID := project.ID

		// 关联批次（如果有批次数据）
		var batchID *model.ID
		if len(batches) > 0 {
			b := batches[i%len(batches)]
			batchID = &b.ID
		}

		status := statuses[i%len(statuses)]
		deliveryDate := time.Now().Add(-time.Duration(30-i%30) * 24 * time.Hour)
		receivedDate := deliveryDate.Add(time.Duration(1+rng.Intn(3)) * 24 * time.Hour)

		itemName := deliveryItems[i%len(deliveryItems)]
		qty := 1 + rng.Intn(100)
		receivedQty := qty
		discrepancy := ""
		if status == "rejected" || (status == "received" && rng.Intn(10) == 0) {
			receivedQty = qty - rng.Intn(5) - 1
			discrepancy = fmt.Sprintf("实际收货 %d 件，差异 %d 件", receivedQty, qty-receivedQty)
		}

		extra := map[string]interface{}{
			"delivery_date":      deliveryDate.Format("2006-01-02"),
			"received_date":      receivedDate.Format("2006-01-02"),
			"signer_name":        signers[i%len(signers)],
			"transport_method":   transportMethods[i%len(transportMethods)],
			"package_type":       packageTypes[i%len(packageTypes)],
			"delivery_item":      itemName,
			"quantity":           qty,
			"received_quantity":  receivedQty,
			"discrepancy":        discrepancy,
			"check_result":       checkResults[i%len(checkResults)],
			"location":           locations[i%len(locations)],
			"weather":            weatherConditions[i%len(weatherConditions)],
			"vehicle_no":         fmt.Sprintf("沪A%05d", 10000+i),
			"driver_name":        fmt.Sprintf("司机%02d", i%30+1),
			"contact_phone":      fmt.Sprintf("138%08d", 10000000+i),
			"delivery_company":   fmt.Sprintf("物流公司%02d", i%10+1),
			"waybill_no":         fmt.Sprintf("WB%010d", 2026000001+i),
			"package_count":      qty/(rng.Intn(4)+1) + 1,
			"temperature":        15 + rng.Intn(25),
			"humidity":           30 + rng.Intn(50),
			"is_urgent":          rng.Intn(5) == 0,
			"has_insurance":      rng.Intn(3) == 0,
			"insurance_amount":   float64(rng.Intn(500000)) + 10000,
			"inspection_report":  fmt.Sprintf("REPORT-%06d", i+1),
			"remarks":            fmt.Sprintf("%s 交付签收，%s", itemName, checkResults[i%len(checkResults)]),
		}
		extData, _ := json.Marshal(extra)

		corrID := model.NewID(idgen.GenerateByModule("field_document"))
		doc := model.FieldDocument{
			ID:            model.NewID(idgen.GenerateByModule("field_document")),
			ModuleType:    "delivery",
			FieldDocNo:    docNo,
			ProjectID:     &projectID,
			BatchID:       batchID,
			CorrelationID: corrID,
			Status:        status,
			ExtData:       extData,
			Remark:        fmt.Sprintf("项目 %s - %s 交付签收单", project.Name, itemName),
			CreatedBy:     userID,
			Base: model.Base{
				CreatedAt: deliveryDate,
				UpdatedAt: receivedDate,
			},
		}

		if err := database.WithContext(ctx).Create(&doc).Error; err != nil {
			log.Printf("  插入失败 %s: %v", docNo, err)
			failCount++
		} else {
			insertCount++
			if insertCount <= 10 || insertCount%20 == 0 {
				log.Printf("  已插入: %s (status: %s, project: %s, item: %s)", docNo, status, project.Name, itemName)
			}
		}
	}

	log.Println("=== 交付签收数据插入完成 ===")
	log.Printf("插入: %d  跳过(已存在): %d  失败: %d", insertCount, skipCount, failCount)
}
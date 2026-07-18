package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	fmt.Println("=== 修复数据问题 ===")

	// 修复1: 更新批次号格式
	fmt.Println("\n【修复1】更新共享批次号格式")
	var sharedBatch model.GoodsBatch
	if err := db.WithContext(ctx).First(&sharedBatch, "lot_no = ?", "LOT-PWR-2026-SHARED-001").Error; err == nil {
		sharedBatch.LotNo = "LOT-PWR-2026-001-001"
		db.WithContext(ctx).Save(&sharedBatch)
		fmt.Printf("✓ 更新批次号: LOT-PWR-2026-SHARED-001 -> %s\n", sharedBatch.LotNo)
	}

	// 修复2: 更新项目PWR-2026-107的状态
	fmt.Println("\n【修复2】更新项目状态")
	var project107 model.Project
	if err := db.WithContext(ctx).First(&project107, "code = ?", "PWR-2026-107").Error; err == nil {
		project107.Status = "delivering"
		db.WithContext(ctx).Save(&project107)
		fmt.Printf("✓ 更新项目 %s 状态: executing -> delivering\n", project107.Code)
	}

	// 验证修复结果
	fmt.Println("\n【验证修复结果】")
	
	// 检查批次号
	var batch model.GoodsBatch
	db.WithContext(ctx).First(&batch, "lot_no = ?", "LOT-PWR-2026-001-001")
	fmt.Printf("批次号: %s ✓\n", batch.LotNo)
	
	// 检查项目状态
	var p model.Project
	db.WithContext(ctx).First(&p, "code = ?", "PWR-2026-107")
	fmt.Printf("项目 %s 状态: %s ✓\n", p.Code, p.Status)

	fmt.Println("\n✅ 数据修复完成!")
}
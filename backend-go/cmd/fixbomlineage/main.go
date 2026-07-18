package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/service/production"
)

func main() {
	fmt.Println("============================================")
	fmt.Println(" BOM三级结构自动修复工具")
	fmt.Println("============================================")
	_ = godotenv.Load(".env")
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	gdb := db.MustConnect(dsn)
	ctx := context.Background()

	gdb.Exec("SET FOREIGN_KEY_CHECKS=0")

	var projects []model.Project
	gdb.Find(&projects)
	fmt.Printf("找到 %d 个项目，开始修复BOM链路...\n", len(projects))

	svc := production.NewBOMLineageService(gdb)
	for _, proj := range projects {
		if err := svc.EnsureProjectBOMs(ctx, proj.ID); err != nil {
			fmt.Printf("  项目 %s 修复失败: %v\n", proj.Code, err)
		} else {
			fmt.Printf("  ✅ 项目 %s BOM链路已修复\n", proj.Code)
		}
	}

	var projBOM, batchBOM, prodBOM, inherit int64
	gdb.Model(&model.BOM{}).Where("bom_scope = ?", "project").Count(&projBOM)
	gdb.Model(&model.BOM{}).Where("bom_scope = ?", "batch").Count(&batchBOM)
	gdb.Model(&model.BOM{}).Where("bom_scope = ?", "product").Count(&prodBOM)
	gdb.Model(&model.BOMInheritance{}).Count(&inherit)
	fmt.Printf("\n========== 修复后统计 ==========\n")
	fmt.Printf("  项目级BOM: %d\n", projBOM)
	fmt.Printf("  批次级BOM: %d\n", batchBOM)
	fmt.Printf("  产品级BOM: %d\n", prodBOM)
	fmt.Printf("  BOM继承关系: %d\n", inherit)

	gdb.Exec("SET FOREIGN_KEY_CHECKS=1")
	fmt.Println("\n✅ BOM链路修复完成!")
	os.Exit(0)
}

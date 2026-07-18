package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/model"
)

func main() {
	// 加载.env文件
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	// 加载配置
	cfg := config.Load()

	fmt.Println("=== 检查服务器使用的数据库配置 ===")
	fmt.Printf("DB_DSN: %s\n", cfg.DBDSN)

	// 连接数据库
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		os.Exit(1)
	}

	// 检查项目表
	var count int64
	database.Model(&model.Project{}).Count(&count)
	fmt.Printf("\n项目数量: %d\n", count)

	if count > 0 {
		var projects []model.Project
		database.Order("created_at DESC").Limit(50).Find(&projects)
		fmt.Println("\n所有项目:")
		for i, p := range projects {
			fmt.Printf("%d. ID: %s, Code: %s, Name: %s, Status: %s\n",
				i+1, p.ID, p.Code, p.Name, p.Status)
		}
	}
}

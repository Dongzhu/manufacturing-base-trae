package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	fmt.Println("=== 模拟服务端查询用户 ===")

	cfg := config.Load()
	fmt.Printf("服务DSN: %s\n", cfg.DBDSN)

	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	fmt.Println("\n【1】查询用户 'admin'")
	var user model.User
	err = db.WithContext(context.Background()).Preload("Roles").Where("username = ?", "admin").First(&user).Error
	if err != nil {
		fmt.Printf("✗ 查询失败: %v\n", err)
		return
	}

	fmt.Println("✓ 查询成功")
	fmt.Printf("  用户ID: %s\n", user.ID)
	fmt.Printf("  用户名: %s\n", user.Username)
	fmt.Printf("  密码哈希: %s\n", user.PasswordHash)
	fmt.Printf("  是否激活: %v\n", user.IsActive)
	fmt.Printf("  角色数: %d\n", len(user.Roles))

	fmt.Println("\n【2】尝试用空用户名查询")
	var user2 model.User
	err = db.WithContext(context.Background()).Preload("Roles").Where("username = ?", "").First(&user2).Error
	if err != nil {
		fmt.Printf("查询空用户名结果: %v\n", err)
	}

	fmt.Println("\n【3】检查数据库表结构")
	var columns []struct {
		Field string `gorm:"column:Field"`
		Type  string `gorm:"column:Type"`
	}
	db.Raw("DESCRIBE users").Scan(&columns)
	fmt.Println("users表字段:")
	for _, col := range columns {
		fmt.Printf("  %s: %s\n", col.Field, col.Type)
	}
}

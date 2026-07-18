package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	fmt.Println("=== 测试服务数据库配置 ===")

	cfg := config.Load()
	fmt.Printf("\n服务配置的DSN: %s\n", cfg.DBDSN)

	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}
	fmt.Println("✓ 数据库连接成功")

	fmt.Println("\n【1】检查用户表")
	var count int64
	db.Raw("SELECT COUNT(*) FROM users").Scan(&count)
	fmt.Printf("用户总数: %d\n", count)

	if count > 0 {
		var user struct {
			Username     string `gorm:"column:username"`
			PasswordHash string `gorm:"column:password_hash"`
			IsActive     int    `gorm:"column:is_active"`
		}
		db.Raw("SELECT username, password_hash, is_active FROM users WHERE username = ?", "admin").Scan(&user)
		fmt.Printf("\n管理员用户信息:\n")
		fmt.Printf("  用户名: %s\n", user.Username)
		fmt.Printf("  是否激活: %d\n", user.IsActive)
		fmt.Printf("  密码哈希: %s\n", user.PasswordHash)

		fmt.Println("\n【2】验证密码")
		password := "123456"
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			fmt.Printf("✗ 密码验证失败: %v\n", err)
		} else {
			fmt.Println("✓ 密码验证成功")
		}

		fmt.Println("\n【3】使用GORM查询用户")
		var gormUser model.User
		err = db.WithContext(context.Background()).Preload("Roles").Where("username = ?", "admin").First(&gormUser).Error
		if err != nil {
			fmt.Printf("✗ GORM查询失败: %v\n", err)
		} else {
			fmt.Printf("✓ GORM查询成功\n")
			fmt.Printf("  用户ID: %s\n", gormUser.ID)
			fmt.Printf("  用户名: %s\n", gormUser.Username)
			fmt.Printf("  是否激活: %v\n", gormUser.IsActive)
			fmt.Printf("  角色数: %d\n", len(gormUser.Roles))
		}
	}
}

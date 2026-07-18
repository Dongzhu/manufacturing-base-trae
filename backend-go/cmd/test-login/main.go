package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	username := flag.String("username", "admin", "用户名")
	password := flag.String("password", "admin123", "密码")
	flag.Parse()

	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	fmt.Println("=== 模拟完整登录流程 ===")

	fmt.Printf("用户名: %s\n", *username)
	fmt.Printf("密码: %s\n", *password)

	fmt.Println("【1】查询用户")
	var user model.User
	err = db.WithContext(context.Background()).Preload("Roles").Where("username = ?", username).First(&user).Error
	if err != nil {
		fmt.Printf("✗ 查询用户失败: %v\n", err)
		return
	}
	fmt.Printf("✓ 找到用户: %s\n", user.Username)
	fmt.Printf("  用户ID: %s\n", user.ID)
	fmt.Printf("  是否激活: %v\n", user.IsActive)

	fmt.Println("\n【2】验证密码")
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*password))
	if err != nil {
		fmt.Printf("✗ 密码验证失败: %v\n", err)
		return
	}
	fmt.Println("✓ 密码验证成功")

	fmt.Println("\n【3】生成JWT token")
	jwt := jwtmgr.NewManager("dev-secret-change-in-production", 86400)

	roles := []string{"admin"}
	token, err := jwt.Sign(user.ID.String(), user.Username, roles)
	if err != nil {
		fmt.Printf("✗ 生成token失败: %v\n", err)
		return
	}
	fmt.Printf("✓ Token生成成功\n")
	fmt.Printf("  Token长度: %d\n", len(token))
	fmt.Printf("  Token: %s\n", token)

	fmt.Println("\n=== 登录流程完成 ===")
}

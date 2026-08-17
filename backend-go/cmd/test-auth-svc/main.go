package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/config"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
	jwtmgr "github.com/manufacturing-base/backend-go/internal/pkg/jwt"
	"github.com/manufacturing-base/backend-go/internal/pkg/ratelimit"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	fmt.Println("=== 测试认证服务 ===")

	cfg := config.Load()
	fmt.Printf("DSN: %s\n", cfg.DBDSN)

	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}
	fmt.Println("✓ 数据库连接成功")

	jwt := jwtmgr.NewManager(cfg.JWTSecret, 86400)
	loginRateLimiter := ratelimit.NewLoginRateLimiter()
	authService := authsvc.NewService(db, jwt, loginRateLimiter)

	fmt.Println("\n【测试登录】")
	fmt.Println("用户名: admin")
	fmt.Println("密码: 123456")

	result, err := authService.Login(context.Background(), "admin", "123456", "127.0.0.1")
	if err != nil {
		fmt.Printf("✗ 登录失败: %v\n", err)
		return
	}

	fmt.Println("✓ 登录成功")
	fmt.Printf("  AccessToken长度: %d\n", len(result.AccessToken))
	fmt.Printf("  RefreshToken长度: %d\n", len(result.RefreshToken))
	fmt.Printf("  用户ID: %s\n", result.User.ID)
	fmt.Printf("  用户名: %s\n", result.User.Username)
	fmt.Printf("  角色: %v\n", result.User.Roles)
}

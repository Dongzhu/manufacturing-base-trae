package main

import (
	"flag"
	"fmt"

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

	fmt.Println("=== 重置管理员密码 ===")

	hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("生成密码哈希失败: %v\n", err)
		return
	}

	fmt.Printf("用户名: %s\n", *username)
	fmt.Printf("原始密码: %s\n", *password)
	fmt.Printf("加密后的哈希: %s\n\n", string(hash))

	err = db.Exec("UPDATE users SET password_hash = ? WHERE username = ?", string(hash), *username).Error
	if err != nil {
		fmt.Printf("更新密码失败: %v\n", err)
		return
	}

	fmt.Println("✓ 密码已重置")
	fmt.Printf("登录信息:\n  用户名: %s\n  密码: %s\n", *username, *password)
}

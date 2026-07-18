package main

import (
	"fmt"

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

	fmt.Println("=== 调试用户数据 ===")

	var users []struct {
		ID           string `gorm:"column:id"`
		Username     string `gorm:"column:username"`
		PasswordHash string `gorm:"column:password_hash"`
		DisplayName  string `gorm:"column:display_name"`
		IsActive     int    `gorm:"column:is_active"`
	}
	db.Raw("SELECT id, username, password_hash, display_name, is_active FROM users").Scan(&users)

	fmt.Printf("用户总数: %d\n\n", len(users))
	for _, u := range users {
		fmt.Printf("用户ID: %s\n", u.ID)
		fmt.Printf("用户名: '%s'\n", u.Username)
		fmt.Printf("显示名称: %s\n", u.DisplayName)
		fmt.Printf("密码哈希长度: %d\n", len(u.PasswordHash))
		fmt.Printf("是否激活: %d\n", u.IsActive)
		fmt.Printf("密码哈希前50字符: %s\n", u.PasswordHash[:min(len(u.PasswordHash), 50)])
		fmt.Println()
	}

	fmt.Println("=== 检查用户名查询 ===")
	var count int64
	db.Raw("SELECT COUNT(*) FROM users WHERE username = ?", "admin").Scan(&count)
	fmt.Printf("查询 username='admin' 结果: %d 条记录\n", count)

	db.Raw("SELECT COUNT(*) FROM users WHERE username = ?", "ADMIN").Scan(&count)
	fmt.Printf("查询 username='ADMIN' 结果: %d 条记录\n", count)

	fmt.Println("\n=== 检查用户角色关联 ===")
	var userRoles []struct {
		UserID string `gorm:"column:user_id"`
		RoleID string `gorm:"column:role_id"`
	}
	db.Raw("SELECT user_id, role_id FROM user_roles").Scan(&userRoles)
	fmt.Printf("用户角色关联数: %d\n", len(userRoles))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

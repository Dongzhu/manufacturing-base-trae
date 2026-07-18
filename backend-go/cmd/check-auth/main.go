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

	fmt.Println("=== 检查认证相关数据 ===")

	fmt.Println("【1】检查管理员用户详情")
	var admin struct {
		ID           string `gorm:"column:id"`
		Username     string `gorm:"column:username"`
		Email        string `gorm:"column:email"`
		DisplayName  string `gorm:"column:display_name"`
		IsActive     int    `gorm:"column:is_active"`
		PasswordHash string `gorm:"column:password_hash"`
	}
	db.Raw("SELECT id, username, email, display_name, is_active, password_hash FROM users WHERE id = ?", "00000000-0000-0000-0000-000000000001").Scan(&admin)
	
	fmt.Printf("  用户ID: %s\n", admin.ID)
	fmt.Printf("  用户名: %s\n", admin.Username)
	fmt.Printf("  邮箱: %s\n", admin.Email)
	fmt.Printf("  显示名称: %s\n", admin.DisplayName)
	fmt.Printf("  是否激活: %d (1=是, 0=否)\n", admin.IsActive)
	
	if admin.IsActive != 1 {
		fmt.Println("\n  ✗ 用户未激活，需要激活...")
		err = db.Exec("UPDATE users SET is_active = 1 WHERE id = ?", "00000000-0000-0000-0000-000000000001").Error
		if err != nil {
			fmt.Printf("    激活失败: %v\n", err)
		} else {
			fmt.Println("    ✓ 用户已激活")
		}
	} else {
		fmt.Println("  ✓ 用户已激活")
	}

	if admin.PasswordHash == "" {
		fmt.Println("\n  ✗ 密码为空，需要设置密码...")
		err = db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`,
			"$2a$10$N9qo8uLOickgx2ZMRZoMye.IjzqAKL9xL5jvMFVdNJHvGCgTq/VEq",
			"00000000-0000-0000-0000-000000000001").Error
		if err != nil {
			fmt.Printf("    设置密码失败: %v\n", err)
		} else {
			fmt.Println("    ✓ 密码已设置")
			fmt.Println("    默认密码: 123456")
		}
	} else {
		fmt.Println("  ✓ 密码已设置")
	}

	fmt.Println("\n【2】检查角色数据")
	var roles []struct {
		ID   string `gorm:"column:id"`
		Code string `gorm:"column:code"`
		Name string `gorm:"column:name"`
	}
	db.Raw("SELECT id, code, name FROM roles").Scan(&roles)
	fmt.Printf("  角色总数: %d\n", len(roles))
	for _, role := range roles {
		fmt.Printf("    - %s (%s): %s\n", role.ID, role.Code, role.Name)
	}

	fmt.Println("\n【3】检查用户角色关联")
	var userRoles []struct {
		RoleID string `gorm:"column:role_id"`
	}
	db.Raw("SELECT role_id FROM user_roles WHERE user_id = ?", "00000000-0000-0000-0000-000000000001").Scan(&userRoles)
	fmt.Printf("  用户角色数: %d\n", len(userRoles))
	for _, ur := range userRoles {
		var role struct {
			Code string `gorm:"column:code"`
			Name string `gorm:"column:name"`
		}
		db.Raw("SELECT code, name FROM roles WHERE id = ?", ur.RoleID).Scan(&role)
		fmt.Printf("    - %s (%s)\n", role.Code, role.Name)
	}

	fmt.Println("\n=== 检查完成 ===")
	fmt.Println("\n登录信息:")
	fmt.Println("  用户名: admin")
	fmt.Println("  密码: 123456")
}

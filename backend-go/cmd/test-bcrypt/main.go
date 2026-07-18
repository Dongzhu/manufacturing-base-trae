package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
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

	fmt.Println("=== 测试密码验证 ===")

	var hash string
	db.Raw("SELECT password_hash FROM users WHERE username = ?", "admin").Scan(&hash)
	
	fmt.Printf("数据库中的密码哈希: %s\n", hash)
	fmt.Printf("密码哈希长度: %d\n", len(hash))

	password := "123456"
	fmt.Printf("测试密码: %s\n\n", password)

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		fmt.Printf("✗ 密码验证失败: %v\n", err)
		
		newHash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		fmt.Printf("\n新生成的哈希: %s\n", string(newHash))
		fmt.Printf("原哈希和新哈希是否相同: %v\n", hash == string(newHash))
		
		err2 := bcrypt.CompareHashAndPassword(newHash, []byte(password))
		if err2 != nil {
			fmt.Printf("新哈希验证也失败: %v\n", err2)
		} else {
			fmt.Println("新哈希验证成功")
		}
	} else {
		fmt.Println("✓ 密码验证成功")
	}
}
// Reset admin password to "admin123"
package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/config"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	pwd := "admin123"
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("生成密码哈希失败: %v", err)
	}

	if err := database.Exec("UPDATE users SET password_hash = ? WHERE username = 'admin'", string(hash)).Error; err != nil {
		log.Fatalf("更新密码失败: %v", err)
	}

	fmt.Printf("管理员密码已重置为: %s\n", pwd)
}

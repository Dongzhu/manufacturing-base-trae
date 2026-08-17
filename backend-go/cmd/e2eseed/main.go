// Reset all users' password to admin123
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}

	const newPwd = "admin123"
	hash, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.MinCost)
	if err != nil {
		log.Fatalf("hash: %v", err)
	}
	hashStr := string(hash)

	// 仅更新 admin 与 factory 两个常用账号
	//（用 IN (...) 形式更高效，避免遍历返回结果逐条 update）
	res := database.Exec(
		"UPDATE users SET password_hash = ? WHERE username IN ('admin','factory','operator','approver','viewer','tester','manager','engineer')",
		hashStr,
	)
	if res.Error != nil {
		log.Fatalf("update: %v", res.Error)
	}
	fmt.Printf("✓ 已将 %d 个常用账号的密码重置为 %q\n", res.RowsAffected, newPwd)

	// 同时对所有用户做一次兜底更新（用于包含上述列表之外账号的场景）
	var total int64
	database.Raw("SELECT COUNT(*) FROM users").Scan(&total)
	if total > res.RowsAffected {
		database.Exec("UPDATE users SET password_hash = ?", hashStr)
		fmt.Printf("✓ 兜底更新：已将全部 %d 个用户的密码统一为 %q\n", total, newPwd)
	}

	// 列出最终结果
	rows, err := database.Raw("SELECT id, username, email FROM users ORDER BY username").Rows()
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	defer func() { _ = rows.Close() }()
	fmt.Println("\n当前用户列表：")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("%-38s %-15s %-30s\n", "ID", "USERNAME", "EMAIL")
	fmt.Println(strings.Repeat("-", 70))
	for rows.Next() {
		var id, username, email string
		_ = rows.Scan(&id, &username, &email)
		fmt.Printf("%-38s %-15s %-30s\n", id, username, email)
	}
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("\n所有用户密码已统一为：%s\n", newPwd)
}

// 执行 000024 交叉节点增强迁移
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "连接失败: %v\n", err)
		os.Exit(1)
	}
	sqlBytes, err := os.ReadFile("../database/migrations/000024_cross_node_enhancements.up.sql")
	if err != nil {
		sqlBytes, err = os.ReadFile("database/migrations/000024_cross_node_enhancements.up.sql")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取迁移文件失败: %v\n", err)
		os.Exit(1)
	}
	for _, stmt := range strings.Split(string(sqlBytes), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		if err := db.Exec(stmt).Error; err != nil {
			if strings.Contains(err.Error(), "Duplicate column") || strings.Contains(err.Error(), "already exists") {
				fmt.Printf("跳过（已存在）: %s...\n", stmt[:min(60, len(stmt))])
				continue
			}
			fmt.Fprintf(os.Stderr, "执行失败: %v\nSQL: %s\n", err, stmt[:min(120, len(stmt))])
			os.Exit(1)
		}
	}
	fmt.Println("✅ 000024 迁移执行完成")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

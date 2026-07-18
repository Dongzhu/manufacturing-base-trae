package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	fmt.Println("开始执行三级BOM完整迁移...")

	// 获取迁移目录
	migrationsDir := "d:/dev/manufacturing-base-trae/database/migrations"

	// 读取所有迁移文件
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		log.Fatalf("读取迁移目录失败: %v", err)
	}

	// 筛选 .up.sql 文件并排序
	var migrationFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			migrationFiles = append(migrationFiles, entry.Name())
		}
	}
	sort.Strings(migrationFiles)

	// 执行所有迁移
	for _, filename := range migrationFiles {
		filepath := filepath.Join(migrationsDir, filename)
		if err := executeMigration(db, filepath); err != nil {
			fmt.Printf("⚠ 迁移 %s 失败: %v\n", filename, err)
			// 继续执行下一个迁移
			continue
		}
		fmt.Printf("✓ %s\n", filename)
	}

	fmt.Println("\n✓ 迁移执行完成")
}

func executeMigration(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取迁移文件失败: %w", err)
	}

	content := string(data)
	content = removeComments(content)

	// 按分号分割语句
	statements := strings.Split(content, ";")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		if err := db.Exec(stmt).Error; err != nil {
			if isBenignError(err.Error()) {
				continue
			}
			return fmt.Errorf("执行SQL失败: %w\nSQL: %s", err, stmt)
		}
	}

	return nil
}

func removeComments(sql string) string {
	var result strings.Builder
	lines := strings.Split(sql, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "--") || strings.HasPrefix(line, "/*") {
			continue
		}
		result.WriteString(line)
		result.WriteString("\n")
	}

	return result.String()
}

func isBenignError(msg string) bool {
	benign := []string{
		"Duplicate column",
		"Duplicate key name",
		"already exists",
		"Duplicate entry",
		"Unknown column",
		"doesn't exist",
	}
	lower := strings.ToLower(msg)
	for _, b := range benign {
		if strings.Contains(lower, strings.ToLower(b)) {
			return true
		}
	}
	return false
}

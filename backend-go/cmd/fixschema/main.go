package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Ping数据库失败: %v", err)
	}

	fmt.Println("开始修复 goods_batches 表...")

	// 1. 添加 project_name 字段（如果不存在）
	var colCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
		WHERE table_schema = DATABASE() AND table_name = 'goods_batches' AND column_name = 'project_name'
	`).Scan(&colCount)
	if err != nil {
		log.Printf("检查 project_name 字段失败: %v", err)
	} else if colCount == 0 {
		_, err = db.Exec(`ALTER TABLE goods_batches ADD COLUMN project_name VARCHAR(200) NOT NULL DEFAULT '' AFTER project_id`)
		if err != nil {
			log.Printf("添加 project_name 字段失败: %v", err)
		} else {
			fmt.Println("✓ 已添加 project_name 字段")
		}
	} else {
		fmt.Println("✓ project_name 字段已存在")
	}

	// 2. 确保 material_name 字段有默认空字符串
	_, err = db.Exec(`ALTER TABLE goods_batches MODIFY COLUMN material_name VARCHAR(200) NOT NULL DEFAULT ''`)
	if err != nil {
		log.Printf("修改 material_name 默认值失败（可能已是正确状态）: %v", err)
	} else {
		fmt.Println("✓ material_name 默认值已设置")
	}

	// 3. 确保 project_name 字段有默认空字符串
	_, err = db.Exec(`ALTER TABLE goods_batches MODIFY COLUMN project_name VARCHAR(200) NOT NULL DEFAULT ''`)
	if err != nil {
		log.Printf("修改 project_name 默认值失败: %v", err)
	} else {
		fmt.Println("✓ project_name 默认值已设置")
	}

	// 4. 更新历史NULL数据
	_, err = db.Exec(`UPDATE goods_batches SET material_name = '' WHERE material_name IS NULL`)
	if err != nil {
		log.Printf("更新 material_name NULL 数据警告: %v", err)
	} else {
		fmt.Println("✓ 历史 material_name NULL 数据已更新")
	}

	_, err = db.Exec(`UPDATE goods_batches SET project_name = '' WHERE project_name IS NULL`)
	if err != nil {
		log.Printf("更新 project_name NULL 数据警告: %v", err)
	} else {
		fmt.Println("✓ 历史 project_name NULL 数据已更新")
	}

	// 5. 显示表结构确认
	fmt.Println("\n当前 goods_batches 表关键字段:")
	rows, err := db.Query(`DESCRIBE goods_batches`)
	if err == nil {
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var field, colType, null, key, extra string
			var def sql.NullString
			if err := rows.Scan(&field, &colType, &null, &key, &def, &extra); err == nil {
				if field == "material_name" || field == "project_name" || field == "material_id" || field == "project_id" {
					defVal := "NULL"
					if def.Valid {
						defVal = def.String
					}
					fmt.Printf("  %-20s %-20s NULL=%s  DEFAULT=%s\n", field, colType, null, defVal)
				}
			}
		}
	}

	fmt.Println("\n修复完成！")
}

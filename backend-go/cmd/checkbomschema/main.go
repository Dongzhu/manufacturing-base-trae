package main

import (
	"fmt"
	"log"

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

	// 查询 boms 表结构
	rows, err := db.Raw("SHOW COLUMNS FROM boms").Rows()
	if err != nil {
		log.Fatalf("查询 boms 表结构失败: %v", err)
	}
	defer func() { _ = rows.Close() }()

	fmt.Println("boms 表字段:")
	for rows.Next() {
		var field, colType, null, key string
		var defaultVal, extra interface{}
		if err := rows.Scan(&field, &colType, &null, &key, &defaultVal, &extra); err != nil {
			log.Printf("扫描行失败: %v", err)
			continue
		}
		fmt.Printf("  %s (%s)\n", field, colType)
	}
}

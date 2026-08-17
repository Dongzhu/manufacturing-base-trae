// 测试 BOMItem CustomFields 字段存储
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 测试不同 JSON 值
	tests := []string{
		"null",
		"{}",
		"[]",
		"",
		"{\"key\":\"val\"}",
	}
	for _, v := range tests {
		var result string
		err := db.QueryRow("SELECT CAST(? AS JSON)", v).Scan(&result)
		fmt.Printf("Input: %q -> ", v)
		if err != nil {
			fmt.Printf("ERR: %v\n", err)
		} else {
			fmt.Printf("OK: %s\n", result)
		}
	}

	// 看 bom_items 表 custom_fields 列的现有值
	rows, err := db.Query("SELECT id, custom_fields, model_3d FROM bom_items WHERE bom_id='6e01c793-e906-44d3-8fe0-c4b509879fb8'")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	fmt.Println("\nExisting bom_items rows for 6e01c793:")
	for rows.Next() {
		var id, cf, m3d sql.NullString
		rows.Scan(&id, &cf, &m3d)
		fmt.Printf("  id=%s custom_fields=%q model_3d=%q\n", id.String, cf.String, m3d.String)
	}

	// 看 bom_items 表的字段定义
	rows2, err := db.Query("SHOW COLUMNS FROM bom_items WHERE Field IN ('custom_fields','model_3d')")
	if err != nil {
		log.Fatal(err)
	}
	defer rows2.Close()
	fmt.Println("\nbom_items custom_fields/model_3d columns:")
	for rows2.Next() {
		var field, type_, null, key, def, extra sql.NullString
		rows2.Scan(&field, &type_, &null, &key, &def, &extra)
		fmt.Printf("  %s: %s null=%s default=%s extra=%s\n", field.String, type_.String, null.String, def.String, extra.String)
	}
}

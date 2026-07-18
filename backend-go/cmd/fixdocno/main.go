package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("检查 field_documents 表结构...")
	rows, _ := db.Query("SHOW COLUMNS FROM field_documents")
	for rows.Next() {
		var field, ftype, null, key, def, extra string
		rows.Scan(&field, &ftype, &null, &key, &def, &extra)
		fmt.Printf("%-20s %s\n", field, ftype)
	}
	rows.Close()

	fmt.Println("\n检查数据...")
	rows, _ = db.Query("SELECT id, module_type, doc_no FROM field_documents LIMIT 5")
	for rows.Next() {
		var id, mt, dn string
		rows.Scan(&id, &mt, &dn)
		fmt.Printf("%s | %s | %s\n", id, mt, dn)
	}
	rows.Close()
}
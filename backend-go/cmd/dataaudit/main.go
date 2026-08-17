package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := sql.Open("mysql", dsn)
	defer db.Close()

	target := strings.Join(os.Args[1:], " ")
	if target == "" {
		target = "projects"
	}

	rows, err := db.Query(fmt.Sprintf("DESCRIBE %s", target))
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	fmt.Printf("Columns of %s:\n", target)
	for rows.Next() {
		var field, ctype, null, key, def, extra sql.NullString
		rows.Scan(&field, &ctype, &null, &key, &def, &extra)
		fmt.Printf("  %-30s %-20s null=%-3s key=%-4s\n", field.String, ctype.String, null.String, key.String)
	}
}

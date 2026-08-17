// Quick DB query tool
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN not set")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if len(os.Args) < 2 {
		log.Fatal("Usage: dbquery <SQL>")
	}

	sqlStr := strings.Join(os.Args[1:], " ")

	// Try Query first; fall back to Exec for non-result statements
	rows, err := db.Query(sqlStr)
	if err != nil {
		// Retry as Exec (handles INSERT/UPDATE/DELETE and multi-statements)
		res, execErr := db.Exec(sqlStr)
		if execErr != nil {
			log.Fatalf("Query/Exec both failed.\nQuery err: %v\nExec err: %v", err, execErr)
		}
		affected, _ := res.RowsAffected()
		fmt.Printf("Exec OK, rows affected: %d\n", affected)
		return
	}
	defer func() { _ = rows.Close() }()

	columns, _ := rows.Columns()
	if len(columns) == 0 {
		fmt.Println("OK (no result columns)")
		return
	}
	for i, c := range columns {
		if i > 0 {
			fmt.Print(" | ")
		}
		fmt.Print(c)
	}
	fmt.Println()

	for rows.Next() {
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))
		for i := range values {
			// Convert []byte to string for display
			var v interface{}
			values[i] = &v
			pointers[i] = &v
		}
		if err := rows.Scan(pointers...); err != nil {
			log.Fatal(err)
		}
		for i, v := range values {
			if i > 0 {
				fmt.Print(" | ")
			}
			val := *(v.(*interface{}))
			if b, ok := val.([]byte); ok {
				fmt.Print(string(b))
			} else {
				fmt.Printf("%v", val)
			}
		}
		fmt.Println()
	}
}

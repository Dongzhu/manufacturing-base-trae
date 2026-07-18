package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
	dsn := os.Getenv("DB_DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var hash string
	if err := db.QueryRow("SELECT password_hash FROM users WHERE username='admin'").Scan(&hash); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Stored hash:", hash)

	for _, pwd := range []string{"admin123", "123456", "Admin@123"} {
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
		fmt.Printf("Password %q: match=%v err=%v\n", pwd, err == nil, err)
	}
}

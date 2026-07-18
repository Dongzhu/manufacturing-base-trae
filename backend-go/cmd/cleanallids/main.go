package main

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var badPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^a0000001-`),
	regexp.MustCompile(`^a1000001-`),
	regexp.MustCompile(`^b0000001-`),
}

func isBadID(id string) bool {
	if id == "" {
		return false
	}
	for _, pattern := range badPatterns {
		if pattern.MatchString(id) {
			return true
		}
	}
	return false
}

func generateShortID(prefix string) string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%s%s%x", prefix, time.Now().Format("060102"), b)[:12]
}

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})

	fixed := 0
	var projects []struct{ ID string }
	db.Table("projects").Find(&projects)

	for _, p := range projects {
		if isBadID(p.ID) {
			newID := generateShortID("PRJ")
			fmt.Printf("%s -> %s\n", p.ID, newID)
			db.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, p.ID)
			db.Exec("UPDATE goods_batches SET project_id = ? WHERE project_id = ?", newID, p.ID)
			db.Exec("UPDATE field_documents SET project_id = ? WHERE project_id = ?", newID, p.ID)
			db.Exec("UPDATE production_orders SET project_id = ? WHERE project_id = ?", newID, p.ID)
			db.Exec("UPDATE outbound_orders SET project_id = ? WHERE project_id = ?", newID, p.ID)
			fixed++
		}
	}

	fmt.Printf("\n修复了 %d 个项目ID\n", fixed)
}
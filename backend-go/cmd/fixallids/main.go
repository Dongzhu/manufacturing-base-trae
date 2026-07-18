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

var badIDPattern = regexp.MustCompile(`^[a-z0-9]{7,8}-0000-0000-0000-0{12}[0-9]*$`)

type Project struct {
	ID                string `gorm:"column:id"`
	RootCorrelationID string `gorm:"column:root_correlation_id"`
	ParentProjectID   *string `gorm:"column:parent_project_id"`
}

type GoodsBatch struct {
	ID            string `gorm:"column:id"`
	ProjectID     string `gorm:"column:project_id"`
	CorrelationID string `gorm:"column:correlation_id"`
	ParentBatchID *string `gorm:"column:parent_batch_id"`
}

type FieldDocument struct {
	ID            string `gorm:"column:id"`
	ProjectID     string `gorm:"column:project_id"`
	BatchID       *string `gorm:"column:batch_id"`
	CorrelationID string `gorm:"column:correlation_id"`
}

func isBadID(id string) bool {
	if id == "" {
		return false
	}
	return badIDPattern.MatchString(id) || len(id) > 20
}

func generateShortID(prefix string) string {
	b := make([]byte, 5)
	rand.Read(b)
	return fmt.Sprintf("%s%s%x", prefix, time.Now().Format("060102"), b)[:13]
}

func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local"
	fmt.Printf("=== 清理数据库无效ID，替换为短格式 ===\n")
	fmt.Printf("数据库: %s\n\n", dsn)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}

	totalFixed := 0

	fmt.Println("=== 1. 修复 projects 表 ===")
	var projects []Project
	db.Find(&projects)
	for _, p := range projects {
		if isBadID(p.ID) {
			newID := generateShortID("PRJ")
			fmt.Printf("  %s -> %s\n", p.ID, newID)
			fixProject(db, p.ID, newID)
			totalFixed++
		}
		if isBadID(p.RootCorrelationID) {
			newID := generateUUID()
			db.Model(&Project{}).Where("id = ?", p.ID).Update("root_correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Println("\n=== 2. 修复 goods_batches 表 ===")
	var batches []GoodsBatch
	db.Find(&batches)
	for _, b := range batches {
		if isBadID(b.ID) {
			newID := generateShortID("BAT")
			fmt.Printf("  %s -> %s\n", b.ID, newID)
			fixBatch(db, b.ID, newID)
			totalFixed++
		}
		if isBadID(b.CorrelationID) {
			newID := generateUUID()
			db.Model(&GoodsBatch{}).Where("id = ?", b.ID).Update("correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Println("\n=== 3. 修复 field_documents 表 ===")
	var docs []FieldDocument
	db.Find(&docs)
	for _, d := range docs {
		if isBadID(d.ID) {
			newID := generateShortID("FD")
			fmt.Printf("  %s -> %s\n", d.ID, newID)
			fixFieldDocument(db, d.ID, newID)
			totalFixed++
		}
		if isBadID(d.CorrelationID) {
			newID := generateUUID()
			db.Model(&FieldDocument{}).Where("id = ?", d.ID).Update("correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Printf("\n=== 修复完成 ===")
	fmt.Printf("\n总共修复了 %d 个无效ID\n", totalFixed)
}

func fixProject(db *gorm.DB, oldID, newID string) {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	tx.Model(&Project{}).Where("parent_project_id = ?", oldID).Update("parent_project_id", newID)
	tx.Exec("UPDATE project_relations SET source_project_id = ? WHERE source_project_id = ?", newID, oldID)
	tx.Exec("UPDATE project_relations SET target_project_id = ? WHERE target_project_id = ?", newID, oldID)
	tx.Model(&GoodsBatch{}).Where("project_id = ?", oldID).Update("project_id", newID)
	tx.Model(&FieldDocument{}).Where("project_id = ?", oldID).Update("project_id", newID)
	tx.Exec("UPDATE production_orders SET project_id = ? WHERE project_id = ?", newID, oldID)
	tx.Exec("UPDATE outbound_orders SET project_id = ? WHERE project_id = ?", newID, oldID)
	tx.Exec("UPDATE projects SET id = ? WHERE id = ?", newID, oldID)
	tx.Commit()
}

func fixBatch(db *gorm.DB, oldID, newID string) {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	tx.Model(&GoodsBatch{}).Where("parent_batch_id = ?", oldID).Update("parent_batch_id", newID)
	tx.Model(&FieldDocument{}).Where("batch_id = ?", oldID).Update("batch_id", newID)
	tx.Exec("UPDATE batch_lineage_events SET batch_id = ? WHERE batch_id = ?", newID, oldID)
	tx.Exec("UPDATE batch_lineage_events SET parent_batch_id = ? WHERE parent_batch_id = ?", newID, oldID)
	tx.Exec("UPDATE batch_lineage_events SET target_batch_id = ? WHERE target_batch_id = ?", newID, oldID)
	tx.Exec("UPDATE inventory SET batch_id = ? WHERE batch_id = ?", newID, oldID)
	tx.Exec("UPDATE outbound_orders SET batch_id = ? WHERE batch_id = ?", newID, oldID)
	tx.Exec("UPDATE production_orders SET batch_id = ? WHERE batch_id = ?", newID, oldID)
	tx.Exec("UPDATE goods_batches SET id = ? WHERE id = ?", newID, oldID)
	tx.Commit()
}

func fixFieldDocument(db *gorm.DB, oldID, newID string) {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	tx.Exec("UPDATE field_documents SET id = ? WHERE id = ?", newID, oldID)
	tx.Commit()
}
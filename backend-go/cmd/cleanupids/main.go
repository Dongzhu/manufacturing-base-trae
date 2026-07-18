package main

import (
	"fmt"
	"regexp"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var zeroPattern = regexp.MustCompile(`0{4}-0{4}-0{4}-0{12}`)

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
	return zeroPattern.MatchString(id)
}

func generateUUID() string {
	return uuid.New().String()
}

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local"
	fmt.Printf("=== 清理数据库中的无效ID格式 ===\n")
	fmt.Printf("数据库: %s\n\n", dsn)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}

	totalFixed := 0

	fmt.Println("=== 1. 检查并修复 projects 表 ===")
	var projects []Project
	db.Find(&projects)
	for _, p := range projects {
		if isBadID(p.ID) {
			newID := generateUUID()
			fmt.Printf("  修复项目ID: %s -> %s\n", p.ID, newID)
			fixProject(db, p.ID, newID)
			totalFixed++
		}
		if isBadID(p.RootCorrelationID) {
			newID := generateUUID()
			fmt.Printf("  修复项目RootCorrelationID: %s -> %s\n", p.RootCorrelationID, newID)
			db.Model(&Project{}).Where("id = ?", p.ID).Update("root_correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Println("\n=== 2. 检查并修复 goods_batches 表 ===")
	var batches []GoodsBatch
	db.Find(&batches)
	for _, b := range batches {
		if isBadID(b.ID) {
			newID := generateUUID()
			fmt.Printf("  修复批次ID: %s -> %s\n", b.ID, newID)
			fixBatch(db, b.ID, newID)
			totalFixed++
		}
		if isBadID(b.CorrelationID) {
			newID := generateUUID()
			fmt.Printf("  修复批次CorrelationID: %s -> %s\n", b.CorrelationID, newID)
			db.Model(&GoodsBatch{}).Where("id = ?", b.ID).Update("correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Println("\n=== 3. 检查并修复 field_documents 表 ===")
	var docs []FieldDocument
	db.Find(&docs)
	for _, d := range docs {
		if isBadID(d.ID) {
			newID := generateUUID()
			fmt.Printf("  修复文档ID: %s -> %s\n", d.ID, newID)
			fixFieldDocument(db, d.ID, newID)
			totalFixed++
		}
		if isBadID(d.CorrelationID) {
			newID := generateUUID()
			fmt.Printf("  修复文档CorrelationID: %s -> %s\n", d.CorrelationID, newID)
			db.Model(&FieldDocument{}).Where("id = ?", d.ID).Update("correlation_id", newID)
			totalFixed++
		}
	}

	fmt.Println("\n=== 4. 检查并修复其他表的CorrelationID ===")
	tables := []string{
		"outbound_orders", "purchase_orders", "sales_orders",
		"production_orders", "shipments", "invoices", "payments",
		"quality_inspections", "inventory_transactions", "approval_records",
		"traceability_events", "contracts",
	}

	for _, table := range tables {
		fmt.Printf("\n  检查 %s...\n", table)
		var results []struct {
			ID            string `gorm:"column:id"`
			CorrelationID string `gorm:"column:correlation_id"`
		}
		db.Table(table).Find(&results)
		for _, r := range results {
			if isBadID(r.CorrelationID) {
				newID := generateUUID()
				fmt.Printf("    修复 %s[%s] CorrelationID: %s -> %s\n", table, r.ID[:8], r.CorrelationID, newID)
				db.Table(table).Where("id = ?", r.ID).Update("correlation_id", newID)
				totalFixed++
			}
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
	tx.Exec("UPDATE quality_inspections SET order_id = ? WHERE order_id = ?", newID, oldID)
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
package main

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}

	// 找所有"日期型字段 + 现在日期"，查看哪些字段存在大量未来日期
	// 这里只关注 production_orders 表
	now := time.Now()

	// production_orders start_date 未来分布
	type Row struct {
		Year int
		Cnt  int64
	}
	var startRows []Row
	db.Raw(`SELECT YEAR(start_date) as year, COUNT(*) as cnt FROM production_orders WHERE start_date IS NOT NULL GROUP BY YEAR(start_date) ORDER BY year`).Scan(&startRows)
	fmt.Println("=== production_orders.start_date 按年份分布 ===")
	for _, r := range startRows {
		tag := ""
		if r.Year > now.Year() {
			tag = " ← 未来"
		} else if r.Year < now.Year()-1 {
			tag = " ← 旧"
		}
		fmt.Printf("  %d  %d 条%s\n", r.Year, r.Cnt, tag)
	}

	// production_orders end_date 未来分布
	db.Raw(`SELECT YEAR(end_date) as year, COUNT(*) as cnt FROM production_orders WHERE end_date IS NOT NULL GROUP BY YEAR(end_date) ORDER BY year`).Scan(&startRows)
	fmt.Println("\n=== production_orders.end_date 按年份分布 ===")
	for _, r := range startRows {
		tag := ""
		if r.Year > now.Year() {
			tag = " ← 未来"
		} else if r.Year < now.Year()-1 {
			tag = " ← 旧"
		}
		fmt.Printf("  %d  %d 条%s\n", r.Year, r.Cnt, tag)
	}

	// quality_inspections inspection_date 未来分布
	db.Raw(`SELECT YEAR(inspection_date) as year, COUNT(*) as cnt FROM quality_inspections WHERE inspection_date IS NOT NULL GROUP BY YEAR(inspection_date) ORDER BY year`).Scan(&startRows)
	fmt.Println("\n=== quality_inspections.inspection_date 按年份分布 ===")
	for _, r := range startRows {
		tag := ""
		if r.Year > now.Year() {
			tag = " ← 未来"
		} else if r.Year < now.Year()-1 {
			tag = " ← 旧"
		}
		fmt.Printf("  %d  %d 条%s\n", r.Year, r.Cnt, tag)
	}

	// shipments shipping_date 未来分布
	db.Raw(`SELECT YEAR(shipping_date) as year, COUNT(*) as cnt FROM shipments WHERE shipping_date IS NOT NULL GROUP BY YEAR(shipping_date) ORDER BY year`).Scan(&startRows)
	fmt.Println("\n=== shipments.shipping_date 按年份分布 ===")
	for _, r := range startRows {
		tag := ""
		if r.Year > now.Year() {
			tag = " ← 未来"
		} else if r.Year < now.Year()-1 {
			tag = " ← 旧"
		}
		fmt.Printf("  %d  %d 条%s\n", r.Year, r.Cnt, tag)
	}

	// 汇总 production_orders 当前状态
	type StatusRow struct {
		Status string
		Cnt    int64
	}
	var statusRows []StatusRow
	db.Raw(`SELECT status, COUNT(*) as cnt FROM production_orders GROUP BY status ORDER BY cnt DESC`).Scan(&statusRows)
	fmt.Println("\n=== production_orders 状态分布 ===")
	for _, r := range statusRows {
		fmt.Printf("  %-20s %d\n", r.Status, r.Cnt)
	}

	// 查询一个未来日期的样本（直接读取字符串）
	type Sample struct {
		ID, No, Status, Start, End, Created string
	}
	var samples []Sample
	db.Raw(`SELECT id, production_order_no, status, CAST(start_date AS CHAR) as start, CAST(end_date AS CHAR) as end, CAST(created_at AS CHAR) as created FROM production_orders WHERE start_date > ? LIMIT 5`, now).Scan(&samples)
	fmt.Println("\n=== 未来 start_date 样本（字符串） ===")
	for _, s := range samples {
		fmt.Printf("  id=%s no=%s status=%s start=%s end=%s created=%s\n", s.ID, s.No, s.Status, s.Start, s.End, s.Created)
	}

	// 统计 start_date 是 2027 但 created_at 是 2026 的条数（即脏数据）
	var dirtyCount int64
	db.Raw(`SELECT COUNT(*) FROM production_orders WHERE start_date > ? AND created_at < ? AND created_at IS NOT NULL`, now, now).Scan(&dirtyCount)
	fmt.Printf("\nstart_date 在未来，但 created_at 已存在的记录数: %d\n", dirtyCount)

	// 同时检查 shipments
	var shipDirty int64
	db.Raw(`SELECT COUNT(*) FROM shipments WHERE shipping_date > ? AND created_at < ? AND created_at IS NOT NULL`, now, now).Scan(&shipDirty)
	fmt.Printf("shipments.shipping_date 在未来，但 created_at 已存在的记录数: %d\n", shipDirty)

	// quality_inspections
	var qiDirty int64
	db.Raw(`SELECT COUNT(*) FROM quality_inspections WHERE inspection_date > ? AND created_at < ? AND created_at IS NOT NULL`, now, now).Scan(&qiDirty)
	fmt.Printf("quality_inspections.inspection_date 在未来，但 created_at 已存在的记录数: %d\n", qiDirty)
}

func strp[T any](p *T) string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%v", *p)
}

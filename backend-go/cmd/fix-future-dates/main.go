// 数据清洗脚本：将未来日期的脏数据修正为就近过去日期。
// 仅处理"业务日期 > 当前时间，但 created_at 正常"的种子数据。
//
// 用法：
//   默认 dry-run：go run ./cmd/fix-future-dates
//   真正写入：    go run ./cmd/fix-future-dates --apply
//
// 备份文件：./fix-future-dates.backup-<timestamp>.json（仅 --apply 时写入）
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const dsn = "root:123456@tcp(localhost:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"

// 修正策略常量
// 默认偏移多少天"过去"
const defaultBackwardDays = 7

// 备份文件名模板
const backupFileTpl = "fix-future-dates.backup-%s.json"

type DirtyRow struct {
	Table  string `json:"table"`
	ID     string `json:"id"`
	Field  string `json:"field"`
	OldVal string `json:"old_val"`
	NewVal string `json:"new_val"`
}

func main() {
	apply := flag.Bool("apply", false, "真正写入数据库（默认 dry-run 仅打印计划）")
	flag.Parse()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	now := time.Now()
	plans := buildPlans(db, now)

	if len(plans) == 0 {
		fmt.Println("✅ 无需修正：未发现未来日期脏数据")
		return
	}

	fmt.Printf("\n=== 修正计划（共 %d 条）===\n", len(plans))
	for i, p := range plans {
		if i < 10 || i == len(plans)-1 {
			fmt.Printf("  [%s] id=%s %s: %s → %s\n", p.Table, p.ID, p.Field, p.OldVal, p.NewVal)
		} else if i == 10 {
			fmt.Println("  ... 仅展示前 10 条与最后 1 条 ...")
		}
	}

	if !*apply {
		fmt.Println("\n⚠️  dry-run 模式，未写入数据库。加 --apply 真正执行")
		return
	}

	// 备份
	backupPath := fmt.Sprintf(backupFileTpl, time.Now().Format("20060102150405"))
	b, _ := json.MarshalIndent(plans, "", "  ")
	if err := os.WriteFile(backupPath, b, 0644); err != nil {
		log.Fatalf("备份写入失败: %v", err)
	}
	fmt.Printf("\n📦 备份已保存: %s\n", backupPath)

	// 真正执行
	applied := 0
	for _, p := range plans {
		newTime, err := time.Parse("2006-01-02 15:04:05.999999", p.NewVal)
		if err != nil {
			log.Printf("解析 new_val 失败: %v (id=%s)", err, p.ID)
			continue
		}
		res := db.Table(p.Table).Where("id = ?", p.ID).Update(p.Field, newTime)
		if res.Error != nil {
			log.Printf("更新失败 %s.%s id=%s: %v", p.Table, p.Field, p.ID, res.Error)
			continue
		}
		if res.RowsAffected > 0 {
			applied++
		}
	}
	fmt.Printf("\n✅ 完成：%d/%d 条已更新\n", applied, len(plans))
}

// buildPlans 计算每张表、每个字段的修正计划
func buildPlans(db *gorm.DB, now time.Time) []DirtyRow {
	var plans []DirtyRow

	// 1. production_orders.start_date
	plans = append(plans, scanAndPlan(db, "production_orders", "start_date", "created_at",
		"start_date", now, defaultBackwardDays)...)

	// 2. production_orders.end_date：用 created_at 作为锚点（避免依赖尚未更新的 start_date）
	plans = append(plans, scanAndPlan(db, "production_orders", "end_date", "created_at",
		"end_date", now, defaultBackwardDays-3)...)

	// 3. quality_inspections.inspection_date
	plans = append(plans, scanAndPlan(db, "quality_inspections", "inspection_date", "created_at",
		"inspection_date", now, defaultBackwardDays)...)

	// 4. shipments.shipping_date
	plans = append(plans, scanAndPlan(db, "shipments", "shipping_date", "created_at",
		"shipping_date", now, defaultBackwardDays)...)

	return plans
}

// scanAndPlan 对指定表/字段扫描未来日期数据，生成修正计划
//   table:      表名
//   field:      需要修正的字段
//   anchorField: 锚点字段（用于生成新值；通常 = created_at，或已被修正的 start_date）
//   fieldName:  仅显示用
//   now:        当前时间
//   backwardDays: 把 future 日期往前推多少天（落在锚点附近）
func scanAndPlan(db *gorm.DB, table, field, anchorField, fieldName string, now time.Time, backwardDays int) []DirtyRow {
	type Row struct {
		ID         string
		Old        time.Time
		Anchor     *time.Time
	}
	var rows []Row
	q := db.Table(table).
		Select("id, " + field + " as old, " + anchorField + " as anchor").
		Where(field+" > ? AND "+anchorField+" IS NOT NULL", now)
	if err := q.Scan(&rows).Error; err != nil {
		log.Printf("scan %s.%s 失败: %v", table, field, err)
		return nil
	}
	out := make([]DirtyRow, 0, len(rows))
	for _, r := range rows {
		// 关键：从 old 中提取时分秒，应用到 anchor - backwardDays 那天
		h, m, s := r.Old.Clock()
		nanos := r.Old.Nanosecond()
		anchor := now
		if r.Anchor != nil {
			anchor = *r.Anchor
		}
		newTime := time.Date(
			anchor.Year(), anchor.Month(), anchor.Day()-backwardDays,
			h, m, s, nanos, anchor.Location(),
		)
		// 防御：如果新值仍然 > now，再次前推
		for newTime.After(now) {
			newTime = newTime.AddDate(0, 0, -backwardDays)
		}
		out = append(out, DirtyRow{
			Table:  table,
			ID:     r.ID,
			Field:  field,
			OldVal: r.Old.Format("2006-01-02 15:04:05.999999"),
			NewVal: newTime.Format("2006-01-02 15:04:05.999999"),
		})
	}
	fmt.Printf("  %s.%s: 发现 %d 条未来日期待修正\n", table, field, len(out))
	return out
}

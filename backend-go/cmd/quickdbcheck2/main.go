// Check boms table structure & missing tables.
package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logfile := "d:/dev/manufacturing-base-trae/quickdbcheck2.log"
	f, _ := os.Create(logfile)
	defer f.Close()
	out := func(format string, a ...interface{}) {
		s := fmt.Sprintf(format, a...)
		fmt.Print(s)
		fmt.Fprint(f, s)
	}

	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	out("=== boms 表结构 ===\n")
	type Col struct {
		Field   string
		Type    string
		Null    string
		Key     string
		Default *string
		Extra   string
	}
	var cols []Col
	gdb.Raw("DESCRIBE boms").Scan(&cols)
	for _, c := range cols {
		def := "<null>"
		if c.Default != nil {
			def = *c.Default
		}
		out("  %-30s %-25s %-6s %-6s def=%s %s\n", c.Field, c.Type, c.Null, c.Key, def, c.Extra)
	}

	out("\n=== bom_process_steps 表结构 ===\n")
	var cols2 []Col
	gdb.Raw("DESCRIBE bom_process_steps").Scan(&cols2)
	if len(cols2) == 0 {
		out("  (空)\n")
	}
	for _, c := range cols2 {
		out("  %-30s %-25s %-6s %-6s\n", c.Field, c.Type, c.Null, c.Key)
	}

	out("\n=== bom_process_steps 记录数 ===\n")
	var n1, n2 int64
	gdb.Table("bom_process_steps").Count(&n1)
	gdb.Table("bom_process_routes").Count(&n2)
	out("  bom_process_steps: %d\n", n1)
	out("  bom_process_routes: %d\n", n2)

	out("\n=== quality_inspections (可能表) ===\n")
	var n3 int64
	gdb.Table("quality_inspections").Count(&n3)
	out("  quality_inspections: %d\n", n3)

	out("\n=== boms 前5条 (使用正确字段) ===\n")
	type BomRow struct {
		ID         string
		BomNo      string
		ProjectID  string
		BatchID    string
		ProductID  string
		BomType    string
		Status     string
	}
	var bs []BomRow
	gdb.Raw("SELECT id, bom_no, project_id, batch_id, product_id, bom_type, status FROM boms LIMIT 5").Scan(&bs)
	for _, b := range bs {
		out("  %s | no=%s | type=%s | status=%s\n", b.ID, b.BomNo, b.BomType, b.Status)
	}

	out("\n=== bom_process_routes 前5条 ===\n")
	type RouteRow struct {
		ID, ProcessStage, ProcessName string
		DurationMin                   int
	}
	var rs []RouteRow
	gdb.Raw("SELECT id, process_stage, process_name, duration_min FROM bom_process_routes LIMIT 5").Scan(&rs)
	for _, r := range rs {
		out("  %s | stage=%s | name=%s | %dmin\n", r.ID, r.ProcessStage, r.ProcessName, r.DurationMin)
	}

	out("\n=== bom_process_routes 表结构 ===\n")
	var cols3 []Col
	gdb.Raw("DESCRIBE bom_process_routes").Scan(&cols3)
	for _, c := range cols3 {
		out("  %-30s %-25s %-6s %-6s\n", c.Field, c.Type, c.Null, c.Key)
	}

	out("\n=== audit_logs 表结构 ===\n")
	var cols4 []Col
	gdb.Raw("DESCRIBE audit_logs").Scan(&cols4)
	if len(cols4) == 0 {
		out("  (空)\n")
	}
	for _, c := range cols4 {
		out("  %-30s %-25s %-6s %-6s\n", c.Field, c.Type, c.Null, c.Key)
	}

	out("\n=== audit_logs 记录数 ===\n")
	var n4, n5 int64
	gdb.Table("audit_logs").Count(&n4)
	gdb.Table("bom_audit_logs").Count(&n5)
	out("  audit_logs: %d\n", n4)
	out("  bom_audit_logs: %d\n", n5)

	out("\n=== bom_process_steps 前5条 ===\n")
	type StepRow struct {
		ID, BomID, Code, Name string
		StepNo                int
	}
	var ss []StepRow
	gdb.Raw("SELECT id, bom_id, code, name, step_no FROM bom_process_steps LIMIT 5").Scan(&ss)
	if len(ss) == 0 {
		out("  (空)\n")
	}
	for _, s := range ss {
		out("  %s | bom=%s | no=%d | %s | %s\n", s.ID, s.BomID, s.StepNo, s.Code, s.Name)
	}

	os.Exit(0)
}

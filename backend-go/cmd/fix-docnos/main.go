// 批量修正历史单据编号为「前缀 + yyyyMMdd + 4位序号」规范格式。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "仅统计，不写入数据库")
	flag.Parse()

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "数据库连接失败: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	if *dryRun {
		fmt.Println("=== 单号迁移预览（dry-run，不写库）===")
		report, err := docno.PreviewMigrate(ctx, database)
		if err != nil {
			fmt.Fprintf(os.Stderr, "预览失败: %v\n", err)
			os.Exit(1)
		}
		total := 0
		for table, n := range report.Tables {
			fmt.Printf("  %s: %d 条待修正\n", table, n)
			total += n
		}
		fmt.Printf("  已规范: %d 条\n", report.Unchanged)
		fmt.Printf("合计待修正: %d 条\n", total)
		return
	}

	fmt.Println("=== 批量修正单据编号 ===")
	fmt.Println("规范: 前缀 + yyyyMMdd + 4位当日序号（按 created_at 排序）")
	fmt.Println()

	report, err := docno.MigrateAll(ctx, database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "迁移失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("【主表更新】")
	for table, n := range report.Tables {
		fmt.Printf("  %s: %d 条已修正\n", table, n)
	}
	fmt.Printf("  未变化: %d 条\n", report.Unchanged)
	fmt.Println()
	fmt.Println("【关联字段更新】")
	for ref, n := range report.Refs {
		if n > 0 {
			fmt.Printf("  %s: %d 条\n", ref, n)
		}
	}
	fmt.Println()
	fmt.Println("✅ 单号批量修正完成")
}

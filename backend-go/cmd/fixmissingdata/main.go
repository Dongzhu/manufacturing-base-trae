package main

import (
	"fmt"
	"log"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"gorm.io/gorm"
)

const dsn = "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"

type projectRow struct {
	ID         string
	Code       string
	Name       string
	CustomerID string
	CorrID     string
}

// Asset 固定资产表模型。
// internal/model 中不存在 Asset 模型（ModelAsset 映射的是 3D 模型资产表 model_assets，字段不符），
// 因此按任务要求本地定义一个简单的 assets 表模型。
type Asset struct {
	ID          string     `gorm:"type:varchar(36);primaryKey"`
	ProjectID   string     `gorm:"type:varchar(36);index"`
	AssetNo     string     `gorm:"size:50;uniqueIndex"`
	Name        string     `gorm:"size:200;not null"`
	Category    string     `gorm:"size:50"`
	Status      string     `gorm:"size:20;default:active"`
	Location    string     `gorm:"size:200"`
	InstalledAt *time.Time `gorm:"type:datetime"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Asset) TableName() string { return "assets" }

func main() {
	fmt.Println("============================================")
	fmt.Println("  缺失数据修复工具 (fixmissingdata)")
	fmt.Println("============================================")

	gdb := db.MustConnect(dsn)
	var dbName string
	gdb.Raw("SELECT DATABASE()").Scan(&dbName)
	fmt.Printf("已连接数据库: %s\n\n", dbName)

	// 任务要求 warehouse_id 使用 'WH-001'，但该字段有外键约束引用 warehouses(id)，
	// 因此先确保存在一个 id/code 为 'WH-001' 的仓库，再使用其有效 ID。
	whID := resolveWarehouse(gdb, "WH-001")
	fmt.Printf("使用仓库 ID: %s\n\n", whID)

	fixInventory(gdb, whID)
	fmt.Println()
	fixOutbound(gdb, whID)
	fmt.Println()
	fixAssets(gdb)

	fmt.Println("\n✅ 全部修复完成")
}

// ---------------- helpers ----------------

func columns(gdb *gorm.DB, table string) map[string]bool {
	cols := map[string]bool{}
	rows, err := gdb.Raw("SELECT column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?", table).Rows()
	if err != nil {
		return cols
	}
	defer func() { _ = rows.Close() }()
	var name string
	for rows.Next() {
		if err := rows.Scan(&name); err == nil {
			cols[strings.ToLower(name)] = true
		}
	}
	return cols
}

func ensureColumn(gdb *gorm.DB, table, col, typeDef string) {
	if !columns(gdb, table)[strings.ToLower(col)] {
		if err := gdb.Exec(fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s", table, col, typeDef)).Error; err != nil {
			fmt.Printf("  警告: 添加列 %s.%s 失败(可能已存在): %v\n", table, col, err)
		} else {
			fmt.Printf("  已添加列 %s.%s\n", table, col)
		}
	}
}

// insertRow 仅插入目标表中实际存在的列，避免未知列导致失败
func insertRow(gdb *gorm.DB, table string, vals map[string]any) error {
	cols := columns(gdb, table)
	keys := make([]string, 0, len(vals))
	for k := range vals {
		if cols[strings.ToLower(k)] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var colNames, placeholders []string
	var args []any
	for _, k := range keys {
		colNames = append(colNames, "`"+k+"`")
		placeholders = append(placeholders, "?")
		args = append(args, vals[k])
	}
	if len(colNames) == 0 {
		return fmt.Errorf("表 %s 无可插入的列", table)
	}
	sql := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", table, strings.Join(colNames, ","), strings.Join(placeholders, ","))
	return gdb.Exec(sql, args...).Error
}

func loadProjects(gdb *gorm.DB) []projectRow {
	rows, err := gdb.Raw("SELECT id, code, name, COALESCE(customer_id,''), COALESCE(root_correlation_id,'') FROM projects WHERE deleted_at IS NULL ORDER BY code").Rows()
	if err != nil {
		log.Fatalf("查询项目失败: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []projectRow
	for rows.Next() {
		var p projectRow
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.CustomerID, &p.CorrID); err != nil {
			log.Fatalf("扫描项目行失败: %v", err)
		}
		out = append(out, p)
	}
	return out
}

// resolveWarehouse 解析一个有效 warehouse_id。
// 优先使用 id=preferred 的仓库；其次 code=preferred；否则尝试新建一个 id=preferred 的仓库；
// 若新建仍失败，回退到任意现有仓库，以保证外键约束通过。
func resolveWarehouse(gdb *gorm.DB, preferred string) string {
	var id string
	gdb.Raw("SELECT id FROM warehouses WHERE id = ? LIMIT 1", preferred).Scan(&id)
	if id != "" {
		fmt.Printf("  [warehouse] 命中 id=%s\n", id)
		return id
	}
	gdb.Raw("SELECT id FROM warehouses WHERE code = ? LIMIT 1", preferred).Scan(&id)
	if id != "" {
		fmt.Printf("  [warehouse] 命中 code=%s -> id=%s\n", preferred, id)
		return id
	}
	now := time.Now()
	if err := gdb.Exec("INSERT INTO warehouses (id, code, name, type, is_active, created_at, updated_at) VALUES (?, ?, ?, 'raw', 1, ?, ?)", preferred, preferred, "主仓库("+preferred+")", now, now).Error; err != nil {
		fmt.Printf("  [warehouse] 新建 %s 失败: %v\n", preferred, err)
	} else {
		fmt.Printf("  [warehouse] 已新建 id=%s\n", preferred)
		return preferred
	}
	gdb.Raw("SELECT id FROM warehouses ORDER BY created_at LIMIT 1").Scan(&id)
	if id != "" {
		fmt.Printf("  [warehouse] 回退使用现有仓库 id=%s\n", id)
		return id
	}
	return preferred
}

// ---------------- Fix 1: inventory ----------------

func fixInventory(gdb *gorm.DB, whID string) {
	fmt.Println("[Fix 1] 补全缺失的 inventory 记录")
	table := "inventory"
	if len(columns(gdb, table)) == 0 {
		if len(columns(gdb, "inventory_transactions")) > 0 {
			table = "inventory_transactions"
			fmt.Printf("  inventory 表不存在，改用 %s\n", table)
		} else {
			fmt.Println("  inventory 与 inventory_transactions 均不存在，跳过")
			return
		}
	} else {
		fmt.Println("  使用 inventory 表")
	}

	// 确保任务要求的字段存在
	ensureColumn(gdb, table, "project_id", "varchar(36)")
	ensureColumn(gdb, table, "unit", "varchar(20) DEFAULT 'pcs'")
	ensureColumn(gdb, table, "batch_id", "varchar(36)")
	ensureColumn(gdb, table, "created_at", "datetime DEFAULT CURRENT_TIMESTAMP")

	projects := loadProjects(gdb)
	fmt.Printf("  项目总数: %d\n", len(projects))

	created := 0
	now := time.Now()
	for _, p := range projects {
		var cnt int64
		gdb.Raw(fmt.Sprintf("SELECT COUNT(*) FROM `%s` WHERE project_id = ?", table), p.ID).Scan(&cnt)
		if cnt > 0 {
			continue
		}

		// 批次（batch_id / lot_no）
		var batchID, lotNo string
		gdb.Raw("SELECT id, COALESCE(lot_no,'') FROM goods_batches WHERE project_id = ? ORDER BY created_at LIMIT 1", p.ID).Row().Scan(&batchID, &lotNo)

		// 从 BOM items 取 3-5 个物料
		type matRow struct{ ID, Unit string }
		var mats []matRow
		rows, err := gdb.Raw("SELECT DISTINCT bi.material_id, COALESCE(NULLIF(bi.unit,''), m.unit, 'pcs') FROM bom_items bi JOIN boms b ON bi.bom_id = b.id LEFT JOIN materials m ON bi.material_id = m.id WHERE b.project_id = ? LIMIT 5", p.ID).Rows()
		if err == nil {
			for rows.Next() {
				var mr matRow
				rows.Scan(&mr.ID, &mr.Unit)
				mats = append(mats, mr)
			}
			rows.Close()
		}
		// 回退：取任意物料
		if len(mats) == 0 {
			rows2, err2 := gdb.Raw("SELECT id, COALESCE(unit,'pcs') FROM materials ORDER BY created_at LIMIT 5").Rows()
			if err2 == nil {
				for rows2.Next() {
					var mr matRow
					rows2.Scan(&mr.ID, &mr.Unit)
					mats = append(mats, mr)
				}
				rows2.Close()
			}
		}
		if len(mats) == 0 {
			fmt.Printf("  跳过项目 %s：无可用物料\n", p.Code)
			continue
		}

		n := len(mats)
		if n > 5 {
			n = 5
		}
		for i := 0; i < n; i++ {
			qty := rand.Intn(91) + 10 // 10-100
			vals := map[string]any{
				"id":           uuid.NewString(),
				"project_id":   p.ID,
				"material_id":  mats[i].ID,
				"warehouse_id": whID,
				"quantity":     qty,
				"unit":         mats[i].Unit,
				"lot_no":       lotNo,
				"updated_at":   now,
				"created_at":   now,
			}
			if batchID != "" {
				vals["batch_id"] = batchID
			}
			if err := insertRow(gdb, table, vals); err != nil {
				fmt.Printf("  警告: 项目 %s 库存记录插入失败: %v\n", p.Code, err)
				continue
			}
			created++
		}
	}
	fmt.Printf("  ✅ 共创建 %d 条 inventory 记录\n", created)
}

// ---------------- Fix 2: outbound_orders ----------------

func fixOutbound(gdb *gorm.DB, whID string) {
	fmt.Println("[Fix 2] 补全缺失的 outbound_orders")
	table := "outbound_orders"
	if len(columns(gdb, table)) == 0 {
		fmt.Println("  outbound_orders 表不存在，跳过")
		return
	}

	// 确保任务要求的字段存在
	ensureColumn(gdb, table, "doc_no", "varchar(50) DEFAULT ''")
	ensureColumn(gdb, table, "product_id", "varchar(36)")
	ensureColumn(gdb, table, "customer_id", "varchar(36)")

	// 找出缺失 outbound_orders 的项目
	rows, err := gdb.Raw("SELECT id, code, name, COALESCE(customer_id,''), COALESCE(root_correlation_id,'') FROM projects WHERE deleted_at IS NULL AND id NOT IN (SELECT DISTINCT project_id FROM outbound_orders WHERE project_id IS NOT NULL) ORDER BY code").Rows()
	if err != nil {
		log.Fatalf("查询缺失出库单项目失败: %v", err)
	}
	var missing []projectRow
	for rows.Next() {
		var p projectRow
		rows.Scan(&p.ID, &p.Code, &p.Name, &p.CustomerID, &p.CorrID)
		missing = append(missing, p)
	}
	rows.Close()
	fmt.Printf("  缺失 outbound_orders 的项目数: %d\n", len(missing))

	created := 0
	now := time.Now()
	seq := 0
	for _, p := range missing {
		seq++
		docNo := fmt.Sprintf("OUT-PWR-2026-%03d", seq)
		// 重跑保护
		var existCnt int64
		gdb.Raw("SELECT COUNT(*) FROM outbound_orders WHERE doc_no = ? OR outbound_order_no = ?", docNo, docNo).Scan(&existCnt)
		if existCnt > 0 {
			continue
		}

		// batch
		var batchID, lotNo string
		gdb.Raw("SELECT id, COALESCE(lot_no,'') FROM goods_batches WHERE project_id = ? ORDER BY created_at LIMIT 1", p.ID).Row().Scan(&batchID, &lotNo)

		// product_id 取自项目 BOM
		var productID string
		gdb.Raw("SELECT COALESCE(product_id,'') FROM boms WHERE project_id = ? AND product_id IS NOT NULL AND product_id <> '' ORDER BY created_at LIMIT 1", p.ID).Scan(&productID)

		// material_id 取自 BOM item（表必需字段）
		var materialID string
		gdb.Raw("SELECT bi.material_id FROM bom_items bi JOIN boms b ON bi.bom_id = b.id WHERE b.project_id = ? ORDER BY bi.created_at LIMIT 1", p.ID).Scan(&materialID)
		if materialID == "" {
			gdb.Raw("SELECT id FROM materials ORDER BY created_at LIMIT 1").Scan(&materialID)
		}
		if materialID == "" {
			fmt.Printf("  跳过项目 %s：无可用 material_id\n", p.Code)
			continue
		}

		corrID := p.CorrID
		if corrID == "" {
			corrID = fmt.Sprintf("fix-corr-%s", p.ID)
		}
		qty := float64(rand.Intn(91) + 10)
		vals := map[string]any{
			"id":                uuid.NewString(),
			"outbound_order_no": docNo,
			"doc_no":            docNo,
			"project_id":        p.ID,
			"correlation_id":    corrID,
			"material_id":       materialID,
			"warehouse_id":      whID,
			"quantity":          qty,
			"lot_no":            lotNo,
			"status":            "completed",
			"updated_at":        now,
			"created_at":        now,
		}
		if batchID != "" {
			vals["batch_id"] = batchID
		}
		if productID != "" {
			vals["product_id"] = productID
		}
		if p.CustomerID != "" {
			vals["customer_id"] = p.CustomerID
		}
		if err := insertRow(gdb, table, vals); err != nil {
			fmt.Printf("  警告: 项目 %s 出库单插入失败: %v\n", p.Code, err)
			continue
		}
		created++
	}
	fmt.Printf("  ✅ 共创建 %d 条 outbound_orders 记录\n", created)
}

// ---------------- Fix 3: assets ----------------

func fixAssets(gdb *gorm.DB) {
	fmt.Println("[Fix 3] 创建 assets 表并种子数据")
	// internal/model 中不存在 Asset 模型（ModelAsset 为 3D 模型资产表 model_assets），
	// 因此使用本地定义的 Asset 模型进行 AutoMigrate。
	if err := gdb.AutoMigrate(&Asset{}); err != nil {
		fmt.Printf("  AutoMigrate assets 失败: %v\n", err)
		return
	}
	fmt.Println("  assets 表已就绪")

	projects := loadProjects(gdb)
	categories := []string{"power_transformer", "switchgear", "cable", "instrument", "protection_relay"}
	locations := []string{"项目现场-主变区", "项目现场-开关室", "项目现场-控制室", "项目现场-电缆沟", "项目现场-继电器室"}

	created := 0
	now := time.Now()
	inst := now
	for i, p := range projects {
		assetNo := fmt.Sprintf("AST-PWR-2026-%03d", i+1)
		var existCnt int64
		gdb.Raw("SELECT COUNT(*) FROM assets WHERE asset_no = ?", assetNo).Scan(&existCnt)
		if existCnt > 0 {
			continue
		}
		a := Asset{
			ID:          uuid.NewString(),
			ProjectID:   p.ID,
			AssetNo:     assetNo,
			Name:        p.Name + "-主设备",
			Category:    categories[i%len(categories)],
			Status:      "in_use",
			Location:    locations[i%len(locations)],
			InstalledAt: &inst,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := gdb.Create(&a).Error; err != nil {
			fmt.Printf("  警告: 资产 %s 创建失败: %v\n", assetNo, err)
			continue
		}
		created++
	}
	var total int64
	gdb.Raw("SELECT COUNT(*) FROM assets").Scan(&total)
	fmt.Printf("  ✅ 本次创建 %d 条 assets 记录，当前总计 %d 条\n", created, total)
}

// seedriskrules seeds BOM Guard risk rules into the bom_guard_risk_rules table.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// BOMGuardRiskRule mirrors the bom_guard_risk_rules table.
type BOMGuardRiskRule struct {
	ID             string `gorm:"primaryKey;size:36"`
	Action         string `gorm:"size:100;index"`
	BOMScope       string `gorm:"size:50;index"` // project, batch, product, *
	RiskLevel      string `gorm:"size:20"`       // low, medium, high
	RequiredLevels int    // 1, 2, 3
	Description    string `gorm:"size:500"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TableName overrides the default table name.
func (BOMGuardRiskRule) TableName() string { return "bom_guard_risk_rules" }

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 1) 检查表是否存在,不存在则用 AutoMigrate 创建。
	exists := gdb.Migrator().HasTable(&BOMGuardRiskRule{})
	if !exists {
		log.Println("表 bom_guard_risk_rules 不存在,执行 AutoMigrate 创建...")
		if err := gdb.AutoMigrate(&BOMGuardRiskRule{}); err != nil {
			log.Fatalf("AutoMigrate 失败: %v", err)
		}
		log.Println("AutoMigrate 完成,表已创建")
	} else {
		log.Println("表 bom_guard_risk_rules 已存在,跳过创建")
	}

	// 2) 加载已存在的规则(action + bom_scope 作为唯一键),用于幂等判断。
	var existing []BOMGuardRiskRule
	if err := gdb.Select("action, bom_scope").Find(&existing).Error; err != nil {
		log.Fatalf("查询现有规则失败: %v", err)
	}
	present := make(map[string]bool, len(existing))
	for _, r := range existing {
		present[r.Action+"|"+r.BOMScope] = true
	}

	// 3) 待播种的规则。
	seed := []BOMGuardRiskRule{
		{Action: "create_bom", BOMScope: "*", RiskLevel: "medium", RequiredLevels: 2, Description: "创建BOM需要二级审核"},
		{Action: "update_bom", BOMScope: "*", RiskLevel: "medium", RequiredLevels: 2, Description: "更新BOM需要二级审核"},
		{Action: "delete_bom", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3, Description: "删除BOM需要三级审核"},
		{Action: "create_bom_item", BOMScope: "*", RiskLevel: "low", RequiredLevels: 1, Description: "创建BOM物料项需要一级审核"},
		{Action: "update_bom_item", BOMScope: "*", RiskLevel: "low", RequiredLevels: 1, Description: "更新BOM物料项需要一级审核"},
		{Action: "delete_bom_item", BOMScope: "*", RiskLevel: "medium", RequiredLevels: 2, Description: "删除BOM物料项需要二级审核"},
		{Action: "create_inheritance", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3, Description: "创建BOM继承关系需要三级审核"},
		{Action: "delete_inheritance", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3, Description: "删除BOM继承关系需要三级审核"},
		{Action: "import_bom", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3, Description: "导入BOM需要三级审核"},
		{Action: "batch_delete", BOMScope: "*", RiskLevel: "high", RequiredLevels: 3, Description: "批量删除需要三级审核"},
		{Action: "commit_sandbox", BOMScope: "project", RiskLevel: "medium", RequiredLevels: 2, Description: "项目级沙箱提交需要二级密码"},
		{Action: "commit_sandbox", BOMScope: "batch", RiskLevel: "medium", RequiredLevels: 2, Description: "批次级沙箱提交需要二级密码"},
		{Action: "commit_sandbox", BOMScope: "product", RiskLevel: "low", RequiredLevels: 1, Description: "产品级沙箱提交需要一级密码"},
	}

	// 检测 created_at 列是否存在,以便兼容由 migration 032 创建的旧表(无时间戳列)。
	hasTimestamps := gdb.Migrator().HasColumn(&BOMGuardRiskRule{}, "CreatedAt")

	created, skipped := 0, 0
	for _, r := range seed {
		key := r.Action + "|" + r.BOMScope
		if present[key] {
			log.Printf("跳过(已存在): action=%s scope=%s", r.Action, r.BOMScope)
			skipped++
			continue
		}
		r.ID = uuid.New().String()
		now := time.Now()
		r.CreatedAt = now
		r.UpdatedAt = now

		var res *gorm.DB
		if hasTimestamps {
			res = gdb.Create(&r)
		} else {
			// 旧表无 created_at/updated_at 列,插入时忽略这两个字段。
			res = gdb.Omit("created_at", "updated_at").Create(&r)
		}
		if res.Error != nil {
			log.Printf("插入失败 action=%s scope=%s: %v", r.Action, r.BOMScope, res.Error)
			continue
		}
		log.Printf("已播种: action=%-20s scope=%-7s risk=%-6s levels=%d  %s", r.Action, r.BOMScope, r.RiskLevel, r.RequiredLevels, r.Description)
		created++
		present[key] = true
	}

	// 4) 汇总。
	var total int64
	gdb.Table("bom_guard_risk_rules").Count(&total)
	fmt.Printf("\n=== 完成 ===\n新增: %d  跳过: %d  表中规则总数: %d\n", created, skipped, total)
}

package main

import (
	"context"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"github.com/manufacturing-base/backend-go/internal/testdata/pwrids"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	fmt.Printf("目标数据库: %s\n", dsn.MustDBName(dsnStr))
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	ctx := context.Background()

	var projects []model.Project
	if err := db.WithContext(ctx).Find(&projects).Error; err != nil {
		fmt.Printf("查询项目失败: %v\n", err)
		return
	}

	fmt.Printf("现有项目数量: %d\n", len(projects))
	for _, p := range projects {
		fmt.Printf("项目: %s - %s\n", p.Code, p.Name)
	}

	for _, p := range projects {
		if len(p.Code) >= 3 && p.Code[:3] == "PWR" && p.Name != "" {
			// 保留已正确编码的 PWR 项目
			continue
		}
	}

	// 若 PWR 项目不足 10 个，补全短 ID 种子
	var pwrCount int64
	db.WithContext(ctx).Model(&model.Project{}).Where("code LIKE ?", "PWR-2026-%").Count(&pwrCount)
	if pwrCount >= 10 {
		fmt.Printf("\n已有 %d 个 PWR 项目，无需补全\n", pwrCount)
		return
	}

	specs := []struct {
		n, num int
		code, name, flow, status, stage string
	}{
		{101, 101, "PWR-2026-101", "华东电网500kV变电站智能化改造一期", "standard", "planning", "procurement"},
		{102, 102, "PWR-2026-102", "华北电网220kV配电站数字化升级工程", "standard", "planning", "procurement"},
		{103, 103, "PWR-2026-103", "南方电网110kV智能调度系统建设项目", "standard", "planning", "procurement"},
		{104, 104, "PWR-2026-104", "西北电网330kV输电线路在线监测改造", "direct-ship", "planning", "procurement"},
		{105, 105, "PWR-2026-105", "华中电网特高压直流控制保护系统升级", "standard", "planning", "procurement"},
		{106, 106, "PWR-2026-106", "东北电网66kV变电站综合自动化改造", "direct-ship", "planning", "procurement"},
		{107, 107, "PWR-2026-107", "西南电网配电网智能终端部署工程", "service-only", "executing", "installation"},
		{108, 108, "PWR-2026-108", "华东电网储能电站智能运维系统建设", "standard", "planning", "procurement"},
		{109, 109, "PWR-2026-109", "华北电网新能源接入控制系统建设", "standard", "planning", "procurement"},
		{110, 110, "PWR-2026-110", "南方电网数字孪生平台建设项目", "service-only", "executing", "acceptance"},
	}

	var created int
	for _, s := range specs {
		var existing model.Project
		if err := db.WithContext(ctx).Where("code = ?", s.code).First(&existing).Error; err == nil {
			continue
		}
		p := model.Project{
			ID:                model.NewID(pwrids.Proj(s.n)),
			Code:              s.code,
			Name:              s.name,
			FlowLineID:        s.flow,
			Status:            s.status,
			CurrentStage:      s.stage,
			RootCorrelationID: model.NewID(pwrids.Corr(s.num)),
		}
		if err := db.WithContext(ctx).Create(&p).Error; err != nil {
			fmt.Printf("创建 %s 失败: %v\n", s.code, err)
			continue
		}
		created++
		fmt.Printf("✓ %s - %s\n", p.Code, p.Name)
	}
	fmt.Printf("\n补全 %d 个项目（请优先使用 generatepwr + loadtestdata 导入完整数据）\n", created)
}

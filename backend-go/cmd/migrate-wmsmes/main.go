package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	fmt.Println("=== 开始 WMS/MES 数据库迁移 ===")

	if err := migrateTables(db); err != nil {
		log.Fatalf("表迁移失败: %v", err)
	}

	if err := seedIndustryTemplate(db); err != nil {
		log.Fatalf("行业模板种子数据失败: %v", err)
	}

	if err := seedOperations(db); err != nil {
		log.Fatalf("工序配置种子数据失败: %v", err)
	}

	if err := seedDefectCodes(db); err != nil {
		log.Fatalf("不良代码种子数据失败: %v", err)
	}

	if err := seedProductionLines(db); err != nil {
		log.Fatalf("产线工位种子数据失败: %v", err)
	}

	fmt.Println("\n=== WMS/MES 数据库迁移完成 ===")
}

func migrateTables(db *gorm.DB) error {
	fmt.Println("[1/5] 迁移数据表...")

	oldTables := []string{
		"defect_codes", "workstations", "production_lines",
		"adapter_operations", "industry_templates",
	}
	for _, t := range oldTables {
		db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", t))
		fmt.Printf("  [ok] 清理旧表: %s\n", t)
	}

	tables := []interface{}{
		&model.IndustryTemplate{},
		&model.EnterpriseAdapter{},
		&model.AdapterOperation{},
		&model.ProductionLine{},
		&model.Workstation{},
		&model.SerialNumber{},
		&model.SNPassingRecord{},
		&model.BOMFeederConfig{},
		&model.MaterialFeedingRecord{},
		&model.TestLog{},
		&model.EquipmentRecord{},
		&model.DefectCode{},
	}

	for _, t := range tables {
		if err := db.AutoMigrate(t); err != nil {
			return fmt.Errorf("迁移 %T 失败: %w", t, err)
		}
		fmt.Printf("  [ok] %T\n", t)
	}

	return nil
}

func seedIndustryTemplate(db *gorm.DB) error {
	fmt.Println("[2/5] 插入电子制造行业模板...")

	var count int64
	db.Model(&model.IndustryTemplate{}).Where("template_code = ?", "electronics").Count(&count)
	if count > 0 {
		fmt.Println("  [skip] 行业模板已存在")
		return nil
	}

	config := model.JSONMap{
		"sn_rule":        "SN{product_code}{date}{seq}",
		"scan_mode":      "barcode",
		"defect_lock":    true,
		"rework_limit":   3,
		"first_pass_yield": true,
	}

	tpl := model.IndustryTemplate{
		ID:               uuid.New().String(),
		TemplateCode:     "electronics",
		TemplateName:     "电力电子制造标准工艺",
		IndustryCategory: "power-electronics",
		Version:          "1.0",
		Description:      "适用于电力监控设备、视频 surveillance 设备、智能终端等电子产品的SMT+组装+测试+包装全流程工艺模板",
		IsActive:         true,
		Config:           config,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := db.Create(&tpl).Error; err != nil {
		return err
	}
	fmt.Printf("  [ok] 行业模板已创建: %s\n", tpl.TemplateName)
	return nil
}

func seedOperations(db *gorm.DB) error {
	fmt.Println("[3/5] 插入电子制造工序配置...")

	var tpl model.IndustryTemplate
	if err := db.Where("template_code = ?", "electronics").First(&tpl).Error; err != nil {
		return fmt.Errorf("查询行业模板失败: %w", err)
	}

	var existingCount int64
	db.Model(&model.AdapterOperation{}).Where("adapter_id = ?", tpl.ID).Count(&existingCount)
	if existingCount > 0 {
		fmt.Println("  [skip] 工序配置已存在")
		return nil
	}

	operations := []struct {
		Code        string
		Name        string
		Type        string
		Seq         int
		KeyPoint    bool
		CycleTime   float64
		Pattern     string
		DefectHandle string
	}{
		{"OP-010", "SMT上料", "process", 10, false, 0, "SMT", "lock"},
		{"OP-020", "锡膏印刷", "process", 20, true, 30, "PRINTER", "lock"},
		{"OP-030", "SPI检测", "inspection", 30, true, 15, "SPI", "lock"},
		{"OP-040", "贴片", "process", 40, true, 120, "SMT", "lock"},
		{"OP-050", "回流焊接", "process", 50, true, 60, "REFLOW", "lock"},
		{"OP-060", "AOI检测", "inspection", 60, true, 20, "AOI", "rework"},
		{"OP-070", "DIP插件", "process", 70, false, 90, "DIP", "lock"},
		{"OP-080", "波峰焊", "process", 80, true, 45, "WAVE", "lock"},
		{"OP-090", "补焊/返修", "process", 90, false, 60, "REWORK", "continue"},
		{"OP-100", "板级测试(ICT)", "test", 100, true, 30, "ICT", "rework"},
		{"OP-110", "功能测试(FCT)", "test", 110, true, 120, "FCT", "rework"},
		{"OP-120", "整机装配", "assembly", 120, true, 180, "ASSY", "lock"},
		{"OP-125", "接线/布线", "assembly", 125, true, 60, "WIRE", "lock"},
		{"OP-130", "老化测试", "test", 130, false, 1440, "AGING", "rework"},
		{"OP-140", "终检(FQC)", "inspection", 140, true, 30, "FQC", "lock"},
		{"OP-150", "包装入库", "packaging", 150, false, 45, "PACK", "lock"},
		{"OP-RWK", "返修工序", "process", 999, false, 0, "REWORK", "continue"},
	}

	now := time.Now()
	for i, op := range operations {
		scanConfig := model.JSONMap{
			"require_scan":    true,
			"scan_sn":         op.Type == "test" || op.Type == "inspection" || op.Seq >= 120,
			"scan_material":   op.Seq <= 90,
			"scan_workstation": true,
			"scan_operator":   true,
		}

		inputFields := model.JSONArray{}
		if op.Type == "test" {
			inputFields = model.JSONArray{
				map[string]interface{}{"field": "test_result", "label": "测试结果", "type": "select", "required": true},
				map[string]interface{}{"field": "test_data", "label": "测试数据", "type": "json", "required": false},
			}
		}
		if op.Type == "inspection" {
			inputFields = model.JSONArray{
				map[string]interface{}{"field": "pass", "label": "是否合格", "type": "boolean", "required": true},
				map[string]interface{}{"field": "defect_codes", "label": "不良代码", "type": "multiselect", "required": false},
			}
		}

		var allowedNext model.JSONArray
		if op.Code != "OP-150" && op.Code != "OP-RWK" {
			if i+1 < len(operations)-1 {
				allowedNext = model.JSONArray{operations[i+1].Code}
			}
		}

		var requiredPrev model.JSONArray
		if op.Seq > 10 && op.Code != "OP-RWK" {
			if i > 0 {
				requiredPrev = model.JSONArray{operations[i-1].Code}
			}
		}

		operation := model.AdapterOperation{
			ID:                      uuid.New().String(),
			AdapterID:               tpl.ID,
			AdapterType:             "industry",
			OperationCode:           op.Code,
			OperationName:           op.Name,
			OperationType:           op.Type,
			SequenceNo:              op.Seq,
			IsParallel:              false,
			IsRequired:              op.Code != "OP-RWK",
			IsKeyPoint:              op.KeyPoint,
			StandardCycleTime:       op.CycleTime,
			WorkstationPattern:      op.Pattern,
			ScanConfig:              scanConfig,
			InputFields:             inputFields,
			OutputConfig:            model.JSONMap{"require_record": true},
			QualityCheckConfig:      model.JSONMap{"enabled": op.Type == "test" || op.Type == "inspection"},
			DefectHandling:          op.DefectHandle,
			AllowedNextOperations:   allowedNext,
			RequiredPreviousOps:     requiredPrev,
			IsActive:                true,
			CreatedAt:               now,
			UpdatedAt:               now,
		}

		if err := db.Create(&operation).Error; err != nil {
			return fmt.Errorf("创建工序 %s 失败: %w", op.Code, err)
		}
		fmt.Printf("  [ok] %s - %s\n", op.Code, op.Name)
	}

	return nil
}

func seedDefectCodes(db *gorm.DB) error {
	fmt.Println("[4/5] 插入不良代码字典...")

	var count int64
	db.Model(&model.DefectCode{}).Count(&count)
	if count > 0 {
		fmt.Println("  [skip] 不良代码已存在")
		return nil
	}

	defects := []struct {
		Code      string
		Name      string
		Type      string
		OpCode    string
		Severity  string
		Desc      string
		Disposition string
	}{
		{"D-SMT-001", "锡膏印刷偏移", "print", "OP-020", "major", "锡膏印刷位置偏移超出规格", "rework"},
		{"D-SMT-002", "锡膏量不足", "print", "OP-020", "major", "锡膏厚度/面积不足", "rework"},
		{"D-SMT-003", "锡膏桥连", "print", "OP-020", "critical", "相邻焊盘锡膏相连", "rework"},
		{"D-SMT-004", "贴片偏移", "mount", "OP-040", "major", "元件贴装位置偏移", "rework"},
		{"D-SMT-005", "元件漏贴", "mount", "OP-040", "critical", "BOM中元件未贴装", "rework"},
		{"D-SMT-006", "元件错贴", "mount", "OP-040", "critical", "贴装了错误的元件型号", "rework"},
		{"D-SMT-007", "元件反向", "mount", "OP-040", "critical", "极性元件方向贴反", "rework"},
		{"D-SMT-008", "虚焊", "solder", "OP-050", "major", "焊锡未完全润湿", "rework"},
		{"D-SMT-009", "连锡短路", "solder", "OP-050", "critical", "相邻引脚焊锡短路", "rework"},
		{"D-SMT-010", "冷焊", "solder", "OP-050", "major", "焊接温度不足导致冷焊", "rework"},
		{"D-SMT-011", "焊点少锡", "solder", "OP-050", "minor", "焊点锡量不足", "rework"},
		{"D-SMT-012", "墓碑效应", "solder", "OP-050", "major", "元件一端翘起立碑", "rework"},
		{"D-ICT-001", "开路", "test", "OP-100", "critical", "电路存在开路", "rework"},
		{"D-ICT-002", "短路", "test", "OP-100", "critical", "电路存在短路", "rework"},
		{"D-ICT-003", "元件值偏差", "test", "OP-100", "major", "电阻/电容值超出公差", "rework"},
		{"D-FCT-001", "功能异常", "test", "OP-110", "critical", "产品功能测试不通过", "rework"},
		{"D-FCT-002", "通信失败", "test", "OP-110", "critical", "设备通信接口测试失败", "rework"},
		{"D-FCT-003", "指示灯异常", "test", "OP-110", "minor", "LED指示灯显示异常", "rework"},
		{"D-ASSY-001", "结构件错装", "assembly", "OP-120", "critical", "装配了错误的结构件", "rework"},
		{"D-ASSY-002", "螺丝漏锁", "assembly", "OP-120", "major", "固定螺丝未完全锁付", "rework"},
		{"D-ASSY-003", "外壳划伤", "appearance", "OP-120", "minor", "外壳表面有划伤痕迹", "use-as-is"},
		{"D-ASSY-004", "接线错误", "assembly", "OP-125", "critical", "内部接线连接错误", "rework"},
		{"D-AGING-001", "老化失效", "test", "OP-130", "critical", "老化测试过程中失效", "scrap"},
		{"D-FQC-001", "标签错误", "packaging", "OP-140", "major", "产品标签/序列号错误", "rework"},
		{"D-FQC-002", "包装附件缺失", "packaging", "OP-140", "major", "包装内附件/说明书缺失", "rework"},
		{"D-FQC-003", "外观不良", "appearance", "OP-140", "minor", "最终外观检验不合格", "use-as-is"},
	}

	now := time.Now()
	for _, d := range defects {
		defect := model.DefectCode{
			ID:            uuid.New().String(),
			DefectCode:    d.Code,
			DefectName:    d.Name,
			DefectType:    d.Type,
			OperationCode: d.OpCode,
			Severity:      d.Severity,
			Description:   d.Desc,
			Disposition:   d.Disposition,
			IsActive:      true,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := db.Create(&defect).Error; err != nil {
			return fmt.Errorf("创建不良代码 %s 失败: %w", d.Code, err)
		}
	}
	fmt.Printf("  [ok] 已插入 %d 条不良代码\n", len(defects))

	return nil
}

func seedProductionLines(db *gorm.DB) error {
	fmt.Println("[5/5] 插入产线和工位数据...")

	var lineCount int64
	db.Model(&model.ProductionLine{}).Count(&lineCount)
	if lineCount > 0 {
		fmt.Println("  [skip] 产线数据已存在")
		return nil
	}

	now := time.Now()

	lines := []struct {
		Code    string
		Name    string
		Type    string
		Workshop string
		Capacity int
		Shift   int
	}{
		{"SMT-L01", "SMT一线", "smt", "SMT车间", 120, 2},
		{"SMT-L02", "SMT二线", "smt", "SMT车间", 120, 2},
		{"DIP-L01", "DIP插件线", "mixed", "DIP车间", 180, 2},
		{"ASSY-L01", "整机装配一线", "assembly", "装配车间", 80, 1},
		{"ASSY-L02", "整机装配二线", "assembly", "装配车间", 80, 1},
		{"PACK-L01", "包装线", "packing", "包装车间", 200, 1},
	}

	type stationDef struct {
		Code    string
		Name    string
		LineCode string
		OpCode  string
		Seq     int
		Type    string
		EquipID string
		IP      string
	}

	var stations []stationDef

	lineIDs := make(map[string]string)
	for _, l := range lines {
		line := model.ProductionLine{
			ID:              uuid.New().String(),
			LineCode:        l.Code,
			LineName:        l.Name,
			LineType:        l.Type,
			Workshop:        l.Workshop,
			CapacityPerHour: l.Capacity,
			ShiftCount:      l.Shift,
			Status:          "active",
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := db.Create(&line).Error; err != nil {
			return fmt.Errorf("创建产线 %s 失败: %w", l.Code, err)
		}
		lineIDs[l.Code] = line.ID
		fmt.Printf("  [ok] 产线: %s - %s\n", l.Code, l.Name)

		switch l.Code {
		case "SMT-L01", "SMT-L02":
			stations = append(stations,
				stationDef{fmt.Sprintf("%s-ST01", l.Code), "上料台", l.Code, "OP-010", 1, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST02", l.Code), "锡膏印刷机", l.Code, "OP-020", 2, "process", "PRINTER-01", "192.168.1.101"},
				stationDef{fmt.Sprintf("%s-ST03", l.Code), "SPI检测", l.Code, "OP-030", 3, "inspection", "SPI-01", "192.168.1.102"},
				stationDef{fmt.Sprintf("%s-ST04", l.Code), "高速贴片机#1", l.Code, "OP-040", 4, "process", "SMT-MOUNTER-01", "192.168.1.103"},
				stationDef{fmt.Sprintf("%s-ST05", l.Code), "高速贴片机#2", l.Code, "OP-040", 5, "process", "SMT-MOUNTER-02", "192.168.1.104"},
				stationDef{fmt.Sprintf("%s-ST06", l.Code), "回流焊炉", l.Code, "OP-050", 6, "process", "REFLOW-01", "192.168.1.105"},
				stationDef{fmt.Sprintf("%s-ST07", l.Code), "AOI检测", l.Code, "OP-060", 7, "inspection", "AOI-01", "192.168.1.106"},
			)
		case "DIP-L01":
			stations = append(stations,
				stationDef{fmt.Sprintf("%s-ST01", l.Code), "插件台#1", l.Code, "OP-070", 1, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST02", l.Code), "插件台#2", l.Code, "OP-070", 2, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST03", l.Code), "波峰焊炉", l.Code, "OP-080", 3, "process", "WAVE-01", "192.168.1.121"},
				stationDef{fmt.Sprintf("%s-ST04", l.Code), "补焊返修台", l.Code, "OP-090", 4, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST05", l.Code), "ICT测试", l.Code, "OP-100", 5, "test", "ICT-01", "192.168.1.122"},
			)
		case "ASSY-L01", "ASSY-L02":
			suffix := "1"
			if l.Code == "ASSY-L02" {
				suffix = "2"
			}
			stations = append(stations,
				stationDef{fmt.Sprintf("%s-ST01", l.Code), "装配台#1", l.Code, "OP-120", 1, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST02", l.Code), "装配台#2", l.Code, "OP-120", 2, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST03", l.Code), "装配台#3", l.Code, "OP-120", 3, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST04", l.Code), "接线工位", l.Code, "OP-125", 4, "process", "", ""},
				stationDef{fmt.Sprintf("%s-ST05", l.Code), fmt.Sprintf("FCT测试位%s", suffix), l.Code, "OP-110", 5, "test", fmt.Sprintf("FCT-%s01", suffix), fmt.Sprintf("192.168.1.%s31", suffix)},
				stationDef{fmt.Sprintf("%s-ST06", l.Code), "老化房入口", l.Code, "OP-130", 6, "test", "", ""},
				stationDef{fmt.Sprintf("%s-ST07", l.Code), "FQC终检", l.Code, "OP-140", 7, "inspection", "", ""},
			)
		case "PACK-L01":
			stations = append(stations,
				stationDef{fmt.Sprintf("%s-ST01", l.Code), "标签打印", l.Code, "OP-150", 1, "packing", "PRINTER-LABEL", ""},
				stationDef{fmt.Sprintf("%s-ST02", l.Code), "装箱工位", l.Code, "OP-150", 2, "packing", "", ""},
				stationDef{fmt.Sprintf("%s-ST03", l.Code), "封箱打包", l.Code, "OP-150", 3, "packing", "", ""},
			)
		}
	}

	for _, s := range stations {
		lineID := lineIDs[s.LineCode]
		station := model.Workstation{
			ID:            uuid.New().String(),
			StationCode:   s.Code,
			StationName:   s.Name,
			LineID:        lineID,
			LineCode:      s.LineCode,
			OperationCode: s.OpCode,
			SequenceNo:    s.Seq,
			StationType:   s.Type,
			EquipmentID:   s.EquipID,
			IPAddress:     s.IP,
			Status:        "active",
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := db.Create(&station).Error; err != nil {
			return fmt.Errorf("创建工位 %s 失败: %w", s.Code, err)
		}
	}
	fmt.Printf("  [ok] 已插入 %d 个工位\n", len(stations))

	return nil
}

func init() {
	_ = json.Marshal
}

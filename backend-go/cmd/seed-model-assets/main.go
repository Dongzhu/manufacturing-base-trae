package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
)

// dbAsset 匹配实际数据库 model_assets 表结构
type dbAsset struct {
	ID            string `gorm:"type:varchar(36);primaryKey"`
	Name          string `gorm:"size:128"`
	Code          string `gorm:"size:64"`
	Category      string `gorm:"size:64"`
	Format        string `gorm:"size:16"`
	FilePath      string `gorm:"column:file_path;size:500"`
	FileSize      int64  `gorm:"column:file_size"`
	ThumbnailPath string `gorm:"column:thumbnail_path;size:500"`
	Vendor        string `gorm:"size:128"`
	Version       string `gorm:"size:32"`
	Description   string `gorm:"type:text"`
	Tags          string `gorm:"size:500"`
	Source        string `gorm:"size:64"`
	SourceID      string `gorm:"column:source_id;size:128"`
	IsActive      bool   `gorm:"column:is_active"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (dbAsset) TableName() string { return "model_assets" }

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	ctx := context.Background()

	log.Println("=== 开始插入3D模型资产数据 (model_assets) ===")

	insertCount := 0
	skipCount := 0
	failCount := 0

	type assetDef struct {
		Code         string
		Name         string
		Description  string
		Category     string
		Vendor       string
		ModelNo      string
		Format       string
		FilePath     string
		ThumbnailPath string
		Version      string
		Tags         []string
		SpecParams   map[string]interface{}
	}

	assets := []assetDef{
		{
			Code: "MDL-DLQ-001", Name: "SF6高压断路器 3D模型",
			Description: "252kV SF6高压断路器三维模型，包含灭弧室、操动机构、绝缘支柱等完整结构",
			Category: "断路器", Vendor: "特变电工股份有限公司", ModelNo: "LW25-252",
			Format: "glb", FilePath: "/models/breaker/sf6_252kv.glb",
			ThumbnailPath: "/thumbnails/breaker/sf6_252kv_thumb.png", Version: "3",
			Tags: []string{"高压", "SF6", "断路器", "252kV"},
			SpecParams: map[string]interface{}{"rated_voltage": "252kV", "rated_current": "3150A", "breaking_capacity": "40kA", "poles": 3},
		},
		{
			Code: "MDL-DLQ-002", Name: "真空断路器 3D模型",
			Description: "12kV户内真空断路器三维模型，适用于中压开关柜",
			Category: "断路器", Vendor: "正泰电气股份有限公司", ModelNo: "ZN63A-12",
			Format: "glb", FilePath: "/models/breaker/vacuum_12kv.glb",
			ThumbnailPath: "/thumbnails/breaker/vacuum_12kv_thumb.png", Version: "2",
			Tags: []string{"中压", "真空", "断路器", "12kV", "户内"},
			SpecParams: map[string]interface{}{"rated_voltage": "12kV", "rated_current": "1250A", "breaking_capacity": "31.5kA", "poles": 3},
		},
		{
			Code: "MDL-BYQ-001", Name: "油浸式电力变压器 3D模型",
			Description: "110kV油浸式三相电力变压器，含散热器、油枕、套管等完整组件",
			Category: "变压器", Vendor: "中国西电集团有限公司", ModelNo: "SZ11-50000/110",
			Format: "gltf", FilePath: "/models/transformer/oil_110kv.gltf",
			ThumbnailPath: "/thumbnails/transformer/oil_110kv_thumb.png", Version: "4",
			Tags: []string{"高压", "油浸", "变压器", "110kV", "电力"},
			SpecParams: map[string]interface{}{"rated_voltage": "110kV/10.5kV", "capacity": "50000kVA", "cooling": "ONAN", "phases": 3},
		},
		{
			Code: "MDL-BYQ-002", Name: "干式变压器 3D模型",
			Description: "10kV环氧树脂浇注干式变压器，适用于室内配电",
			Category: "变压器", Vendor: "顺特电气设备有限公司", ModelNo: "SCB13-2000/10",
			Format: "glb", FilePath: "/models/transformer/dry_10kv.glb",
			ThumbnailPath: "/thumbnails/transformer/dry_10kv_thumb.png", Version: "2",
			Tags: []string{"中压", "干式", "变压器", "10kV", "室内"},
			SpecParams: map[string]interface{}{"rated_voltage": "10kV/0.4kV", "capacity": "2000kVA", "insulation": "F级", "phases": 3},
		},
		{
			Code: "MDL-GLKG-001", Name: "GW4型隔离开关 3D模型",
			Description: "户外高压交流隔离开关，双柱水平旋转式结构",
			Category: "隔离开关", Vendor: "河南平高电气股份有限公司", ModelNo: "GW4-126",
			Format: "glb", FilePath: "/models/disconnector/gw4_126kv.glb",
			ThumbnailPath: "/thumbnails/disconnector/gw4_126kv_thumb.png", Version: "1",
			Tags: []string{"高压", "隔离开关", "户外", "126kV"},
			SpecParams: map[string]interface{}{"rated_voltage": "126kV", "rated_current": "2000A", "type": "双柱水平旋转", "mounting": "户外"},
		},
		{
			Code: "MDL-GLKG-002", Name: "GW5型隔离开关 3D模型",
			Description: "户外高压V型隔离开关，结构紧凑，适用于变电站",
			Category: "隔离开关", Vendor: "河南平高电气股份有限公司", ModelNo: "GW5-72.5",
			Format: "obj", FilePath: "/models/disconnector/gw5_72kv.obj",
			ThumbnailPath: "/thumbnails/disconnector/gw5_72kv_thumb.png", Version: "1",
			Tags: []string{"高压", "隔离开关", "V型", "72.5kV"},
			SpecParams: map[string]interface{}{"rated_voltage": "72.5kV", "rated_current": "1250A", "type": "V型", "mounting": "户外"},
		},
		{
			Code: "MDL-HGQ-001", Name: "电流互感器 3D模型",
			Description: "220kV油浸式电流互感器，倒立式结构",
			Category: "互感器", Vendor: "大连第一互感器有限责任公司", ModelNo: "LVB-220",
			Format: "glb", FilePath: "/models/transformer/ct_220kv.glb",
			ThumbnailPath: "/thumbnails/transformer/ct_220kv_thumb.png", Version: "2",
			Tags: []string{"高压", "互感器", "电流", "220kV", "油浸"},
			SpecParams: map[string]interface{}{"rated_voltage": "220kV", "ratio": "1200/5A", "accuracy": "0.2S", "type": "倒立式"},
		},
		{
			Code: "MDL-HGQ-002", Name: "电压互感器 3D模型",
			Description: "110kV电容式电压互感器，叠装式结构",
			Category: "互感器", Vendor: "桂林电力电容器有限责任公司", ModelNo: "TYD110/√3-0.02H",
			Format: "gltf", FilePath: "/models/transformer/pt_110kv.gltf",
			ThumbnailPath: "/thumbnails/transformer/pt_110kv_thumb.png", Version: "1",
			Tags: []string{"高压", "互感器", "电压", "110kV", "电容式"},
			SpecParams: map[string]interface{}{"rated_voltage": "110kV", "ratio": "110/√3/0.1/√3kV", "accuracy": "0.2", "type": "电容式"},
		},
		{
			Code: "MDL-BLQ-001", Name: "氧化锌避雷器 3D模型",
			Description: "220kV瓷外套氧化锌避雷器，适用于变电站防雷保护",
			Category: "避雷器", Vendor: "西安西电避雷器有限责任公司", ModelNo: "Y10W-204/532",
			Format: "glb", FilePath: "/models/arrester/zno_220kv.glb",
			ThumbnailPath: "/thumbnails/arrester/zno_220kv_thumb.png", Version: "2",
			Tags: []string{"高压", "避雷器", "氧化锌", "220kV", "防雷"},
			SpecParams: map[string]interface{}{"rated_voltage": "204kV", "continuous_voltage": "150kV", "discharge_current": "10kA", "housing": "瓷外套"},
		},
		{
			Code: "MDL-KGG-001", Name: "铠装移开式开关柜 3D模型",
			Description: "12kV铠装移开式交流金属封闭开关设备，含断路器手车、母线室、电缆室",
			Category: "开关柜", Vendor: "许继电气股份有限公司", ModelNo: "KYN28A-12",
			Format: "glb", FilePath: "/models/switchgear/kyn28_12kv.glb",
			ThumbnailPath: "/thumbnails/switchgear/kyn28_12kv_thumb.png", Version: "3",
			Tags: []string{"中压", "开关柜", "铠装", "12kV", "户内"},
			SpecParams: map[string]interface{}{"rated_voltage": "12kV", "rated_current": "3150A", "busbar_current": "3150A", "protection": "IP4X"},
		},
		{
			Code: "MDL-KGG-002", Name: "低压配电柜 3D模型",
			Description: "低压抽出式配电柜，适用于400V配电系统",
			Category: "开关柜", Vendor: "正泰电气股份有限公司", ModelNo: "MNS",
			Format: "glb", FilePath: "/models/switchgear/mns_400v.glb",
			ThumbnailPath: "/thumbnails/switchgear/mns_400v_thumb.png", Version: "2",
			Tags: []string{"低压", "配电柜", "抽屉式", "400V"},
			SpecParams: map[string]interface{}{"rated_voltage": "400V", "rated_current": "6300A", "type": "抽屉式", "protection": "IP30"},
		},
		{
			Code: "MDL-GIS-001", Name: "GIS组合电器 3D模型",
			Description: "126kV气体绝缘金属封闭开关设备，集断路器、隔离开关、接地开关、互感器于一体",
			Category: "GIS组合电器", Vendor: "新东北电气集团高压开关有限公司", ModelNo: "ZF12-126",
			Format: "glb", FilePath: "/models/gis/zf12_126kv.glb",
			ThumbnailPath: "/thumbnails/gis/zf12_126kv_thumb.png", Version: "4",
			Tags: []string{"高压", "GIS", "组合电器", "126kV", "SF6"},
			SpecParams: map[string]interface{}{"rated_voltage": "126kV", "rated_current": "2000A", "gas": "SF6", "rated_pressure": "0.5MPa"},
		},
		{
			Code: "MDL-DLZD-001", Name: "110kV电缆终端 3D模型",
			Description: "110kV交联聚乙烯绝缘电缆户外终端，含应力锥和伞裙结构",
			Category: "电缆终端", Vendor: "长缆电工科技股份有限公司", ModelNo: "YJZWC4-64/110",
			Format: "glb", FilePath: "/models/cable/terminal_110kv.glb",
			ThumbnailPath: "/thumbnails/cable/terminal_110kv_thumb.png", Version: "1",
			Tags: []string{"高压", "电缆", "终端", "110kV", "交联聚乙烯"},
			SpecParams: map[string]interface{}{"rated_voltage": "110kV", "cable_type": "XLPE", "section": "630mm²", "type": "户外终端"},
		},
		{
			Code: "MDL-MX-001", Name: "管型母线 3D模型",
			Description: "35kV绝缘管型母线，用于变电站内大电流传输",
			Category: "母线", Vendor: "深圳市沃尔核材股份有限公司", ModelNo: "GMP-35/4000",
			Format: "glb", FilePath: "/models/busbar/tube_35kv.glb",
			ThumbnailPath: "/thumbnails/busbar/tube_35kv_thumb.png", Version: "1",
			Tags: []string{"中压", "母线", "管型", "35kV", "绝缘"},
			SpecParams: map[string]interface{}{"rated_voltage": "35kV", "rated_current": "4000A", "type": "绝缘管型", "material": "铝"},
		},
		{
			Code: "MDL-DRQ-001", Name: "并联电容器组 3D模型",
			Description: "10kV框架式并联电容器成套装置，含电容器单元、串联电抗器、放电线圈",
			Category: "电容器", Vendor: "桂林电力电容器有限责任公司", ModelNo: "TBB10-6000/334-AK",
			Format: "gltf", FilePath: "/models/capacitor/shunt_10kv.gltf",
			ThumbnailPath: "/thumbnails/capacitor/shunt_10kv_thumb.png", Version: "2",
			Tags: []string{"中压", "电容器", "并联", "10kV", "无功补偿"},
			SpecParams: map[string]interface{}{"rated_voltage": "10kV", "capacity": "6000kvar", "type": "框架式", "reactance_rate": "6%"},
		},
		{
			Code: "MDL-DKQ-001", Name: "干式空心电抗器 3D模型",
			Description: "35kV干式空心并联电抗器，环氧树脂浸渍，用于无功补偿",
			Category: "电抗器", Vendor: "北京电力设备总厂有限公司", ModelNo: "BKGKL-20000/35",
			Format: "glb", FilePath: "/models/reactor/dry_35kv.glb",
			ThumbnailPath: "/thumbnails/reactor/dry_35kv_thumb.png", Version: "1",
			Tags: []string{"中压", "电抗器", "干式", "空心", "35kV"},
			SpecParams: map[string]interface{}{"rated_voltage": "35kV", "capacity": "20000kvar", "type": "干式空心", "insulation": "F级"},
		},
		{
			Code: "MDL-SVG-001", Name: "SVG静止无功发生器 3D模型",
			Description: "10kV链式SVG静止无功发生器，IGBT功率模块级联结构",
			Category: "SVG", Vendor: "思源电气股份有限公司", ModelNo: "QNSVG-10/10",
			Format: "glb", FilePath: "/models/svg/chain_10kv.glb",
			ThumbnailPath: "/thumbnails/svg/chain_10kv_thumb.png", Version: "2",
			Tags: []string{"中压", "SVG", "静止无功发生", "10kV", "IGBT"},
			SpecParams: map[string]interface{}{"rated_voltage": "10kV", "capacity": "±10Mvar", "topology": "链式", "power_module": "IGBT"},
		},
		{
			Code: "MDL-UPS-001", Name: "UPS不间断电源 3D模型",
			Description: "工业级在线式UPS电源，含整流器、逆变器、蓄电池组、旁路开关",
			Category: "UPS电源", Vendor: "华为技术有限公司", ModelNo: "UPS5000-H-1200kVA",
			Format: "glb", FilePath: "/models/ups/ups5000.glb",
			ThumbnailPath: "/thumbnails/ups/ups5000_thumb.png", Version: "1",
			Tags: []string{"低压", "UPS", "不间断电源", "工业级", "在线式"},
			SpecParams: map[string]interface{}{"rated_power": "1200kVA", "input_voltage": "380V", "output_voltage": "380V", "efficiency": "97%"},
		},
		{
			Code: "MDL-ZLP-001", Name: "直流屏 3D模型",
			Description: "变电站用直流电源系统，含充电模块、蓄电池组、馈线屏",
			Category: "直流屏", Vendor: "许继电气股份有限公司", ModelNo: "GZDW-220/200Ah",
			Format: "glb", FilePath: "/models/dcpanel/gzdw_220v.glb",
			ThumbnailPath: "/thumbnails/dcpanel/gzdw_220v_thumb.png", Version: "1",
			Tags: []string{"直流", "直流屏", "变电站", "蓄电池", "220V"},
			SpecParams: map[string]interface{}{"rated_voltage": "DC220V", "battery_capacity": "200Ah", "charging_modules": 4, "battery_type": "阀控式铅酸"},
		},
		{
			Code: "MDL-PDX-001", Name: "配电箱 3D模型",
			Description: "户外不锈钢配电箱，IP65防护等级，含进线开关、馈线回路、计量装置",
			Category: "配电箱", Vendor: "浙江天正电气股份有限公司", ModelNo: "XM-630A",
			Format: "obj", FilePath: "/models/distribution/xm_box.obj",
			ThumbnailPath: "/thumbnails/distribution/xm_box_thumb.png", Version: "1",
			Tags: []string{"低压", "配电箱", "户外", "不锈钢", "IP65"},
			SpecParams: map[string]interface{}{"rated_voltage": "400V", "rated_current": "630A", "protection": "IP65", "material": "不锈钢"},
		},
		{
			Code: "MDL-TT-001", Name: "输电铁塔 3D模型",
			Description: "110kV双回路角钢输电铁塔，猫头塔型，含基础、塔身、横担、地线支架",
			Category: "铁塔", Vendor: "浙江盛达铁塔有限公司", ModelNo: "1GGH4-SZ2",
			Format: "gltf", FilePath: "/models/tower/110kv_double.gltf",
			ThumbnailPath: "/thumbnails/tower/110kv_double_thumb.png", Version: "2",
			Tags: []string{"高压", "铁塔", "输电", "110kV", "双回路"},
			SpecParams: map[string]interface{}{"voltage_level": "110kV", "type": "猫头塔", "circuits": 2, "height": "45m", "material": "Q345角钢"},
		},
		{
			Code: "MDL-JYZ-001", Name: "复合绝缘子 3D模型",
			Description: "220kV棒形悬式复合绝缘子，硅橡胶伞裙，端部金具压接式",
			Category: "绝缘子", Vendor: "襄樊国网合成绝缘子股份有限公司", ModelNo: "FXBW-220/100",
			Format: "glb", FilePath: "/models/insulator/composite_220kv.glb",
			ThumbnailPath: "/thumbnails/insulator/composite_220kv_thumb.png", Version: "1",
			Tags: []string{"高压", "绝缘子", "复合", "220kV", "硅橡胶"},
			SpecParams: map[string]interface{}{"rated_voltage": "220kV", "mechanical_load": "100kN", "creepage": "6300mm", "material": "硅橡胶"},
		},
		{
			Code: "MDL-JJ-001", Name: "电力金具组件 3D模型",
			Description: "输电线路常用金具组合，含悬垂线夹、耐张线夹、接续管、防振锤、间隔棒",
			Category: "金具", Vendor: "中国能源建设集团南京线路器材有限公司", ModelNo: "NXJ-4/400",
			Format: "glb", FilePath: "/models/fittings/fittings_set.glb",
			ThumbnailPath: "/thumbnails/fittings/fittings_set_thumb.png", Version: "1",
			Tags: []string{"金具", "输电", "线路", "导线", "附件"},
			SpecParams: map[string]interface{}{"applicable_conductor": "LGJ-400/35", "material": "铝合金", "finish": "热镀锌", "includes": "悬垂线夹、耐张线夹、防振锤"},
		},
		{
			Code: "MDL-JCZZ-001", Name: "在线监测装置 3D模型",
			Description: "变压器油中溶解气体在线监测装置，含油气分离单元、色谱分析单元、数据采集器",
			Category: "监测装置", Vendor: "思源电气股份有限公司", ModelNo: "TROM-600",
			Format: "glb", FilePath: "/models/monitor/dga_online.glb",
			ThumbnailPath: "/thumbnails/monitor/dga_online_thumb.png", Version: "2",
			Tags: []string{"监测", "在线", "变压器", "油色谱", "智能"},
			SpecParams: map[string]interface{}{"measured_gases": "H2,CO,CH4,C2H4,C2H2,C2H6", "sampling": "真空脱气", "communication": "RS485/4G", "power": "DC24V"},
		},
		{
			Code: "MDL-CGQ-001", Name: "无线温度传感器 3D模型",
			Description: "SAW声表面波无线温度传感器，用于开关柜触头、电缆接头测温",
			Category: "传感器", Vendor: "上海安科瑞电气股份有限公司", ModelNo: "ATE400",
			Format: "glb", FilePath: "/models/sensor/wireless_temp.glb",
			ThumbnailPath: "/thumbnails/sensor/wireless_temp_thumb.png", Version: "1",
			Tags: []string{"传感器", "无线", "温度", "SAW", "智能"},
			SpecParams: map[string]interface{}{"range": "-40~+125°C", "accuracy": "±0.5°C", "type": "SAW声表面波", "communication": "433MHz无线"},
		},
	}

	now := time.Now()
	for _, a := range assets {
		// 幂等检查：通过 code 去重
		var count int64
		if err := database.WithContext(ctx).Model(&dbAsset{}).Where("code = ?", a.Code).Count(&count).Error; err != nil {
			log.Printf("  查询失败 %s: %v", a.Code, err)
			failCount++
			continue
		}
		if count > 0 {
			log.Printf("  跳过已存在: %s (%s)", a.Code, a.Name)
			skipCount++
			continue
		}

		tagsJSON, _ := json.Marshal(a.Tags)
		specJSON, _ := json.Marshal(a.SpecParams)

		// 将规格参数合并到 description 中
		desc := a.Description
		if len(specJSON) > 0 {
			desc = fmt.Sprintf("%s | 规格参数: %s", a.Description, string(specJSON))
		}

		asset := dbAsset{
			ID:            idgen.GenerateByModule("model_asset"),
			Name:          a.Name,
			Code:          a.Code,
			Category:      a.Category,
			Format:        a.Format,
			FilePath:      a.FilePath,
			FileSize:      1024 * 1024 * int64(5+len(a.Name)%20),
			ThumbnailPath: a.ThumbnailPath,
			Vendor:        a.Vendor,
			Version:       a.Version,
			Description:   desc,
			Tags:          string(tagsJSON),
			Source:        "local",
			SourceID:      a.FilePath,
			IsActive:      true,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		if err := database.WithContext(ctx).Create(&asset).Error; err != nil {
			log.Printf("  插入失败 %s (%s): %v", a.Code, a.Name, err)
			failCount++
		} else {
			insertCount++
			log.Printf("  已插入: %s - %s (category: %s, format: %s)", a.Code, a.Name, a.Category, a.Format)
		}
	}

	log.Println("=== 3D模型资产数据插入完成 ===")
	log.Printf("插入: %d  跳过(已存在): %d  失败: %d", insertCount, skipCount, failCount)
}
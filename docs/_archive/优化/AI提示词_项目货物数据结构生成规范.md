# AI提示词：电力电网智能化项目货物数据结构生成规范

## 1. 任务目标

基于电力电网智能化项目实际场景，生成符合行业标准的项目货物数据结构，包含层级化的货物组成关系、视频监控系统配置及完整的物料清单。

---

## 2. 数据结构层级关系定义

### 2.1 三层数据结构体系

```
项目(Project)
└── 批次(Batch) [1..N]
    └── 货物(Goods) [1..N]
        └── 物料/部件(Material/Component) [1..N]
```

### 2.2 层级关系属性定义

| 层级 | 实体名称 | 核心属性 | 数量约束 |
|------|----------|----------|----------|
| L1 | 项目(Project) | 项目编码、名称、客户、流程线类型、状态 | 1个项目 |
| L2 | 批次(Batch) | 批次编号、项目ID、状态、工序阶段、数量 | 1~N批 |
| L3 | 货物(Goods) | 货物名称、型号、规格、批次ID、数量 | 1~N件/批 |
| L4 | 物料/部件 | 物料编码、名称、规格、单位、数量、技术参数 | 1~N种/件 |

---

## 3. 视频监控系统配置要求

### 3.1 系统组成要素

每个项目必须包含 **3-5套** 完整视频监控系统，每套系统包含以下核心组件：

| 组件类型 | 必选/可选 | 技术参数要求 | 数量范围 |
|----------|----------|--------------|----------|
| 视频监控服务器 | 必选 | CPU:≥8核, 内存:≥32GB, 存储:≥2TB SSD | 1台/系统 |
| 硬盘录像机(NVR) | 必选 | 支持≥32路, 4K解码, RAID5, ≥8TB存储 | 1台/系统 |
| 摄像机 | 必选 | IP高清, ≥400万像素, 红外夜视, POE供电 | 4~16台/系统 |
| 安装立杆 | 必选 | 高度3~6米, 不锈钢材质, 含基础预埋件 | 与摄像机数量匹配 |
| 安装配件 | 必选 | 支架、护罩、电源、网线、光纤收发器 | 配套数量 |
| 显示器 | 可选 | ≥42寸, 高清分辨率 | 0~2台/系统 |
| 交换机 | 必选 | POE交换机, ≥24口, 千兆端口 | 1~2台/系统 |

### 3.2 摄像机类型细分

| 类型 | 应用场景 | 技术参数 | 示例型号 |
|------|----------|----------|----------|
| 枪型摄像机 | 室外开阔区域 | 宽动态、强光抑制 | DS-2CD2T47G1-L |
| 半球摄像机 | 室内/半室外 | 广角、防暴 | DS-2CD3347WD-L |
| 球型摄像机 | 大范围监控 | 云台旋转、变焦 | DS-2DE4423IW-DE |
| 热成像摄像机 | 夜视/测温 | 热成像传感器 | DS-2TD2617B-3/PA |

---

## 4. 物料分类体系

### 4.1 一级分类

| 分类编码 | 分类名称 | 说明 |
|----------|----------|------|
| HW-A | 硬件设备 | 服务器、NVR、摄像机、显示器 |
| HW-B | 安装材料 | 立杆、支架、护罩、桥架 |
| HW-C | 网络设备 | 交换机、路由器、光纤收发器 |
| HW-D | 线缆配件 | 网线、光纤、电源线、接头 |
| SW-A | 软件系统 | 监控平台软件、存储管理软件 |
| SERVICE | 服务费用 | 安装调试、培训、维保 |

### 4.2 技术参数标准

所有物料必须包含以下技术参数：
- **型号规格**：产品具体型号
- **品牌**：制造商名称
- **技术参数**：核心性能指标
- **执行标准**：行业标准编号（如GB/T、IEC标准）
- **安装要求**：安装环境、空间要求
- **质保期**：厂家质保年限

---

## 5. 数据准确性验证标准

### 5.1 行业标准依据

| 标准编号 | 标准名称 | 适用范围 |
|----------|----------|----------|
| GB/T 28181 | 公共安全视频监控联网系统信息传输、交换、控制技术要求 | 系统联网规范 |
| GB 50348 | 安全防范工程技术标准 | 工程设计规范 |
| IEC 62676 | 视频监控系统技术要求 | 设备技术规范 |
| GB/T 16676 | 银行安全防范报警监控联网系统技术要求 | 特殊场景规范 |

### 5.2 数据验证规则

1. **唯一性验证**：物料编码、批次编号、项目编码全局唯一
2. **完整性验证**：必填字段不得为空
3. **一致性验证**：父子关系ID必须有效关联
4. **数量守恒验证**：拆分/合并后数量保持一致
5. **技术合规验证**：参数符合行业标准范围

---

## 6. 输出格式要求

### 6.1 数据结构JSON Schema

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "title": "项目货物数据结构",
  "required": ["project", "batches"],
  "properties": {
    "project": {
      "type": "object",
      "required": ["id", "code", "name", "customer_id"],
      "properties": {
        "id": {"type": "string"},
        "code": {"type": "string", "pattern": "^PWR-\\d{4}-\\d{3}$"},
        "name": {"type": "string"},
        "customer_id": {"type": "string"},
        "flow_line_id": {"type": "string", "enum": ["standard", "direct-ship", "service-only"]},
        "status": {"type": "string"},
        "remark": {"type": "string"}
      }
    },
    "batches": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["id", "lot_no", "project_id", "material_name", "quantity"],
        "properties": {
          "id": {"type": "string"},
          "lot_no": {"type": "string", "pattern": "^LOT-PWR-\\d{4}-\\d{3}-\\d{3}$"},
          "project_id": {"type": "string"},
          "material_id": {"type": "string"},
          "material_name": {"type": "string"},
          "quantity": {"type": "number", "minimum": 0},
          "unit": {"type": "string"},
          "current_stage": {"type": "string"},
          "correlation_id": {"type": "string"},
          "goods_list": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "id": {"type": "string"},
                "name": {"type": "string"},
                "model": {"type": "string"},
                "spec": {"type": "string"},
                "quantity": {"type": "number"},
                "components": {
                  "type": "array",
                  "items": {
                    "type": "object",
                    "properties": {
                      "material_code": {"type": "string"},
                      "material_name": {"type": "string"},
                      "spec": {"type": "string"},
                      "unit": {"type": "string"},
                      "quantity": {"type": "number"},
                      "tech_params": {"type": "object"}
                    }
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
```

### 6.2 交付物清单

| 交付物 | 格式 | 说明 |
|--------|------|------|
| 项目货物数据JSON | `.json` | 完整的层级化数据结构 |
| 物料主数据Excel | `.xlsx` | 物料编码、名称、规格、参数 |
| BOM清单 | `.xlsx` | 成品货物的物料组成关系 |
| 数据字典 | `.md` | 字段定义、枚举值说明 |
| 验证报告 | `.md` | 数据准确性验证结果 |

---

## 7. 执行要求

### 7.1 数据生成规则

1. **项目规模**：生成10个电力电网智能化项目数据
2. **视频监控系统**：每个项目包含3-5套完整系统
3. **批次数量**：每个项目包含3-5个批次
4. **货物多样性**：每批包含多种不同类型货物
5. **物料完整性**：每种货物包含完整的物料组成清单

### 7.2 技术参数真实性要求

- 摄像机型号参考海康威视、大华等主流品牌真实型号
- 技术参数符合实际产品规格
- 执行标准引用真实国家标准编号
- 数量和单位符合实际项目场景

### 7.3 行业资料参考来源

1. 海康威视官方产品手册
2. 大华技术产品规格书
3. GB/T 28181-2016 国家标准
4. 电力行业视频监控系统设计规范
5. 变电站智能化改造项目案例

---

## 8. 示例输出结构

```json
{
  "project": {
    "id": "PWR-001",
    "code": "PWR-2026-101",
    "name": "华东电网500kV变电站智能化改造一期",
    "customer_id": "CUST-001",
    "flow_line_id": "standard",
    "status": "executing"
  },
  "batches": [
    {
      "id": "BATCH-001",
      "lot_no": "LOT-PWR-2026-101-001",
      "project_id": "PWR-001",
      "material_name": "视频监控系统",
      "quantity": 1,
      "unit": "套",
      "current_stage": "production",
      "goods_list": [
        {
          "id": "GOODS-001",
          "name": "视频监控服务器",
          "model": "DS-VM8100S",
          "spec": "2U机架式",
          "quantity": 1,
          "components": [
            {
              "material_code": "HW-A-001",
              "material_name": "服务器主机",
              "spec": "Intel Xeon Silver 4310*2/32GB DDR4*4/480GB SSD*2/2TB SATA*4",
              "unit": "台",
              "quantity": 1,
              "tech_params": {
                "cpu_cores": 12,
                "memory": "128GB",
                "storage": "2TB SSD + 8TB SATA",
                "network": "10Gbps*2",
                "power_supply": "550W冗余"
              }
            }
          ]
        }
      ]
    }
  ]
}
```

---

## 9. 质量保证

1. **数据准确性**：所有技术参数符合行业标准和产品实际规格
2. **结构完整性**：层级关系清晰，关联正确
3. **业务合理性**：符合电力电网项目实际场景
4. **可追溯性**：支持全链路追溯查询
5. **可扩展性**：数据结构支持后续功能扩展
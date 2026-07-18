# BOM 模板库端到端设计文档 v1.0

> 本版本基于 BOM Studio P2 收尾计划（2026-07-08）实现整理。
> 修订记录：v1.0.2026-07-08: 初版发布，覆盖模板 CRUD + 另存为 + 从模板创建全链路、TemplateData JSON schema、scope 路由、2 位小数硬约束执行点

## 1. 设计目标

为 BOM Studio 提供一套完整的"模板库"机制，覆盖：
1. **预置行业标准模板**：开箱即用，覆盖电子/电力/工业控制/新能源/食品/医疗/汽车/通信等 12 个行业
2. **用户自定义模板**：用户可将任意已有 BOM 另存为模板
3. **从模板创建 BOM**：选模板后一键展开物料项
4. **预览机制**：实际应用前可预览展开结果

## 2. 数据模型

### 2.1 表结构 `bom_config_templates`

| 字段 | 类型 | 说明 |
|---|---|---|
| id | VARCHAR(32) PK | 主键 |
| name | VARCHAR(200) | 模板名称 |
| code | VARCHAR(100) UNIQUE | 模板编码 |
| description | TEXT | 描述 |
| industry_type | VARCHAR(50) | 行业分类（electronics/power/industrial_control/...）|
| scope | VARCHAR(20) | 适用范围（project/batch/product）|
| template_data | JSON | 物料项清单（见 §2.2）|
| is_active | TINYINT(1) | 是否启用 |
| tags | VARCHAR(500) | 逗号分隔的标签 |
| usage_count | INT DEFAULT 0 | 使用次数统计 |
| created_by | VARCHAR(32) | 创建人 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

迁移文件：[000055_bom_config_templates.sql]、[000056_bom_template_library_seed.up.sql]

### 2.2 template_data JSON Schema

```json
{
  "items": [
    {
      "material_code": "MAT-MCU-001",
      "name": "STM32F4主控芯片",
      "spec": "STM32F407VGT6",
      "quantity": 1.00,
      "unit": "pcs",
      "category": "电子元件",
      "remark": "主控芯片"
    }
  ],
  "metadata": {
    "version": "1.0",
    "source": "行业标准",
    "applicable_products": ["智能控制器", "PLC 控制柜"]
  }
}
```

## 3. 后端实现

### 3.1 核心 service [bom_config_apply.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_config_apply.go)

| 函数 | 职责 |
|---|---|
| `ApplyTemplate(bomID, templateID)` | 把模板物料项应用到指定 BOM |
| `SaveAsTemplate(scope, parentID, bomID, templateReq)` | 当前 BOM 另存为模板 |
| `PreviewTemplate(templateID, overrides)` | 预览（不写入数据库） |
| `ListTemplates(industry, scope)` | 列表 + 筛选 |

### 3.2 2 位小数硬约束执行点

```go
// 在 ApplyTemplate / SaveAsTemplate 中
func normalizeQuantity(q float64) float64 {
    return math.Round(q*100) / 100
}
```

- 入口校验（[bom_config_apply.go:35-50](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_config_apply.go#L35-L50)）
- 数据库写入前再次归一化
- 序列化到 JSON 前最后一次归一化
- 共 3 道防线

### 3.3 API 端点

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/bom-scope/config-templates` | 模板列表（支持 industry/scope 筛选）|
| GET | `/bom-scope/config-templates/:id` | 模板详情 |
| POST | `/bom-scope/config-templates` | 创建自定义模板 |
| POST | `/bom-scope/config-templates/preview` | 预览 |
| POST | `/bom-scope/{scope}/{parentID}/{bomID}/save-as-template` | 另存为模板（按 scope 路由）|

## 4. 前端实现

### 4.1 模板库入口 [BOMConfigTemplates.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.vue)

- NModal + 搜索框 + 行业下拉
- 卡片网格：12 个预置模板
- 预览：NModal 内嵌 NDataTable
- 选择：emit('select', template) 由父组件处理

### 4.2 模板选择器 [BomTemplatePicker.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/BomTemplatePicker.vue)

- "新建 BOM" 对话框中嵌入
- 选择模板后写入 `template_id`
- 提交时后端据此展开物料项

### 4.3 API 封装 [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts#L65-L68)

```typescript
listConfigTemplates: () => request.get('/bom-scope/config-templates'),
createConfigTemplate: (data) => request.post('/bom-scope/config-templates', data),
getConfigTemplate: (id) => request.get(`/bom-scope/config-templates/${id}`),
previewConfigTemplate: (data) => request.post('/bom-scope/config-templates/preview', data),
saveAsTemplate: (scope, parentId, bomId, data) =>
  request.post(`/bom-scope/${scope}/${parentId}/${bomId}/save-as-template`, data),
```

## 5. 测试

### 5.1 后端
- 单元测试：[bom_config_apply_test.go]（模板展开/quantity 归一化/scope 路由）
- handler 测试：[bom_scope_handler_test.go]（401/200/400/404/409 全路径）

### 5.2 前端
- [BOMConfigTemplates.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.test.ts)：9 个用例
  - 模板列表加载
  - 行业筛选
  - 关键字搜索（name / tags）
  - 预览
  - 选择 emit
  - 行业列表唯一性
  - 空状态处理

## 6. 风险与缓解

| 风险 | 等级 | 缓解 |
|---|---|---|
| 模板数据过大（200+ 项） | 中 | UI 提示 + 服务端分页 |
| 行业枚举扩展 | 低 | `industry_type` 改 VARCHAR 而非 ENUM |
| 模板与 BOM 同步升级 | 中 | 模板更新不影响已创建的 BOM（快照机制） |
| 另存为模板产生冗余 | 低 | 定期清理 `usage_count = 0` 的自定义模板 |

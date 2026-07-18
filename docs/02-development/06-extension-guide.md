# 06 扩展指南

## 1. 新增一个业务域 (以"设备"为例)

1. **数据模型** (新建 `000036_equipment.up.sql` / `.down.sql`)

```sql
-- up
CREATE TABLE equipment (
  id VARCHAR(36) PRIMARY KEY,
  equipment_no VARCHAR(64) UNIQUE NOT NULL,
  name VARCHAR(128) NOT NULL,
  model VARCHAR(64),
  serial_no VARCHAR(128),
  project_id VARCHAR(64),
  status VARCHAR(32) DEFAULT 'idle',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_project (project_id),
  KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

2. **Model** (`internal/model/equipment.go`)

```go
type Equipment struct {
  ID         string     `gorm:"column:id;primaryKey" json:"id"`
  EquipmentNo string    `gorm:"column:equipment_no;uniqueIndex" json:"equipment_no"`
  Name       string     `gorm:"column:name" json:"name"`
  // ...
  CreatedAt  time.Time  `json:"created_at"`
  UpdatedAt  time.Time  `json:"updated_at"`
  DeletedAt  *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}
func (Equipment) TableName() string { return "equipment" }
```

3. **Service** (`internal/service/equipment/service.go`)

```go
type Service struct { db *gorm.DB }
func New(db *gorm.DB) *Service { return &Service{db: db} }
func (s *Service) List(ctx, q) ([]Equipment, error) { ... }
func (s *Service) Get(ctx, id) (*Equipment, error) { ... }
func (s *Service) Create(ctx, in) (*Equipment, error) { ... }
```

4. **Handler** (`internal/api/handler/equipment.go`)

5. **Router** (在 `router.go` 加 `/equipment`)

6. **前端 API** (`frontend-vue/src/api/equipment.ts`)

7. **前端 View** (`views/equipment/EquipmentListView.vue`)

8. **权限** (`system_settings.permissions` 加 equipment:read/write)

9. **导航** (更新 `000016_navigation_config_seed.sql`)

10. **OpenAPI** (`contracts/openapi.yaml` 加 paths + schemas)

11. **文档** (在 `06-design/`、`03-api/` 加条目)

12. **测试** (单测 + E2E + 测试数据)

## 2. 新增一个模板类型 (以"PDF 直出"为例)

1. **后端** 加 `template_type = "pdf"` 支持 (在 `template.Service.Create` 校验白名单)
2. **Python 服务** 暴露 `POST /api/render/pdf` 接收 HTML
3. **binding 渲染** 落 `business_object_reports.file_format='pdf'`
4. **OpenAPI** 加 PDF 渲染相关 paths

## 3. 新增一个业务-模板 Binding (以"现场安装单"为例)

1. 确认 `entity_types` 已有 `field.installation` (在 `000035` 已有)
2. 创建模板 (在 `custom_templates` 表)

```sql
INSERT INTO custom_templates (id, template_code, template_name, entity_type, template_type, content, is_default, status, version)
VALUES (UUID(), 'tpl.field.installation.v1', '现场安装单标准模板', 'field.installation', 'html', '<h1>{{.DocNo}}</h1>...', TRUE, 'active', 1);
```

3. 创建 binding

```sql
INSERT INTO template_bindings (id, binding_name, entity_type, template_id, category, status, priority, enabled)
VALUES (UUID(), '安装单-标准模板', 'field.installation', '<template_id>', 'standard', 'in_progress', 100, TRUE);
```

4. 详情页接 `useEntityReport({ mode: 'binding', entityType: () => 'field.installation' })`

## 4. 新增一个数据加载器

如果新 entity_type 不在 `DataLoader` 中:

```go
// internal/service/template/data_loader.go
func (dl *DataLoader) loadEquipment(entityID string) (map[string]any, error) {
  var e model.Equipment
  if err := dl.db.First(&e, "id = ?", entityID).Error; err != nil {
    return nil, err
  }
  return map[string]any{
    "ID":           e.ID,
    "EquipmentNo":  e.EquipmentNo,
    "Name":         e.Name,
    "Model":        e.Model,
    "SerialNo":     e.SerialNo,
    "Status":       e.Status,
    "CreatedAt":    e.CreatedAt,
  }, nil
}

// 在 Load 路由表加
case "equipment":
  return dl.loadEquipment(entityID)
```

并在 `entity_types` 表加 `type_key='equipment'`, `table_ref='equipment'`。

## 5. 新增一个 FuncMap 函数

```go
// internal/service/template/func_map.go
var FuncMap = template.FuncMap{
  // ...
  "currencyCNY": func(v float64) string {
    return fmt.Sprintf("¥ %.2f", v)
  },
}
```

模板中用 `{{currencyCNY .Amount}}`。

## 6. 部署到现有环境

- 数据库迁移: `make migrate` (执行 `000036`)
- 重启 Go 服务: `systemctl restart mfg-go`
- 前端无需重启 (静态资源)
- 验证: `curl http://localhost:8080/api/v1/equipment -H "Authorization: Bearer ..."`

# 05 生产 API

## 生产工单 (orders)

| Method | Path | 说明 |
|--------|------|------|
| GET | `/production/orders` | 列表 |
| GET | `/production/orders/:id` | 详情 |
| POST | `/production/orders` | 创建 |
| PUT | `/production/orders/:id` | 更新 |
| DELETE | `/production/orders/:id` | 删除 |
| POST | `/production/orders/:id/start` | 开工 |
| POST | `/production/orders/:id/complete` | 完工 |
| POST | `/production/orders/:id/cancel` | 取消 |
| GET | `/production/orders/:id/processes` | 工序列表 |
| GET | `/production/orders/:id/reports` | 报工列表 |
| POST | `/production/orders/:id/processes/:pid/report` | 工序报工, body `{qty, qualified_qty, ...}` |
| GET | `/production/orders/:id/inspections` | 关联检验单 |
| GET | `/production/orders/:id/preview-report` | binding 预览 |
| GET | `/production/orders/:id/generate-report` | binding 生成 |

## 工序 (processes)

| Method | Path |
|--------|------|
| GET | `/production/processes` |
| GET | `/production/processes/:id` |
| POST | `/production/processes` |
| PUT | `/production/processes/:id` |
| DELETE | `/production/processes/:id` |

## 报工 (reports)

| Method | Path |
|--------|------|
| GET | `/production/reports` |
| GET | `/production/reports/:id` |
| POST | `/production/reports` |
| PUT | `/production/reports/:id` |

## BOM 物料清单 (boms)

| Method | Path | 说明 |
|--------|------|------|
| GET | `/production/boms` | BOM列表 |
| GET | `/production/boms/:id` | BOM详情 |
| POST | `/production/boms` | 创建BOM |
| PUT | `/production/boms/:id` | 更新BOM |
| DELETE | `/production/boms/:id` | 删除BOM |
| POST | `/production/boms/:id/activate` | 激活BOM版本 |
| GET | `/production/boms/:id/tree` | 获取BOM树结构 |
| GET | `/production/boms/:id/diff?to=xxx` | BOM版本对比 |
| POST | `/production/boms/:id/copy` | 复制BOM |
| POST | `/production/boms/:id/snapshot` | 创建BOM快照 |
| GET | `/production/boms/:id/total-qty?planned_qty=1` | 物料需求汇总 |

### BOM 列表接口

**请求**
```
GET /production/boms?product_id=xxx&page=1&page_size=20
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| product_id | string(uuid) | 否 | 按产品ID过滤 |
| page | integer | 否 | 页码，默认1 |
| page_size | integer | 否 | 每页数量，默认20 |

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": "uuid",
        "product_id": "uuid",
        "product": {
          "id": "uuid",
          "code": "P001",
          "name": "产品名称"
        },
        "version": "V1.0",
        "is_active": true,
        "remark": "备注",
        "item_count": 10,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### 创建 BOM 接口

**请求**
```
POST /production/boms
```

**请求体**
```json
{
  "product_id": "uuid",
  "version": "V1.0",
  "remark": "备注",
  "is_active": false,
  "items": [
    {
      "material_id": "uuid",
      "quantity": 10,
      "unit": "个",
      "is_key_part": true
    }
  ]
}
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| product_id | string(uuid) | 是 | 产品ID |
| version | string | 是 | 版本号 |
| remark | string | 否 | 备注 |
| is_active | boolean | 否 | 是否激活 |
| items | array | 是 | BOM明细项 |
| items[].material_id | string(uuid) | 是 | 物料ID |
| items[].quantity | number | 是 | 数量 |
| items[].unit | string | 否 | 单位 |
| items[].is_key_part | boolean | 否 | 是否关键件 |

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "uuid",
    "product_id": "uuid",
    "version": "V1.0",
    "is_active": false,
    "item_count": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 获取 BOM 树结构

**请求**
```
GET /production/boms/:id/tree
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": "uuid",
      "code": "P001",
      "name": "成品",
      "level": 1,
      "level_label": "L1",
      "quantity": 1,
      "unit": "台",
      "children": [
        {
          "id": "uuid",
          "code": "S001",
          "name": "子系统A",
          "level": 2,
          "level_label": "L2",
          "quantity": 1,
          "unit": "套",
          "children": []
        }
      ]
    }
  ]
}
```

### BOM 版本对比

**请求**
```
GET /production/boms/:id/diff?to=target_bom_id
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| to | string(uuid) | 是 | 目标BOM版本ID |

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "added": [
      { "material_id": "uuid", "material_name": "新增物料", "quantity": 5 }
    ],
    "removed": [
      { "material_id": "uuid", "material_name": "删除物料", "quantity": 2 }
    ],
    "changed": [
      {
        "material_id": "uuid",
        "material_name": "变更物料",
        "qty_from": 10,
        "qty_to": 15
      }
    ],
    "unchanged": 8
  }
}
```

### 物料需求汇总

**请求**
```
GET /production/boms/:id/total-qty?planned_qty=100
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| planned_qty | number | 否 | 计划生产数量，默认1 |

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "material_id": "uuid",
      "material_code": "M001",
      "material_name": "物料名称",
      "spec": "规格型号",
      "qty": 100,
      "unit": "个",
      "is_key_part": true,
      "has_substitute": false
    }
  ]
}
```

### 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400 | 请求参数错误 / 激活中的BOM不可修改/删除 |
| 404 | BOM不存在 |
| 409 | 产品已有激活的BOM版本 |
# 02 主数据 API

> 物料、供应商、客户、项目、批次、产品、BOM

## 1. 物料 (material)

| Method | Path | 说明 |
|--------|------|------|
| GET | `/materials` | 列表, `?category=&search=` |
| GET | `/materials/:id` | 详情 |
| POST | `/materials` | 创建 |
| PUT | `/materials/:id` | 更新 |
| DELETE | `/materials/:id` | 删除 |
| GET | `/materials/:id/stock` | 库存汇总 |

## 2. 供应商 (supplier)

| Method | Path |
|--------|------|
| GET | `/suppliers` |
| GET | `/suppliers/:id` |
| POST | `/suppliers` |
| PUT | `/suppliers/:id` |
| DELETE | `/suppliers/:id` |
| GET | `/suppliers/:id/orders` | 该供应商的订单 |

## 3. 客户 (customer)

| Method | Path |
|--------|------|
| GET | `/customers` |
| GET | `/customers/:id` |
| POST | `/customers` |
| PUT | `/customers/:id` |
| DELETE | `/customers/:id` |
| GET | `/customers/:id/orders` |

## 4. 项目 (project)

| Method | Path | 说明 |
|--------|------|------|
| GET | `/projects` | 树形列表 |
| GET | `/projects/:id` | 详情 |
| POST | `/projects` | 创建 |
| PUT | `/projects/:id` | 更新 |
| DELETE | `/projects/:id` | 删除 |
| GET | `/projects/:id/batches` | 子批次 |
| GET | `/projects/:id/orders` | 所有订单 |
| GET | `/projects/:id/trace` | 追溯图 |

## 5. 批次 (batch)

| Method | Path | 说明 |
|--------|------|------|
| GET | `/batches` | 列表 |
| GET | `/batches/:id` | 详情 |
| POST | `/batches` | 创建 |
| PUT | `/batches/:id` | 更新 |
| DELETE | `/batches/:id` | 删除 |
| GET | `/batches/:id/lineage` | 批次血缘 |

## 6. 产品 (product)

| Method | Path |
|--------|------|
| GET | `/products` |
| GET | `/products/:id` |
| POST | `/products` |
| PUT | `/products/:id` |
| DELETE | `/products/:id` |

## 7. BOM

| Method | Path | 说明 |
|--------|------|------|
| GET | `/boms` | 列表 |
| GET | `/boms/:id` | 详情 (含 items) |
| POST | `/boms` | 创建 |
| PUT | `/boms/:id` | 更新 |
| DELETE | `/boms/:id` | 删除 |
| GET | `/products/:id/bom` | 该产品的 BOM |
| POST | `/boms/:id/clone` | 克隆 BOM |
| POST | `/boms/:id/publish` | 发布为正式版 |

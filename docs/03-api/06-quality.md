# 06 质量 API

| Method | Path | 说明 |
|--------|------|------|
| GET | `/quality/inspections` | 列表, `?entity_type=&entity_id=&state=&date_from=&date_to=` |
| GET | `/quality/inspections/:id` | 详情 |
| POST | `/quality/inspections` | 创建 |
| PUT | `/quality/inspections/:id` | 更新 |
| DELETE | `/quality/inspections/:id` | 删除 |
| POST | `/quality/inspections/:id/submit` | 提交 |
| POST | `/quality/inspections/:id/approve` | 审核通过 |
| POST | `/quality/inspections/:id/reject` | 审核拒绝 |
| GET | `/quality/inspections/:id/items` | 检验项 |
| PUT | `/quality/inspections/:id/items` | 改检验项 |
| GET | `/quality/inspections/:id/results` | 检验结果 |
| GET | `/quality/inspections/:id/preview-report` | binding 预览 |
| GET | `/quality/inspections/:id/generate-report` | binding 生成 |

## 质检模板

| Method | Path | 说明 |
|--------|------|------|
| GET | `/quality/templates` | 列表 |
| GET | `/quality/templates/:id` | 详情 |
| POST | `/quality/templates` | 创建 |
| PUT | `/quality/templates/:id` | 更新 |
| DELETE | `/quality/templates/:id` | 删除 |
| POST | `/quality/templates/:id/clone` | 克隆 |
| POST | `/quality/templates/:id/publish` | 发布 |
| POST | `/quality/templates/:id/deprecate` | 弃用 |
| POST | `/quality/templates/:id/archive` | 归档 |
| POST | `/quality/templates/batch-active` | 批量启停 `{ids, is_active}` |
| GET | `/quality/templates/:id/versions` | 版本 |
| POST | `/quality/templates/:id/versions/:v/rollback` | 回滚 |

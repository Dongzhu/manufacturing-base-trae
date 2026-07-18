# 03 API 文档总览

> 智造全链路管控系统 — RESTful API 完整说明
> 主源: `contracts/openapi.yaml` (100+ paths, 35+ schemas)

## 文件清单

| 文件 | 内容 |
|------|------|
| `00-overview.md` | 通用约定、版本、鉴权、分页、错误码、限流 |
| `01-auth-and-user.md` | 认证、用户、角色、权限 |
| `02-master-data.md` | 主数据: 物料/供应商/客户/项目/批次/产品/BOM |
| `03-purchase.md` | 采购订单 |
| `04-template-api.md` | **模板引擎全量 API** (custom + quality + **binding** + entity_types) |
| `05-production.md` | 生产订单、工序、报工 |
| `06-quality.md` | 质量检验、模板、批量启停 |
| `07-warehouse.md` | 入库、出库、库存、批次 |
| `08-logistics.md` | 销售订单、发货、客户 |
| `09-field.md` | 现场单据 |
| `10-contract.md` | 合同、模板、签署、归档、扫描 |
| `11-invoice.md` | 发票、模板、海关付汇、付款 |
| `12-dataio.md` | 数据导入导出 |
| `13-search-and-trace.md` | 全文检索、追溯图 |
| `14-approval.md` | 审批流 |
| `15-dashboard.md` | 仪表盘 |
| `16-files.md` | 文件上传下载 |
| `17-settings.md` | 系统设置、字典、签名、导航 |
| `18-audit.md` | 审计日志 |
| `19-api-help-center.md` | **API 查询帮助系统 + 帮助中心集成方案** (端点深化 / 搜索 / 试调 / 代码生成) |
| `20-swagger-go-official-fallback.md` | **Go 版 Swagger 文档服务 + 官方 Swagger UI 兜底集成** |
| `21-api-docs-readable-guide.md` | **给第一次接 API 的人看的说明** |
| `22-api-rules-codes-and-change-effects.md` | **API 规则、编码与更新效果** |

## 阅读建议

- 集成方: 先读 `00-overview.md` 与 `04-template-api.md` (新模板 binding 是重点)
- 前端开发: 按需查阅
- 外部系统对接: `00` + `12-dataio.md` + `13-search-and-trace.md`
- API 维护者 / 平台组: 必读 `19-api-help-center.md`(端点规范、错误码字典、CI 校验) 与 `20-swagger-go-official-fallback.md`(Go 版 Swagger 服务落地)
- 第一次接 API 的同事: 先读 `21-api-docs-readable-guide.md`,再打开 `/docs/swagger` 试调
- 需要确认规则、编码、更新效果的人: 读 `22-api-rules-codes-and-change-effects.md`

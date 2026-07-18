# 07-19 业务 API 速查

> 本文件聚合其余 13 个业务域,每个域给关键端点与 Schema 提示

## 7. 仓储 (/warehouse/*)

```
GET    /warehouse/inbound
GET    /warehouse/inbound/:id
POST   /warehouse/inbound
PUT    /warehouse/inbound/:id
POST   /warehouse/inbound/:id/confirm

GET    /warehouse/outbound
GET    /warehouse/outbound/:id
POST   /warehouse/outbound
PUT    /warehouse/outbound/:id
POST   /warehouse/outbound/:id/confirm

GET    /warehouse/stock
GET    /warehouse/stock/:material_id

GET    /goods/batches
GET    /goods/batches/:id
GET    /goods/batches/:id/lineage
```

## 8. 物流 (/sales/*, /shipments, /customers)

```
GET    /sales/orders
GET    /sales/orders/:id
POST   /sales/orders
PUT    /sales/orders/:id
POST   /sales/orders/:id/confirm
POST   /sales/orders/:id/cancel

GET    /shipments
GET    /shipments/:id
POST   /shipments
PUT    /shipments/:id
POST   /shipments/:id/dispatch
POST   /shipments/:id/arrive
POST   /shipments/:id/sign

GET    /customers
POST   /customers
...
```

## 9. 现场 (/field/*)

```
GET    /field/documents
GET    /field/documents/:id
POST   /field/documents
PUT    /field/documents/:id
POST   /field/documents/:id/sign
GET    /field/documents/:id/processes
POST   /field/documents/:id/processes/:pid/complete
GET    /field/documents/:id/assets
```

## 10. 合同 (/contracts, /contract-templates)

```
GET    /contracts
GET    /contracts/:id
POST   /contracts
PUT    /contracts/:id
POST   /contracts/:id/sign
POST   /contracts/:id/archive
POST   /contracts/:id/scan        # OCR 提取
GET    /contracts/:id/files

GET    /contract-templates
POST   /contract-templates
...

GET    /signatures
POST   /signatures
```

## 11. 发票 (/invoices, /invoice-templates, /payments, /customs)

```
GET    /invoices
GET    /invoices/:id
POST   /invoices
PUT    /invoices/:id
POST   /invoices/:id/certify
GET    /invoice-templates
...

GET    /payments
POST   /payments
...

GET    /customs/payments
POST   /customs/payments
```

## 12. 数据导入导出 (/dataio)

```
POST   /dataio/import/:entity      body: file(multipart)
GET    /dataio/import/:entity/template   下载导入模板
GET    /dataio/export/:entity      query: filters
POST   /dataio/import/:entity/preview    预演导入结果
```

## 13. 全文检索与追溯 (/search, /trace)

```
GET    /search?q=&type=
GET    /search/suggest?q=

GET    /trace/entity/:type/:id
GET    /trace/forward/:type/:id
GET    /trace/backward/:type/:id
GET    /trace/timeline/:type/:id
GET    /trace/graph/:type/:id
```

## 14. 审批 (/approvals)

```
GET    /approvals
GET    /approvals/:id
POST   /approvals
POST   /approvals/:id/approve
POST   /approvals/:id/reject
POST   /approvals/:id/withdraw
GET    /approvals/:id/history
```

## 15. 仪表盘 (/dashboard)

```
GET    /dashboard/overview
GET    /dashboard/production
GET    /dashboard/quality
GET    /dashboard/warehouse
GET    /dashboard/finance
GET    /dashboard/trace-stats
```

## 16. 文件 (/files)

```
POST   /files/upload
GET    /files/:id
GET    /files/:id/download
DELETE /files/:id
POST   /files/batch-download  返回 zip
```

## 17. 设置 (/settings, /system-params, /signature, /navigation)

```
GET    /settings
PUT    /settings

GET    /system-params
PUT    /system-params/:key

GET    /signatures
POST   /signatures
DELETE /signatures/:id

GET    /navigation/menu
PUT    /navigation/menu
```

## 18. 审计 (/audit)

```
GET    /audit-logs
GET    /audit-logs/:id
```

仅 admin。

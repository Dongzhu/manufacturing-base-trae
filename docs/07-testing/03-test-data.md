# 03 测试数据规范

## 1. 电力场景

主测试场景: 10kV/35kV/110kV 电缆、变压器、开关柜。

### 1.1 主数据

- 物料: 50 个, 含 5 个分类 (电缆/变压器/开关柜/保护/通讯)
- 供应商: 10 个
- 客户: 5 个电力公司
- 项目: 10 个 (电网工程)

### 1.2 项目模板

每个项目包含:

- 1 个 PO (3-5 个物料)
- 1 个 PPO (1-2 个产品)
- 2-3 个工序
- 2 个 IQC, 1 个 IPQC, 1 个 FQC
- 1 个发货
- 1 个现场交付
- 1 个资产登记

## 2. 文件位置

- `database/test-data/power-grid-full-chain.sql`: 全量测试数据
- `database/test-data/add_trace_109_208.sql`: 补充追溯
- `database/seed_data/100_power_grid_projects_seed.sql`: 项目种子

## 3. 隔离

- 每个 E2E 跑前: `cleanup_partial.sql` 清业务表
- 然后跑 `power-grid-full-chain.sql`
- 用独立 schema 避免污染

## 4. 数据生成

- 内部测试数据: SQL 脚本
- 压力测试: faker 脚本生成百万级
- 边界场景: 手写 SQL 注入异常

## 5. fixture 模式

`database/test-data/fixtures/`:

```
material/
  power_cable_10kv.sql
  transformer.sql
po/
  standard.sql
  rush.sql
binding/
  high_voltage_po.sql
```

每个 fixture 独立可执行,便于按需加载。

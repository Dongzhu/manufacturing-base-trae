# 制造业管理系统数据质量全面检查与修正计划

## 一、背景与目标

### 1.1 问题背景
经过代码库探索，发现以下核心数据质量问题：

**ID格式混乱（最严重）**
- `init-database.sql` 使用标准UUID（36字符）：`550e8400-e29b-41d4-a716-446655440001`
- `test_data_final.sql` 使用业务编号格式：`TEST-PROJ-001`
- `seed/main.go` 使用简化格式：`model.NewID("SUP-001")`
- `idgen.go` 生成短ID格式（12字符）：`PRJ260706A1B2`
- 数据库字段定义为 `CHAR(36)` 但实际数据格式不统一

**前端Mock数据混入生产代码**
- `frontend-vue/src/api/demo/` 目录包含完整的演示模式实现
- 包含硬编码的导航菜单、供应商、物料、订单等业务数据
- 演示模式通过 `mode.ts` 控制，启用时绕过真实API

**种子数据不一致**
- `seed/main.go` 供应商编码 `SUP-A001` vs SQL中 `SUP-001`
- 物料名称/规格在两个数据源中完全不同

**数据完整性问题**
- 部分表（如 `traceability_events`、`data_operations`）缺少测试数据
- 外键关联可能存在不一致

### 1.2 目标（基于用户决策）
- ✅ **统一使用短ID格式**：`[前缀2-4位][日期6位][随机码2-6位]`，共12字符
- ✅ **Demo数据转换为测试数据**：将前端demo数据迁移到数据库，然后移除demo代码
- ✅ **全量重建数据**：清空数据库，使用统一规范重新生成所有数据
- ✅ **全面处理**：ID统一、去Mock化、数据完整性、CRUD测试全部执行

## 二、ID格式规范

### 2.1 短ID格式定义
```
格式：[前缀][日期][随机码]
长度：12字符
正则：^([A-Z]{2,4})(\d{6})([0-9a-fA-F]{2,6})$
示例：PRJ260706A1B2
```

### 2.2 模块前缀映射（来自 `idgen/validate.go`）
| 模块 | 前缀 | 说明 |
|------|------|------|
| project | PRJ | 项目 |
| goods_batch/batch | BAT | 批次 |
| material/product | MAT | 物料/产品 |
| bom/bom_item | BOM | BOM |
| purchase_order | PO | 采购订单 |
| sales_order | SO | 销售订单 |
| production_order | PO | 生产订单 |
| shipment | SH | 发货单 |
| invoice | SI | 发票 |
| payment | PAY | 付款 |
| warehouse | WH | 仓库 |
| customer | CUS | 客户 |
| supplier | SUP | 供应商 |
| contract | CT | 合同 |
| field_document | FD | 现场文档 |
| outbound_order | OO | 出库单 |
| user | USR | 用户 |
| batch_lineage_event | LE | 批次追溯事件 |
| project_relation | REL | 项目关联 |

### 2.3 业务单号格式
```
格式：[前缀][日期8位][序号3位]
示例：PO20260706001（采购订单）
      SO20260706001（销售订单）
      PRJ20260706001（项目编号）
```

## 三、实施步骤

### 阶段一：ID生成器标准化（0.5天）
**任务：**
1. 确认 `backend-go/internal/pkg/idgen/idgen.go` 的生成逻辑正确
2. 确认 `backend-go/internal/pkg/idgen/validate.go` 的验证规则正确
3. 更新数据库schema，将ID字段从 `CHAR(36)` 改为 `VARCHAR(20)`

**关键文件：**
- `backend-go/internal/pkg/idgen/idgen.go` - ID生成逻辑
- `backend-go/internal/pkg/idgen/validate.go` - ID验证规则
- `backend-go/internal/model/types.go` - ID类型定义
- `database/init-database.sql` - 数据库schema

### 阶段二：数据库全量重建（1.5天）
**任务：**
1. 创建新的数据库初始化脚本
   - 使用短ID格式生成所有主键
   - 使用业务单号格式生成所有单号
   - 确保外键关联正确

2. 创建完整的测试数据脚本
   - 10个项目，每个项目完整的业务链路
   - 采购订单 → 入库 → 生产领用 → 生产 → 质检 → 发货 → 签收
   - 确保数据一致性

3. 将前端demo数据迁移到数据库
   - 从 `frontend-vue/src/api/demo/store.ts` 提取业务数据
   - 转换为SQL插入语句
   - 合并到测试数据脚本中

**关键文件：**
- `database/init-database.sql` - 重建schema
- `database/test_data_final.sql` - 重建测试数据
- `backend-go/cmd/seed/main.go` - 更新种子数据

### 阶段三：前端去Mock化（1天）
**任务：**
1. 移除演示模式代码
   - 删除 `frontend-vue/src/api/demo/` 整个目录
   - 移除 `request.ts` 中的demo adapter逻辑
   - 清理所有demo相关的引用

2. 确保所有API调用指向真实后端
   - 检查所有API调用是否使用真实的请求函数
   - 移除硬编码的测试数据

3. 更新前端配置
   - 更新API基础URL配置
   - 确保环境变量配置正确

**关键文件：**
- `frontend-vue/src/api/demo/` - 整个目录删除
- `frontend-vue/src/api/request.ts` - 移除demo逻辑
- `frontend-vue/src/api/*.ts` - 检查所有API调用

### 阶段四：后端数据模型更新（1天）
**任务：**
1. 更新所有model的ID生成逻辑
   - 确保所有Create操作使用 `idgen.GenerateByModule()`
   - 移除硬编码的ID生成

2. 更新Service层的CRUD操作
   - 确保ID验证逻辑正确
   - 确保外键关联正确

3. 更新种子数据工具
   - 使用短ID格式生成种子数据
   - 确保与数据库脚本一致

**关键文件：**
- `backend-go/internal/model/models.go` - 数据模型
- `backend-go/internal/service/*/service.go` - 所有service
- `backend-go/cmd/seed/main.go` - 种子数据

### 阶段五：自动化检查工具开发（1.5天）
**任务：**
1. 开发 `data-validator` 工具
   - 检查所有表的必填字段
   - 检查数据格式（日期、金额、枚举值）
   - 检查ID格式是否符合短ID规范

2. 开发 `id-compliance-checker` 工具
   - 检查所有ID是否符合短ID格式
   - 检查单号是否符合业务编号格式
   - 生成不合规记录清单

3. 开发 `foreign-key-validator` 工具
   - 检查所有外键引用的完整性
   - 识别孤立记录
   - 生成关联问题报告

**技术实现：**
- 使用Go语言开发命令行工具
- 放置在 `backend-go/cmd/` 目录下
- 支持批量处理和报告生成

### 阶段六：CRUD操作测试（1.5天）
**任务：**
1. 编写CRUD测试用例
   - 覆盖所有service的CRUD操作
   - 包含正常流程和异常场景
   - 包含边界条件测试

2. 执行测试
   - 运行单元测试
   - 运行集成测试
   - 记录测试结果

3. 修复发现的问题
   - 修复CRUD操作中的bug
   - 优化数据验证逻辑
   - 改进错误处理

4. 性能测试
   - 测试高并发场景
   - 优化响应时间
   - 确保系统稳定性

### 阶段七：数据质量验证（0.5天）
**任务：**
1. 运行全量数据检查
2. 生成数据质量报告
3. 验证数据准确率达到99.9%以上
4. 验证所有业务链路的数据完整性

## 四、关键文件清单

### 4.1 需要修改的后端文件
**ID生成与验证：**
- `backend-go/internal/pkg/idgen/idgen.go` - ID生成逻辑
- `backend-go/internal/pkg/idgen/validate.go` - ID验证规则
- `backend-go/internal/model/types.go` - ID类型定义

**数据模型：**
- `backend-go/internal/model/models.go` - 核心数据模型定义

**Service层（CRUD操作）：**
- `backend-go/internal/service/project/service.go`
- `backend-go/internal/service/purchase/service.go`
- `backend-go/internal/service/production/service.go`
- `backend-go/internal/service/quality/service.go`
- `backend-go/internal/service/warehouse/service.go`
- `backend-go/internal/service/logistics/service.go`
- `backend-go/internal/service/finance/service.go`
- `backend-go/internal/service/contract/service.go`

**种子数据：**
- `backend-go/cmd/seed/main.go` - 种子数据加载

**数据修复工具（需开发）：**
- `backend-go/cmd/data-validator/main.go` - 数据验证工具
- `backend-go/cmd/id-checker/main.go` - ID合规性检查工具
- `backend-go/cmd/fk-validator/main.go` - 外键验证工具

### 4.2 需要修改的前端文件
**需要删除的目录：**
- `frontend-vue/src/api/demo/` - 整个演示模式目录

**需要修改的文件：**
- `frontend-vue/src/api/request.ts` - 移除demo adapter逻辑
- `frontend-vue/src/api/*.ts` - 检查所有API调用

**测试工具（保留）：**
- `frontend-vue/src/test-utils/mockApi.ts` - 测试用mock工具
- `frontend-vue/src/test-utils/mockStorage.ts` - 测试用mock存储

### 4.3 数据库脚本
**需要重写的脚本：**
- `database/init-database.sql` - 使用短ID格式重建
- `database/test_data_final.sql` - 使用短ID格式重建

**需要新增的脚本：**
- `database/migrate_to_short_ids.sql` - ID迁移脚本（如需保留旧数据）

## 五、验证方案

### 5.1 数据质量验证
**验证步骤：**
1. 运行数据检查工具，生成报告
2. 检查ID格式合规率（目标：100%）
3. 检查外键关联完整性（目标：100%）
4. 检查必填字段完整率（目标：100%）
5. 检查数据格式规范率（目标：99.9%以上）

**验证命令：**
```bash
# 运行数据验证工具
cd backend-go
go run cmd/data-validator/main.go -report

# 运行ID合规性检查
go run cmd/id-checker/main.go -report

# 运行外键验证
go run cmd/fk-validator/main.go -report
```

### 5.2 功能验证
**验证步骤：**
1. 重建数据库
   ```bash
   mysql -u root -p < database/init-database.sql
   mysql -u root -p < database/test_data_final.sql
   ```

2. 启动后端服务
   ```bash
   cd backend-go
   go run cmd/server/main.go
   ```

3. 启动前端服务
   ```bash
   cd frontend-vue
   npm run dev
   ```

4. 测试关键功能
   - 登录系统
   - 查看项目列表
   - 创建采购订单
   - 创建生产订单
   - 查看质检记录
   - 查看库存数据
   - 查看发货记录

5. 测试CRUD操作
   - 创建、读取、更新、删除各类业务对象
   - 验证数据一致性
   - 验证错误处理

### 5.3 性能验证
**验证步骤：**
1. 使用压力测试工具测试API响应时间
2. 验证高并发场景下的数据一致性
3. 优化慢查询

## 六、风险与应对

### 6.1 数据迁移风险
**风险：** 全量重建会丢失所有现有数据
**应对：**
- 备份现有数据库
- 在测试环境先验证所有修改
- 确认新数据完全覆盖旧数据的业务场景
- 准备回滚方案

### 6.2 前端去Mock化风险
**风险：** 移除Mock数据后可能导致页面无法正常显示
**应对：**
- 确保后端API已完全实现
- 确保测试数据已准备就绪
- 分模块逐步移除Mock数据
- 保留回退能力

### 6.3 ID格式统一风险
**风险：** 统一ID格式可能影响现有业务逻辑
**应对：**
- 先分析所有ID的使用场景
- 确保前端和后端都支持新格式
- 全量重建避免迁移问题
- 提供ID验证工具确保格式正确

## 七、时间计划

| 阶段 | 任务 | 预计时间 | 负责人 |
|------|------|----------|--------|
| 阶段一 | ID生成器标准化 | 0.5天 | - |
| 阶段二 | 数据库全量重建 | 1.5天 | - |
| 阶段三 | 前端去Mock化 | 1天 | - |
| 阶段四 | 后端数据模型更新 | 1天 | - |
| 阶段五 | 自动化工具开发 | 1.5天 | - |
| 阶段六 | CRUD测试 | 1.5天 | - |
| 阶段七 | 数据质量验证 | 0.5天 | - |
| **总计** | | **7.5天** | |

## 八、交付物清单

### 8.1 文档
- [ ] ID格式规范文档
- [ ] 数据检查清单模板
- [ ] 数据质量报告

### 8.2 工具
- [ ] 数据验证工具（data-validator）
- [ ] ID合规性检查工具（id-checker）
- [ ] 外键验证工具（fk-validator）

### 8.3 代码修改
- [ ] 后端数据模型更新
- [ ] 后端Service层优化
- [ ] 前端去Mock化处理
- [ ] 数据库脚本重写

### 8.4 测试
- [ ] CRUD测试用例
- [ ] 测试报告
- [ ] 性能测试报告

## 九、验收标准

1. **数据质量**
   - ID格式合规率：100%
   - 外键关联完整率：100%
   - 必填字段完整率：100%
   - 数据格式规范率：≥99.9%

2. **功能完整性**
   - 所有CRUD操作正常工作
   - 所有页面正常显示
   - 数据一致性100%

3. **性能指标**
   - API响应时间 < 500ms
   - 系统支持100并发用户
   - 无数据丢失或损坏

4. **代码质量**
   - 无Mock数据混入生产代码
   - 所有测试通过
   - 代码符合规范

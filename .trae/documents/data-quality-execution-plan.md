# 数据质量全面检查与修正执行计划

## 一、当前状态分析

### 已完成（阶段一、二）
- **ID生成器**：`backend-go/internal/pkg/idgen/idgen.go` 已实现12字符短ID生成（`[前缀2-4位][YYMMDD][随机码]`），`validate.go` 已实现正则校验
- **数据库Schema**：`database/init-database.sql` 所有业务表ID字段已改为 `VARCHAR(20)`，迁移脚本 `000022_optimize_id_format.up.sql` 已就绪
- **测试数据**：`database/seed_data/050_unified_test_data.sql` 已创建，包含10个完整项目业务链路，所有ID使用短ID格式

### 待完成（阶段三~七）

#### 阶段三：前端去Mock化
**现状**：`frontend-vue/src/api/demo/` 目录包含24个文件（adapter、store、mode、seed、各种业务数据等），`request.ts` 中 `dispatch()` 函数在demo模式下直接调用 `demoAdapter()` 绕过真实API，后端不可用时也会降级到demo。

#### 阶段四：后端数据模型验证
**现状**：
- Service层Create方法已正确使用 `idgen`（project/service.go、field/service.go、relations.go等）
- **问题**：`backend-go/cmd/seed/main.go` 使用硬编码ID（`model.NewID("SUP-001")`、`model.NewID("MAT-001")` 等），不符合短ID格式
- **问题**：测试文件中大量使用非短ID（`model.NewID("1")`、`model.NewID("a1000001-...")`）

#### 阶段五：自动化检查工具
**现状**：已有 `cmd/validate-full/main.go`（数据完整性校验）、`cmd/checkids/main.go`（ID格式检查）、`cmd/checkdata/main.go`（数据检查）等工具，但功能分散，缺少统一的综合检查工具。

#### 阶段六：CRUD测试
**现状**：各service已有 `*_test.go` 文件，`project/integration_test.go` 覆盖较完整，但部分测试使用非短ID。

#### 阶段七：数据质量验证
需在前述阶段完成后执行全量验证。

---

## 二、执行步骤

### 阶段三：前端去Mock化

#### 步骤3.1：删除demo目录
- 删除 `frontend-vue/src/api/demo/` 整个目录（24个文件）
- 保留 `frontend-vue/src/test-utils/` 下的测试工具

#### 步骤3.2：重写 `frontend-vue/src/api/request.ts`
移除所有demo相关代码：
- 移除第2-3行的demo导入（`demoAdapter`、`shouldUseDemoAdapter`、`checkBackendAvailability`、`isBackendAvailable`、`isDemoToken`、`disableDemoMode`）
- 移除第11行 `backendCheckPromise` 变量
- 移除第13-17行 `ensureBackendChecked()` 函数
- 移除第70-72行 `isDemoToken`/`disableDemoMode` 调用
- 重写第94-118行 `dispatch()` 函数：移除demo模式判断和降级逻辑，直接调用 `httpClient.request()`
- 移除第120-123行开发环境自动检查后端的逻辑

**修改后的 `dispatch()` 函数**：
```typescript
async function dispatch<T>(config: AxiosRequestConfig): Promise<T> {
  const internal = stampHeaders(config)
  try {
    const response = await httpClient.request(internal)
    return unwrapBody(response.data) as T
  } catch (error) {
    rejectHttpError(error)
  }
}
```

#### 步骤3.3：清理其他demo引用
- 搜索并移除所有 `import ... from './demo/...'` 引用
- 检查 `.env` 文件中的 `VITE_FORCE_DEMO` 变量并移除
- 检查登录页面是否有demo token相关逻辑

#### 步骤3.4：验证前端功能
- 启动前端开发服务器，确认所有页面正常加载
- 确认API调用直接指向真实后端（无demo拦截）

---

### 阶段四：后端数据模型验证

#### 步骤4.1：更新 `backend-go/cmd/seed/main.go`
将所有硬编码ID替换为 `idgen` 生成的短ID：
- `model.NewID("SUP-001")` → `model.NewID(idgen.GenerateByModule("supplier"))`
- `model.NewID("MAT-001")` → `model.NewID(idgen.GenerateByModule("material"))`
- `model.NewID("PROD-001")` → `model.NewID(idgen.GenerateByModule("product"))`
- `model.NewID("CUST-001")` → `model.NewID(idgen.GenerateByModule("customer"))`
- `model.NewID("QT-001")` → `model.NewID(idgen.GenerateByModule("quality_template"))`（或保持固定ID，因为模板是系统预置）
- `model.NewID("WH-001")` → `model.NewID(idgen.GenerateByModule("warehouse"))`
- `model.NewID("ASSET-001")` → `model.NewID(idgen.GenerateByModule("field_document"))`

**注意**：种子数据需要幂等性（已有检查 `code` 唯一性），ID改为动态生成不影响幂等逻辑。

#### 步骤4.2：验证所有Service的Create方法
确认以下service的Create方法均使用 `idgen`：
- `project/service.go` ✅ 已使用 `idgen.ProjectID()`
- `field/service.go` ✅ 已使用 `idgen.GenerateByModule("field_document")`
- `project/relations.go` ✅ 已使用 `idgen.GenerateByModule("project_relation")`
- 其他service（purchase、production、quality、warehouse、logistics、finance、contract等）需逐一检查

#### 步骤4.3：更新测试文件中的硬编码ID
- `backend-go/internal/test/power_grid_test.go`：将UUID格式ID改为短ID
- `backend-go/internal/service/dataio/service_integration_test.go`：将 `model.NewID("1")` 改为短ID
- `backend-go/cmd/complete/main.go`：将UUID格式ID改为短ID

---

### 阶段五：自动化检查工具开发

#### 步骤5.1：创建综合数据质量检查工具
创建 `backend-go/cmd/data-quality/main.go`，整合以下检查功能：

1. **ID格式合规性检查**：遍历所有业务表，使用 `idgen.ValidateID()` 检查每个ID字段
2. **外键关联完整性检查**：检查所有外键引用的记录是否存在
3. **必填字段完整性检查**：检查NOT NULL字段是否有空值
4. **数据格式规范检查**：检查日期、金额、枚举值等格式
5. **单号格式检查**：检查业务单号是否符合 `[前缀][日期8位][序号3位]` 格式

**输出**：生成JSON格式的检查报告，包含每张表的问题统计。

#### 步骤5.2：运行检查并修复问题
- 对运行时数据库执行全量检查
- 记录所有不合规数据
- 制定修复方案并执行

---

### 阶段六：CRUD操作测试

#### 步骤6.1：运行现有测试套件
```bash
cd backend-go
go test ./internal/service/... -v -count=1
```

#### 步骤6.2：补充缺失的测试用例
对缺少测试的service补充CRUD测试：
- 每个service至少覆盖：Create（正常+异常）、Read（单条+列表）、Update、Delete
- 包含边界条件：空值、超长字符串、重复创建、删除不存在的记录
- 包含外键约束测试：引用不存在的外键

#### 步骤6.3：修复测试中发现的问题
- 修复因ID格式变更导致的测试失败
- 修复因数据不一致导致的断言失败

---

### 阶段七：数据质量验证

#### 步骤7.1：重建数据库
```bash
mysql -u root -p < database/init-database.sql
mysql -u root -p < database/seed_data/050_unified_test_data.sql
```

#### 步骤7.2：运行数据质量检查工具
```bash
cd backend-go
go run cmd/data-quality/main.go
```

#### 步骤7.3：启动系统验证功能
- 启动后端服务
- 启动前端服务
- 测试关键业务流程：登录 → 项目列表 → 采购订单 → 生产订单 → 质检 → 发货

#### 步骤7.4：生成数据质量报告
- ID格式合规率：目标100%
- 外键关联完整率：目标100%
- 必填字段完整率：目标100%
- CRUD操作通过率：目标100%

---

## 三、关键文件清单

### 需要修改的文件
| 文件 | 修改内容 |
|------|----------|
| `frontend-vue/src/api/demo/` (整个目录) | 删除 |
| `frontend-vue/src/api/request.ts` | 移除demo逻辑 |
| `backend-go/cmd/seed/main.go` | 使用idgen替换硬编码ID |
| `backend-go/internal/test/power_grid_test.go` | UUID改为短ID |
| `backend-go/internal/service/dataio/service_integration_test.go` | 硬编码ID改为短ID |
| `backend-go/cmd/complete/main.go` | UUID改为短ID |

### 需要创建的文件
| 文件 | 用途 |
|------|------|
| `backend-go/cmd/data-quality/main.go` | 综合数据质量检查工具 |

---

## 四、验收标准

1. **前端**：无demo目录，request.ts无demo逻辑，所有API调用指向真实后端
2. **后端**：所有seed数据使用短ID格式，所有service使用idgen生成ID
3. **数据**：ID格式合规率100%，外键关联完整率100%
4. **测试**：所有CRUD测试通过，无因ID格式导致的失败
5. **功能**：系统关键业务流程正常运行

---

## 五、执行顺序

1. 阶段三（前端去Mock化）→ 2. 阶段四（后端数据模型验证）→ 3. 阶段五（自动化工具）→ 4. 阶段六（CRUD测试）→ 5. 阶段七（数据质量验证）

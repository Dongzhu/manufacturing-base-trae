# 02 编码规范

## 1. Go (后端)

### 1.1 命名

- 包: 小写单词,`auth` / `template` / `quality`
- 文件: `snake_case.go`,按职责:`<domain>_<role>.go`,如 `purchase_order_service.go`
- 类型: `PascalCase`,结构体不加前缀
- 方法/函数: 驼峰,导出大写开头
- 错误变量: `ErrXxx`,如 `ErrNotFound`
- 接收器: 1-2 字母,与类型名相关,如 `func (s *Service) ...`

### 1.2 注释

- 导出符号必须有 doc 注释 (golint)
- 注释以符号名开头:`// Service ...`
- TODO: `// TODO(username): 描述`

### 1.3 错误处理

```go
// 业务错误
if errors.Is(err, gorm.ErrRecordNotFound) {
    return nil, apperr.New(apperr.CodeNotFound, "模板不存在")
}

// 包装
if err != nil {
    return fmt.Errorf("load template: %w", err)
}
```

- 不允许 `panic` 处理业务错误
- 错误码定义: `internal/apperr/codes.go`

### 1.4 日志

- 用 `log/slog` (Go 1.22+)
- 字段: `slog.String("template_id", id)`, `slog.Int("count", n)`
- 错误: `slog.Error("msg", "error", err)`

### 1.5 测试

- 文件: `xxx_test.go`,与代码同包
- 表驱动: `t.Run("name", func(t *testing.T) { ... })`
- 覆盖率目标: 业务 service ≥ 70%, handler ≥ 50%

### 1.6 Git

- 分支: `feat/xxx`, `fix/xxx`, `chore/xxx`
- 提交: Conventional Commits
  - `feat(template): add binding system`
  - `fix(quality): correct inspection result sum`
  - `docs(arch): update template engine v1.6`
- PR 至少 1 个 reviewer,通过 CI

## 2. TypeScript / Vue (前端)

### 2.1 命名

- 文件: `PascalCase.vue` (组件) / `camelCase.ts` (工具/逻辑)
- 类型/接口: `PascalCase`,以业务名词结尾, 如 `PurchaseOrder`
- API 函数: `动词 + 名词`, `listPurchaseOrders` / `createBinding`
- 变量/函数: `camelCase`
- 常量: `UPPER_SNAKE_CASE`

### 2.2 注释

```ts
/**
 * useEntityReport - 详情页报告生成 composable
 *
 * @example
 *   const r = useEntityReport({ mode: 'binding', entityType: () => 'production.order' })
 */
```

### 2.3 错误处理

- API 调用统一 try/catch,展示 Naive UI `useMessage().error`
- 不可恢复错误抛到上层 (路由守卫)

### 2.4 组件

- `<script setup lang="ts">` 必选
- Props 用 `defineProps<{}>()` 类型声明
- 事件用 `defineEmits<{}>()`
- 模板简洁,逻辑下沉到 composable

### 2.5 Composable

- 命名: `useXxx`
- 返回响应式状态 + 操作方法 (对象形式,非数组)

## 3. SQL / 迁移

- 见 `07-database-migrations.md`

## 4. 通用

- 一行不超过 100 字符
- 字符串优先用双引号 (Go) / 单引号 (TS) / 反引号 (Shell)
- 提交前运行 `go vet ./...` 与 `tsc --noEmit`

# 智造全链路管控系统 - 开发文档

> 版本: v1.0.0 | 状态: 正式版
> 本文档为开发者提供环境配置、开发规范、开发流程等指导。

---

## 1. 开发环境配置

### 1.1 环境要求

| 工具 | 版本要求 | 说明 |
|------|----------|------|
| Docker Desktop | Latest | 容器运行环境 |
| Go | 1.22+ | 后端主语言 |
| Node.js | 20+ | 前端运行环境 |
| Git | Latest | 版本控制 |
| PostgreSQL | 16 | 数据库（容器） |
| Redis | 7.2 | 缓存（容器） |

### 1.2 快速启动

#### 步骤 1: 克隆代码

```bash
git clone <repository-url>
cd manufacturing-base
```

#### 步骤 2: 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 文件，配置数据库密码等
```

#### 步骤 3: 启动基础设施

```powershell
# Windows
.\scripts\dev.ps1 infra

# Linux/Mac
make dev-infra
```

#### 步骤 4: 数据库迁移

```powershell
# Windows
.\scripts\dev.ps1 migrate

# Linux/Mac
cd backend-go && go run ./cmd/migrate up
```

#### 步骤 5: 启动后端

```powershell
# Windows
.\scripts\dev.ps1 go

# Linux/Mac
cd backend-go && go run ./cmd/server
# 后端地址: http://localhost:8088
```

#### 步骤 6: 启动前端

```powershell
# Windows
.\scripts\dev.ps1 vue

# Linux/Mac
cd frontend-vue && npm install && npm run dev
# 前端地址: http://localhost:3000
```

#### 默认账号

- 用户名: `admin`
- 密码: `admin123`

### 1.3 一键启动

```powershell
.\scripts\dev.ps1 all
```

---

## 2. 项目结构说明

### 2.1 后端 Go 结构

```
backend-go/
├── cmd/
│   ├── server/          # 主服务入口
│   │   └── main.go
│   └── migrate/         # 数据库迁移
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handler/    # HTTP 处理函数
│   │   │   ├── auth.go
│   │   │   ├── purchase.go
│   │   │   ├── production.go
│   │   │   └── ...
│   │   ├── middleware/ # 中间件
│   │   │   ├── auth.go
│   │   │   ├── cors.go
│   │   │   └── rbac.go
│   │   ├── response/   # 响应封装
│   │   │   └── response.go
│   │   └── router/     # 路由配置
│   │       └── router.go
│   ├── domain/        # 领域模型（状态机）
│   │   ├── purchase/
│   │   │   └── state.go
│   │   └── production/
│   │       └── state.go
│   ├── model/         # 数据模型（GORM）
│   │   ├── models.go
│   │   ├── projects.go
│   │   └── ...
│   ├── pkg/          # 公共包
│   │   ├── db/
│   │   ├── jwt/
│   │   ├── query/
│   │   └── cache/
│   └── service/     # 业务逻辑
│       ├── auth/
│       ├── purchase/
│       ├── production/
│       └── ...
├── migrations/      # 数据库迁移文件
├── test/           # 测试文件
└── go.mod
```

### 2.2 前端 Vue 结构

```
frontend-vue/
├── src/
│   ├── api/           # API 调用模块
│   │   ├── request.ts  # 请求封装
│   │   ├── auth.ts
│   │   ├── purchase.ts
│   │   ├── production.ts
│   │   └── ...
│   ├── components/    # 公共组件
│   │   ├── PageLayout.vue
│   │   ├── DataTable.vue
│   │   └── ...
│   ├── composables/   # 组合式函数
│   │   ├── useBreakpoints.ts
│   │   ├── useWorkScope.ts
│   │   └── ...
│   ├── domain/       # 领域模型
│   │   └── project-batch.ts
│   ├── layouts/      # 布局组件
│   │   ├── AppShell.vue
│   │   └── ...
│   ├── router/      # 路由配置
│   │   └── index.ts
│   ├── stores/       # Pinia 状态管理
│   │   ├── auth.ts
│   │   └── workContext.ts
│   ├── styles/      # 样式文件
│   │   └── page.css
│   ├── utils/       # 工具函数
│   ├── views/       # 页面组件
│   │   ├── DashboardView.vue
│   │   ├── project/
│   │   ├── purchase/
│   │   ├── production/
│   │   └── ...
│   ├── App.vue
│   └── main.ts
├── public/
├── package.json
└── vite.config.ts
```

---

## 3. 开发规范

### 3.1 代码风格

#### Go 代码规范

- 遵循 Go 官方 [Effective Go](https://go.dev/doc/effective_go) 规范
- 使用 `gofmt` 格式化代码
- 命名规范：
  - 包名：小写，无下划线
  - 结构体：大写驼峰
  - 变量：小写驼峰
  - 常量：大写下划线

#### Vue/TypeScript 代码规范

- 遵循 Vue 3 组合式 API 规范
- 使用 TypeScript 严格模式
- 命名规范：
  - 组件名：大写驼峰
  - 变量：小写驼峰
  - 常量：大写下划线
  - CSS 类名：kebab-case

### 3.2 API 设计规范

#### RESTful 规范

| 操作 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 列表 | GET | /purchase/orders | 获取订单列表 |
| 详情 | GET | /purchase/orders/{id} | 获取订单详情 |
| 创建 | POST | /purchase/orders | 创建订单 |
| 更新 | PUT | /purchase/orders/{id} | 更新订单 |
| 删除 | DELETE | /purchase/orders/{id} | 删除订单 |
| 操作 | POST | /purchase/orders/{id}/{action} | 执行动作 |

#### 请求参数规范

- 路径参数：用于唯一标识
- 查询参数：用于过滤、分页、排序
- 请求体：用于创建、更新

```json
// 分页参数
{
  "page": 1,
  "page_size": 20
}

// 过滤参数
{
  "status": "draft",
  "search": "keyword"
}
```

### 3.3 数据库规范

#### 命名规范

- 表名：snake_case，复数形式（如 `purchase_orders`）
- 列名：snake_case（如 `order_no`）
- 索引：`idx_{表名}_{列名}`

#### 字段规范

- 所有表必须有 `id`、`created_at`、`updated_at`、`deleted_at`
- 业务表必须有 `created_by`、`updated_by`
- 金额使用 DECIMAL(15,2)
- 数量使用 DECIMAL(12,3)
- 枚举使用 VARCHAR(20)

### 3.4 Git 规范

#### 分支命名

- 主分支：`main`
- 开发分支：`develop`
- 功能分支：`feature/{功能名}`
- 修复分支：`fix/{问题描述}`

#### 提交信息

```
<type>: <subject>

<body>

<footer>
```

类型：
- feat: 新功能
- fix: 修复bug
- docs: 文档
- style: 代码格式
- refactor: 重构
- test: 测试
- chore: 构建/工具

---

## 4. 模块开发指南

### 4.1 后端模块开发

#### 创建新的 Handler

```go
// internal/api/handler/example.go
package handler

type ExampleHandler struct {
    svc *service.ExampleService
}

func NewExampleHandler(svc *service.ExampleService) *ExampleHandler {
    return &ExampleHandler{svc: svc}
}

func (h *ExampleHandler) ListExamples(c *gin.Context) {
    var req ListExamplesRequest
    if err := c.ShouldBindQuery(&req); err != nil {
        response.Error(c, http.StatusBadRequest, err.Error())
        return
    }
    
    examples, err := h.svc.ListExamples(c.Request.Context(), req)
    if err != nil {
        response.Error(c, http.StatusInternalServerError, err.Error())
        return
    }
    
    response.OK(c, examples)
}
```

#### 创建新的 Service

```go
// internal/service/example/service.go
package service

type ExampleService struct {
    db    *gorm.DB
    cache *cache.Cache
}

func NewExampleService(db *gorm.DB, cache *cache.Cache) *ExampleService {
    return &ExampleService{db: db, cache: cache}
}

func (s *ExampleService) ListExamples(ctx context.Context, req ListExamplesRequest) ([]Example, error) {
    var examples []Example
    query := s.db.WithContext(ctx)
    
    if req.Status != "" {
        query = query.Where("status = ?", req.Status)
    }
    
    offset := (req.Page - 1) * req.PageSize
    if err := query.Offset(offset).Limit(req.PageSize).Find(&examples).Error; err != nil {
        return nil, err
    }
    
    return examples, nil
}
```

#### 状态机实现

```go
// internal/domain/example/state.go
package domain

type ExampleStateMachine struct {
    current State
}

func (sm *ExampleStateMachine) CanTransition(action Action) bool {
    transitions := map[State][]State{
        Draft:     {Submitted},
        Submitted: {Approved, Rejected},
        Approved:  {Closed},
        Rejected:  {Draft},
    }
    
    allowed, ok := transitions[sm.current]
    if !ok {
        return false
    }
    
    for _, s := range allowed {
        if s == action.TargetState() {
            return true
        }
    }
    return false
}
```

### 4.2 前端模块开发

#### 创建新的 View

```vue
<!-- src/views/example/ExampleListView.vue -->
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { NDataTable, NButton, useMessage } from 'naive-ui'
import { listExamples, deleteExample } from '@/api/example'
import type { Example } from '@/api/example'

const message = useMessage()
const loading = ref(false)
const data = ref<Example[]>([])

const columns = [
  { title: '名称', key: 'name' },
  { title: '状态', key: 'status' },
  {
    title: '操作',
    key: 'actions',
    render: (row) => [
      h(NButton, { onClick: () => handleDetail(row) }, () => '详情'),
    ]
  }
]

async function load() {
  loading.value = true
  try {
    const res = await listExamples({ page: 1, page_size: 20 })
    data.value = res.data.items
  } catch (e) {
    message.error('加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header">
      <h2>示例列表</h2>
      <NButton type="primary">新建</NButton>
    </header>
    <NDataTable :columns="columns" :data="data" :loading="loading" />
  </div>
</template>
```

#### 创建新的 API 模块

```typescript
// src/api/example.ts
import request from './request'

export interface Example {
  id: string
  name: string
  status: string
}

export function listExamples(params: { page?: number; page_size?: number }) {
  return request.get<unknown, { data: { items: Example[]; total: number } }>('/examples', { params })
}

export function getExample(id: string) {
  return request.get<unknown, { data: Example }>(`/examples/${id}`)
}

export function createExample(data: Partial<Example>) {
  return request.post<unknown, { data: Example }>('/examples', data)
}
```

### 4.3 数据库迁移

#### 创建新迁移

```sql
-- database/migrations/000014_new_feature.up.sql
CREATE TABLE new_feature (
    id CHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL
);

CREATE INDEX idx_new_feature_name ON new_feature(name);
```

#### 回滚迁移

```sql
-- database/migrations/000014_new_feature.down.sql
DROP INDEX idx_new_feature_name ON new_feature;
DROP TABLE new_feature;
```

---

## 5. 测试指南

### 5.1 后端测试

```bash
# 运行单元测试
cd backend-go
go test ./...

# 运行集成测试
go test -tags=integration ./test/integration/...

# 运行特定测试
go test -v ./internal/service/purchase/...
```

### 5.2 前端测试

```bash
cd frontend-vue

# 运行单元测试
npm run test

# 运行 E2E 测试
npm run test:e2e

# 运行覆盖率
npm run test:cov
```

### 5.3 API E2E 测试

```powershell
# 冒烟测试
.\scripts\e2e-chain.ps1

# 完整链路测试
.\scripts\e2e-chain.ps1 -Full
```

---

## 6. 调试指南

### 6.1 后端调试

```bash
# 启用调试模式
export DEBUG=1

# 查看日志
docker compose logs -f backend-go

# 使用 Delve 调试
dlv debug ./cmd/server
```

### 6.2 前端调试

```bash
# 开发模式
npm run dev

# 查看网络请求
# Chrome DevTools -> Network

# Vue DevTools
# Chrome 扩展商店搜索 Vue DevTools
```

### 6.3 数据库调试

```bash
# 连接数据库
psql -h localhost -U admin -d manufacturing

# 查看查询日志
# 编辑 postgresql.conf: log_statement = 'all'
```

---

## 7. 常用命令

### 7.1 Makefile 命令

```bash
# 启动开发环境
make dev

# 运行测试
make test

# 构建
make build

# 清理
make clean
```

### 7.2 Docker 命令

```bash
# 启动所有服务
docker compose -f deploy/docker-compose.dev.yml up -d

# 查看日志
docker compose -f deploy/docker-compose.dev.yml logs -f

# 停止服务
docker compose -f deploy/docker-compose.dev.yml down
```

---

## 8. 常见问题

### 8.1 数据库连接失败

检查：
1. PostgreSQL 容器是否运行
2. .env 中数据库配置是否正确
3. 端口 5432 是否被占用

### 8.2 前端构建失败

解决：
```bash
cd frontend-vue
rm -rf node_modules package-lock.json
npm install
```

### 8.3 后端编译失败

解决：
```bash
cd backend-go
go mod tidy
go build ./...
```

---

*文档版本: v1.0.0 | 最后更新: 2026-06-16*

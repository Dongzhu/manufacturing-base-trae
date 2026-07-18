# 智能制造全链路追踪系统设计方案

## 一、系统总体架构设计

### 1.1 系统架构图

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              前端层 (Web 4.0)                                │
├──────────────┬──────────────┬──────────────┬────────────────────────────────┤
│  Vue 3 SPA   │ React 18 SPA │ Angular 17   │  移动端 H5/小程序              │
│  (Quasar/    │  (Ant Design │  (Material)  │  (Uni-app)                     │
│   Naive UI)  │   Pro)       │              │                                │
└──────┬───────┴──────┬───────┴──────┬───────┴───────┬────────────────────────┘
       │              │              │               │
       └──────────────┼──────────────┼───────────────┘
                      ▼              ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          API 网关层 (Kong/APISIX)                            │
│                   认证/限流/熔断/灰度/日志/监控                               │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
        ┌─────────────┬───────────────┼───────────────┬─────────────┐
        ▼             ▼               ▼               ▼             ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│ Go 服务      │ │ Java 服务    │ │ C++ 服务     │ │ Python 服务  │ │ Node.js 服务│
│ (核心业务)   │ │ (数据中台)   │ │ (高性能计算) │ │ (AI/分析)    │ │ (实时推送)   │
│ Port:8080    │ │ Port:8081    │ │ Port:8082    │ │ Port:8083    │ │ Port:8084    │
└──────┬───────┘ └──────┬───────┘ └──────┬───────┘ └──────┬───────┘ └──────┬───────┘
       │                │                │               │               │
       └────────────────┴────────────────┴───────────────┴───────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          服务网格层 (Istio/Linkerd)                          │
│                         服务发现/负载均衡/链路追踪                           │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
        ┌─────────────┬───────────────┼───────────────┬─────────────┐
        ▼             ▼               ▼               ▼             ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│  PostgreSQL  │ │  TimescaleDB │ │    Redis     │ │   MinIO      │ │ Elasticsearch│
│  (主业务库)  │ │  (时序数据)  │ │  (缓存/锁)   │ │  (文件存储)  │ │  (日志检索)  │
└──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘

                              ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                        消息队列层 (Kafka/Pulsar)                             │
│                      事件驱动/数据同步/异步处理                               │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 技术栈选型

| 层级 | 技术选型 | 说明 |
|------|----------|------|
| 前端 Vue 3 | Vue 3 + TypeScript + Vite + Pinia + Vue Router + Naive UI | Web 4.0 玻璃态设计 |
| 前端 React | React 18 + TypeScript + Vite + Zustand + React Router + Ant Design Pro | 企业级组件库 |
| 前端 Angular | Angular 17 + TypeScript + NgRx + Angular Material | Google 企业标准 |
| 后端 Go | Go 1.21+ + Gin/Fiber + GORM + Wire + Zap | 高性能核心服务 |
| 后端 Java | Java 21 + Spring Boot 3 + Spring Cloud + MyBatis-Plus | 企业级微服务 |
| 后端 C++ | C++20 + Drogon + PostgreSQL libpq + nlohmann/json | 极致性能场景 |
| 后端 Python | Python 3.12 + FastAPI + SQLAlchemy + Celery + Pandas | AI/数据分析 |
| 数据库 | PostgreSQL 16 + TimescaleDB + Citus (分片) | 主从+分片 |
| 缓存 | Redis 7.2 (Cluster + Sentinel) | 多级缓存 |
| 消息队列 | Apache Kafka 3.6 + Pulsar 3.0 | 事件驱动架构 |
| 文件存储 | MinIO + HDFS (冷热分层) | 对象存储 |
| 搜索引擎 | Elasticsearch 8.11 + IK 分词 | 全文检索 |
| 链路追踪 | Jaeger + OpenTelemetry | 分布式追踪 |
| 监控 | Prometheus + Grafana + Loki | 可观测性 |
| API 网关 | Kong 3.6 + APISIX 3.7 | 统一入口 |
| 容器编排 | Kubernetes 1.28 + Helm | 云原生部署 |
| CI/CD | GitLab CI + ArgoCD | 持续交付 |

## 二、核心数据模型设计

### 2.1 领域模型 (DDD)

```sql
-- 采购领域
CREATE TABLE purchase_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_no VARCHAR(50) UNIQUE NOT NULL,
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    order_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status VARCHAR(20) NOT NULL, -- draft, submitted, approved, shipped, received, closed
    total_amount DECIMAL(15,2),
    currency VARCHAR(3) DEFAULT 'CNY',
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE purchase_order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES materials(id),
    quantity DECIMAL(12,3),
    unit_price DECIMAL(15,2),
    amount DECIMAL(15,2),
    expected_date DATE,
    lot_no VARCHAR(50),
    quality_status VARCHAR(20)
);

-- 生产领域
CREATE TABLE production_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_no VARCHAR(50) UNIQUE NOT NULL,
    product_id UUID NOT NULL REFERENCES products(id),
    planned_quantity INTEGER NOT NULL,
    actual_quantity INTEGER,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL, -- planned, released, in_progress, completed, closed
    bom_version VARCHAR(50),
    routing_version VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE production_routings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    routing_no VARCHAR(50) UNIQUE,
    product_id UUID NOT NULL REFERENCES products(id),
    version VARCHAR(20) NOT NULL,
    is_active BOOLEAN DEFAULT false
);

CREATE TABLE routing_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    routing_id UUID NOT NULL REFERENCES production_routings(id),
    operation_seq INTEGER NOT NULL,
    workcenter_id UUID NOT NULL REFERENCES workcenters(id),
    setup_time_minutes INTEGER,
    run_time_per_unit_minutes DECIMAL(10,4),
    wait_time_minutes INTEGER,
    move_time_minutes INTEGER
);

-- 质量管理领域 (支持自定义模板)
CREATE TABLE quality_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_code VARCHAR(50) UNIQUE NOT NULL,
    template_name VARCHAR(100) NOT NULL,
    template_type VARCHAR(20) NOT NULL, -- iqc, ipqc, oqc, test_report
    schema_definition JSONB NOT NULL, -- 自定义字段定义
    layout_config JSONB, -- 布局配置
    style_config JSONB, -- 样式配置
    version INTEGER DEFAULT 1,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE quality_inspections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    inspection_no VARCHAR(50) UNIQUE NOT NULL,
    template_id UUID REFERENCES quality_templates(id),
    source_type VARCHAR(20) NOT NULL, -- purchase, production, warehouse, shipping
    source_id UUID NOT NULL,
    inspector_id UUID REFERENCES users(id),
    inspection_date TIMESTAMPTZ DEFAULT NOW(),
    result VARCHAR(20), -- pass, fail, pending
    defect_count INTEGER DEFAULT 0,
    acceptance_criteria JSONB,
    measurements JSONB, -- 动态测量数据
    attachments JSONB, -- 附件列表
    report_generated BOOLEAN DEFAULT false,
    report_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 仓储领域
CREATE TABLE warehouses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL, -- raw, wip, finished, defective
    location JSONB,
    is_active BOOLEAN DEFAULT true
);

CREATE TABLE inventory_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_no VARCHAR(50) UNIQUE NOT NULL,
    material_id UUID NOT NULL REFERENCES materials(id),
    warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    lot_no VARCHAR(50) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL, -- receipt, issue, transfer, adjustment, return
    quantity DECIMAL(12,3) NOT NULL,
    before_quantity DECIMAL(12,3),
    after_quantity DECIMAL(12,3),
    source_type VARCHAR(30),
    source_id UUID,
    reference_no VARCHAR(50),
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 物流领域
CREATE TABLE shipments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shipment_no VARCHAR(50) UNIQUE NOT NULL,
    order_type VARCHAR(20) NOT NULL, -- sales, transfer, return
    order_id UUID NOT NULL,
    carrier_id UUID REFERENCES carriers(id),
    tracking_no VARCHAR(100),
    shipping_date TIMESTAMPTZ,
    estimated_arrival DATE,
    actual_arrival TIMESTAMPTZ,
    current_status VARCHAR(20), -- created, picked, packed, shipped, in_transit, delivered, exception
    status_updates JSONB,
    delivery_proof_url TEXT,
    signature_image_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 财务领域
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_no VARCHAR(50) UNIQUE NOT NULL,
    invoice_type VARCHAR(20) NOT NULL, -- sales, purchase, credit, debit
    reference_type VARCHAR(20) NOT NULL, -- sales_order, purchase_order
    reference_id UUID NOT NULL,
    customer_id UUID,
    supplier_id UUID,
    issue_date DATE NOT NULL,
    due_date DATE,
    total_amount DECIMAL(15,2) NOT NULL,
    tax_amount DECIMAL(15,2),
    currency VARCHAR(3) DEFAULT 'CNY',
    status VARCHAR(20), -- draft, sent, paid, overdue, cancelled
    payment_date DATE,
    payment_reference VARCHAR(100),
    pdf_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 全链路追溯 (事件溯源)
CREATE TABLE traceability_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID DEFAULT gen_random_uuid(),
    event_type VARCHAR(50) NOT NULL,
    aggregate_type VARCHAR(50) NOT NULL,
    aggregate_id UUID NOT NULL,
    correlation_id UUID, -- 关联追踪ID
    causation_id UUID, -- 原因事件ID
    event_data JSONB NOT NULL,
    metadata JSONB,
    user_id UUID,
    occurred_at TIMESTAMPTZ DEFAULT NOW(),
    source_ip INET,
    user_agent TEXT
);

CREATE INDEX idx_trace_aggregate ON traceability_events(aggregate_type, aggregate_id);
CREATE INDEX idx_trace_correlation ON traceability_events(correlation_id);
CREATE INDEX idx_trace_occurred ON traceability_events(occurred_at DESC);

-- 自定义模板存储
CREATE TABLE custom_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_code VARCHAR(50) UNIQUE NOT NULL,
    template_name VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL, -- purchase_order, production_report, quality_report, invoice, shipping_label
    template_type VARCHAR(20) NOT NULL, -- html, pdf, excel, word
    content TEXT NOT NULL, -- 模板内容 (HTML/模板语法)
    css_style TEXT,
    script_content TEXT, -- JavaScript/脚本
    data_mapping JSONB, -- 数据字段映射
    preview_image TEXT,
    is_default BOOLEAN DEFAULT false,
    version INTEGER DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 数据导入导出记录
CREATE TABLE data_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_type VARCHAR(10) NOT NULL, -- import, export
    entity_type VARCHAR(50) NOT NULL,
    template_id UUID REFERENCES custom_templates(id),
    file_name VARCHAR(255),
    file_url TEXT,
    record_count INTEGER,
    status VARCHAR(20), -- pending, processing, completed, failed
    error_log TEXT,
    created_by UUID,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

## 三、业务工作流设计

### 3.1 核心工作流 BPMN

```
采购流程:
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│ 创建采购单 │───▶│ 审批流程 │───▶│ 发送订单 │───▶│ 供应商   │───▶│ 入库质检 │
└──────────┘    └──────────┘    └──────────┘    │ 发货确认 │    └──────────┘
                                                 └──────────┘

生产流程:      ┌──────────┐
               │ 生产工单  │
               └────┬─────┘
                    ▼
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│ 领料出库 │───▶│ 工序加工 │───▶│ 过程检验 │───▶│ 完工入库 │───▶│ 最终检验 │
└──────────┘    │ (多工序) │    │ (IPQC)   │    └──────────┘    │ (OQC)    │
                └──────────┘    └──────────┘                   └──────────┘

全链路追踪:     批次/Lot号贯穿全流程
采购批次 ──▶ 入库批次 ──▶ 生产批次 ──▶ 成品批次 ──▶ 发货批次
    │            │            │            │            │
    └────────────┴────────────┴────────────┴────────────┘
                        追溯图谱
```

### 3.2 状态机设计

```go
// 订单状态机
type OrderStateMachine struct {
    transitions map[string][]string
}

func (sm *OrderStateMachine) Init() {
    sm.transitions = map[string][]string{
        "draft":      {"submitted", "cancelled"},
        "submitted":  {"approved", "rejected"},
        "approved":   {"released", "cancelled"},
        "released":   {"in_production", "hold"},
        "in_production": {"quality_check", "paused"},
        "quality_check": {"completed", "rework", "rejected"},
        "completed":  {"shipped", "warehouse"},
        "shipped":    {"delivered", "returned"},
        "delivered":  {"invoiced", "closed"},
        "invoiced":   {"paid", "overdue"},
        "paid":       {"closed"},
    }
}
```

## 四、前后端分离实现

### 4.1 Vue 3 前端实现

**项目结构:**
```
manufacturing-vue/
├── src/
│   ├── api/                 # API 接口层
│   │   ├── modules/
│   │   │   ├── purchase.ts
│   │   │   ├── production.ts
│   │   │   ├── quality.ts
│   │   │   ├── warehouse.ts
│   │   │   └── logistics.ts
│   │   └── request.ts       # Axios 封装
│   ├── assets/              # 静态资源
│   ├── components/          # 公共组件
│   │   ├── TraceViewer/     # 追溯图谱组件
│   │   ├── TemplateEditor/  # 模板编辑器
│   │   ├── DataGrid/        # 智能表格
│   │   └── Dashboard/       # 仪表盘
│   ├── composables/         # 组合式函数
│   │   ├── useRealtime.ts   # WebSocket 实时数据
│   │   ├── useTraceability.ts
│   │   └── useExport.ts
│   ├── layouts/             # 布局组件
│   │   └── MainLayout.vue   # Web 4.0 玻璃态布局
│   ├── router/              # 路由配置
│   ├── stores/              # Pinia 状态管理
│   │   ├── auth.ts
│   │   ├── app.ts
│   │   └── notification.ts
│   ├── styles/              # 全局样式
│   │   └── web4.0.scss      # Web 4.0 设计系统
│   ├── types/               # TypeScript 类型定义
│   ├── utils/               # 工具函数
│   └── views/               # 页面视图
│       ├── dashboard/
│       ├── purchase/
│       ├── production/
│       ├── quality/
│       ├── warehouse/
│       ├── logistics/
│       ├── finance/
│       └── traceability/
├── index.html
├── package.json
├── vite.config.ts
└── tsconfig.json
```

**核心代码示例 - Vue 3:**

```typescript
// src/api/request.ts
import axios from 'axios';
import { ElMessage } from 'element-plus';
import { useAuthStore } from '@/stores/auth';

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: 30000,
});

request.interceptors.request.use((config) => {
  const authStore = useAuthStore();
  if (authStore.token) {
    config.headers.Authorization = `Bearer ${authStore.token}`;
  }
  // 添加追踪ID
  config.headers['X-Trace-Id'] = crypto.randomUUID();
  return config;
});

request.interceptors.response.use(
  (response) => response.data,
  (error) => {
    ElMessage.error(error.response?.data?.message || '请求失败');
    return Promise.reject(error);
  }
);

// src/views/traceability/TraceGraph.vue
<script setup lang="ts">
import { ref, onMounted, watch } from 'vue';
import * as echarts from 'echarts';
import { getTraceabilityGraph } from '@/api/traceability';

const props = defineProps<{
  lotNo: string;
  depth?: number;
}>();

const chartRef = ref<HTMLElement>();
let chart: echarts.ECharts;

const loadGraph = async () => {
  const data = await getTraceabilityGraph(props.lotNo, props.depth || 3);
  
  const option = {
    title: { text: `追溯图谱 - ${props.lotNo}` },
    tooltip: { trigger: 'item', formatter: '{b}' },
    series: [{
      type: 'graph',
      layout: 'force',
      symbolSize: 50,
      roam: true,
      label: { show: true, position: 'right' },
      edgeSymbol: ['none', 'arrow'],
      edgeLabel: { show: true, formatter: '{c}' },
      data: data.nodes.map(node => ({
        name: node.name,
        category: node.type,
        symbol: getSymbolByType(node.type),
        itemStyle: { color: getColorByType(node.type) }
      })),
      links: data.links,
      categories: [
        { name: '采购批次', itemStyle: { color: '#5470c6' } },
        { name: '生产批次', itemStyle: { color: '#fac858' } },
        { name: '成品批次', itemStyle: { color: '#ee6666' } },
        { name: '质检记录', itemStyle: { color: '#73c0de' } }
      ],
      force: { repulsion: 500, edgeLength: 150, layoutAnimation: true },
      lineStyle: { color: 'source', curveness: 0.3, type: 'solid' }
    }]
  };
  
  chart.setOption(option);
};

onMounted(() => {
  chart = echarts.init(chartRef.value);
  loadGraph();
});

watch(() => props.lotNo, loadGraph);
</script>

<template>
  <div ref="chartRef" class="trace-graph" style="height: 600px; width: 100%"></div>
</template>

<!-- Web 4.0 玻璃态样式 -->
<style lang="scss">
.web4-glass {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(12px);
  border-radius: 24px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  
  &:hover {
    background: rgba(255, 255, 255, 0.15);
    border-color: rgba(255, 255, 255, 0.3);
    transition: all 0.3s ease;
  }
}

@keyframes gradient-shift {
  0% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}

.web4-gradient-bg {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #f093fb 100%);
  background-size: 200% 200%;
  animation: gradient-shift 10s ease infinite;
}
</style>
```

### 4.2 React 18 前端实现

```tsx
// src/App.tsx
import React, { Suspense } from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { ConfigProvider, Spin } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RecoilRoot } from 'recoil';

const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 60 * 1000, retry: 3 } }
});

const Dashboard = React.lazy(() => import('./pages/Dashboard'));
const TraceabilityPage = React.lazy(() => import('./pages/Traceability'));

function App() {
  return (
    <RecoilRoot>
      <QueryClientProvider client={queryClient}>
        <ConfigProvider locale={zhCN} theme={{
          token: {
            colorPrimary: '#667eea',
            borderRadius: 12,
            motion: true,
          },
          components: {
            Table: { headerBg: 'rgba(102, 126, 234, 0.05)' }
          }
        }}>
          <BrowserRouter>
            <Suspense fallback={<Spin size="large" className="global-spinner" />}>
              <Routes>
                <Route path="/" element={<Dashboard />} />
                <Route path="/traceability/:lotNo" element={<TraceabilityPage />} />
              </Routes>
            </Suspense>
          </BrowserRouter>
        </ConfigProvider>
      </QueryClientProvider>
    </RecoilRoot>
  );
}

// src/hooks/useRealtime.ts
import { useEffect, useRef, useState } from 'react';
import { io, Socket } from 'socket.io-client';

export function useRealtime<T>(event: string, initialData: T) {
  const [data, setData] = useState<T>(initialData);
  const socketRef = useRef<Socket>();

  useEffect(() => {
    socketRef.current = io(import.meta.env.VITE_WS_URL, {
      transports: ['websocket'],
      reconnection: true,
    });

    socketRef.current.on(event, (payload: T) => {
      setData(payload);
    });

    return () => {
      socketRef.current?.disconnect();
    };
  }, [event]);

  return { data, setData };
}
```

### 4.3 Go 后端完整实现

```go
// cmd/server/main.go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "go.uber.org/zap"
)

func main() {
    // 初始化日志
    logger, _ := zap.NewProduction()
    defer logger.Sync()
    
    // 数据库连接
    dsn := os.Getenv("DB_DSN")
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        PrepareStmt: true,
        Logger:      gormLogger.New(logger),
    })
    if err != nil {
        logger.Fatal("Failed to connect database", zap.Error(err))
    }
    
    // Redis 连接
    rdb := redis.NewClient(&redis.Options{
        Addr: os.Getenv("REDIS_ADDR"),
        DB:   0,
    })
    
    // 初始化服务
    purchaseService := service.NewPurchaseService(db, rdb, logger)
    productionService := service.NewProductionService(db, rdb, logger)
    qualityService := service.NewQualityService(db, rdb, logger)
    warehouseService := service.NewWarehouseService(db, rdb, logger)
    logisticsService := service.NewLogisticsService(db, rdb, logger)
    traceabilityService := service.NewTraceabilityService(db, logger)
    
    // 设置路由
    router := setupRouter(purchaseService, productionService, qualityService, 
                         warehouseService, logisticsService, traceabilityService)
    
    // 启动服务器
    srv := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }
    
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("Failed to start server", zap.Error(err))
        }
    }()
    
    // 优雅关闭
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    if err := srv.Shutdown(ctx); err != nil {
        logger.Error("Server forced shutdown", zap.Error(err))
    }
}

// internal/service/purchase.go
package service

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    
    "manufacturing/internal/model"
    "manufacturing/internal/repository"
)

type PurchaseService struct {
    db          *gorm.DB
    rdb         *redis.Client
    logger      *zap.Logger
    repo        *repository.PurchaseRepository
    eventBus    *EventBus
}

func NewPurchaseService(db *gorm.DB, rdb *redis.Client, logger *zap.Logger) *PurchaseService {
    return &PurchaseService{
        db:       db,
        rdb:      rdb,
        logger:   logger,
        repo:     repository.NewPurchaseRepository(db),
        eventBus: NewEventBus(),
    }
}

// 创建采购订单 (支持事务和事件溯源)
func (s *PurchaseService) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*model.PurchaseOrder, error) {
    // 参数校验
    if err := s.validateOrder(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    // 生成订单号
    orderNo := s.generateOrderNo()
    
    order := &model.PurchaseOrder{
        ID:          uuid.New(),
        OrderNo:     orderNo,
        SupplierID:  req.SupplierID,
        OrderDate:   time.Now(),
        Status:      "draft",
        TotalAmount: req.TotalAmount,
        CreatedBy:   req.UserID,
    }
    
    // 事务处理
    err := s.db.Transaction(func(tx *gorm.DB) error {
        // 保存订单
        if err := s.repo.CreateWithTx(tx, order); err != nil {
            return err
        }
        
        // 保存订单明细
        for _, item := range req.Items {
            orderItem := &model.PurchaseOrderItem{
                ID:       uuid.New(),
                OrderID:  order.ID,
                MaterialID: item.MaterialID,
                Quantity: item.Quantity,
                UnitPrice: item.UnitPrice,
                Amount:   item.Quantity * item.UnitPrice,
            }
            if err := tx.Create(orderItem).Error; err != nil {
                return err
            }
        }
        
        // 记录事件溯源
        event := &model.TraceabilityEvent{
            EventID:       uuid.New(),
            EventType:     "PURCHASE_ORDER_CREATED",
            AggregateType: "purchase_order",
            AggregateID:   order.ID,
            CorrelationID: req.CorrelationID,
            EventData:     s.marshalEvent(order),
            Metadata:      map[string]interface{}{"user_id": req.UserID, "ip": req.IP},
            OccurredAt:    time.Now(),
        }
        return tx.Create(event).Error
    })
    
    if err != nil {
        s.logger.Error("Failed to create purchase order", zap.Error(err))
        return nil, err
    }
    
    // 清除相关缓存
    s.invalidateCache(ctx, "purchase_orders")
    
    // 发布事件
    s.eventBus.Publish("purchase.order.created", order)
    
    return order, nil
}

// 智能订单状态跟踪 (支持 WebSocket 推送)
func (s *PurchaseService) TrackOrder(ctx context.Context, orderID uuid.UUID) (*OrderTracking, error) {
    // 先查缓存
    cacheKey := fmt.Sprintf("order:tracking:%s", orderID)
    cached, err := s.rdb.Get(ctx, cacheKey).Result()
    if err == nil {
        var tracking OrderTracking
        json.Unmarshal([]byte(cached), &tracking)
        return &tracking, nil
    }
    
    // 查询订单及关联数据
    order, err := s.repo.GetByIDWithDetails(orderID)
    if err != nil {
        return nil, err
    }
    
    tracking := &OrderTracking{
        OrderNo:     order.OrderNo,
        Status:      order.Status,
        CurrentStep: s.getCurrentStep(order.Status),
        Timeline:    s.buildTimeline(order),
        NextSteps:   s.getAvailableNextSteps(order.Status),
    }
    
    // 缓存 5 分钟
    data, _ := json.Marshal(tracking)
    s.rdb.Set(ctx, cacheKey, data, 5*time.Minute)
    
    return tracking, nil
}

// 批量导入 (支持自定义模板)
func (s *PurchaseService) ImportOrders(ctx context.Context, req *ImportRequest) (*ImportResult, error) {
    // 解析模板
    template, err := s.getTemplate(req.TemplateID)
    if err != nil {
        return nil, err
    }
    
    // 解析导入数据
    parser := NewDataParser(template.SchemaDefinition)
    records, err := parser.Parse(req.FileData)
    if err != nil {
        return nil, err
    }
    
    result := &ImportResult{
        Total:     len(records),
        Success:   0,
        Failures:  []ImportError{},
    }
    
    for i, record := range records {
        if err := s.validateAndCreateFromRecord(record); err != nil {
            result.Failures = append(result.Failures, ImportError{
                Row:     i + 1,
                Message: err.Error(),
            })
        } else {
            result.Success++
        }
    }
    
    // 记录导入操作
    s.recordDataOperation(ctx, "import", "purchase_order", req.TemplateID, result)
    
    return result, nil
}

// 动态导出 (支持自定义格式)
func (s *PurchaseService) ExportOrders(ctx context.Context, req *ExportRequest) ([]byte, string, error) {
    // 查询数据
    orders, err := s.repo.Query(req.Filters)
    if err != nil {
        return nil, "", err
    }
    
    // 获取导出模板
    template, err := s.getTemplate(req.TemplateID)
    if err != nil {
        return nil, "", err
    }
    
    // 根据模板类型生成导出文件
    exporter := NewDataExporter(template)
    switch template.TemplateType {
    case "excel":
        return exporter.ToExcel(orders)
    case "pdf":
        return exporter.ToPDF(orders)
    case "csv":
        return exporter.ToCSV(orders)
    default:
        return exporter.ToJSON(orders)
    }
}

// 全链路追溯
func (s *PurchaseService) GetTraceability(ctx context.Context, orderID uuid.UUID) (*TraceabilityGraph, error) {
    var events []model.TraceabilityEvent
    if err := s.db.Where("aggregate_type = ? AND aggregate_id = ?", "purchase_order", orderID).
        Order("occurred_at ASC").
        Find(&events).Error; err != nil {
        return nil, err
    }
    
    // 构建关联关系
    graph := &TraceabilityGraph{
        Nodes: []GraphNode{},
        Edges: []GraphEdge{},
    }
    
    for _, event := range events {
        graph.Nodes = append(graph.Nodes, GraphNode{
            ID:        event.EventID.String(),
            Type:      event.EventType,
            Timestamp: event.OccurredAt,
            Data:      event.EventData,
        })
    }
    
    // 查询关联的其他领域实体
    s.enrichWithRelatedEntities(graph, orderID)
    
    return graph, nil
}

// internal/middleware/traceability.go
func TraceabilityMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 生成或获取追踪ID
        traceID := c.GetHeader("X-Trace-Id")
        if traceID == "" {
            traceID = uuid.New().String()
        }
        
        // 生成 Span ID
        spanID := uuid.New().String()[:16]
        
        // 设置上下文
        ctx := context.WithValue(c.Request.Context(), "trace_id", traceID)
        ctx = context.WithValue(ctx, "span_id", spanID)
        c.Request = c.Request.WithContext(ctx)
        
        // 设置响应头
        c.Header("X-Trace-Id", traceID)
        
        // 记录请求日志
        logger := zap.L().With(
            zap.String("trace_id", traceID),
            zap.String("span_id", spanID),
            zap.String("method", c.Request.Method),
            zap.String("path", c.Request.URL.Path),
            zap.String("ip", c.ClientIP()),
        )
        logger.Info("Request started")
        
        start := time.Now()
        c.Next()
        
        logger.Info("Request completed",
            zap.Int("status", c.Writer.Status()),
            zap.Duration("duration", time.Since(start)),
        )
    }
}
```

### 4.4 Java Spring Boot 后端实现

```java
// ManufacturingApplication.java
package com.manufacturing;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.cloud.openfeign.EnableFeignClients;
import org.springframework.scheduling.annotation.EnableAsync;
import org.springframework.transaction.annotation.EnableTransactionManagement;

@SpringBootApplication
@EnableFeignClients
@EnableAsync
@EnableTransactionManagement
public class ManufacturingApplication {
    public static void main(String[] args) {
        SpringApplication.run(ManufacturingApplication.class, args);
    }
}

// PurchaseOrderController.java
@RestController
@RequestMapping("/api/v1/purchase")
@Slf4j
@Tag(name = "采购管理")
public class PurchaseOrderController {
    
    @Autowired
    private PurchaseOrderService purchaseService;
    
    @PostMapping("/orders")
    @Operation(summary = "创建采购订单")
    public ResponseEntity<ApiResponse<PurchaseOrderDTO>> createOrder(
            @Valid @RequestBody CreateOrderRequest request,
            @RequestHeader(value = "X-Trace-Id", required = false) String traceId) {
        
        TraceContext.setTraceId(traceId);
        try {
            PurchaseOrderDTO order = purchaseService.createOrder(request);
            return ResponseEntity.ok(ApiResponse.success(order));
        } finally {
            TraceContext.clear();
        }
    }
    
    @GetMapping("/traceability/{orderId}")
    @Operation(summary = "全链路追溯")
    public ResponseEntity<ApiResponse<TraceabilityGraphDTO>> getTraceability(
            @PathVariable UUID orderId) {
        return ResponseEntity.ok(ApiResponse.success(purchaseService.getTraceability(orderId)));
    }
    
    @PostMapping("/export")
    @Operation(summary = "导出数据")
    public ResponseEntity<Resource> exportOrders(
            @RequestBody ExportRequest request,
            HttpServletResponse response) throws IOException {
        
        byte[] data = purchaseService.exportOrders(request);
        
        ByteArrayResource resource = new ByteArrayResource(data);
        return ResponseEntity.ok()
                .header(HttpHeaders.CONTENT_DISPOSITION, 
                       "attachment; filename=orders." + request.getFormat())
                .contentType(MediaType.APPLICATION_OCTET_STREAM)
                .body(resource);
    }
}

// PurchaseOrderService.java
@Service
@Slf4j
@Transactional
public class PurchaseOrderService {
    
    @Autowired
    private PurchaseOrderRepository orderRepository;
    
    @Autowired
    private TraceabilityEventRepository eventRepository;
    
    @Autowired
    private RedisTemplate<String, Object> redisTemplate;
    
    @Autowired
    private ApplicationEventPublisher eventPublisher;
    
    @Autowired
    private TemplateEngine templateEngine;
    
    public PurchaseOrderDTO createOrder(CreateOrderRequest request) {
        // 生成订单号
        String orderNo = generateOrderNo();
        
        PurchaseOrder order = new PurchaseOrder();
        order.setId(UUID.randomUUID());
        order.setOrderNo(orderNo);
        order.setSupplierId(request.getSupplierId());
        order.setStatus(OrderStatus.DRAFT);
        order.setTotalAmount(request.getTotalAmount());
        
        // 保存订单
        PurchaseOrder saved = orderRepository.save(order);
        
        // 记录事件溯源
        TraceabilityEvent event = TraceabilityEvent.builder()
                .eventId(UUID.randomUUID())
                .eventType("PURCHASE_ORDER_CREATED")
                .aggregateType("purchase_order")
                .aggregateId(saved.getId())
                .eventData(JSON.toJSONString(saved))
                .occurredAt(LocalDateTime.now())
                .build();
        eventRepository.save(event);
        
        // 发布领域事件
        eventPublisher.publishEvent(new OrderCreatedEvent(saved));
        
        // 异步生成PDF报告
        CompletableFuture.runAsync(() -> generatePDFReport(saved));
        
        return convertToDTO(saved);
    }
    
    @Cacheable(value = "order:tracking", key = "#orderId")
    public OrderTrackingDTO trackOrder(UUID orderId) {
        PurchaseOrder order = orderRepository.findByIdWithDetails(orderId)
                .orElseThrow(() -> new NotFoundException("订单不存在"));
        
        List<TraceabilityEvent> events = eventRepository.findByAggregateId(orderId);
        
        return OrderTrackingDTO.builder()
                .orderNo(order.getOrderNo())
                .status(order.getStatus())
                .timeline(buildTimeline(events))
                .build();
    }
    
    @CacheEvict(value = {"order:tracking", "purchase:list"}, key = "#orderId")
    public void updateOrderStatus(UUID orderId, OrderStatus newStatus) {
        PurchaseOrder order = orderRepository.findById(orderId).orElseThrow();
        order.setStatus(newStatus);
        orderRepository.save(order);
    }
}
```

### 4.5 Python FastAPI 后端实现

```python
# main.py
from fastapi import FastAPI, File, UploadFile, Depends, HTTPException, BackgroundTasks
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import StreamingResponse, FileResponse
from sqlalchemy.ext.asyncio import AsyncSession
from contextlib import asynccontextmanager
import asyncio
import pandas as pd
import aioredis
from typing import Optional

from app.api import purchase, production, quality, warehouse, logistics
from app.core.database import engine, get_db, init_db
from app.core.config import settings
from app.services.ai_analyzer import AIAnalyzer

@asynccontextmanager
async def lifespan(app: FastAPI):
    # 启动时初始化
    await init_db()
    app.state.redis = await aioredis.from_url(settings.REDIS_URL)
    app.state.ai_analyzer = AIAnalyzer()
    yield
    # 关闭时清理
    await app.state.redis.close()
    await engine.dispose()

app = FastAPI(
    title="智能制造系统 API",
    version="2.0.0",
    lifespan=lifespan,
    docs_url="/api/docs",
    redoc_url="/api/redoc"
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# 注册路由
app.include_router(purchase.router, prefix="/api/v1/purchase", tags=["采购"])
app.include_router(production.router, prefix="/api/v1/production", tags=["生产"])
app.include_router(quality.router, prefix="/api/v1/quality", tags=["质量"])
app.include_router(warehouse.router, prefix="/api/v1/warehouse", tags=["仓储"])
app.include_router(logistics.router, prefix="/api/v1/logistics", tags=["物流"])

# quality.py - 质量检验模块
from fastapi import APIRouter, Depends, HTTPException, BackgroundTasks
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy import select, and_
from typing import List, Dict, Any
import json
import pandas as pd
from datetime import datetime

router = APIRouter()

class QualityService:
    def __init__(self, db: AsyncSession, redis, ai_analyzer):
        self.db = db
        self.redis = redis
        self.ai_analyzer = ai_analyzer
    
    async def create_inspection(self, data: Dict[str, Any]) -> Dict:
        """创建质检记录"""
        inspection_no = f"IQC{datetime.now().strftime('%Y%m%d%H%M%S')}"
        
        # 根据模板验证数据
        template = await self.get_template(data['template_id'])
        validator = DataValidator(template['schema_definition'])
        
        if not validator.validate(data['measurements']):
            raise ValueError("数据验证失败")
        
        # 保存质检记录
        inspection = {
            'id': str(uuid.uuid4()),
            'inspection_no': inspection_no,
            'template_id': data['template_id'],
            'source_type': data['source_type'],
            'source_id': data['source_id'],
            'inspector_id': data['inspector_id'],
            'inspection_date': datetime.now(),
            'measurements': data['measurements'],
            'result': 'pass' if validator.is_pass(data['measurements']) else 'fail'
        }
        
        # 入库
        await self.db.execute(
            insert(QualityInspection).values(**inspection)
        )
        await self.db.commit()
        
        # 自动生成质检报告
        if data.get('auto_generate_report'):
            await self.generate_report(inspection)
        
        # AI 异常检测
        if inspection['result'] == 'fail':
            await self.ai_analyzer.analyze_defect(inspection)
        
        return inspection
    
    async def generate_report(self, inspection: Dict) -> str:
        """自动生成质检报告"""
        template = await self.get_template(inspection['template_id'])
        
        # 渲染 HTML 报告
        html_content = await self.render_report(template, inspection)
        
        # 转换为 PDF
        pdf_bytes = await html_to_pdf(html_content)
        
        # 上传到 MinIO
        report_url = await upload_to_minio(
            f"reports/{inspection['inspection_no']}.pdf",
            pdf_bytes
        )
        
        # 更新记录
        await self.db.execute(
            update(QualityInspection)
            .where(QualityInspection.id == inspection['id'])
            .values(report_generated=True, report_url=report_url)
        )
        await self.db.commit()
        
        return report_url
    
    async def batch_import(self, file: UploadFile, template_id: str) -> Dict:
        """批量导入质检数据"""
        df = await self.read_excel(file)
        
        template = await self.get_template(template_id)
        mapper = FieldMapper(template['data_mapping'])
        
        results = {'success': 0, 'failed': 0, 'errors': []}
        
        for idx, row in df.iterrows():
            try:
                mapped_data = mapper.map(row.to_dict())
                await self.create_inspection(mapped_data)
                results['success'] += 1
            except Exception as e:
                results['failed'] += 1
                results['errors'].append({'row': idx + 1, 'error': str(e)})
        
        return results

@router.post("/inspections")
async def create_inspection(
    data: Dict[str, Any],
    db: AsyncSession = Depends(get_db),
    request: Request
):
    service = QualityService(db, request.app.state.redis, request.app.state.ai_analyzer)
    result = await service.create_inspection(data)
    return {"code": 200, "data": result}

@router.post("/inspections/import")
async def batch_import(
    file: UploadFile = File(...),
    template_id: str = None,
    background_tasks: BackgroundTasks = None,
    db: AsyncSession = Depends(get_db)
):
    """批量导入质检数据"""
    service = QualityService(db, None, None)
    
    # 后台处理大数据量导入
    if background_tasks:
        background_tasks.add_task(service.batch_import, file, template_id)
        return {"code": 202, "message": "导入任务已提交"}
    
    result = await service.batch_import(file, template_id)
    return {"code": 200, "data": result}
```

## 五、自定义模板引擎实现

```go
// internal/template/engine.go
package template

import (
    "bytes"
    "encoding/json"
    "fmt"
    "html/template"
    "strings"
    "text/template"
    
    "github.com/PuerkitoBio/goquery"
    "github.com/chromedp/chromedp"
    "github.com/xuri/excelize/v2"
    "gopkg.in/gomail.v2"
)

type TemplateEngine struct {
    templateRepo *TemplateRepository
    chromCtx     context.Context
}

// 动态模板渲染
func (e *TemplateEngine) Render(data map[string]interface{}, templateDef *CustomTemplate) ([]byte, error) {
    switch templateDef.TemplateType {
    case "html":
        return e.renderHTML(data, templateDef)
    case "pdf":
        return e.renderPDF(data, templateDef)
    case "excel":
        return e.renderExcel(data, templateDef)
    case "word":
        return e.renderWord(data, templateDef)
    default:
        return nil, fmt.Errorf("unsupported template type: %s", templateDef.TemplateType)
    }
}

func (e *TemplateEngine) renderHTML(data map[string]interface{}, tpl *CustomTemplate) ([]byte, error) {
    // 支持 Go template + JavaScript 表达式
    tmpl, err := template.New(tpl.TemplateCode).
        Funcs(template.FuncMap{
            "formatDate":   formatDate,
            "formatNumber": formatNumber,
            "currency":     formatCurrency,
            "sum":          sum,
            "avg":          avg,
            "groupBy":      groupBy,
            "toJSON":       toJSON,
        }).
        Parse(tpl.Content)
    
    if err != nil {
        return nil, err
    }
    
    // 执行数据绑定
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        return nil, err
    }
    
    // 应用样式
    styledHTML := e.applyStyles(buf.String(), tpl.CSSStyle)
    
    // 执行嵌入式脚本
    if tpl.ScriptContent != "" {
        styledHTML = e.executeScripts(styledHTML, data, tpl.ScriptContent)
    }
    
    return []byte(styledHTML), nil
}

func (e *TemplateEngine) renderPDF(data map[string]interface{}, tpl *CustomTemplate) ([]byte, error) {
    // 先渲染 HTML
    html, err := e.renderHTML(data, tpl)
    if err != nil {
        return nil, err
    }
    
    // 使用 chromedp 转换为 PDF
    ctx, cancel := chromedp.NewContext(e.chromCtx)
    defer cancel()
    
    var pdfBuf []byte
    err = chromedp.Run(ctx,
        chromedp.Navigate("data:text/html,"+string(html)),
        chromedp.ActionFunc(func(ctx context.Context) error {
            // 等待页面渲染完成
            return nil
        }),
        chromedp.PrintToPDF(&pdfBuf, chromedp.PrintToPDFWithLandscape(false)),
    )
    
    return pdfBuf, err
}

func (e *TemplateEngine) renderExcel(data map[string]interface{}, tpl *CustomTemplate) ([]byte, error) {
    f := excelize.NewFile()
    
    // 解析模板中的工作表定义
    worksheets := e.parseWorksheets(tpl.Content)
    
    for _, ws := range worksheets {
        sheet := f.NewSheet(ws.Name)
        
        // 设置表头
        for col, header := range ws.Headers {
            cell := fmt.Sprintf("%s1", excelize.ColumnNumberToName(col+1))
            f.SetCellValue(ws.Name, cell, header)
            f.SetCellStyle(ws.Name, cell, cell, ws.HeaderStyle)
        }
        
        // 填充数据
        dataRows := e.extractData(data, ws.DataPath)
        for rowIdx, rowData := range dataRows {
            for colIdx, field := range ws.Columns {
                cell := fmt.Sprintf("%s%d", 
                    excelize.ColumnNumberToName(colIdx+1), 
                    rowIdx+2)
                value := e.getFieldValue(rowData, field)
                f.SetCellValue(ws.Name, cell, value)
                
                // 应用条件格式
                if condition := ws.GetCondition(colIdx); condition != nil {
                    if condition.Matches(value) {
                        f.SetCellStyle(ws.Name, cell, cell, condition.Style)
                    }
                }
            }
        }
        
        // 应用汇总公式
        if ws.HasTotals {
            totalRow := len(dataRows) + 2
            for colIdx, field := range ws.Columns {
                if field.Aggregate == "sum" {
                    cell := fmt.Sprintf("%s%d", 
                        excelize.ColumnNumberToName(colIdx+1), 
                        totalRow)
                    startCell := fmt.Sprintf("%s2", excelize.ColumnNumberToName(colIdx+1))
                    endCell := fmt.Sprintf("%s%d", 
                        excelize.ColumnNumberToName(colIdx+1), 
                        len(dataRows)+1)
                    formula := fmt.Sprintf("SUM(%s:%s)", startCell, endCell)
                    f.SetCellFormula(ws.Name, cell, formula)
                }
            }
        }
        
        f.SetActiveSheet(sheet)
    }
    
    var buf bytes.Buffer
    if err := f.Write(&buf); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}
```

## 六、AI 辅助开发提示词

### 6.1 Cursor IDE 完整提示词

```markdown
# Cursor AI 开发提示词 - 智能制造系统全栈开发

## 项目概述
开发一个企业级智能制造全链路追踪系统，采用微服务架构，支持采购、生产、质量、仓储、物流、财务全流程管理。

## 技术栈要求
- 前端: Vue 3 + TypeScript + Vite + Pinia + Naive UI (Web 4.0 设计)
- 后端: Go 1.21 + Gin + GORM + PostgreSQL + Redis
- 部署: Docker + Kubernetes

## 完整开发指令集

### 第一阶段: 项目初始化 (提示词 1)
```
请帮我创建一个完整的智能制造系统项目结构，包含以下模块:
1. 前端 Vue 3 项目 (使用 create-vue 脚手架)
2. 后端 Go 项目 (使用 go mod init)
3. Docker 配置文件
4. docker-compose.yml (包含 PostgreSQL, Redis, MinIO, Kafka)
5. Makefile (包含常用命令)
6. .gitignore 文件

要求:
- 前后端分离架构
- 支持热重载开发环境
- 包含完整的目录结构说明
- 每个模块独立可运行
```

### 第二阶段: 数据库设计与迁移 (提示词 2)
```
请生成完整的数据库迁移文件，包含以下表结构:
1. users, roles, permissions (RBAC权限)
2. suppliers, materials, products (基础数据)
3. purchase_orders, purchase_order_items (采购)
4. production_orders, routings, operations (生产)
5. quality_templates, quality_inspections (质量)
6. warehouses, inventory_transactions (仓储)
7. shipments, carriers (物流)
8. invoices, payments (财务)
9. traceability_events (事件溯源)
10. custom_templates, data_operations (自定义模板)

要求:
- 使用 PostgreSQL 16，支持 JSONB
- 包含索引优化建议
- 使用 TimescaleDB 处理时序数据
- 支持软删除和审计字段
- 生成 Go GORM Model 文件
- 生成 Python SQLAlchemy Model 文件
- 生成 Java JPA Entity 文件
```

### 第三阶段: 后端核心服务开发 (提示词 3)
```
请开发 Go 后端核心服务，实现以下功能:

1. 采购模块:
   - 创建/查询/更新/删除采购订单
   - 订单审批流程 (状态机)
   - 供应商管理
   - 采购订单导出 (PDF/Excel)
   - 批量导入采购订单

2. 生产模块:
   - 生产工单管理
   - BOM 和工艺路线管理
   - 生产排程 (APS 算法)
   - 工序报工
   - 生产进度跟踪

3. 质量模块:
   - 动态质检模板 (JSON Schema)
   - IQC/IPQC/OQC 检验
   - 质检报告自动生成
   - SPC 统计分析
   - 不合格品处理流程

4. 仓储模块:
   - 多仓库管理
   - 库存批次管理 (Lot号)
   - 入库/出库/移库/盘点
   - 库存预警
   - 条码/RFID 集成

5. 物流模块:
   - 发货单管理
   - 物流跟踪 (对接快递鸟/菜鸟)
   - 电子签收
   - 运输异常处理

6. 财务模块:
   - 发票管理
   - 付款/收款
   - 对账功能

7. 全链路追溯:
   - 事件溯源架构
   - 追溯图谱生成
   - 批次追溯 (上下行)
   - 可视化溯源看板

要求:
- 使用领域驱动设计 (DDD)
- 实现 Repository 模式
- 使用依赖注入 (wire)
- 实现 Redis 缓存 (多级缓存)
- 使用 Kafka 消息队列 (异步处理)
- 实现 Opentelemetry 链路追踪
- 完整的单元测试和集成测试
- API 文档 (Swagger/OpenAPI)
```

### 第四阶段: 自定义模板引擎 (提示词 4)
```
请实现完整的自定义模板引擎，支持以下功能:

1. 模板定义:
   - 可视化模板编辑器 (拖拽式)
   - 支持 HTML/PDF/Excel/Word 格式
   - 支持变量绑定和表达式
   - 支持条件渲染和循环
   - 支持数据聚合 (sum/avg/group)

2. 模板存储:
   - 模板版本管理
   - 模板分类管理
   - 模板权限控制
   - 模板导入/导出

3. 动态渲染:
   - 数据动态绑定
   - 样式动态应用
   - 脚本执行 (JavaScript)
   - 图表自动生成 (ECharts)

4. 导出功能:
   - 支持批量导出
   - 支持定时导出 (邮件发送)
   - 支持大文件异步导出
   - 导出记录和审计

5. 导入功能:
   - 支持 Excel/CSV/JSON 导入
   - 字段映射配置
   - 数据校验规则
   - 导入错误处理和回滚

请生成完整的后端代码和前端可视化编辑器组件。
```

### 第五阶段: 前端 Vue 3 开发 (提示词 5)
```
请开发完整的 Vue 3 + TypeScript 前端应用，要求:

1. Web 4.0 设计风格:
   - 玻璃态毛玻璃效果 (backdrop-filter)
   - 动态渐变背景
   - 微交互动画 (Framer Motion 风格)
   - 3D 元素和视差滚动
   - 暗色/亮色主题切换
   - 响应式设计 (PC/Pad/Mobile)

2. 核心页面:
   - 智能驾驶舱 Dashboard (实时数据大屏)
   - 采购管理页面 (CRUD + 工作流)
   - 生产管理页面 (甘特图 + 排程)
   - 质量管理页面 (SPC 图表 + 报告)
   - 仓储管理页面 (3D 仓库地图)
   - 物流跟踪页面 (地图轨迹)
   - 全链路追溯页面 (图谱可视化)
   - 系统管理页面 (用户/角色/权限)

3. 高级组件:
   - 动态表格 (支持行编辑/批量操作/自定义列)
   - 流程设计器 (BPMN 流程配置)
   - 报表设计器 (拖拽式报表生成)
   - 追溯图谱 (ECharts Graph)
   - 实时通知 (WebSocket)
   - 文件上传组件 (断点续传)
   - 扫码组件 (条码/二维码)

4. 状态管理:
   - Pinia 模块化
   - 持久化存储
   - 多标签页状态保持

5. 性能优化:
   - 路由懒加载
   - 组件异步加载
   - 虚拟滚动 (大数据量)
   - 缓存策略 (Service Worker)
   - CDN 加速

请生成完整的代码，确保可以直接运行。
```

### 第六阶段: 部署和 DevOps (提示词 6)
```
请生成完整的 Kubernetes 部署配置和 CI/CD 流水线:

1. Kubernetes 资源:
   - Deployment (前端/后端/数据库)
   - Service (ClusterIP/LoadBalancer)
   - Ingress (Nginx + SSL)
   - ConfigMap/Secret
   - PVC (持久化存储)
   - HPA (自动伸缩)
   - PodDisruptionBudget

2. Helm Charts:
   - 可配置的 Helm values
   - 环境隔离 (dev/staging/prod)

3. CI/CD (GitLab CI):
   - 代码检查 (golangci-lint, ESLint)
   - 单元测试 (覆盖率 > 80%)
   - 构建镜像 (多阶段构建)
   - 推送镜像仓库
   - 部署到 K8s (ArgoCD)

4. 监控告警:
   - Prometheus 指标采集
   - Grafana 仪表盘
   - Loki 日志聚合
   - Tempo 链路追踪
   - AlertManager 告警规则

5. 灾备方案:
   - 数据库定时备份
   - 跨区域复制
   - 故障切换脚本

请生成所有配置文件。
```

### 第七阶段: 性能优化 (提示词 7)
```
请对系统进行全面的性能优化:

1. 数据库优化:
   - 索引优化建议
   - 查询优化 (避免 N+1)
   - 分区表设计 (按时间)
   - 读写分离
   - 分库分表 (Citus)

2. 缓存策略:
   - 多级缓存 (L1: 本地缓存, L2: Redis)
   - 缓存预热
   - 缓存穿透/击穿/雪崩防护
   - Cache-Aside 模式

3. API 性能:
   - 接口响应时间 < 100ms (P99)
   - 并发支持 > 10000 QPS
   - 限流/熔断/降级
   - 异步处理 (消息队列)

4. 前端性能:
   - 首屏加载 < 1s
   - Lighthouse 评分 > 95
   - 图片懒加载/WebP
   - 代码分割和 Tree Shaking

请生成性能测试脚本和优化报告模板。
```

## 七、Web 4.0 设计规范

### 7.1 设计令牌 (Design Tokens)

```scss
// web4.0-tokens.scss
:root {
  // 玻璃态颜色
  --glass-bg: rgba(255, 255, 255, 0.08);
  --glass-border: rgba(255, 255, 255, 0.15);
  --glass-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  --glass-highlight: rgba(255, 255, 255, 0.1);
  
  // 动态渐变
  --gradient-primary: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  --gradient-secondary: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  --gradient-success: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  --gradient-warning: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
  
  // 微光效
  --neon-glow: 0 0 10px rgba(102, 126, 234, 0.5),
               0 0 20px rgba(102, 126, 234, 0.3),
               0 0 30px rgba(102, 126, 234, 0.1);
  
  // 间距系统 (8px base)
  --space-xs: 4px;
  --space-sm: 8px;
  --space-md: 16px;
  --space-lg: 24px;
  --space-xl: 32px;
  --space-2xl: 48px;
  --space-3xl: 64px;
  
  // 圆角
  --radius-sm: 8px;
  --radius-md: 12px;
  --radius-lg: 16px;
  --radius-xl: 24px;
  --radius-full: 9999px;
  
  // 动画时长
  --duration-fast: 150ms;
  --duration-base: 300ms;
  --duration-slow: 500ms;
  --easing-smooth: cubic-bezier(0.4, 0, 0.2, 1);
  --easing-bounce: cubic-bezier(0.68, -0.55, 0.265, 1.55);
}

// 毛玻璃组件样式
.glass-card {
  background: var(--glass-bg);
  backdrop-filter: blur(12px);
  border: 1px solid var(--glass-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--glass-shadow);
  transition: all var(--duration-base) var(--easing-smooth);
  
  &:hover {
    background: rgba(255, 255, 255, 0.12);
    border-color: rgba(255, 255, 255, 0.25);
    transform: translateY(-2px);
  }
}

// 3D 倾斜效果
.tilt-3d {
  transform-style: preserve-3d;
  transition: transform var(--duration-base) var(--easing-smooth);
  
  &:hover {
    transform: rotateX(5deg) rotateY(5deg) translateZ(10px);
  }
}

// 流光边框
.animated-border {
  position: relative;
  overflow: hidden;
  
  &::before {
    content: '';
    position: absolute;
    inset: 0;
    padding: 2px;
    background: linear-gradient(90deg, 
      transparent, 
      rgba(102, 126, 234, 0.8), 
      transparent);
    mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0);
    mask-composite: xor;
    animation: border-flow 3s linear infinite;
  }
}

@keyframes border-flow {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}
```

### 7.2 3D 交互组件示例

```vue
<!-- 3D 仓库地图组件 -->
<script setup lang="ts">
import { ref, onMounted } from 'vue';
import * as THREE from 'three';
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls';
import { CSS2DRenderer, CSS2DObject } from 'three/examples/jsm/renderers/CSS2DRenderer';

const containerRef = ref<HTMLElement>();

onMounted(() => {
  const scene = new THREE.Scene();
  scene.background = new THREE.Color(0x050b1a);
  scene.fog = new THREE.FogExp2(0x050b1a, 0.002);
  
  const camera = new THREE.PerspectiveCamera(45, 1, 0.1, 1000);
  camera.position.set(20, 15, 20);
  camera.lookAt(0, 0, 0);
  
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
  renderer.setSize(containerRef.value!.clientWidth, containerRef.value!.clientHeight);
  renderer.shadowMap.enabled = true;
  renderer.setPixelRatio(window.devicePixelRatio);
  containerRef.value!.appendChild(renderer.domElement);
  
  // CSS2 渲染文字标签
  const labelRenderer = new CSS2DRenderer();
  labelRenderer.setSize(containerRef.value!.clientWidth, containerRef.value!.clientHeight);
  labelRenderer.domElement.style.position = 'absolute';
  labelRenderer.domElement.style.top = '0px';
  labelRenderer.domElement.style.left = '0px';
  labelRenderer.domElement.style.pointerEvents = 'none';
  containerRef.value!.appendChild(labelRenderer.domElement);
  
  // 添加光源
  const ambientLight = new THREE.AmbientLight(0x404060);
  scene.add(ambientLight);
  
  const directionalLight = new THREE.DirectionalLight(0xffffff, 1);
  directionalLight.position.set(5, 10, 7);
  directionalLight.castShadow = true;
  scene.add(directionalLight);
  
  const backLight = new THREE.PointLight(0x4466cc, 0.5);
  backLight.position.set(-2, 5, -5);
  scene.add(backLight);
  
  // 创建仓库货架
  const createRack = (x: number, z: number, color: number) => {
    const group = new THREE.Group();
    
    // 货架主体
    const geometry = new THREE.BoxGeometry(2, 3, 1.5);
    const material = new THREE.MeshStandardMaterial({ 
      color: color,
      metalness: 0.7,
      roughness: 0.3,
      emissive: new THREE.Color(color).multiplyScalar(0.1)
    });
    const rack = new THREE.Mesh(geometry, material);
    rack.castShadow = true;
    rack.receiveShadow = true;
    rack.position.y = 1.5;
    group.add(rack);
    
    // 货架边框发光效果
    const edgesGeo = new THREE.EdgesGeometry(geometry);
    const edgesMat = new THREE.LineBasicMaterial({ color: 0x00aaff });
    const wireframe = new THREE.LineSegments(edgesGeo, edgesMat);
    wireframe.position.y = 1.5;
    group.add(wireframe);
    
    group.position.set(x, 0, z);
    return group;
  };
  
  // 生成 5x5 货架网格
  const rackColors = [0x4a90e2, 0x50e3c2, 0xf5a623, 0xd0021b, 0x8b572a];
  for (let i = -4; i <= 4; i+=2) {
    for (let j = -4; j <= 4; j+=2) {
      const color = rackColors[(Math.abs(i) + Math.abs(j)) % rackColors.length];
      const rack = createRack(i, j, color);
      scene.add(rack);
    }
  }
  
  // 添加地面网格
  const gridHelper = new THREE.GridHelper(30, 20, 0x4a90e2, 0x2c3e50);
  gridHelper.position.y = -0.5;
  gridHelper.material.transparent = true;
  gridHelper.material.opacity = 0.3;
  scene.add(gridHelper);
  
  // 粒子系统 (Web 4.0 特效)
  const particleCount = 2000;
  const particlesGeometry = new THREE.BufferGeometry();
  const particlePositions = new Float32Array(particleCount * 3);
  for (let i = 0; i < particleCount; i++) {
    particlePositions[i*3] = (Math.random() - 0.5) * 60;
    particlePositions[i*3+1] = Math.random() * 15;
    particlePositions[i*3+2] = (Math.random() - 0.5) * 40;
  }
  particlesGeometry.setAttribute('position', new THREE.BufferAttribute(particlePositions, 3));
  
  const particlesMaterial = new THREE.PointsMaterial({
    color: 0x667eea,
    size: 0.08,
    transparent: true,
    blending: THREE.AdditiveBlending
  });
  const particles = new THREE.Points(particlesGeometry, particlesMaterial);
  scene.add(particles);
  
  // 控件
  const controls = new OrbitControls(camera, renderer.domElement);
  controls.enableDamping = true;
  controls.dampingFactor = 0.05;
  controls.autoRotate = true;
  controls.autoRotateSpeed = 1;
  controls.enableZoom = true;
  controls.enablePan = true;
  
  // 动画循环
  let time = 0;
  function animate() {
    requestAnimationFrame(animate);
    time += 0.01;
    
    // 粒子漂浮动画
    particles.rotation.y = time * 0.05;
    particles.rotation.x = Math.sin(time * 0.1) * 0.1;
    
    controls.update();
    renderer.render(scene, camera);
    labelRenderer.render(scene, camera);
  }
  animate();
  
  // 响应窗口大小变化
  window.addEventListener('resize', () => {
    const width = containerRef.value!.clientWidth;
    const height = containerRef.value!.clientHeight;
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    renderer.setSize(width, height);
    labelRenderer.setSize(width, height);
  });
});
</script>

<template>
  <div ref="containerRef" class="warehouse-3d"></div>
</template>

<style scoped>
.warehouse-3d {
  width: 100%;
  height: 600px;
  border-radius: 24px;
  overflow: hidden;
  background: linear-gradient(135deg, #050b1a 0%, #0a1a2f 100%);
}
</style>
```

## 八、部署和启动指南

### 8.1 Docker Compose 配置

```yaml
# docker-compose.yml
version: '3.8'

services:
  postgres:
    image: timescale/timescaledb:2.11-pg16
    environment:
      POSTGRES_DB: manufacturing
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U admin"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7.2-alpine
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
    ports:
      - "6379:6379"

  minio:
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: ${MINIO_USER}
      MINIO_ROOT_PASSWORD: ${MINIO_PASSWORD}
    volumes:
      - minio_data:/data
    ports:
      - "9000:9000"
      - "9001:9001"

  kafka:
    image: confluentinc/cp-kafka:latest
    depends_on:
      - zookeeper
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://kafka:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    ports:
      - "9092:9092"

  zookeeper:
    image: confluentinc/cp-zookeeper:latest
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    ports:
      - "2181:2181"

  backend-go:
    build:
      context: ./backend-go
      dockerfile: Dockerfile
    environment:
      DB_DSN: postgres://admin:${DB_PASSWORD}@postgres:5432/manufacturing
      REDIS_ADDR: redis:6379
      REDIS_PASSWORD: ${REDIS_PASSWORD}
      KAFKA_BROKERS: kafka:9092
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_started
      kafka:
        condition: service_started
    ports:
      - "8080:8080"
    deploy:
      replicas: 3
      resources:
        limits:
          cpus: '2'
          memory: 2G

  frontend-vue:
    build:
      context: ./frontend-vue
      dockerfile: Dockerfile
    ports:
      - "3000:80"
    depends_on:
      - backend-go

  nginx:
    image: nginx:alpine
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
    ports:
      - "80:80"
      - "443:443"
    depends_on:
      - frontend-vue
      - backend-go

volumes:
  postgres_data:
  redis_data:
  minio_data:
```

### 8.2 一键部署脚本

```bash
#!/bin/bash
# deploy.sh

set -e

echo "🚀 开始部署智能制造系统..."

# 加载环境变量
source .env

# 构建所有服务
echo "📦 构建 Docker 镜像..."
docker-compose build --parallel

# 启动基础设施
echo "🗄️ 启动数据库和中间件..."
docker-compose up -d postgres redis minio kafka

# 等待数据库就绪
echo "⏳ 等待数据库就绪..."
until docker-compose exec postgres pg_isready -U admin; do
  sleep 2
done

# 运行数据库迁移
echo "🔄 运行数据库迁移..."
docker-compose run --rm backend-go ./migrate up

# 启动后端服务
echo "🔧 启动后端服务..."
docker-compose up -d backend-go

# 启动前端服务
echo "🎨 启动前端服务..."
docker-compose up -d frontend-vue

# 启动 Nginx
echo "🌐 启动 Nginx 网关..."
docker-compose up -d nginx

# 初始化数据
echo "📊 初始化基础数据..."
curl -X POST http://localhost/api/v1/init-data

echo "✅ 部署完成！"
echo "📍 访问地址: http://localhost"
echo "📊 Grafana: http://localhost:3001 (admin/admin)"
echo "🔍 查看日志: docker-compose logs -f"
```

## 九、项目交付清单

### 交付物结构
```
manufacturing-system/
├── docs/                          # 文档
│   ├── api/                      # OpenAPI 文档
│   ├── architecture/             # 架构设计文档
│   ├── deployment/               # 部署文档
│   └── user-manual/              # 用户手册
├── backend-go/                   # Go 后端服务
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   ├── migrations/
│   └── Dockerfile
├── backend-java/                 # Java 后端服务
│   ├── src/
│   ├── pom.xml
│   └── Dockerfile
├── backend-python/               # Python 后端服务
│   ├── app/
│   ├── requirements.txt
│   └── Dockerfile
├── frontend-vue/                 # Vue 3 前端
│   ├── src/
│   ├── public/
│   ├── Dockerfile
│   └── nginx.conf
├── frontend-react/               # React 前端
│   ├── src/
│   ├── public/
│   └── Dockerfile
├── frontend-angular/             # Angular 前端
│   ├── src/
│   └── Dockerfile
├── k8s/                          # Kubernetes 配置
│   ├── base/
│   ├── overlays/
│   └── helm/
├── scripts/                      # 运维脚本
│   ├── deploy.sh
│   ├── backup.sh
│   └── monitor.sh
├── tests/                        # 测试
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

这个设计方案提供了完整的智能制造全链路追踪系统实现，包含所有核心功能、技术栈选型、代码实现、部署方案和 AI 辅助开发提示词。系统支持多语言后端、多框架前端，具备企业级的高性能、高可用、可扩展特性。
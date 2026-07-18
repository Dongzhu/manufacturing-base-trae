# 文档管理系统架构设计文档

## 1. 系统概述

本文档管理系统是一个全面的文档处理平台，包含发票编辑与设计模块和合同管理模块两大核心功能，支持多种文档类型的创建、编辑、审批、归档和追溯。

## 2. 系统架构

### 2.1 技术栈

**后端：**
- Go 1.21+
- Gin Web Framework
- GORM ORM
- PostgreSQL/MySQL 数据库
- Redis 缓存

**前端：**
- Vue 3
- TypeScript
- Naive UI 组件库
- Vite 构建工具

### 2.2 系统分层架构

```
┌─────────────────────────────────────────┐
│           前端展示层 (Vue 3)              │
│  - 发票模板管理界面                       │
│  - 发票设计编辑器                         │
│  - 合同模板管理界面                       │
│  - 合同版本管理界面                       │
│  - 合同审批流程界面                       │
└─────────────────────────────────────────┘
                    ↓ HTTP API
┌─────────────────────────────────────────┐
│           API处理层 (Gin)                 │
│  - InvoiceDesignHandler                  │
│  - ContractExtensionHandler              │
│  - 认证授权中间件                         │
│  - CORS和安全中间件                       │
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│           业务逻辑层 (Service)            │
│  - InvoiceDesignService                  │
│  - ContractExtensionService              │
│  - TemplateService                       │
│  - VersionService                        │
│  - ClauseService                         │
│  - OriginalService                       │
│  - ApprovalFlowService                   │
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│           数据访问层 (GORM)               │
│  - InvoiceTemplate Model                 │
│  - InvoiceDesign Model                   │
│  - ContractTemplate Model                │
│  - ContractVersion Model                 │
│  - ContractClause Model                  │
│  - ContractOriginal Model                │
│  - ContractApprovalFlow Model            │
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│           数据存储层                      │
│  - PostgreSQL/MySQL                      │
│  - Redis缓存                             │
│  - 文件存储 (MinIO/本地)                  │
└─────────────────────────────────────────┘
```

## 3. 核心功能模块

### 3.1 发票编辑与设计模块

#### 3.1.1 功能特性

1. **发票模板管理**
   - 支持国家税务局统一电子发票格式（增值税普通发票和增值税专用发票）
   - 提供外国发票模板及编辑功能
   - 模板字段定义和布局配置
   - 模板版本管理和法务审核

2. **发票设计编辑**
   - 基于模板创建发票设计
   - 实时合规检查（验证必填字段、税号格式等）
   - 设计审批和归档流程
   - 打印历史记录

3. **合规检查**
   - 中国增值税发票合规验证
   - 外国发票格式验证
   - 必填字段检查
   - 税号和金额格式验证

#### 3.1.2 数据模型

**发票模板表 (invoice_templates)**
- id: 主键
- template_code: 模板编码
- template_name: 模板名称
- template_type: 模板类型（china_vat_normal, china_vat_special, foreign）
- country_code: 国家代码
- template_schema: 模板字段定义（JSON）
- layout_config: 布局配置（JSON）
- is_active: 是否启用
- is_default: 是否默认模板
- version: 版本号

**发票设计表 (invoice_designs)**
- id: 主键
- design_no: 设计编号
- template_id: 关联模板
- invoice_id: 关联发票
- design_data: 设计数据（JSON）
- design_status: 设计状态（draft, approved, archived）
- version: 版本号

**发票合规检查表 (invoice_compliance_checks)**
- id: 主键
- invoice_id: 关联发票
- check_type: 检查类型
- check_result: 检查结果
- check_details: 检查详情

#### 3.1.3 API接口

```
GET    /invoice-templates          # 获取模板列表
GET    /invoice-templates/:id      # 获取单个模板
POST   /invoice-templates          # 创建模板
PUT    /invoice-templates/:id      # 更新模板
DELETE /invoice-templates/:id      # 删除模板

GET    /invoice-designs            # 获取设计列表
GET    /invoice-designs/:id        # 获取单个设计
POST   /invoice-designs            # 创建设计
PUT    /invoice-designs/:id        # 更新设计
POST   /invoice-designs/:id/approve # 审批设计
POST   /invoice-designs/:id/archive # 归档设计
DELETE /invoice-designs/:id        # 删除设计
```

### 3.2 合同管理模块

#### 3.2.1 功能特性

1. **合同模板管理**
   - 多种合同类型模板（采购、销售、服务、其他）
   - 模板变量定义和替换
   - 条款库集成
   - 法务审核流程

2. **合同编辑与版本控制**
   - 从模板快速生成合同
   - 合同内容编辑
   - 版本历史记录
   - 修改追踪和审批

3. **合同原件处理**
   - 扫描件上传和管理
   - OCR识别和内容提取
   - 签署状态管理
   - 归档和保留期限管理

4. **合同条款库**
   - 标准条款管理
   - 条款分类（付款、交付、质量、责任、终止）
   - 条款变量定义
   - 法务审核和使用统计

5. **审批流程**
   - 多级审批流程配置
   - 审批步骤管理
   - 审批历史记录
   - 流程状态追踪

#### 3.2.2 数据模型

**合同模板表 (contract_templates)**
- id: 主键
- template_code: 模板编码
- template_name: 模板名称
- contract_type: 合同类型
- template_content: 模板内容
- template_vars: 模板变量（JSON）
- clause_library: 条款库配置（JSON）
- legal_review_status: 法务审核状态

**合同版本表 (contract_versions)**
- id: 主键
- contract_id: 关联合同
- version_number: 版本号
- version_content: 版本内容
- change_type: 变更类型
- is_current: 是否当前版本

**合同修改追踪表 (contract_change_tracks)**
- id: 主键
- contract_id: 关联合同
- version_id: 关联版本
- field_name: 字段名称
- old_value: 旧值
- new_value: 新值
- approval_status: 审批状态

**合同原件表 (contract_originals)**
- id: 主键
- contract_id: 关联合同
- original_file_id: 原件文件ID
- ocr_status: OCR状态
- ocr_result: OCR结果（JSON）
- archive_status: 归档状态

**合同条款库表 (contract_clause_library)**
- id: 主键
- clause_code: 条款编码
- clause_name: 条款名称
- clause_category: 条款类别
- clause_content: 条款内容
- usage_count: 使用次数

**合同审批流程表 (contract_approval_flows)**
- id: 主键
- contract_id: 关联合同
- flow_type: 流程类型
- current_step: 当前步骤
- total_steps: 总步骤数
- flow_status: 流程状态

#### 3.2.3 API接口

```
GET    /contract-templates              # 获取模板列表
GET    /contract-templates/:id          # 获取单个模板
POST   /contract-templates              # 创建模板
PUT    /contract-templates/:id          # 更新模板
POST   /contract-templates/:id/approve  # 审批模板
DELETE /contract-templates/:id          # 删除模板
POST   /contract-templates/:id/generate # 从模板生成合同

GET    /contracts/:id/versions          # 获取版本历史
GET    /contracts/:id/versions/current  # 获取当前版本
POST   /contracts/:id/versions          # 创建新版本

GET    /contract-clauses                # 获取条款列表
GET    /contract-clauses/:id            # 获取单个条款
POST   /contract-clauses                # 创建条款
PUT    /contract-clauses/:id            # 更新条款
POST   /contract-clauses/:id/approve    # 审批条款

GET    /contracts/:id/originals         # 获取原件列表
GET    /contract-originals/:id          # 获取单个原件
POST   /contracts/:id/originals         # 创建原件记录
POST   /contract-originals/:id/archive  # 归档原件

POST   /contracts/:id/approval-flows    # 创建审批流程
POST   /approval-flows/:id/steps/:step  # 处理审批步骤
```

## 4. 扩展性设计

### 4.1 模块化架构

系统采用模块化设计，每个功能模块独立开发、测试和部署：

- 发票模块：invoice_design
- 合同模块：contract_extension
- 文档模块：document（已有）
- OCR模块：ocr（已有）

### 4.2 插件化模板系统

模板系统支持插件化扩展：

- 自定义模板类型
- 自定义字段验证规则
- 自定义合规检查逻辑
- 自定义布局渲染

### 4.3 工作流引擎

审批流程支持自定义配置：

- 多级审批
- 条件分支
- 并行审批
- 委托审批

### 4.4 OCR集成

OCR服务采用代理模式，支持多种OCR引擎：

- Python OCR服务（当前）
- 第三方OCR API（可扩展）
- 自研OCR引擎（可扩展）

## 5. 安全与合规

### 5.1 数据安全

- 用户认证和授权（JWT）
- RBAC权限控制
- 数据加密存储
- 操作日志记录

### 5.2 合规检查

- 发票格式合规验证
- 合同条款法务审核
- 数据完整性检查
- 业务规则验证

### 5.3 审计追踪

- 操作历史记录
- 版本变更追踪
- 审批流程记录
- 合规检查记录

## 6. 性能优化

### 6.1 缓存策略

- Redis缓存列表数据
- 模板数据缓存
- 审批流程状态缓存
- 缓存失效策略

### 6.2 数据库优化

- 索引优化
- 查询优化
- 分页查询
- 连接池管理

### 6.3 异步处理

- OCR处理异步执行
- 审批通知异步发送
- 报表生成异步处理

## 7. 测试策略

### 7.1 单元测试

- 服务层逻辑测试
- 数据模型验证测试
- 合规检查逻辑测试
- API接口测试

### 7.2 集成测试

- API集成测试
- 数据库集成测试
- OCR服务集成测试
- 审批流程集成测试

### 7.3 性能测试

- API响应时间测试
- 数据库查询性能测试
- 并发处理测试
- 缓存性能测试

## 8. 部署架构

### 8.1 容器化部署

- Docker容器化
- Kubernetes编排
- 微服务架构
- 服务发现和负载均衡

### 8.2 数据库部署

- 主从复制
- 数据备份
- 数据迁移
- 数据恢复

### 8.3 文件存储

- MinIO对象存储
- 本地文件存储
- 文件备份
- 文件访问控制

## 9. 监控与运维

### 9.1 应用监控

- API性能监控
- 错误日志监控
- 业务指标监控
- 用户行为分析

### 9.2 系统监控

- 服务器资源监控
- 数据库性能监控
- 缓存性能监控
- 文件存储监控

### 9.3 告警机制

- 错误告警
- 性能告警
- 业务异常告警
- 安全告警

## 10. 未来扩展

### 10.1 功能扩展

- 更多发票类型支持
- 更多合同类型模板
- 电子签章集成
- 文档协作编辑

### 10.2 技术扩展

- AI辅助文档生成
- 智能合规检查
- 自然语言处理
- 机器学习优化

### 10.3 业务扩展

- 多语言支持
- 多币种支持
- 国际化模板
- 跨境业务支持

## 11. 总结

本文档管理系统采用了现代化的技术架构和最佳实践，实现了发票编辑与设计、合同管理等核心功能。系统具备良好的扩展性、安全性和性能，能够满足企业的文档管理需求，并为未来的功能扩展和技术升级奠定了坚实的基础。

所有功能模块的设计与开发严格遵循相关行业规范和业务要求，采用经过大量实际验证的最佳实践进行系统架构设计和代码实现，建立了完善的测试流程，确保系统功能的准确性和稳定性。
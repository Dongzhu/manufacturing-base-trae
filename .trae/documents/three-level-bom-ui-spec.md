# 三级BOM界面设计规范

## 1. 概述

本文档定义三级BOM模块的界面设计规范，包括色彩系统、字体层级、组件规范和响应式布局。

## 2. 色彩系统

### 2.1 主色调

| 变量 | 色值 | 用途 |
|------|------|------|
| `--bom-primary` | #1890ff | 主按钮、选中状态、链接 |
| `--bom-primary-hover` | #40a9ff | 主按钮悬停 |
| `--bom-primary-active` | #096dd9 | 主按钮点击 |

### 2.2 功能色

| 变量 | 色值 | 用途 |
|------|------|------|
| `--bom-success` | #52c41a | 成功状态、通过标识 |
| `--bom-success-hover` | #73d13d | 成功状态悬停 |
| `--bom-warning` | #faad14 | 警告状态、待处理标识 |
| `--bom-warning-hover` | #ffc53d | 警告状态悬停 |
| `--bom-error` | #f5222d | 错误状态、失败标识 |
| `--bom-error-hover` | #ff4d4f | 错误状态悬停 |

### 2.3 中性色

| 变量 | 色值 | 用途 |
|------|------|------|
| `--bom-bg-base` | #f5f7fa | 页面底色 |
| `--bom-bg-card` | #ffffff | 卡片底色 |
| `--bom-bg-hover` | #f0f2f5 | 悬停底色 |
| `--bom-border` | #e8eaed | 主要边框 |
| `--bom-border-light` | #f0f0f0 | 浅色边框 |
| `--bom-text-primary` | #1f2937 | 主要文字 |
| `--bom-text-secondary` | #6b7280 | 辅助文字 |
| `--bom-text-disabled` | #bfbfbf | 禁用文字 |

### 2.4 状态徽章色

| 类名 | 背景色 | 文字色 | 用途 |
|------|--------|--------|------|
| `bom-stat-badge--info` | #e6f7ff | #1890ff | 普通信息 |
| `bom-stat-badge--success` | #f6ffed | #52c41a | 成功/通过 |
| `bom-stat-badge--warning` | #fffbe6 | #faad14 | 警告/待处理 |
| `bom-stat-badge--error` | #fff2f0 | #f5222d | 错误/失败 |

## 3. 字体层级

| 层级 | 字号 | 字重 | 用途 |
|------|------|------|------|
| H1/标题 | 20px | 700 | 页面主标题 |
| H2/卡片标题 | 16px | 600 | 卡片头部 |
| H3/区块标题 | 14px | 600 | 区块标题 |
| 正文 | 14px | 400 | 表格内容、表单标签 |
| 辅助文字 | 12px | 400 | 提示信息、时间戳 |
| 小字 | 12px | 400 | 标签、徽章 |

## 4. 组件规范

### 4.1 面包屑导航 (BomBreadcrumb)

- 位置：页面顶部，与主内容区之间 1px 底部分隔线
- 样式：当前节点 primary 色加粗，历史节点 secondary 色
- 交互：点击历史节点可导航到对应层级
- 分隔符：`>` 图标（ChevronForward）

### 4.2 层级树 (BomHierarchyTree)

- 位置：左侧边栏，固定宽度 240px
- 布局：项目 → 批次（按 project_id 过滤）→ 产品
- 交互：节点点击切换 tab 并加载对应BOM详情
- 状态：loading 显示 spin，无数据显示 empty

### 4.3 数据表格

- 使用 naive-ui NDataTable 组件
- 行悬停：`--bom-bg-hover` 背景
- 分页：底部居中，支持 page_size 切换
- 空状态：NEmpty 组件

### 4.4 审计日志面板 (BomAuditLogPanel)

- 筛选栏：日期范围 (NDatePicker) + 实体类型 (NSelect) + 操作类型 (NSelect) + 操作人 (NInput)
- 表格列：时间、实体类型、实体ID、操作、字段、旧值、新值、操作人、操作
- 操作：每行提供"恢复"按钮

### 4.5 数据溯源视图 (BomLineageView)

- 垂直时间线布局
- 每层：卡片样式（bom_no, version, scope, status）
- 层级间：向下箭头连接
- 卡片悬停：primary 边框高亮

### 4.6 弹窗/对话框

- 使用 naive-ui NModal 组件
- 宽度：600px（表单弹窗）
- 表单：label-placement="left", label-width="100"
- 按钮：取消（default）+ 确定（primary）

## 5. 布局规范

### 5.1 整体布局

```
┌──────────────────────────────────────────────────────┐
│ BomBreadcrumb                                        │
├────────────┬─────────────────────────────────────────┤
│ SIDEBAR    │ MAIN CONTENT                           │
│ 240px      │ flex: 1                                │
│            │                                         │
│ 层级树     │ n-tabs:                                │
│            │ [项目级] [批次级] [产品级] [关系]        │
│            │ [结构树] [溯源] [对比] [审计] [模板]     │
│            │                                         │
│            │ Tab内容区                               │
└────────────┴─────────────────────────────────────────┘
```

### 5.2 圆角与阴影

| 变量 | 值 | 用途 |
|------|-----|------|
| `--bom-radius` | 8px | 卡片、面板圆角 |
| `--bom-radius-sm` | 4px | 按钮、标签圆角 |
| `--bom-shadow` | 0 1px 3px rgba(0,0,0,0.08) | 卡片默认阴影 |
| `--bom-shadow-md` | 0 4px 12px rgba(0,0,0,0.1) | 卡片悬停阴影 |

## 6. 响应式设计

### 6.1 断点定义

| 断点 | 设备 | 布局 |
|------|------|------|
| ≥ 1366px | PC桌面 | sidebar 固定240px，主内容区弹性 |
| 768px - 1365px | 平板 | sidebar 绝对定位可折叠，遮盖模式 |
| < 768px | 移动端 | 面包屑隐藏，筛选栏全宽 |

### 6.2 平板适配

```css
@media (max-width: 1365px) {
  .bom-layout-sider {
    position: absolute;
    z-index: 10;
    box-shadow: var(--bom-shadow-md);
  }
}
```

### 6.3 移动端适配

```css
@media (max-width: 767px) {
  .bom-breadcrumb { display: none; }
  .bom-filter-bar .n-input,
  .bom-filter-bar .n-select,
  .bom-filter-bar .n-date-picker { width: 100%; }
}
```

## 7. 交互规范

### 7.1 操作反馈

| 操作 | 反馈方式 | 示例 |
|------|---------|------|
| 创建成功 | 绿色 success toast | "BOM创建成功" |
| 操作失败 | 红色 error toast | "创建失败: xxx" |
| 数据加载中 | Spin 组件 | 表格/列表区域 |
| 无数据 | Empty 组件 | "暂无数据" |
| 删除确认 | Popconfirm 弹窗 | "确定删除此BOM?" |

### 7.2 过渡动画

```css
--bom-transition: all 0.2s ease;
```

应用于：按钮 hover、卡片 hover、菜单展开/折叠、tab 切换
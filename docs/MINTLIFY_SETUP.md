# Mintlify 文档网站部署指南

本文档介绍如何将现有的 Markdown 文档转换为 Mintlify 现代化的文档网站。

## 🚀 Mintlify 带来的价值

### 1. 自动导航与搜索
- 基于 `docs.json` 自动生成左侧导航
- 内置全文搜索，支持中文
- 面包屑导航自动显示

### 2. OpenAPI 集成
- 直接从 `contracts/openapi.yaml` 生成交互式 API 文档
- 包含代码示例（curl、JS、Python、Go）
- 支持在线测试端点

### 3. 现代化组件
- Callout: 提示框（info、warning、tip、note）
- Card & CardGroup: 卡片展示
- Tabs: 标签页切换
- Steps: 步骤流程
- 代码块高亮与复制

### 4. 主题与响应式
- 自动暗/亮模式切换
- 移动端适配
- 可自定义主题色（当前使用绿色系）

### 5. SEO 优化
- 自动生成 meta 标签
- 结构化数据支持
- 社交卡片预览

---

## 📦 快速开始

### 安装依赖

```bash
cd docs
npm install
```

### 本地预览

```bash
npm run dev
# 访问 http://localhost:3000
```

### 构建部署

```bash
npm run build
```

---

## 📁 文件结构

```
docs/
├── docs.json                 # Mintlify 配置文件（导航、主题、OpenAPI）
├── introduction.mdx          # 首页（使用 MDX + Mintlify 组件）
├── api-reference.mdx         # API 参考入口
├── package.json              # 依赖与脚本
├── MINTLIFY_SETUP.md         # 本文件
├── 01-architecture/          # 现有文档目录
├── 02-development/
├── 03-api/
├── 04-sdk/
├── 05-operations/
├── 06-design/
├── 07-testing/
└── _archive/
```

---

## 🎨 配置说明

### docs.json 关键配置

```json
{
  "name": "智造全链路管控系统",
  "colors": {
    "primary": "#0D9373",    // 主题主色
    "light": "#55D799",
    "dark": "#0A6B56"
  },
  "anchors": [
    {
      "name": "API Reference",
      "openapi": "/contracts/openapi.yaml",  // OpenAPI 集成
      "url": "api-reference"
    }
  ],
  "navigation": {
    "groups": [
      {
        "group": "快速开始",
        "pages": ["introduction", "..."]
      }
    ]
  }
}
```

---

## 🔄 现有文档迁移指南

### 1. 文件扩展名
- 使用 `.mdx` 替代 `.md` 可以使用 React 组件
- 原有 `.md` 文件也可继续使用

### 2. 添加 Mintlify 组件

```mdx
import { Callout, Card, CardGroup, Steps, Tabs, Tab } from '@mintlify/components';

<Callout type="info">
  这是提示信息
</Callout>

<CardGroup cols={2}>
  <Card title="标题" icon="icon-name">
    内容
  </Card>
</CardGroup>
```

### 3. OpenAPI 集成
已在 `docs.json` 中配置：
```json
{
  "anchors": [{
    "name": "API Reference",
    "openapi": "/contracts/openapi.yaml"
  }]
}
```

---

## 🌐 部署选项

### 选项 1: Mintlify Cloud（推荐）
```bash
# 安装 Mintlify CLI
npm install -g mintlify

# 登录并部署
mintlify login
mintlify deploy
```

### 选项 2: 自托管
```bash
npm run build
# 将 dist/ 目录部署到任意静态托管服务
```

### 选项 3: Vercel/Netlify
```bash
# 连接 GitHub 仓库到 Vercel
# 自动部署每次提交
```

---

## ✅ 后续优化建议

1. **添加 Logo**: 将 logo 文件放入 `/logo/light.svg` 和 `/logo/dark.svg`
2. **自定义域名**: 在 Mintlify Dashboard 配置
3. **分析集成**: 已配置 Google Analytics（修改 docs.json 中的 measurementId）
4. **更多组件**: 探索 [Mintlify 组件库](https://mintlify.com/docs/content/components/accordion)
5. **搜索优化**: 使用 Mintlify 内置搜索，无需额外配置

---

## 📚 参考资源

- [Mintlify 官方文档](https://mintlify.com/docs)
- [OpenAPI 规范](https://swagger.io/specification/)
- [MDX 语法](https://mdxjs.com/)

---

## ❓ 常见问题

### Q: 现有 Markdown 文件需要修改吗？
A: 不需要，Mintlify 兼容标准 Markdown。使用 `.mdx` 可以获得更多组件功能。

### Q: 中文搜索支持吗？
A: 支持，Mintlify 内置全文搜索支持中文内容。

### Q: OpenAPI 文件更新后需要重建吗？
A: 不需要，Mintlify 会在每次请求时读取最新文件。

### Q: 可以私有化部署吗？
A: 可以，Mintlify 支持导出静态文件进行自托管。

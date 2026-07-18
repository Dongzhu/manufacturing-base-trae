# third-party 参考研究与可视化编辑器原型

本目录用于**学习参考**业界主流建站系统、可视化/低代码/零代码框架的设计思路与实现思路，
并在 `visual-editor-prototype/` 下落地一个**独立可运行**的 WYSIWYG 可视化编辑器原型。

> 说明：本目录不直接引入下列项目的完整源码（多数为 PHP/React 技术栈，与本项目 Go+Vue 不兼容，且体积巨大）。
> 而是提炼其**核心设计模式、数据结构、交互范式**，以"精读笔记 + 关键代码摘录 + 模式映射"的形式沉淀，
> 最终在 `visual-editor-prototype/` 中以 Vue 3 + TypeScript 重新实现，做到学以致用。

## 目录结构

```
third-party/
├── README.md                              # 本文件
├── research/                              # 研究笔记
│   ├── 01-cms-templates.md                # WordPress Gutenberg / DedeCMS / ThinkPHP 模板与区块
│   ├── 02-page-builders.md                # GrapesJS / Craft.js / Webflow 页面构建器
│   ├── 03-rich-text.md                    # TipTap / ProseMirror / Quill 富文本
│   ├── 04-flow-diagrams.md                # Vue Flow / React Flow / bpmn.js / drawio 流程图
│   ├── 05-form-schema.md                  # Formily / form.io Schema 表单
│   ├── 06-canvas-whiteboard.md            # Excalidraw / Fabric.js / Konva / tldraw 画布白板
│   └── 07-unified-abstractions.md         # 统一抽象与设计模式总结
└── visual-editor-prototype/               # 独立可视化编辑器原型（Vue3 + Vite + TS）
    ├── package.json
    ├── vite.config.ts
    ├── index.html
    └── src/
        ├── core/                          # 核心引擎（类型/状态/命令/插件/Schema）
        ├── shell/                         # 统一外壳（Toolbar/面板/模式切换）
        ├── editors/                       # 各类编辑器实现
        │   ├── document/                  # Word-like 文档编辑器
        │   ├── canvas/                    # PPT-like 画布编辑器
        │   ├── flow/                      # Visio-like 流程图编辑器
        │   ├── form/                      # 宜搭-like 表单低代码
        │   ├── mindmap/                   # 思维导图
        │   └── architecture/              # 架构图
        └── shared/                        # 通用组件与工具
```

## 学习目标

通过对下列项目的精读，提炼出可复用的**统一抽象**，并在原型中实现：

| 类别 | 项目 | 借鉴要点 |
|------|------|----------|
| CMS 建站 | WordPress Gutenberg | Block 区块模型、区块目录、InnerBlocks 嵌套、区块样式变体 |
| CMS 建站 | DedeCMS | 模板标签 `{dede:field}`、频道模型、自定义字段、标签库 |
| 框架 | ThinkPHP | 模板引擎（taglib/变量/循环/条件/继承）、视图层分层 |
| 页面构建 | GrapesJS | 组件树、样式管理器、Trait Manager、设备预览、代码导出 |
| 页面构建 | Craft.js | 节点树、Connector 拖拽、React 组件即 Block |
| 富文本 | TipTap / ProseMirror | Schema 驱动的文档模型、ProseMirror Plugin、命令、Mark/Node |
| 流程图 | Vue Flow / React Flow | 节点+边、Handle、自动布局、MiniMap、Controls |
| 流程图 | bpmn.js | BPMN 元素、palette、context-pad、建模规则 |
| 表单 | Formily | JSON Schema、Field/ArrayField/VoidField、Reactions、Designer |
| 表单 | form.io | Form Builder、组件拖拽、条件显示、校验 |
| 画布 | Excalidraw | Element 模型、绑定、手绘风格、协作 |
| 画布 | Fabric.js / Konva | Object 模型、变换、Group、序列化 |
| 画布 | tldraw | Shape 模型、Binding、Arrow、Asset |

## 原型设计原则

1. **统一抽象**：所有编辑器共享 `Schema / Node / Command / Plugin / Selection` 五大核心抽象
2. **所见即所得**：编辑态即渲染态，预览无需切换
3. **多模式融合**：一个外壳，多种编辑器（文档/画布/流程/表单/思维导图/架构图）
4. **零依赖现有代码**：原型独立运行，跑通后再合并回主项目
5. **可扩展**：通过插件机制注册新编辑器、新节点类型、新属性面板
6. **可序列化**：所有内容可导出为 JSON，可重新加载还原
7. **安全**：动态内容转义、白名单节点、CSS 净化（沿用现有 layoutRenderer 安全设计）

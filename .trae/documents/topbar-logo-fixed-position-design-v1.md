# 顶栏与 Logo 区域固定定位实施文档 v1.0

> 文档状态：已完成 · 实施日期：2026-07-09
> 适用版本：智造全链路管控系统 v1.0+
> 关联文件：`frontend-vue/src/layouts/AppShell.vue`、`frontend-vue/src/styles/responsive.css`、`frontend-vue/src/layouts/AppShell.test.ts`

## 1. 需求背景

登录后，用户在浏览长内容（如 BOM Studio 长树、报表列表、长追溯时间线等）时，期望：

1. **页面顶部区块**（含项目选择、用户信息、退出按钮等顶栏）始终可见，避免每次操作都需要滚动到顶部。
2. **Logo 区域**（左侧侧边栏顶部的「智造系统」品牌区）始终可见，便于随时切换主导航。
3. 主体内容不被遮挡，使用时不会出现页面跳动或布局错位。
4. 桌面端和移动端均能正确显示。
5. 固定区域背景不透明，避免下方滚动内容产生视觉干扰。
6. 切换折叠/展开状态时，平滑过渡，无跳动。

## 2. 实施方案

### 2.1 核心技术方案

采用 `position: fixed` 固定定位 + `padding/margin` 补偿 + `transition` 平滑过渡：

| 区域 | 定位 | 偏移 | 备注 |
| --- | --- | --- | --- |
| 顶栏（`.app-topbar`） | `position: fixed` | `top: 0; left: 0; right: 0` | z-index: 1001 |
| 侧边栏（`.app-sidebar`） | `position: fixed` | `top: var(--topbar-height); left: 0; bottom: 0` | z-index: 1000；移动端通过 transform 隐藏/显示 |
| 内容区（`.app-content`） | 静态 | `padding-top: var(--topbar-height)` 桌面端加 `margin-left: var(--sidebar-width)` | 侧边栏折叠时 margin-left 切换为 `var(--sidebar-collapsed)` |

### 2.2 触发条件

通过 `computed` 派生 `isAuthenticated`：

```typescript
const isAuthenticated = computed(() => auth.isLoggedIn)
```

只有登录后才应用 `is-sticky` 类。模板中条件绑定：

- `.app-topbar` → `:class="{ 'is-sticky': isAuthenticated }"`
- `.app-sidebar` → `:class="{ 'is-sticky': isAuthenticated, ... }"`
- `.app-content` → `:class="{ 'is-sticky': isAuthenticated, 'is-sidebar-collapsed': collapsed }"`

注：`AppShell` 由 `router/index.ts` 中 `requiresAuth: true` 守卫保护，登录前不会挂载；这里保留 `isAuthenticated` 判断以满足「登录状态验证后立即应用」语义，并便于未来扩展（如未登录预览态）。

### 2.3 样式规格

**顶栏 `.app-topbar.is-sticky`**

```css
position: fixed;
top: 0;
left: 0;
right: 0;
z-index: 1001;
background: rgba(15, 23, 42, 0.98) !important;  /* 接近不透明，避免视觉穿透 */
backdrop-filter: blur(16px) saturate(140%);
-webkit-backdrop-filter: blur(16px) saturate(140%);
box-shadow: 0 2px 12px rgba(0, 0, 0, 0.28);       /* 与下方内容分隔 */
```

**侧边栏 `.app-sidebar.is-sticky`**

```css
position: fixed;
top: var(--topbar-height);
left: 0;
bottom: 0;
width: var(--sidebar-width);
height: calc(100vh - var(--topbar-height));
z-index: 1000;
background: rgba(30, 41, 59, 0.98) !important;
backdrop-filter: blur(16px) saturate(140%);
-webkit-backdrop-filter: blur(16px) saturate(140%);
box-shadow: 2px 0 12px rgba(0, 0, 0, 0.22);
```

- 折叠态：`.app-sidebar.is-sticky.is-collapsed { width: var(--sidebar-collapsed); }`
- 移动端隐藏：`.app-sidebar.is-sticky.is-mobile-hidden { transform: translateX(-100%); }`
- 移动端显示：`.app-sidebar.is-sticky.is-mobile-visible { transform: translateX(0); }`

**内容区 `.app-content.is-sticky`**

```css
padding-top: calc(var(--topbar-height) + var(--space-md)) !important;  /* 桌面端 56+16 */
margin-left: 0;                                                       /* 移动端不偏移 */

@media (min-width: 1024px) {
  .app-content.is-sticky { margin-left: var(--sidebar-width); }
  .app-content.is-sticky.is-sidebar-collapsed { margin-left: var(--sidebar-collapsed); }
}

@media (max-width: 1023px) {
  .app-content.is-sticky {
    margin-left: 0;
    padding-top: calc(var(--topbar-height) + var(--space-sm)) !important;  /* 移动端 56+8 */
  }
}
```

### 2.4 平滑过渡

所有相关元素声明 `transition`：

- 顶栏：`background-color 0.3s ease, box-shadow 0.3s ease, transform 0.3s ease`
- 侧边栏：`top 0.3s ease, transform 0.3s ease, width 0.3s ease, height 0.3s ease`
- 内容区：`padding-top 0.3s ease, margin-left 0.3s ease`

侧边栏展开/折叠、内容区边距切换时均以 0.3s 平滑过渡。

### 2.5 移动端兼容

`responsive.css` 中将 `.app-sidebar.is-mobile-hidden` 和 `.app-sidebar.is-mobile-visible` 的 `top` 由 `0` 改为 `var(--topbar-height)`，确保移动端侧边栏显示时不会覆盖固定顶栏。

底部导航 `.app-bottom-nav` 仍以 `position: fixed` 显示在屏幕底部（`bottom: 0`），与顶栏独立。

## 3. 验证结果

### 3.1 单元测试

`frontend-vue/src/layouts/AppShell.test.ts` 新增 7 条测试用例：

| # | 用例 | 期望结果 |
| --- | --- | --- |
| 1 | 登录后顶栏应用 is-sticky 类（桌面端） | `.app-topbar` 包含 `is-sticky` |
| 2 | 未登录时不应用 is-sticky 类 | `.app-topbar` 不含 `is-sticky` |
| 3 | 登录后侧边栏应用 is-sticky 类（桌面端） | `.app-sidebar` 包含 `is-sticky` |
| 4 | 登录后内容区应用 is-sticky 类（桌面端） | `.app-content` 包含 `is-sticky` |
| 5 | 桌面端登录后内容区应用 is-sidebar-collapsed 类（折叠时） | 折叠切换后 `.app-content` 包含 `is-sidebar-collapsed` |
| 6 | 移动端登录后顶栏应用 is-sticky 类 | `.app-topbar` 包含 `is-sticky` |
| 7 | 移动端登录后侧边栏应用 is-sticky 类 | `.app-sidebar` 包含 `is-sticky` |

执行结果：

```
RUN  v2.1.9 D:/dev/manufacturing-base-trae/frontend-vue
 ✓ src/layouts/AppShell.test.ts (28 tests) 973ms
 Test Files  1 passed (1)
      Tests  28 passed (28)
```

### 3.2 浏览器 E2E 验证

通过浏览器实测（http://localhost:15057/，admin / admin123）：

1. **登录后仪表盘**：顶栏、侧边栏与 Logo 区域正确显示在顶部和左侧。
2. **滚动内容区**：`window.scrollTo(0, 500)` 和 `window.scrollTo(0, 1200)` 后，截图中顶栏（智造全链路管控系统）和侧边栏（智造系统 + 导航）仍稳定显示在原位置，主体内容正常滚动。
3. **BOM Studio 页面**：固定定位同样生效，长内容滚动时顶栏与 Logo 区域不消失。
4. **侧边栏折叠**：点击切换按钮后，菜单文字隐藏、仅图标显示；内容区平滑扩展，无跳动。
5. **背景不透明**：固定区域使用 `rgba(..., 0.98)` + `backdrop-filter: blur(16px) saturate(140%)`，下方滚动内容无视觉穿透。

## 4. 影响范围

| 文件 | 修改类型 | 说明 |
| --- | --- | --- |
| `frontend-vue/src/layouts/AppShell.vue` | 修改 | 新增 `isAuthenticated` 计算属性、模板 `is-sticky` 类绑定、`.is-sticky` 样式块、`.app-content` 折叠态过渡 |
| `frontend-vue/src/styles/responsive.css` | 修改 | 移动端侧边栏 `top` 偏移由 `0` 改为 `var(--topbar-height)` |
| `frontend-vue/src/layouts/AppShell.test.ts` | 修改 | `authState` 增补 `isLoggedIn` 字段、`beforeEach` 重置；新增 7 条固定定位测试 |

## 5. 后续可拓展

- 顶栏滚动后自动隐藏、下拉再出现的「智能隐藏」效果（类似 macOS 顶栏）。
- 多账号切换下顶栏用户信息快速切换。
- 顶栏主题色与暗色/亮色模式联动。

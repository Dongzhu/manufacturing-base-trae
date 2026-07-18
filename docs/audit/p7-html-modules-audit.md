# P7 HTML 模块安全审计报告

- 审计日期：2026-07-05
- 审计类型：只读静态分析（未修改任何源代码）
- 审计范围：3 个独立 HTML 模块
- 审计依据：XSS、postMessage、iframe 沙箱、JWT 传输、CSP、SRI、DOM 型注入、代码质量

## 审计目标文件概览

| # | 文件路径 | 大小 | 行数 | 风险等级 |
|---|---------|------|------|---------|
| 1 | `d:\dev\manufacturing-base-trae\bom-studio-v4\bom-studio-v4.html` | 128.9 KB (128,901 B) | 2,101 | Low |
| 2 | `d:\dev\manufacturing-base-trae\bom-deep-design\bom-deep-design.html` | 67.1 KB (67,067 B) | 1,541 | Minimal |
| 3 | `d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html` | 107.3 KB (107,295 B) | 2,825 | Critical |

总体结论：**bom-studio-v3.html 风险最高**，含未校验的 postMessage 接收器、明文 JWT 通过 postMessage 传输并写入 localStorage、后端数据未转义写入 innerHTML 等多处严重缺陷；其余两个文件因数据源为静态常量且无外部输入面，实际风险较低，但仍存在 CSP/SRI 缺失等共性问题。

---

## 文件 1：bom-studio-v4/bom-studio-v4.html

### 模块特征
- 自包含演示页，`BOM_DATA` 为硬编码常量（line 546）
- 无 `fetch` / `XMLHttpRequest` / `postMessage` / `URLSearchParams` / `localStorage` / `sessionStorage` 调用
- 无任何外部数据输入面，所有渲染均基于可信静态数据
- 树节点渲染使用 `textContent`（line 937），安全

### 安全风险

| 等级 | 风险 | 位置 | 说明 |
|------|------|------|------|
| Medium | 外部 CDN 脚本无 SRI | line 540-541 | `https://cdnjs.cloudflare.com/ajax/libs/three.js/r128/three.min.js` 与 `https://cdn.jsdelivr.net/npm/three@0.128.0/examples/js/controls/OrbitControls.js` 均未添加 `integrity` 属性；CDN 被劫持时可直接注入恶意脚本。three.js r128 版本较旧，存在已知 CVE。 |
| Medium | 无 CSP | 全文 | 未声明任何 `Content-Security-Policy`（meta 或头），无法缓解 XSS 与内联脚本注入。 |
| Low | 大量内联事件处理器 | 全文（38 处 `onclick=`） | 例如 line 270-362、line 280-336；阻断严格 CSP 部署，且若未来引入动态数据易转为 XSS 注入面。 |
| Low | innerHTML 写入模式（XSS-ready） | line 885, 906, 1021, 1115, 1159, 1192, 1320, 1414, 1421, 1442-1448, 1502, 1514, 1603, 1858, 2047, 2068, 2102, 2115, 2154, 2165 | 当前数据源 `BOM_DATA` 为可信常量，不可利用；但 line 1320 (`subSel.innerHTML = ...${s.code}...${s.name}...`) 与 line 1443-1448 (`results.innerHTML = ...${m.node.name}...${m.bomName}...`) 是典型 XSS-ready 模板，一旦数据源切换为后端/用户输入立即转化为 High 风险。 |
| Low | 无 X-Frame-Options / frame-ancestors | 全文 | 若被宿主 iframe 嵌入，缺少 clickjacking 防护。 |

### 代码质量问题
- 3D 资源释放处理较规范（line 1761 `renderer.dispose()` + `removeEventListener`）。
- `requestAnimationFrame` 调用（line 1885、1898、1900、1917、1919）局部使用，未持久化 id，但都在动画结束自停，影响可控。
- 全文单文件、无模块化，维护性较差，但符合"独立模块"设计意图。

### 修复建议
1. 为两处 CDN 引用补 `integrity` + `crossorigin="anonymous"`；考虑升级 three.js 至当前稳定版。
2. 增加 CSP meta：`<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self' cdnjs.cloudflare.com cdn.jsdelivr.net; ...">`。
3. 将 38 处内联 `onclick` 迁移为 `addEventListener` 绑定，为后续严格 CSP 铺路。
4. 对 line 1320、1443 等模板统一引入 `escapeHtml()` 工具函数，对 `${s.name}`、`${m.node.name}` 等插值转义，避免未来数据源变更触发 XSS。
5. 若该页会被宿主 iframe 嵌入，应通过宿主在响应头补 `X-Frame-Options: SAMEORIGIN` 或 CSP `frame-ancestors`。

---

## 文件 2：bom-deep-design/bom-deep-design.html

### 模块特征
- 最干净的一个模块
- 无 `innerHTML` / `outerHTML` / `document.write` / `eval` / `new Function`
- 无 `postMessage` / `addEventListener('message')` / `fetch` / `XMLHttpRequest`
- 无 `localStorage` / `sessionStorage` / `jwt` / `token` / `Authorization`
- 无 `location.search` / `location.hash` / `URLSearchParams`
- 无内联事件处理器（`onclick=` 等 0 处）
- 无外部 CDN / 脚本引用（完全离线自包含）
- 无 `<iframe>` / `window.open`

### 安全风险

| 等级 | 风险 | 位置 | 说明 |
|------|------|------|------|
| Low | 无 CSP | 全文 | 仅 `charset` 与 `viewport` 两个 meta，未声明 CSP。虽然当前无攻击面，仍建议补防御性 CSP。 |
| Low | 无 X-Frame-Options / frame-ancestors | 全文 | 缺少 clickjacking 防护。 |

### 代码质量问题
- 未发现显著代码质量问题。该模块无动态数据流，结构清晰。

### 修复建议
1. 补防御性 CSP meta（即便当前无攻击面，纵深防御仍有价值）。
2. 若被宿主 iframe 嵌入，由宿主补 `frame-ancestors`。

---

## 文件 3：bom-editor-v2/bom-studio-v3.html（最高风险）

### 模块特征
- 完整的后端集成模块：含 `fetch` API 客户端（line 1262-1316）、JWT Bearer 鉴权（line 1265）、`localStorage` 持久化（line 1244、1827、3025、3033）
- postMessage 双向通信（line 1754-1842）：与父窗口交互接收 token、BOM 数据、主题、选择指令
- URL 参数读取（line 1573-1578）：`theme`、`productId`、`bomId`
- 外部 CDN：three.js 0.158.0（line 7）
- 25 处内联 `onclick` 处理器
- 13 处 `innerHTML` 写入，多处流入后端不可信数据

### 安全风险

#### Critical

| 风险 | 位置 | 说明 |
|------|------|------|
| postMessage 接收器无 origin / source 校验 | line 1782-1841 | `window.addEventListener('message', async function(e) {...})` 全程未引用 `e.origin` 或 `e.source`，任意页面只要能让该模块加载（例如通过 iframe 嵌入、或浏览器扩展注入）即可向其投递伪造消息。任何恶意网页可触发 `bom-studio:load`（覆盖 currentBom）、`bom-studio:select`、`bom-studio:theme`、`bom-studio:token`、`bom-studio:refresh` 等分支。 |
| postMessage 目标 origin 通配 | line 1756 | `window.parent.postMessage({ type, ...data }, '*')` 将所有外发消息（含可能携带的 BOM 数据、saved 通知中的 name 等）发往任意 origin，若父窗口被重定向或替换，敏感数据可泄漏给任意域。 |
| JWT 明文经 postMessage 传输并写入 localStorage | line 1824-1831, 1244, 1827 | 接收 `bom-studio:token` 后 `accessToken = msg.token; localStorage.setItem(LS_KEY_TOKEN, accessToken);`。结合上述无 origin 校验，任意源可向该模块投递伪造 token（劫持鉴权），亦可诱导该模块用攻击者控制的 token 发起请求。同时 token 落地 localStorage，一旦发生 XSS 即可被窃取。 |

#### High

| 风险 | 位置 | 说明 |
|------|------|------|
| 后端数据未转义写入 innerHTML（DOM 型 XSS） | line 2245-2253（`renderNode`）、line 2568-2571（`addAnnotation`）、line 2742（`renderTreeNode`）、line 2808-2813（自定义字段） | `<div class="node-name">${node.name}</div>`、`<span class="node-code">${node.code \|\| ''}</span>`、`<strong>${name}</strong>`、`<span class="custom-field-key">${k}</span>` 等模板直接插值。`node.name` / `node.code` / `node.spec` / 自定义字段 key/val 全部源自后端 API 响应（line 1372-1376 `convertBackendTreeToInternal` 无任何转义）或 postMessage `bom-studio:load` payload（line 1789-1803）。后端 BOM 节点名如 `<img src=x onerror=alert(document.cookie)>` 将直接执行。 |
| postMessage payload 注入 DOM | line 1789-1803 → 上述 innerHTML sinks | `bom-studio:load` 分支直接 `currentBom = convertBackendTreeToInternal(payload.bom...)` 后 `renderAll()`，攻击者（结合无 origin 校验）可投递含恶意 `name`/`code` 的 BOM 树触发存储型/反射型 XSS。 |
| 节点 id 插值进内联事件处理器 | line 2739、line 1873 | `onclick="selectNode('${node.id}', {center: true})"` 与 `ondragstart="onDragStart(event, '${c.id}')"`。`node.id` 来自后端（line 1379 `'node-' + (node.id || idCounter.val)`，若后端 `id` 含单引号或 `')` 可断出 JS 上下文执行任意代码。`c.id` 当前源自硬编码 `COMPONENT_LIBRARY`（line 1083），暂不可利用，但模式脆弱。 |

#### Medium

| 风险 | 位置 | 说明 |
|------|------|------|
| 外部 CDN 脚本无 SRI | line 7 | `https://cdn.jsdelivr.net/npm/three@0.158.0/build/three.min.js` 未加 `integrity`，CDN 被劫持即整站沦陷。 |
| 无 CSP | 全文 | 未声明 CSP，无法缓解上述 XSS 与内联脚本注入。 |
| 25 处内联事件处理器 | 全文 | 阻断严格 CSP 部署；与 line 2739 等 id 插值叠加放大注入风险。 |
| URL 参数 `theme` 未限制取值 | line 1573-1575 | 当前 `applyTheme` 仅做 `theme === 'dark' ? 'dark' : 'light'` 三元判断（line 1773），未写入 DOM，属安全；但若后续扩展为 class 或样式插值，需重新评估。 |
| localStorage 存储敏感 BOM 数据 | line 3025、3033 | Demo 模式与保存失败降级均将完整 BOM 写入 localStorage；若 BOM 含敏感工艺/成本数据，存在泄漏面（XSS 可读、物理访问可读）。 |

#### Low

| 风险 | 位置 | 说明 |
|------|------|------|
| 无 X-Frame-Options / frame-ancestors | 全文 | 该模块被设计为可被父窗口 iframe 嵌入，但本身不约束嵌入方，易被恶意页面 clickjack 进而利用 postMessage 漏洞。 |
| `animationId` 未取消（内存泄漏） | line 1249、2690 | `animationId = requestAnimationFrame(animate)` 设置后从未调用 `cancelAnimationFrame`；3D 场景重建或页面卸载时旧循环可能持续。 |
| `sendParent` 吞异常 | line 1755-1757 | `try {...} catch(e) {}` 静默吞错，调试与监控盲区。 |
| token 等待超时无清理 | line 1625-1629 | `v4TokenWaitTimeout` 在收到 token 时清理（line 1828），但若从未收到 token，定时器仅触发一次后未置 null（影响小）。 |
| 错误消息拼接 `err.message` | line 3034 | `'保存到服务器失败，已保存到本地: ' + err.message` 经 `toast()` 调用，而 `toast` 使用 `textContent`（line 1528），安全；但后端返回的错误消息会原样展示给用户，可能泄漏内部细节。 |

### 代码质量问题
1. **错误处理**：API 层 try/catch 较完整（line 1271-1288），但 `sendParent` 静默吞错（line 1757）。
2. **边界检查**：`convertBackendTreeToInternal` 对多种后端格式做了兼容（line 1354-1363），但未对 `node.name`/`node.code` 长度与字符集做校验。
3. **内存管理**：3D 资源 `dispose` 在 v4 中有处理，本文件未见几何体/材质显式释放，仅 `renderer` 未跟踪 `animationId` 取消。
4. **postMessage 协议**：消息类型用 `bom-studio:` 前缀约定，但无版本协商、无 schema 校验、无重放保护。
5. **状态机**：`v4BackendConnected` / `accessToken` / `isDirty` 等全局态散落，并发消息（如连续 `bom-studio:token`）可能产生竞态。

### 修复建议（按优先级）

**P0（必须立即修复）**

1. **postMessage 接收器加 origin 白名单**：
   ```js
   const ALLOWED_ORIGINS = ['https://your-host.example.com', 'https://trusted-parent.example.com'];
   window.addEventListener('message', async function(e) {
     if (!ALLOWED_ORIGINS.includes(e.origin)) return;       // 严格校验来源
     if (e.source !== window.parent) return;                // 限定为父窗口
     // ...原有逻辑
   });
   ```
2. **postMessage 外发限定 origin**：将 line 1756 的 `'*'` 替换为已知父窗口 origin，或通过 `bom-studio:ready` 时由父窗口先告知其 origin。
3. **JWT 传输改造**：
   - 优先：父窗口通过 HttpOnly Cookie 下发 token，子页面 `fetch` 时 `credentials: 'include'`，避免 token 经 postMessage/JS 可见。
   - 次优：若必须 postMessage 传递，必须叠加 origin 校验（见 P0-1），且 token 仅保存在内存变量，不写入 localStorage。
   - 移除 `localStorage.setItem(LS_KEY_TOKEN, ...)`（line 1827）与 `localStorage.getItem(LS_KEY_TOKEN)`（line 1244）。

**P1（高危修复）**

4. **统一转义工具 + 替换所有 innerHTML 插值**：
   ```js
   const escapeHtml = (s) => String(s ?? '').replace(/[&<>"']/g,
     c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
   ```
   对 line 2245-2253、2568-2571、2742、2808-2813 等所有 `${node.name}` / `${node.code}` / `${k}` / `${allFields[k]}` 全部包裹 `escapeHtml(...)`。
5. **节点 id 改用 `data-*` 属性 + `addEventListener`**：移除 line 2739、1873 的内联 `onclick="selectNode('${node.id}'...)"`，改为 `el.dataset.nodeId = node.id; el.addEventListener('click', () => selectNode(node.id, {center:true}))`，杜绝 id 字符断出 JS 上下文。
6. **postMessage payload schema 校验**：`bom-studio:load` 分支对 `payload.bom` 做结构校验（必填字段、类型、长度上限），拒绝异常结构。

**P2（中危加固）**

7. **CDN 加 SRI**：为 line 7 的 three.js 计算 SHA-384 哈希并加 `integrity` + `crossorigin="anonymous"`。
8. **部署 CSP**：建议 `<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self' cdn.jsdelivr.net; connect-src 'self' https://your-api.example.com; frame-ancestors 'self'; ...">`；同步移除全部 25 处内联 `onclick`。
9. **`frame-ancestors`**：由宿主通过响应头约束可嵌入该模块的父域。
10. **BOM 数据 localStorage 加密或禁用**：评估是否真的需要本地持久化；若需要，至少对敏感字段脱敏。

**P3（低危/代码质量）**

11. 3D 场景重建时调用 `cancelAnimationFrame(animationId)` 并 `geometry.dispose()` / `material.dispose()`。
12. `sendParent` 的 catch 块至少 `console.warn` 一行，便于排查。
13. `v4TokenWaitTimeout` 触发后置 null；考虑用 Promise 替代 setTimeout 轮询。
14. 后端错误消息 `err.message` 在 `toast` 前做白名单过滤或截断。

---

## 跨文件共性问题

| 共性问题 | 文件 1 | 文件 2 | 文件 3 | 建议 |
|---------|--------|--------|--------|------|
| 无 CSP meta | 是 | 是 | 是 | 三文件均补防御性 CSP |
| 无 X-Frame-Options / frame-ancestors | 是 | 是 | 是 | 由宿主在响应头统一注入 |
| CDN 无 SRI | 是（2 处） | 否 | 是（1 处） | 全部补 `integrity` |
| 内联事件处理器 | 38 处 | 0 | 25 处 | 迁移至 `addEventListener` |
| innerHTML 模板插值未转义 | 22 处（静态数据） | 0 | 13 处（动态数据） | 引入 `escapeHtml` 工具统一包裹 |

## 修复优先级总览

| 优先级 | 文件 | 项 |
|--------|------|----|
| P0 | bom-studio-v3.html | postMessage origin/source 校验、JWT 传输与存储改造 |
| P1 | bom-studio-v3.html | innerHTML 转义、节点 id 内联处理器替换、payload schema 校验 |
| P2 | 全部 | CDN SRI、CSP、frame-ancestors、移除内联 onclick |
| P3 | bom-studio-v3.html | 3D 资源释放、错误处理、定时器清理 |

## 审计方法说明

- 仅做只读静态分析，未修改任何源代码。
- 使用 Grep 搜索关键模式：`innerHTML`、`outerHTML`、`document.write`、`eval(`、`new Function`、`postMessage`、`addEventListener('message'`、`sandbox`、`frame-ancestors`、`Content-Security-Policy`、`jwt`、`token`、`localStorage`、`sessionStorage`、`fetch(`、`XMLHttpRequest`、`location.search`、`URLSearchParams`、`onclick=`、`integrity=`、`crossorigin`、`requestAnimationFrame` 等。
- 对命中行使用 Read 工具读取上下文（典型读取 10-90 行）以判定数据流与可利用性。
- 未执行动态运行时验证；如需运行时确认，可进一步启用 TRAE-debugger 流程。

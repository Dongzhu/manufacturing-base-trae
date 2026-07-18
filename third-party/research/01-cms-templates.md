# 01 - CMS 建站系统模板与区块设计

> 研究对象：WordPress Gutenberg、DedeCMS、ThinkPHP
> 目标：提炼"模板引擎 + 区块/字段 + 主题/频道模型"三大设计模式，为统一抽象提供参考。

---

## 1. WordPress Gutenberg（古腾堡区块编辑器）

### 1.1 核心数据模型：Block

Gutenberg 把一切内容都抽象为 **Block**。一篇文章 = Block 数组。

```typescript
// 简化的 Block 结构（源自 @wordpress/blocks PHP+JS 双端）
interface Block {
  clientId: string        // 唯一 ID（前端生成）
  name: string            // 'core/paragraph' | 'core/columns' | 'my-plugin/cta'
  isValid: boolean
  attributes: Record<string, any>  // 区块属性（由 schema 定义）
  innerBlocks: Block[]    // 嵌套子区块（关键！支持树形）
  innerHTML: string       // 序列化后的 HTML
  innerContent: string[]  // 与 innerBlocks 对齐的内容片段
}
```

### 1.2 Block 类型注册（registerBlockType）

```javascript
registerBlockType('my-plugin/cta', {
  title: 'Call to Action',
  icon: 'megaphone',
  category: 'widgets',
  attributes: {
    text: { type: 'string', source: 'html', selector: 'a' },
    url:  { type: 'string', source: 'attribute', selector: 'a', attribute: 'href' },
  },
  supports: {
    align: true,
    html: false,
    color: { background: true, text: true },
    spacing: { margin: true, padding: true },
  },
  edit: ({ attributes, setAttributes }) => <EditableBlock {...} />,
  save: ({ attributes }) => <a href={attributes.url}>{attributes.text}</a>,
})
```

**关键设计**：
- `attributes.source` 声明属性如何从 HTML 中提取/写回 → **序列化双向绑定**
- `supports` 声明区块支持哪些通用能力（对齐/颜色/间距）→ **能力声明式**
- `edit` / `save` 分离 → **编辑态与渲染态分离但同源**
- `InnerBlocks` 允许区块嵌套 → **树形结构**

### 1.3 区块目录（Block Directory）与变体（Variations）

- **Block Directory**：在线搜索安装区块插件（WP 5.5+）
- **Block Variations**：同一区块的预设变体，例如 `core/columns` 的 1/2、1/3 布局
- **Block Styles**：纯样式变体（不改属性，只改 className）

### 1.4 模板层级与主题

WordPress 主题通过**模板层级**决定加载哪个 PHP 文件：
```
single-{post-type}.php → single.php → singular.php → index.php
archive-{post-type}.php → archive.php → index.php
```
**模式**：**模板按"类型 + 上下文"匹配**，回退到通用模板。

### 1.5 短代码（Shortcode）→ 区块演进

```php
[gallery ids="1,2,3"]   // 旧式短代码
<!-- wp:gallery {"ids":[1,2,3]} /-->  // 新式区块注释（HTML 中保留可逆序列化）
```
**关键**：区块以 HTML 注释形式存储，**普通 HTML 渲染不丢失结构**，可双向解析。

---

## 2. DedeCMS（织梦 CMS）

### 2.1 模板标签体系

DedeCMS 用 `{dede:xxx}` 标签在 HTML 中嵌入动态逻辑：

```html
<!-- 列表标签 -->
{dede:arclist typeid='1' row='10' titlelen='40' orderby='pubdate'}
  <li><a href="[field:arcurl/]">[field:title/]</a> - [field:pubdate function="MyDate('Y-m-d',@me)"/]</li>
{/dede:arclist}

<!-- 字段标签 -->
{dede:field name='title'/}
{dede:field.body/}

<!-- 全局变量 -->
{dede:global.cfg_webname/}
```

**设计要点**：
- **标签 = 组件**：每个标签有属性 + 内容模板 + 数据源
- **`[field:xxx/]` 占位符**：在标签内容中引用数据字段
- **`function="..."` 过滤器**：字段值经函数处理（类似 Vue filter）
- **嵌套支持**：标签可嵌套，内层可引用外层数据

### 2.2 频道模型（Channel Type）与自定义字段

DedeCMS 的核心是**频道模型**：
- **文章模型**：title, writer, source, body, ...
- **图片模型**：title, litpic, imgurls, ...
- **商品模型**：title, price, stock, ...

每个频道可**自定义字段**（addon 表），后台表单自动生成。
**模式**：**Schema 驱动的字段定义 + 自动表单生成**（与 Formily 同源思想）。

### 2.3 标签库（Tag Library）

DedeCMS 把常用标签封装为类（PHP）：
```php
class ArclistTag extends TagLib {
  function Arclist($atts, $refObj, $fields) {
    // 解析属性、查询数据库、渲染内容
  }
}
```
**模式**：**标签 = 服务端组件**，属性即 Props，内容即 Slot。

---

## 3. ThinkPHP 模板引擎

### 3.1 模板标签语法

```html
<!-- 变量 -->
{$user.name}
{$user.name|default='匿名'}

<!-- 函数过滤 -->
{$create_time|date='Y-m-d',###}

<!-- 条件 -->
{if condition="$status eq 1"} 启用 {else /} 禁用 {/if}

<!-- 循环 -->
{volist name="list" id="vo" key="i"}
  <li>{$i}. {$vo.title}</li>
{/volist}

<!-- 包含 -->
{include file="public/header" /}

<!-- 继承 -->
{extend name="base" /}
{block name="content"} 内容 {/block}
```

### 3.2 模板继承与 Block

ThinkPHP 支持**模板继承**（类似 Django/Django）：
```html
<!-- base.html -->
<html>
  <body>
    {block name="header"}默认头部{/block}
    {block name="content"}默认内容{/block}
  </body>
</html>

<!-- page.html -->
{extend name="base" /}
{block name="content"}覆盖内容{/block}
```
**模式**：**布局槽位（Slot）+ 子模板覆盖**，与 Vue `<slot>` 同源。

### 3.3 Taglib（自定义标签库）

```php
namespace app\common\taglib;
use think\template\TagLib;
class My extends TagLib {
  protected $tags = [
    'slider' => ['attr' => 'id,name', 'close' => 1],
  ];
  public function tagSlider($tag, $content) {
    return '<?php echo \app\common\Slider::render(' . $tag['id'] . '); ?>';
  }
}
```
**模式**：**自定义标签 = 编译期组件**，模板编译为 PHP 代码。

---

## 4. 三大 CMS 模式提炼

| 模式 | WordPress | DedeCMS | ThinkPHP |
|------|-----------|---------|----------|
| 内容单元 | Block（树形） | 标签 + 字段 | 标签 + 变量 |
| 字段定义 | attributes schema | 频道模型 + 自定义字段 | 模型属性 |
| 嵌套 | InnerBlocks | 标签嵌套 | volist 嵌套 |
| 复用 | 区块变体/样式 | 标签库 | Taglib |
| 布局 | 模板层级 | 模板文件 | extend + block |
| 序列化 | HTML 注释（可逆） | PHP 渲染 | PHP 编译 |
| 表单生成 | 区块属性面板 | 频道字段后台表单 | 模型属性自动表单 |

## 5. 对原型的启示

1. **统一 Block 模型**：所有内容都是 `Block { id, type, attributes, children }`
2. **Schema 驱动属性**：每个 Block 类型声明属性 schema，属性面板自动生成
3. **嵌套即树**：Block 可嵌套，对应树形图层
4. **编辑/渲染同源**：`edit` 与 `save` 共用 schema，避免双份维护
5. **可逆序列化**：JSON ↔ HTML 双向转换（参考 Gutenberg 注释方案）
6. **模板继承**：支持 `extend + block` 槽位机制，复用布局
7. **标签库即组件库**：DedeCMS 标签库 = Vue 组件库 = Block 目录

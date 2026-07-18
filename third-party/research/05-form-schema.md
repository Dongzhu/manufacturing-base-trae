# 05 - Schema 驱动表单（Form Schema）

> 研究对象：Formily、form.io、FormRender、JSON Schema Form
> 目标：提炼"JSON Schema + 字段类型 + Reactions 联动 + Designer 设计器"四大能力。

---

## 1. Formily（阿里表单引擎）

Formily 是国内最成熟的 Schema 驱动表单方案，含 `@formily/core`、`@formily/vue`、`@formily/designable`。

### 1.1 三大核心模型

```typescript
// Field：字段
interface Field {
  path: FormPath          // 'user.name'
  value: any
  initialValue: any
  visible: boolean
  display: 'visible' | 'hidden' | 'none'
  editable: boolean
  readOnly: boolean
  errors: string[]
  warnings: string[]
  validator: Validator
  reactions: Reaction[]   // 联动
}

// ArrayField：数组字段（表格/列表）
interface ArrayField extends Field {
  value: any[]
  push(value): void
  remove(index): void
  move(from, to): void
}

// VoidField：纯展示字段（不存值，如分组标题）
interface VoidField {
  path: FormPath
  visible: boolean
  display: 'visible' | 'hidden' | 'none'
}
```

**关键设计**：
- **Field / ArrayField / VoidField 三类**：值字段、数组字段、纯展示字段
- **路径寻址**：`'user.addresses.0.city'` 树形路径
- **状态机**：visible/display/editable/readOnly 多维状态

### 1.2 JSON Schema 描述

```json
{
  "type": "object",
  "properties": {
    "name": {
      "type": "string",
      "title": "姓名",
      "x-decorator": "FormItem",
      "x-component": "Input",
      "x-component-props": { "placeholder": "请输入" },
      "x-validator": { "required": true, "max": 20 }
    },
    "age": {
      "type": "number",
      "title": "年龄",
      "x-component": "NumberPicker",
      "x-reactions": {
        "dependencies": ["name"],
        "fulfill": {
          "state": { "visible": "{{$deps[0] !== ''}}" }
        }
      }
    }
  }
}
```

**关键扩展字段**（Formily 在标准 JSON Schema 上扩展）：
- `x-decorator`：装饰器组件（通常是 FormItem，包 label/error）
- `x-component`：字段组件
- `x-component-props`：组件 props
- `x-reactions`：联动规则
- `x-validator`：校验规则

### 1.3 Reactions 联动（核心）

```json
{
  "x-reactions": {
    "dependencies": ["type", "amount"],
    "fulfill": {
      "state": {
        "visible": "{{$deps[0] === 'special'}}",
        "value": "{{$deps[1] * 1.1}}"
      },
      "schema": {
        "title": "{{$deps[0] === 'special' ? '特殊金额' : '普通金额'}}"
      },
      "run": "console.log($self.value)"
    }
  }
}
```

**模式**：
- **dependencies**：声明依赖字段
- **fulfill.state**：修改自身状态（visible/value/...）
- **fulfill.schema**：修改自身 schema（title/props/...）
- **fulfill.run**：执行副作用
- **`{{$deps[0]}}` 表达式**：依赖值注入，类似 Vue 计算属性

### 1.4 Designer（设计器）

`@formily/designable` 提供表单设计器：
- **ComponentTreeWidget**：组件树（拖拽排序）
- **DesignerWidget**：画布
- **SettingsPanel**：属性面板
- **ComponentPanel**：组件库

设计器输出 Schema，运行时用 `SchemaField` 渲染。

---

## 2. form.io

form.io 用更扁平的 JSON 描述表单：

```json
{
  "title": "User Form",
  "components": [
    {
      "type": "textfield",
      "key": "firstName",
      "label": "First Name",
      "validate": { "required": true, "maxLength": 50 },
      "conditional": { "show": true, "when": "hasName", "eq": true }
    },
    {
      "type": "select",
      "key": "country",
      "label": "Country",
      "data": { "values": [{ "value": "us", "label": "USA" }] }
    }
  ]
}
```

**特点**：
- **扁平 components 数组**（非嵌套 schema）
- **conditional 联动**：`{ show, when, eq }` 简单三元
- **data 数据源**：下拉/单选数据源声明

---

## 3. JSON Schema Form（标准方案）

```json
{
  "schema": {
    "type": "object",
    "properties": {
      "name": { "type": "string", "title": "Name" }
    }
  },
  "uiSchema": {
    "name": { "ui:widget": "text", "ui:help": "Your full name" }
  }
}
```

**模式**：**schema + uiSchema 分离**，数据约束与 UI 表现解耦。

---

## 4. 四大表单模式提炼

| 能力 | Formily | form.io | JSON Schema Form |
|------|---------|---------|------------------|
| Schema | JSON Schema + x- 扩展 | 扁平 components | schema + uiSchema |
| 字段类型 | Field/ArrayField/VoidField | components | 标准 JSON 类型 |
| 联动 | x-reactions（表达式） | conditional | uiSchema |
| 校验 | x-validator | validate | JSON Schema |
| 设计器 | designable | Form Builder | react-jsonschema-form |
| 运行时 | SchemaField | Formio | Form |

## 5. 对原型的启示

1. **统一 Schema 描述**：`{ type, title, properties, x-component, x-reactions }`
2. **三类字段**：值字段、数组字段、纯展示字段，覆盖表单/列表/分组
3. **联动表达式**：`{{$deps[0]}}` 依赖注入 + 表达式求值
4. **校验内置**：required/max/min/pattern/custom
5. **设计器与运行时分离**：设计器输出 Schema，运行时渲染
6. **组件注册表**：组件名 → Vue 组件，可扩展
7. **路径寻址**：`'user.0.name'` 树形路径，支持嵌套数据
8. **与文档/画布统一**：表单字段也是 Block，可拖入画布

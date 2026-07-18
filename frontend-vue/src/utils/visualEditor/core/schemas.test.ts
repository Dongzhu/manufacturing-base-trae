/**
 * schemas.test.ts
 *
 * 测试 registerAllSchemas() 注册逻辑、EDITOR_TYPES 元信息、contractSchemas re-export。
 * 由于内部 schema 数组未导出，通过 mock registry 来验证注册调用。
 */
import { describe, it, expect, vi, beforeEach, beforeAll } from 'vitest'

const { registerSchemasMock, registerEditorSchemasMock, clearMock } = vi.hoisted(() => ({
  registerSchemasMock: vi.fn(),
  registerEditorSchemasMock: vi.fn(),
  clearMock: vi.fn(),
}))

vi.mock('./registry', () => ({
  registry: {
    registerSchemas: registerSchemasMock,
    registerEditorSchemas: registerEditorSchemasMock,
    clear: clearMock,
  },
}))

import { registerAllSchemas, EDITOR_TYPES } from './schemas'
import { contractSchemas, registerContractSchemas } from './schemas'
import { registry } from './registry'

describe('schemas.ts', () => {
  beforeEach(() => {
    registerSchemasMock.mockClear()
    registerEditorSchemasMock.mockClear()
    clearMock.mockClear()
  })

  describe('registerAllSchemas()', () => {
    it('调用 registry.registerSchemas 一次（合并所有 schema）', () => {
      registerAllSchemas()
      expect(registerSchemasMock).toHaveBeenCalledTimes(1)
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      expect(Array.isArray(all)).toBe(true)
      expect(all.length).toBeGreaterThan(50)
    })

    it('合并的 schema 数组包含文档节点（doc/paragraph/heading 等）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('doc')
      expect(types).toContain('paragraph')
      expect(types).toContain('heading')
      expect(types).toContain('list')
      expect(types).toContain('quote')
      expect(types).toContain('image')
      expect(types).toContain('table')
      expect(types).toContain('divider')
      expect(types).toContain('spacer')
      expect(types).toContain('templateVar')
      expect(types).toContain('codeBlock')
      expect(types).toContain('callout')
      expect(types).toContain('badge')
      expect(types).toContain('pageBreak')
      expect(types).toContain('link')
      expect(types).toContain('imageGallery')
    })

    it('合并的 schema 数组包含报告节点（reportHeader/dataTable/chart 等）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('reportHeader')
      expect(types).toContain('reportFooter')
      expect(types).toContain('dataTable')
      expect(types).toContain('chart')
      expect(types).toContain('metricsCard')
      expect(types).toContain('toc')
      expect(types).toContain('watermark')
      expect(types).toContain('pageNumber')
      expect(types).toContain('dataBlock')
      expect(types).toContain('variableLoop')
      expect(types).toContain('signature')
      expect(types).toContain('quoteBlock')
      expect(types).toContain('sectionHeader')
    })

    it('合并的 schema 数组包含画布节点（canvas/rect/ellipse 等）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('canvas')
      expect(types).toContain('rect')
      expect(types).toContain('ellipse')
      expect(types).toContain('text')
      expect(types).toContain('group')
      expect(types).toContain('line')
      expect(types).toContain('arrow')
      expect(types).toContain('stickyNote')
    })

    it('合并的 schema 数组包含流程图节点（flowGraph/flowNode/edge）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('flowGraph')
      expect(types).toContain('flowNode')
      expect(types).toContain('edge')
    })

    it('合并的 schema 数组包含表单节点（form/field/formItem/button 等）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('form')
      expect(types).toContain('field')
      expect(types).toContain('formItem')
      expect(types).toContain('button')
      expect(types).toContain('formDivider')
      expect(types).toContain('rating')
      expect(types).toContain('slider')
      expect(types).toContain('dateRange')
    })

    it('合并的 schema 数组包含思维导图节点（mindmapRoot/topic）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('mindmapRoot')
      expect(types).toContain('topic')
    })

    it('合并的 schema 数组包含架构图节点（archDiagram/service/database 等）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('archDiagram')
      expect(types).toContain('service')
      expect(types).toContain('database')
      expect(types).toContain('queue')
      expect(types).toContain('actor')
      expect(types).toContain('boundary')
    })

    it('合并的 schema 数组包含合同节点（contractClause/contractSection 等 11 个）', () => {
      registerAllSchemas()
      const all = registerSchemasMock.mock.calls[0][0] as any[]
      const types = all.map((s) => s.type)
      expect(types).toContain('contractClause')
      expect(types).toContain('contractSection')
      expect(types).toContain('contractPartyInfo')
      expect(types).toContain('contractSignBlock')
      expect(types).toContain('contractSchedule')
      expect(types).toContain('scheduleItem')
      expect(types).toContain('contractTableOfContents')
      expect(types).toContain('contractTotalAmount')
      expect(types).toContain('contractRiskAlert')
      expect(types).toContain('contractEffectiveDate')
      expect(types).toContain('contractNumber')
    })

    it('为 6 种编辑器类型调用 registerEditorSchemas', () => {
      registerAllSchemas()
      expect(registerEditorSchemasMock).toHaveBeenCalledTimes(6)
      const editorTypes = registerEditorSchemasMock.mock.calls.map((c) => c[0])
      expect(editorTypes).toContain('document')
      expect(editorTypes).toContain('canvas')
      expect(editorTypes).toContain('flow')
      expect(editorTypes).toContain('form')
      expect(editorTypes).toContain('mindmap')
      expect(editorTypes).toContain('architecture')
    })

    it('document 编辑器包含文档/报告/合同所有节点类型', () => {
      registerAllSchemas()
      const documentCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'document')
      expect(documentCall).toBeDefined()
      const types = documentCall![1] as string[]
      expect(types).toContain('paragraph')
      expect(types).toContain('heading')
      expect(types).toContain('reportHeader')
      expect(types).toContain('chart')
      expect(types).toContain('contractClause')
      expect(types).toContain('contractSection')
    })

    it('canvas 编辑器只包含画布节点类型', () => {
      registerAllSchemas()
      const canvasCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'canvas')
      expect(canvasCall).toBeDefined()
      const types = canvasCall![1] as string[]
      expect(types).toContain('canvas')
      expect(types).toContain('rect')
      expect(types).toContain('ellipse')
      expect(types).toContain('text')
      expect(types).not.toContain('paragraph')
      expect(types).not.toContain('contractClause')
    })

    it('flow 编辑器只包含流程图节点类型', () => {
      registerAllSchemas()
      const flowCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'flow')
      expect(flowCall).toBeDefined()
      const types = flowCall![1] as string[]
      expect(types).toContain('flowGraph')
      expect(types).toContain('flowNode')
      expect(types).toContain('edge')
      expect(types).not.toContain('paragraph')
    })

    it('form 编辑器只包含表单节点类型', () => {
      registerAllSchemas()
      const formCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'form')
      expect(formCall).toBeDefined()
      const types = formCall![1] as string[]
      expect(types).toContain('form')
      expect(types).toContain('field')
      expect(types).toContain('formItem')
      expect(types).toContain('button')
      expect(types).toContain('rating')
      expect(types).toContain('slider')
      expect(types).toContain('dateRange')
      expect(types).not.toContain('paragraph')
    })

    it('mindmap 编辑器只包含思维导图节点类型', () => {
      registerAllSchemas()
      const mindmapCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'mindmap')
      expect(mindmapCall).toBeDefined()
      const types = mindmapCall![1] as string[]
      expect(types).toContain('mindmapRoot')
      expect(types).toContain('topic')
      expect(types).not.toContain('paragraph')
    })

    it('architecture 编辑器只包含架构图节点类型', () => {
      registerAllSchemas()
      const archCall = registerEditorSchemasMock.mock.calls.find((c) => c[0] === 'architecture')
      expect(archCall).toBeDefined()
      const types = archCall![1] as string[]
      expect(types).toContain('archDiagram')
      expect(types).toContain('service')
      expect(types).toContain('database')
      expect(types).toContain('queue')
      expect(types).toContain('actor')
      expect(types).toContain('boundary')
      expect(types).not.toContain('paragraph')
    })
  })

  describe('schema 结构完整性', () => {
    const allSchemas: any[] = []
    beforeAll(() => {
      registerAllSchemas()
      allSchemas.push(...(registerSchemasMock.mock.calls[0][0] as any[]))
    })

    it('每个 schema 都有 type 字段（非空字符串）', () => {
      for (const s of allSchemas) {
        expect(typeof s.type).toBe('string')
        expect(s.type.length).toBeGreaterThan(0)
      }
    })

    it('每个 schema 都有 group 字段（合法值）', () => {
      const validGroups = ['block', 'inline', 'shape', 'flowNode', 'field', 'edge', 'root']
      for (const s of allSchemas) {
        expect(validGroups).toContain(s.group)
      }
    })

    it('每个 schema 都有 title 字段（非空字符串）', () => {
      for (const s of allSchemas) {
        expect(typeof s.title).toBe('string')
        expect(s.title.length).toBeGreaterThan(0)
      }
    })

    it('每个 schema 都有 isContainer 布尔字段', () => {
      for (const s of allSchemas) {
        expect(typeof s.isContainer).toBe('boolean')
      }
    })

    it('每个 schema 都有 props 数组字段', () => {
      for (const s of allSchemas) {
        expect(Array.isArray(s.props)).toBe(true)
      }
    })

    it('容器节点有 allowedChildren 数组', () => {
      for (const s of allSchemas) {
        if (s.isContainer) {
          expect(Array.isArray(s.allowedChildren)).toBe(true)
          expect(s.allowedChildren.length).toBeGreaterThan(0)
        }
      }
    })

    it('type 重复只发生在跨编辑器复用的节点（image 在文档和画布中都有）', () => {
      const types = allSchemas.map((s) => s.type)
      const unique = new Set(types)
      const duplicates = types.filter((t: string) => {
        const set = new Set<string>()
        let count = 0
        for (const x of types) {
          if (x === t) count++
        }
        return count > 1
      })
      const uniqueDuplicates = Array.from(new Set(duplicates))
      expect(uniqueDuplicates).toEqual(['image'])
      expect(unique.size).toBe(types.length - 1)
    })

    it('paragraph 的 props 包含 text 和 align', () => {
      const paragraph = allSchemas.find((s) => s.type === 'paragraph')
      expect(paragraph).toBeDefined()
      const propNames = paragraph!.props.map((p: any) => p.name)
      expect(propNames).toContain('text')
      expect(propNames).toContain('align')
      expect(propNames).toContain('style')
    })

    it('heading 的 props 包含 level 选项 H1-H4', () => {
      const heading = allSchemas.find((s) => s.type === 'heading')
      expect(heading).toBeDefined()
      const levelProp = heading!.props.find((p: any) => p.name === 'level')
      expect(levelProp).toBeDefined()
      const values = levelProp!.options.map((o: any) => o.value)
      expect(values).toEqual([1, 2, 3, 4])
      expect(levelProp!.default).toBe(2)
    })

    it('templateVar 的 field 有 validator', () => {
      const templateVar = allSchemas.find((s) => s.type === 'templateVar')
      expect(templateVar).toBeDefined()
      const fieldProp = templateVar!.props.find((p: any) => p.name === 'field')
      expect(fieldProp).toBeDefined()
      expect(typeof fieldProp!.validator).toBe('function')
      expect(fieldProp!.validator('')).toBe('字段名不能为空')
      expect(fieldProp!.validator('foo')).toBeNull()
    })

    it('contractClause 的 clauseCode 有 validator', () => {
      const clause = allSchemas.find((s) => s.type === 'contractClause')
      expect(clause).toBeDefined()
      const codeProp = clause!.props.find((p: any) => p.name === 'clauseCode')
      expect(codeProp).toBeDefined()
      expect(typeof codeProp!.validator).toBe('function')
      expect(codeProp!.validator('')).toBe('条款编号不能为空')
      expect(codeProp!.validator('A001')).toBeNull()
    })

    it('dataTable 有 columns/rows/striped 等 props', () => {
      const dataTable = allSchemas.find((s) => s.type === 'dataTable')
      expect(dataTable).toBeDefined()
      const propNames = dataTable!.props.map((p: any) => p.name)
      expect(propNames).toContain('caption')
      expect(propNames).toContain('columns')
      expect(propNames).toContain('rows')
      expect(propNames).toContain('striped')
      expect(propNames).toContain('bordered')
      expect(propNames).toContain('compact')
      expect(propNames).toContain('highlightColumn')
    })

    it('chart 的 kind 选项包含 6 种图表类型', () => {
      const chart = allSchemas.find((s) => s.type === 'chart')
      expect(chart).toBeDefined()
      const kindProp = chart!.props.find((p: any) => p.name === 'kind')
      expect(kindProp).toBeDefined()
      const values = kindProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['bar', 'column', 'line', 'pie', 'area', 'donut'])
      expect(kindProp!.default).toBe('column')
    })

    it('canvas 是 root 节点且 hidden', () => {
      const canvas = allSchemas.find((s) => s.type === 'canvas')
      expect(canvas).toBeDefined()
      expect(canvas!.group).toBe('root')
      expect(canvas!.hidden).toBe(true)
      expect(canvas!.isContainer).toBe(true)
    })

    it('rect 有 defaultSize', () => {
      const rect = allSchemas.find((s) => s.type === 'rect')
      expect(rect).toBeDefined()
      expect(rect!.defaultSize).toEqual({ width: 120, height: 80 })
    })

    it('flowNode 的 kind 选项包含 start/process/decision/end', () => {
      const flowNode = allSchemas.find((s) => s.type === 'flowNode')
      expect(flowNode).toBeDefined()
      const kindProp = flowNode!.props.find((p: any) => p.name === 'kind')
      expect(kindProp).toBeDefined()
      const values = kindProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['start', 'process', 'decision', 'end'])
    })

    it('field 的 inputType 选项包含 9 种类型', () => {
      const field = allSchemas.find((s) => s.type === 'field')
      expect(field).toBeDefined()
      const inputTypeProp = field!.props.find((p: any) => p.name === 'inputType')
      expect(inputTypeProp).toBeDefined()
      const values = inputTypeProp!.options.map((o: any) => o.value)
      expect(values).toEqual([
        'text', 'number', 'password', 'date', 'select',
        'checkbox', 'radio', 'textarea', 'switch',
      ])
    })

    it('database 的 engine 选项包含 mysql/postgres/mongo/redis', () => {
      const database = allSchemas.find((s) => s.type === 'database')
      expect(database).toBeDefined()
      const engineProp = database!.props.find((p: any) => p.name === 'engine')
      expect(engineProp).toBeDefined()
      const values = engineProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['mysql', 'postgres', 'mongo', 'redis'])
    })

    it('doc 节点的 allowedChildren 包含所有基础块类型', () => {
      const doc = allSchemas.find((s) => s.type === 'doc')
      expect(doc).toBeDefined()
      expect(doc!.allowedChildren).toContain('paragraph')
      expect(doc!.allowedChildren).toContain('heading')
      expect(doc!.allowedChildren).toContain('list')
      expect(doc!.allowedChildren).toContain('quote')
      expect(doc!.allowedChildren).toContain('image')
      expect(doc!.allowedChildren).toContain('table')
      expect(doc!.allowedChildren).toContain('codeBlock')
      expect(doc!.allowedChildren).toContain('callout')
      expect(doc!.allowedChildren).toContain('templateVar')
    })

    it('contractClause 是容器，allowedChildren 包含 paragraph 和 table', () => {
      const clause = allSchemas.find((s) => s.type === 'contractClause')
      expect(clause).toBeDefined()
      expect(clause!.isContainer).toBe(true)
      expect(clause!.allowedChildren).toContain('paragraph')
      expect(clause!.allowedChildren).toContain('table')
      expect(clause!.allowedChildren).toContain('templateVar')
      expect(clause!.allowedChildren).toContain('callout')
    })

    it('contractSchedule 是容器，allowedChildren 只有 scheduleItem', () => {
      const schedule = allSchemas.find((s) => s.type === 'contractSchedule')
      expect(schedule).toBeDefined()
      expect(schedule!.isContainer).toBe(true)
      expect(schedule!.allowedChildren).toEqual(['scheduleItem'])
    })

    it('scheduleItem 是 hidden', () => {
      const scheduleItem = allSchemas.find((s) => s.type === 'scheduleItem')
      expect(scheduleItem).toBeDefined()
      expect(scheduleItem!.hidden).toBe(true)
    })

    it('contractSection 的 sectionTitle 有 validator', () => {
      const section = allSchemas.find((s) => s.type === 'contractSection')
      expect(section).toBeDefined()
      const titleProp = section!.props.find((p: any) => p.name === 'sectionTitle')
      expect(titleProp).toBeDefined()
      expect(typeof titleProp!.validator).toBe('function')
      expect(titleProp!.validator('')).toBe('章节标题不能为空')
      expect(titleProp!.validator('第一章 总则')).toBeNull()
    })

    it('contractPartyInfo 的 partyRole 选项包含 4 种角色', () => {
      const party = allSchemas.find((s) => s.type === 'contractPartyInfo')
      expect(party).toBeDefined()
      const roleProp = party!.props.find((p: any) => p.name === 'partyRole')
      expect(roleProp).toBeDefined()
      const values = roleProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['party_a', 'party_b', 'party_c', 'party_d'])
    })

    it('contractTotalAmount 的 currency 选项包含 CNY/USD/EUR/JPY', () => {
      const amount = allSchemas.find((s) => s.type === 'contractTotalAmount')
      expect(amount).toBeDefined()
      const currencyProp = amount!.props.find((p: any) => p.name === 'currency')
      expect(currencyProp).toBeDefined()
      const values = currencyProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['CNY', 'USD', 'EUR', 'JPY'])
    })

    it('contractRiskAlert 的 level 选项包含 info/warning/error', () => {
      const alert = allSchemas.find((s) => s.type === 'contractRiskAlert')
      expect(alert).toBeDefined()
      const levelProp = alert!.props.find((p: any) => p.name === 'level')
      expect(levelProp).toBeDefined()
      const values = levelProp!.options.map((o: any) => o.value)
      expect(values).toEqual(['info', 'warning', 'error'])
    })

    it('paragraph 的 defaultProps 包含 align=left', () => {
      const paragraph = allSchemas.find((s) => s.type === 'paragraph')
      expect(paragraph).toBeDefined()
      expect(paragraph!.defaultProps).toMatchObject({ text: '', align: 'left' })
    })

    it('list 的 defaultProps 包含 ordered=false', () => {
      const list = allSchemas.find((s) => s.type === 'list')
      expect(list).toBeDefined()
      expect(list!.defaultProps).toMatchObject({ ordered: false })
    })

    it('spacer 的 defaultProps 包含 height=24', () => {
      const spacer = allSchemas.find((s) => s.type === 'spacer')
      expect(spacer).toBeDefined()
      expect(spacer!.defaultProps).toMatchObject({ height: 24 })
    })

    it('callout 的 defaultProps 包含 variant=info', () => {
      const callout = allSchemas.find((s) => s.type === 'callout')
      expect(callout).toBeDefined()
      expect(callout!.defaultProps).toMatchObject({ variant: 'info' })
    })

    it('link 的 defaultProps 包含 newTab=true', () => {
      const link = allSchemas.find((s) => s.type === 'link')
      expect(link).toBeDefined()
      expect(link!.defaultProps).toMatchObject({ newTab: true })
    })

    it('imageGallery 的 defaultProps 包含 columns=3', () => {
      const gallery = allSchemas.find((s) => s.type === 'imageGallery')
      expect(gallery).toBeDefined()
      expect(gallery!.defaultProps).toMatchObject({ columns: 3 })
    })

    it('watermark 的 defaultProps 包含 opacity=0.08 和 rotate=-30', () => {
      const watermark = allSchemas.find((s) => s.type === 'watermark')
      expect(watermark).toBeDefined()
      expect(watermark!.defaultProps).toMatchObject({ opacity: 0.08, rotate: -30 })
    })

    it('boundary 的 defaultSize 是 300x200', () => {
      const boundary = allSchemas.find((s) => s.type === 'boundary')
      expect(boundary).toBeDefined()
      expect(boundary!.defaultSize).toEqual({ width: 300, height: 200 })
    })

    it('mindmapRoot 是 root 节点且 hidden', () => {
      const root = allSchemas.find((s) => s.type === 'mindmapRoot')
      expect(root).toBeDefined()
      expect(root!.group).toBe('root')
      expect(root!.hidden).toBe(true)
    })

    it('archDiagram 是 root 节点且 hidden', () => {
      const arch = allSchemas.find((s) => s.type === 'archDiagram')
      expect(arch).toBeDefined()
      expect(arch!.group).toBe('root')
      expect(arch!.hidden).toBe(true)
    })

    it('form 是 root 节点且 hidden，包含 title/labelWidth props', () => {
      const form = allSchemas.find((s) => s.type === 'form')
      expect(form).toBeDefined()
      expect(form!.group).toBe('root')
      expect(form!.hidden).toBe(true)
      expect(form!.isContainer).toBe(true)
      const propNames = form!.props.map((p: any) => p.name)
      expect(propNames).toContain('title')
      expect(propNames).toContain('labelWidth')
    })

    it('group（画布组合）是 hidden 容器', () => {
      const group = allSchemas.find((s) => s.type === 'group')
      expect(group).toBeDefined()
      expect(group!.hidden).toBe(true)
      expect(group!.isContainer).toBe(true)
    })

    it('tableRow 和 tableCell 是 hidden', () => {
      const tableRow = allSchemas.find((s) => s.type === 'tableRow')
      const tableCell = allSchemas.find((s) => s.type === 'tableCell')
      expect(tableRow).toBeDefined()
      expect(tableCell).toBeDefined()
      expect(tableRow!.hidden).toBe(true)
      expect(tableCell!.hidden).toBe(true)
    })

    it('listItem 是 hidden 容器', () => {
      const listItem = allSchemas.find((s) => s.type === 'listItem')
      expect(listItem).toBeDefined()
      expect(listItem!.hidden).toBe(true)
      expect(listItem!.isContainer).toBe(true)
    })

    it('edge（流程图连线）是 hidden', () => {
      const edge = allSchemas.find((s) => s.type === 'edge')
      expect(edge).toBeDefined()
      expect(edge!.hidden).toBe(true)
    })
  })

  describe('EDITOR_TYPES 常量', () => {
    it('包含 6 种编辑器类型', () => {
      expect(Array.isArray(EDITOR_TYPES)).toBe(true)
      expect(EDITOR_TYPES).toHaveLength(6)
    })

    it('每种类型都有 type/title/icon/description 字段', () => {
      for (const t of EDITOR_TYPES) {
        expect(typeof t.type).toBe('string')
        expect(typeof t.title).toBe('string')
        expect(typeof t.icon).toBe('string')
        expect(typeof t.description).toBe('string')
        expect(t.type.length).toBeGreaterThan(0)
        expect(t.title.length).toBeGreaterThan(0)
        expect(t.description.length).toBeGreaterThan(0)
      }
    })

    it('type 值唯一', () => {
      const types = EDITOR_TYPES.map((t) => t.type)
      const unique = new Set(types)
      expect(unique.size).toBe(types.length)
    })

    it('包含 document 类型', () => {
      const doc = EDITOR_TYPES.find((t) => t.type === 'document')
      expect(doc).toBeDefined()
      expect(doc!.title).toBe('文档')
      expect(doc!.icon).toBe('📄')
    })

    it('包含 canvas 类型', () => {
      const canvas = EDITOR_TYPES.find((t) => t.type === 'canvas')
      expect(canvas).toBeDefined()
      expect(canvas!.title).toBe('画布')
      expect(canvas!.icon).toBe('🎨')
    })

    it('包含 flow 类型', () => {
      const flow = EDITOR_TYPES.find((t) => t.type === 'flow')
      expect(flow).toBeDefined()
      expect(flow!.title).toBe('流程图')
      expect(flow!.icon).toBe('🔀')
    })

    it('包含 form 类型', () => {
      const form = EDITOR_TYPES.find((t) => t.type === 'form')
      expect(form).toBeDefined()
      expect(form!.title).toBe('表单')
      expect(form!.icon).toBe('📝')
    })

    it('包含 mindmap 类型', () => {
      const mindmap = EDITOR_TYPES.find((t) => t.type === 'mindmap')
      expect(mindmap).toBeDefined()
      expect(mindmap!.title).toBe('思维导图')
      expect(mindmap!.icon).toBe('🧠')
    })

    it('包含 architecture 类型', () => {
      const arch = EDITOR_TYPES.find((t) => t.type === 'architecture')
      expect(arch).toBeDefined()
      expect(arch!.title).toBe('架构图')
      expect(arch!.icon).toBe('🏗')
    })
  })

  describe('contractSchemas re-export', () => {
    it('contractSchemas 是数组且包含 11 个 schema', () => {
      expect(Array.isArray(contractSchemas)).toBe(true)
      expect(contractSchemas).toHaveLength(11)
    })

    it('contractSchemas 包含所有 11 种合同节点类型', () => {
      const types = contractSchemas.map((s) => s.type)
      expect(types).toEqual([
        'contractClause',
        'contractSection',
        'contractPartyInfo',
        'contractSignBlock',
        'contractSchedule',
        'scheduleItem',
        'contractTableOfContents',
        'contractTotalAmount',
        'contractRiskAlert',
        'contractEffectiveDate',
        'contractNumber',
      ])
    })

    it('所有 contractSchemas 都有 category=合同', () => {
      for (const s of contractSchemas) {
        expect(s.category).toBe('合同')
      }
    })

    it('registerContractSchemas 调用 registry.registerSchemas', () => {
      registerContractSchemas()
      expect(registerSchemasMock).toHaveBeenCalledTimes(1)
      const passed = registerSchemasMock.mock.calls[0][0]
      expect(passed).toBe(contractSchemas)
    })

    it('registerContractSchemas 注册 document 编辑器类型', () => {
      registerContractSchemas()
      expect(registerEditorSchemasMock).toHaveBeenCalledTimes(1)
      const call = registerEditorSchemasMock.mock.calls[0]
      expect(call[0]).toBe('document')
      expect(call[1]).toEqual(contractSchemas.map((s) => s.type))
    })

    it('registry.clear() 在测试中可调用', () => {
      registry.clear()
      expect(clearMock).toHaveBeenCalledTimes(1)
    })
  })
})

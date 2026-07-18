import { describe, expect, it } from 'vitest'
import { normalizeDocFields } from './normalize'

describe('normalizeDocFields', () => {
  describe('基础别名映射', () => {
    it('maps legacy purchase_order_no to order_no', () => {
      const out = normalizeDocFields({ purchase_order_no: 'PO202606170001', status: 'draft' })
      expect(out.order_no).toBe('PO202606170001')
    })

    it('maps production_order_no to order_no', () => {
      const out = normalizeDocFields({ production_order_no: 'MO202606170001' })
      expect(out.order_no).toBe('MO202606170001')
    })

    it('maps sales_order_no to order_no', () => {
      const out = normalizeDocFields({ sales_order_no: 'SO202606170001' })
      expect(out.order_no).toBe('SO202606170001')
    })

    it('maps field_doc_no to doc_no', () => {
      const out = normalizeDocFields({ field_doc_no: 'DR202606170001' })
      expect(out.doc_no).toBe('DR202606170001')
    })

    it('maps outbound_order_no to doc_no', () => {
      const out = normalizeDocFields({ outbound_order_no: 'OB202606170001' })
      expect(out.doc_no).toBe('OB202606170001')
    })

    it('normalizes paginated items', () => {
      const out = normalizeDocFields({
        items: [{ production_order_no: 'MO202606170001' }],
        total: 1,
      })
      expect(out.items[0].order_no).toBe('MO202606170001')
    })

    it('keeps canonical fields when both exist', () => {
      const out = normalizeDocFields({ order_no: 'PO1', purchase_order_no: 'PO2' })
      expect(out.order_no).toBe('PO1')
    })
  })

  describe('边界情况', () => {
    it('null 输入返回 null', () => {
      expect(normalizeDocFields(null)).toBe(null)
    })

    it('undefined 输入返回 undefined', () => {
      expect(normalizeDocFields(undefined)).toBe(undefined)
    })

    it('空对象返回空对象', () => {
      const out = normalizeDocFields({})
      expect(out).toEqual({})
    })

    it('原始类型 string 返回原值', () => {
      expect(normalizeDocFields('test string')).toBe('test string')
    })

    it('原始类型 number 返回原值', () => {
      expect(normalizeDocFields(42)).toBe(42)
    })

    it('原始类型 boolean 返回原值', () => {
      expect(normalizeDocFields(true)).toBe(true)
    })

    it('null 在对象属性中正常处理', () => {
      const out = normalizeDocFields({ purchase_order_no: null, status: 'draft' })
      // null 值不会被映射（因为 out[legacy] != null 条件不满足）
      expect(out.status).toBe('draft')
    })
  })

  describe('嵌套对象处理', () => {
    it('不递归处理普通嵌套对象（仅处理顶层字段）', () => {
      // normalizeDocFields 设计上只处理顶层字段和 items 数组
      const out = normalizeDocFields({
        outer: {
          purchase_order_no: 'PO202606170001',
        },
      }) as { outer: { purchase_order_no: string } }
      // 嵌套对象保持原样
      expect(out.outer.purchase_order_no).toBe('PO202606170001')
      // 顶层没有 order_no
      expect((out as Record<string, unknown>).order_no).toBeUndefined()
    })

    it('不递归处理多层嵌套（仅处理顶层字段）', () => {
      const out = normalizeDocFields({
        level1: {
          level2: {
            level3: {
              purchase_order_no: 'PO-DEEP',
            },
          },
        },
      }) as { level1: { level2: { level3: { purchase_order_no: string } } } }
      // 嵌套层级保持原样
      expect(out.level1.level2.level3.purchase_order_no).toBe('PO-DEEP')
    })
  })

  describe('数组处理', () => {
    it('处理数组中的每个对象', () => {
      const out = normalizeDocFields([
        { purchase_order_no: 'PO1' },
        { purchase_order_no: 'PO2' },
        { purchase_order_no: 'PO3' },
      ]) as Array<{ order_no?: string }>
      expect(out[0].order_no).toBe('PO1')
      expect(out[1].order_no).toBe('PO2')
      expect(out[2].order_no).toBe('PO3')
    })

    it('处理空数组', () => {
      const out = normalizeDocFields([]) as unknown[]
      expect(out).toEqual([])
    })

    it('处理 items 数组中的嵌套对象', () => {
      const out = normalizeDocFields({
        items: [
          { purchase_order_no: 'PO-INNER' },
        ],
      }) as { items: Array<{ order_no?: string }> }
      expect(out.items[0].order_no).toBe('PO-INNER')
    })
  })

  describe('混合场景', () => {
    it('同时处理多个不同的别名（按定义顺序执行）', () => {
      // DOC_FIELD_ALIASES 顺序：purchase_order_no -> order_no, field_doc_no -> doc_no, outbound_order_no -> doc_no
      // field_doc_no 在 outbound_order_no 之前，所以 field_doc_no 映射到 doc_no 后，outbound_order_no 不再映射（因为 doc_no 已有值）
      const out = normalizeDocFields({
        purchase_order_no: 'PO1',
        sales_order_no: 'SO1',
        field_doc_no: 'DR1',
        outbound_order_no: 'OB1',
      }) as { order_no?: string; doc_no?: string }
      expect(out.order_no).toBe('PO1')
      // field_doc_no 先处理设置 doc_no，outbound_order_no 后处理但 doc_no 已有值所以跳过
      expect(out.doc_no).toBe('DR1')
    })

    it('对象中有多个别名但无 canonical 时只映射第一个', () => {
      const out = normalizeDocFields({
        purchase_order_no: 'PO-VALUE',
        production_order_no: 'MO-VALUE',
      }) as { order_no?: string; production_order_no?: string }
      // purchase_order_no 映射到 order_no，production_order_no 保持不变
      expect(out.order_no).toBe('PO-VALUE')
      expect(out.production_order_no).toBe('MO-VALUE')
    })

    it('保留原始字段同时添加规范字段', () => {
      const out = normalizeDocFields({ purchase_order_no: 'PO-KEEP' }) as { purchase_order_no?: string; order_no?: string }
      // 实现是 { ...obj } 然后设置 out[canonical] = out[legacy]
      // 所以原始字段被保留
      expect(out.purchase_order_no).toBe('PO-KEEP')
      expect(out.order_no).toBe('PO-KEEP')
    })
  })

  describe('复杂对象结构', () => {
    it('处理包含 items 的分页响应', () => {
      const out = normalizeDocFields({
        items: [
          { purchase_order_no: 'PO1', status: 'draft' },
          { production_order_no: 'MO1', status: 'planned' },
        ],
        total: 2,
        page: 1,
        page_size: 20,
      }) as { items: Array<{ order_no?: string; status: string }>; total: number }
      expect(out.items[0].order_no).toBe('PO1')
      expect(out.items[1].order_no).toBe('MO1')
      expect(out.total).toBe(2)
    })

    it('处理 API 错误响应格式', () => {
      const out = normalizeDocFields({
        code: 5001,
        message: '业务错误',
        data: null,
        purchase_order_no: 'PO-ERROR',
      }) as { code: number; order_no?: string }
      expect(out.code).toBe(5001)
      expect(out.order_no).toBe('PO-ERROR')
    })
  })
})

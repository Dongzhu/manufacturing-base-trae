import { describe, it, expect } from 'vitest'
import { useTableConfig, ACTION_COL_WIDTH, ACTION_COL_MIN_WIDTH, DEFAULT_SCROLL_X, STRING_COL_MIN_WIDTH, TABLE_CONTAINER_MIN_WIDTH, createActionColumn, createDataColumn, calcScrollX } from './useTableConfig'

describe('useTableConfig', () => {
  describe('常量定义', () => {
    it('ACTION_COL_WIDTH 为 180', () => {
      expect(ACTION_COL_WIDTH).toBe(180)
    })

    it('ACTION_COL_MIN_WIDTH 为 80', () => {
      expect(ACTION_COL_MIN_WIDTH).toBe(80)
    })

    it('DEFAULT_SCROLL_X 为 800', () => {
      expect(DEFAULT_SCROLL_X).toBe(800)
    })

    it('STRING_COL_MIN_WIDTH 为 120', () => {
      expect(STRING_COL_MIN_WIDTH).toBe(120)
    })

    it('TABLE_CONTAINER_MIN_WIDTH 为 480', () => {
      expect(TABLE_CONTAINER_MIN_WIDTH).toBe(480)
    })
  })

  describe('createActionColumn', () => {
    it('创建默认操作列配置（含 ellipsis tooltip 基线）', () => {
      const column = createActionColumn({
        render: () => null,
      })

      expect(column.key).toBe('actions')
      expect(column.title).toBe('操作')
      expect(column.fixed).toBe('right')
      expect(column.width).toBe(ACTION_COL_WIDTH)
      expect(column.align).toBe('center')
      expect(column.ellipsis).toEqual({ tooltip: true })
    })

    it('render 函数被保留', () => {
      const mockRender = () => null
      const column = createActionColumn({
        render: mockRender,
      })

      expect(column.render).toBe(mockRender)
    })

    it('类型安全 - 泛型支持', () => {
      interface Item {
        id: string
        name: string
      }

      const column = createActionColumn<Item>({
        render: () => null,
      })

      expect(column.key).toBe('actions')
    })

    it('不允许覆盖 key、title、fixed', () => {
      const column = createActionColumn({
        render: () => null,
        key: 'custom-key',
        title: '自定义',
        fixed: 'left',
      } as any)

      expect(column.key).toBe('actions')
      expect(column.title).toBe('操作')
      expect(column.fixed).toBe('right')
    })

    it('不允许覆盖 width、align、ellipsis', () => {
      const column = createActionColumn({
        render: () => null,
        width: 200,
        align: 'left',
        ellipsis: false,
      } as any)

      expect(column.width).toBe(ACTION_COL_WIDTH)
      expect(column.align).toBe('center')
      // 基线规则：ellipsis 强制 tooltip
      expect(column.ellipsis).toEqual({ tooltip: true })
    })
  })

  describe('createDataColumn', () => {
    it('创建 string 列默认配置', () => {
      const column = createDataColumn('materialName', '物料名称')

      expect(column.key).toBe('materialName')
      expect(column.title).toBe('物料名称')
      expect(column.minWidth).toBe(STRING_COL_MIN_WIDTH)
      expect(column.width).toBeUndefined()
      expect(column.ellipsis).toEqual({ tooltip: true })
    })

    it('调用方可覆盖 minWidth', () => {
      const column = createDataColumn('code', '编码', { minWidth: 140 })

      expect(column.minWidth).toBe(140)
    })

    it('调用方可显式声明 width（与 minWidth 共存但 Naive UI 行为以 width 优先）', () => {
      const column = createDataColumn('qty', '数量', { width: 100, minWidth: 80 })

      expect(column.width).toBe(100)
      expect(column.minWidth).toBe(80)
    })

    it('调用方可覆盖 ellipsis（向后兼容）', () => {
      const column = createDataColumn('actions', '操作', { ellipsis: false })

      expect(column.ellipsis).toBe(false)
    })

    it('render 函数被保留', () => {
      const mockRender = () => null
      const column = createDataColumn('action', '操作', { render: mockRender })

      expect(column.render).toBe(mockRender)
    })

    it('类型安全 - 泛型支持', () => {
      interface Item {
        id: string
        materialName: string
      }

      const column = createDataColumn<Item>('materialName', '物料名称')

      expect(column.key).toBe('materialName')
    })
  })

  describe('calcScrollX', () => {
    it('计算默认列宽的滚动宽度', () => {
      const scrollX = calcScrollX(5)

      expect(scrollX).toBe(600)
    })

    it('计算自定义列宽的滚动宽度', () => {
      const scrollX = calcScrollX(5, 150)

      expect(scrollX).toBe(750)
    })

    it('0 列时返回 0', () => {
      const scrollX = calcScrollX(0)

      expect(scrollX).toBe(0)
    })

    it('负数列数返回负数', () => {
      const scrollX = calcScrollX(-1)

      expect(scrollX).toBe(-120)
    })

    it('小数列宽', () => {
      const scrollX = calcScrollX(5, 125.5)

      expect(scrollX).toBe(627.5)
    })
  })

  describe('useTableConfig', () => {
    it('返回所有配置项', () => {
      const config = useTableConfig()

      expect(config.resizable).toBe(true)
      expect(config.rowHeight).toBe(44)
      expect(config.DEFAULT_SCROLL_X).toBe(DEFAULT_SCROLL_X)
      expect(config.ACTION_COL_WIDTH).toBe(ACTION_COL_WIDTH)
      expect(config.ACTION_COL_MIN_WIDTH).toBe(ACTION_COL_MIN_WIDTH)
      expect(config.STRING_COL_MIN_WIDTH).toBe(STRING_COL_MIN_WIDTH)
      expect(config.TABLE_CONTAINER_MIN_WIDTH).toBe(TABLE_CONTAINER_MIN_WIDTH)
      expect(typeof config.createActionColumn).toBe('function')
      expect(typeof config.createDataColumn).toBe('function')
      expect(typeof config.calcScrollX).toBe('function')
    })

    it('createActionColumn 方法可用', () => {
      const config = useTableConfig()
      const column = config.createActionColumn({ render: () => null })

      expect(column.key).toBe('actions')
      expect(column.fixed).toBe('right')
    })

    it('createDataColumn 方法可用', () => {
      const config = useTableConfig()
      const column = config.createDataColumn('materialName', '物料名称')

      expect(column.key).toBe('materialName')
      expect(column.ellipsis).toEqual({ tooltip: true })
    })

    it('calcScrollX 方法可用', () => {
      const config = useTableConfig()
      const scrollX = config.calcScrollX(10)

      expect(scrollX).toBe(1200)
    })
  })
})

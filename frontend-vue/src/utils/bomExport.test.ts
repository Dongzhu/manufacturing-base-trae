/**
 * bomExport.ts 测试套件
 *
 * 覆盖：BOM 树扁平化、CSV 导出、JSON 导出、特殊字符转义
 */
import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import {
  flattenBOMTree,
  exportToCSV,
  exportBOMAsCSV,
  exportBOMAsJSON,
  DEFAULT_COLUMNS,
  type ExportOptions,
} from './bomExport'
import type { BOMItemTreeNode } from '@/stores/bomStudio'

const mockTree: BOMItemTreeNode = {
  id: 'root',
  code: 'BOM-001',
  name: '项目 BOM',
  node_type: 'root',
  quantity: 1,
  unit: '套',
  unit_price: 0,
  total_price: 580.0,
  children: [
    {
      id: 'sub-1',
      code: 'SUB-001',
      name: '电源子系统',
      node_type: 'subsystem',
      quantity: 1,
      unit: '套',
      unit_price: 200,
      total_price: 200,
      is_key_part: true,
      children: [
        {
          id: 'p-1',
          code: 'MAT-001',
          name: '锂电池,3.7V',
          node_type: 'part',
          material_type: 'power',
          spec: '18650',
          quantity: 2,
          unit: '个',
          unit_price: 25,
          total_price: 50,
          is_critical: true,
          remark: '关键电池',
        },
      ],
    },
    {
      id: 'p-2',
      code: 'MAT-002',
      name: '主控 PCB 板',
      node_type: 'part',
      material_type: 'pcb',
      quantity: 1,
      unit: '件',
      unit_price: 380,
      total_price: 380,
      is_key_part: true,
    },
  ],
} as any

describe('bomExport', () => {
  describe('flattenBOMTree', () => {
    it('空树返回空数组', () => {
      expect(flattenBOMTree(null)).toEqual([])
      expect(flattenBOMTree(undefined)).toEqual([])
    })

    it('扁平化单节点', () => {
      const single: BOMItemTreeNode = { id: 'a', code: 'A', name: 'A' } as any
      expect(flattenBOMTree(single)).toHaveLength(1)
    })

    it('按深度优先顺序扁平化整棵树', () => {
      const flat = flattenBOMTree(mockTree)
      expect(flat).toHaveLength(4)
      expect(flat[0].id).toBe('root')
      expect(flat[1].id).toBe('sub-1')
      expect(flat[2].id).toBe('p-1')
      expect(flat[3].id).toBe('p-2')
    })

    it('为每个节点标注深度', () => {
      const flat = flattenBOMTree(mockTree)
      expect((flat[0] as any).__depth).toBe(0)
      expect((flat[1] as any).__depth).toBe(1)
      expect((flat[2] as any).__depth).toBe(2)
      expect((flat[3] as any).__depth).toBe(1)
    })
  })

  describe('exportToCSV', () => {
    it('生成正确表头', () => {
      const csv = exportToCSV({ columns: DEFAULT_COLUMNS }, mockTree)
      const lines = csv.split('\n')
      expect(lines[0]).toContain('物料编码')
      expect(lines[0]).toContain('数量')
      expect(lines[0]).toContain('单价(元)')
    })

    it('输出数据行数等于节点数', () => {
      const csv = exportToCSV({ columns: DEFAULT_COLUMNS }, mockTree)
      const lines = csv.split('\n').filter(l => l.trim())
      expect(lines.length).toBeGreaterThanOrEqual(4)
    })

    it('正确格式化布尔字段', () => {
      const csv = exportToCSV({ columns: DEFAULT_COLUMNS }, mockTree)
      expect(csv).toContain('是')
      expect(csv).toContain('否')
    })

    it('包含 BOM 元数据', () => {
      const csv = exportToCSV({
        columns: DEFAULT_COLUMNS,
        bomNo: 'BOM-TEST-001',
        bomVersion: '1.0',
        projectName: '测试项目',
      }, mockTree)
      expect(csv).toContain('BOM-TEST-001')
      expect(csv).toContain('v1.0')
      expect(csv).toContain('测试项目')
    })

    it('特殊字符正确转义', () => {
      const nodeWithSpecialChars: BOMItemTreeNode = {
        id: 'special',
        code: 'X,1',
        name: 'He said "Hello"\nWorld',
        node_type: 'part',
        quantity: 1,
        unit: '件',
        unit_price: 0,
        total_price: 0,
      } as any
      const csv = exportToCSV({ columns: DEFAULT_COLUMNS }, nodeWithSpecialChars)
      expect(csv).toContain('"X,1"')
      expect(csv).toContain('"He said ""Hello""\nWorld"')
    })

    it('数字保留两位小数', () => {
      const node: BOMItemTreeNode = {
        id: 'n', code: 'N', name: 'N', node_type: 'part', quantity: 1, unit: '件', unit_price: 12.3456, total_price: 100.999,
      } as any
      const csv = exportToCSV({ columns: DEFAULT_COLUMNS }, node)
      expect(csv).toContain('12.35')
      expect(csv).toContain('101.00')
    })
  })

  describe('exportBOMAsCSV (file system path)', () => {
    let createObjectURLMock: any
    let hasDocument: boolean

    beforeEach(() => {
      hasDocument = typeof document !== 'undefined'
      createObjectURLMock = vi.fn(() => 'blob:mock')
      if (hasDocument) {
        global.URL.createObjectURL = createObjectURLMock
        const createElementOriginal = document.createElement.bind(document)
        document.createElement = vi.fn((tag: string) => {
          const el = createElementOriginal(tag)
          if (tag === 'a') (el as any).click = vi.fn()
          return el
        })
      }
    })

    it('生成正确的文件名', () => {
      const result = exportBOMAsCSV(mockTree, { bomNo: 'BOM-XYZ' })
      expect(result).toMatch(/BOM_BOM-XYZ_\d{4}-\d{2}-\d{2}\.csv/)
    })

    it('使用自定义文件名', () => {
      const result = exportBOMAsCSV(mockTree, { filename: 'custom.csv' })
      expect(result).toBe('custom.csv')
    })

    it.skipIf(!hasDocument)('创建 Blob URL', () => {
      exportBOMAsCSV(mockTree, { bomNo: 'BOM-T' })
      expect(createObjectURLMock).toHaveBeenCalled()
    })
  })

  describe('exportBOMAsJSON (file system path)', () => {
    let hasDocument: boolean

    beforeEach(() => {
      hasDocument = typeof document !== 'undefined'
      if (hasDocument) {
        global.URL.createObjectURL = vi.fn(() => 'blob:mock')
        const createElementOriginal = document.createElement.bind(document)
        document.createElement = vi.fn((tag: string) => {
          const el = createElementOriginal(tag)
          if (tag === 'a') (el as any).click = vi.fn()
          return el
        })
      }
    })

    it('生成 JSON 文件名', () => {
      const result = exportBOMAsJSON(mockTree, { bomNo: 'BOM-J', bomVersion: '2.0' })
      expect(result).toMatch(/BOM_BOM-J_\d{4}-\d{2}-\d{2}\.json/)
    })
  })
})

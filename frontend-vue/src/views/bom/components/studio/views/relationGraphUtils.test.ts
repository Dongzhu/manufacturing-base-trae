/**
 * relationGraphUtils.ts 测试套件
 *
 * 覆盖：节点样式计算、边高亮逻辑、G6 数据构建、树节点统计
 */
import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import {
  levelConfig,
  getNodeDisplayName,
  truncateText,
  getNodeStyle,
  buildEdgeHighlightUpdates,
  buildG6Data,
  countTreeNodes,
} from './relationGraphUtils'
import type { BOMInfo, ProjectBOMTree } from '@/stores/bomStudio'

describe('relationGraphUtils', () => {
  beforeEach(() => {
    document.body.setAttribute('data-theme', 'light')
  })

  afterEach(() => {
    document.body.removeAttribute('data-theme')
  })

  describe('levelConfig', () => {
    it('应包含 project/batch/product 三个层级的配置', () => {
      expect(levelConfig.project).toBeDefined()
      expect(levelConfig.batch).toBeDefined()
      expect(levelConfig.product).toBeDefined()
    })

    it('每个层级应有 mainColor 和 labelText', () => {
      for (const cfg of Object.values(levelConfig)) {
        expect(cfg.mainColor).toBeTruthy()
        expect(cfg.labelText).toBeTruthy()
        expect(cfg.stroke).toBeTruthy()
      }
    })
  })

  describe('getNodeDisplayName', () => {
    const baseBom: BOMInfo = {
      id: 'bom-1',
      bom_no: 'BOM-001',
      version: '1.0',
    }

    it('优先返回 product.name', () => {
      const bom = { ...baseBom, product: { id: 'p1', code: 'P001', name: '产品A' } }
      expect(getNodeDisplayName(bom, 'product')).toBe('产品A')
    })

    it('其次返回 project.name', () => {
      const bom = { ...baseBom, project: { id: 'pj1', code: 'PJ001', name: '项目X' } }
      expect(getNodeDisplayName(bom, 'project')).toBe('项目X')
    })

    it('再次返回批次号', () => {
      const bom = { ...baseBom, batch: { id: 'b1', lot_no: 'LOT-2024' } }
      expect(getNodeDisplayName(bom, 'batch')).toBe('批次 LOT-2024')
    })

    it('project 层级可使用 fallbackProjectName', () => {
      expect(getNodeDisplayName(baseBom, 'project', '默认项目名')).toBe('默认项目名')
    })

    it('非 project 层级不使用 fallbackProjectName', () => {
      expect(getNodeDisplayName(baseBom, 'batch', '默认项目名')).toBe('BOM-001')
    })

    it('最后返回 remark', () => {
      const bom = { ...baseBom, remark: '备注信息' }
      expect(getNodeDisplayName(bom, 'product')).toBe('备注信息')
    })

    it('兜底返回 bom_no', () => {
      expect(getNodeDisplayName(baseBom, 'product')).toBe('BOM-001')
    })
  })

  describe('truncateText', () => {
    it('空字符串返回空', () => {
      expect(truncateText('')).toBe('')
    })

    it('短文本不截断', () => {
      expect(truncateText('hello')).toBe('hello')
    })

    it('长文本截断并加省略号', () => {
      const result = truncateText('这是一个很长的文本内容', 6)
      expect(result).toBe('这是一个很…')
      expect(result.length).toBe(6)
    })

    it('自定义 maxLen', () => {
      expect(truncateText('abcdefghij', 5)).toBe('abcd…')
    })

    it('默认 maxLen 为 12', () => {
      expect(truncateText('short')).toBe('short')
      expect(truncateText('a'.repeat(15))).toHaveLength(12)
    })
  })

  describe('getNodeStyle', () => {
    it('默认状态返回基础样式', () => {
      const style = getNodeStyle('project', false)
      expect(style.fill).toBe('#ffffff')
      expect(style.stroke).toBe(levelConfig.project.stroke)
      expect(style.lineWidth).toBe(2)
      expect(style.labelFill).toBe('#1e293b')
    })

    it('选中状态使用该层级的主色作为高亮', () => {
      const style = getNodeStyle('project', true)
      expect(style.fill).toBe(levelConfig.project.mainColor)
      expect(style.stroke).toBe(levelConfig.project.mainColor)
      expect(style.lineWidth).toBe(3)
      expect(style.shadowBlur).toBe(28)
      expect(style.labelFill).toBe('#ffffff')
    })

    it('悬停状态返回中等样式', () => {
      const style = getNodeStyle('batch', false, true)
      expect(style.lineWidth).toBe(2.5)
      expect(style.shadowBlur).toBe(20)
      expect(style.shadowOffsetY).toBe(6)
    })

    it('选中状态优先于悬停状态', () => {
      const style = getNodeStyle('product', true, true)
      expect(style.fill).toBe(levelConfig.product.mainColor)
      expect(style.lineWidth).toBe(3)
    })

    it('不同层级使用不同 stroke 颜色', () => {
      const projectStyle = getNodeStyle('project', false)
      const batchStyle = getNodeStyle('batch', false)
      const productStyle = getNodeStyle('product', false)
      expect(projectStyle.stroke).not.toBe(batchStyle.stroke)
      expect(batchStyle.stroke).not.toBe(productStyle.stroke)
    })

    it('未知层级回退到 project 配置', () => {
      const style = getNodeStyle('unknown' as any, false)
      expect(style.stroke).toBe(levelConfig.project.stroke)
    })
  })

  describe('buildEdgeHighlightUpdates', () => {
    const mockEdges = [
      { id: 'e1', source: 'node-a', target: 'node-b' },
      { id: 'e2', source: 'node-b', target: 'node-c' },
      { id: 'e3', source: 'node-c', target: 'node-d' },
    ]

    it('高亮与选中节点关联的边', () => {
      const updates = buildEdgeHighlightUpdates(mockEdges, 'node-b')
      const highlighted = updates.find(u => u.id === 'e1')
      expect(highlighted?.style.stroke).toBe('#6366f1')
      expect(highlighted?.style.lineWidth).toBe(2.2)
      expect(highlighted?.style.strokeOpacity).toBe(1)
    })

    it('淡化与选中节点无关的边', () => {
      const updates = buildEdgeHighlightUpdates(mockEdges, 'node-a')
      const dimmed = updates.find(u => u.id === 'e3')
      expect(dimmed?.style.stroke).toBe('rgba(148, 163, 184, 0.5)')
      expect(dimmed?.style.lineWidth).toBe(1.6)
      expect(dimmed?.style.strokeOpacity).toBe(0.55)
    })

    it('正确处理 source 和 target 匹配', () => {
      const updates = buildEdgeHighlightUpdates(mockEdges, 'node-c')
      const e2 = updates.find(u => u.id === 'e2')
      const e3 = updates.find(u => u.id === 'e3')
      expect(e2?.style.stroke).toBe('#6366f1')
      expect(e3?.style.stroke).toBe('#6366f1')
    })

    it('空边数组返回空数组', () => {
      expect(buildEdgeHighlightUpdates([], 'node-a')).toEqual([])
    })
  })

  describe('buildG6Data', () => {
    const mockTree: ProjectBOMTree = {
      project: { id: 'pj1', name: '测试项目' },
      roots: [
        {
          bom: { id: 'bom-1', bom_no: 'BOM-001', version: '1.0', product: { id: 'p1', code: 'P001', name: '产品A' } },
          level: 'project',
          item_count: 5,
          subsystem_count: 2,
          has_children: true,
          children: [
            {
              bom: { id: 'bom-2', bom_no: 'BOM-002', version: '1.0', batch: { id: 'b1', lot_no: 'LOT-001' } },
              level: 'batch',
              item_count: 3,
              subsystem_count: 1,
              has_children: false,
            },
          ],
        },
      ],
      total_boms: 2,
    }

    it('空树返回空数据', () => {
      const result = buildG6Data(null, null)
      expect(result.nodes).toHaveLength(0)
      expect(result.edges).toHaveLength(0)
    })

    it('正确构建节点数据', () => {
      const result = buildG6Data(mockTree, null)
      expect(result.nodes).toHaveLength(2)

      const projectNode = result.nodes.find(n => n.data.level === 'project')
      expect(projectNode).toBeDefined()
      expect(projectNode!.data.bomId).toBe('bom-1')
      expect(projectNode!.data.displayName).toBe('产品A')
      expect(projectNode!.data.itemCount).toBe(5)
    })

    it('正确构建边数据', () => {
      const result = buildG6Data(mockTree, null)
      expect(result.edges).toHaveLength(1)
      expect(result.edges[0].source).toBe('bom-1')
      expect(result.edges[0].target).toBe('bom-2')
    })

    it('选中节点时关联边高亮', () => {
      const result = buildG6Data(mockTree, 'bom-1')
      const edge = result.edges[0]
      expect(edge.style.stroke).toBe('#4f46e5')
      expect(edge.style.lineWidth).toBe(2.2)
      expect(edge.style.strokeOpacity).toBe(1)
    })

    it('未选中节点时边使用默认样式', () => {
      const result = buildG6Data(mockTree, null)
      const edge = result.edges[0]
      expect(edge.style.strokeOpacity).toBe(0.6)
      expect(edge.style.lineWidth).toBe(1.6)
      expect(edge.style.stroke).toBe('rgba(148, 163, 184, 0.55)')
    })

    it('节点包含正确的 badge 配置', () => {
      const result = buildG6Data(mockTree, null)
      const projectNode = result.nodes.find(n => n.data.level === 'project')
      expect(projectNode!.style.badges).toHaveLength(3)
      expect(projectNode!.style.badges[0].text).toBe('项目')
    })
  })

  describe('countTreeNodes', () => {
    it('空树返回全零', () => {
      expect(countTreeNodes(null)).toEqual({ project: 0, batch: 0, product: 0 })
    })

    it('正确统计各层级节点数', () => {
      const tree: ProjectBOMTree = {
        roots: [
          {
            bom: { id: 'b1', bom_no: 'B001', version: '1' },
            level: 'project',
            item_count: 0,
            subsystem_count: 0,
            has_children: true,
            children: [
              {
                bom: { id: 'b2', bom_no: 'B002', version: '1' },
                level: 'batch',
                item_count: 0,
                subsystem_count: 0,
                has_children: true,
                children: [
                  {
                    bom: { id: 'b3', bom_no: 'B003', version: '1' },
                    level: 'product',
                    item_count: 0,
                    subsystem_count: 0,
                    has_children: false,
                  },
                ],
              },
              {
                bom: { id: 'b4', bom_no: 'B004', version: '1' },
                level: 'batch',
                item_count: 0,
                subsystem_count: 0,
                has_children: false,
              },
            ],
          },
        ],
        total_boms: 4,
      }
      expect(countTreeNodes(tree)).toEqual({ project: 1, batch: 2, product: 1 })
    })
  })
})

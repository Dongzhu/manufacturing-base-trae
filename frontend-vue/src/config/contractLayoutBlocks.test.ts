import { describe, expect, it } from 'vitest'
import {
  CONTRACT_LAYOUT_BLOCKS,
  compileContractLayout,
  isContractLayoutEntity,
  defaultLayoutIdsForEntity,
  parseLayoutFromMapping,
} from './contractLayoutBlocks'

describe('contractLayoutBlocks', () => {
  describe('CONTRACT_LAYOUT_BLOCKS', () => {
    it('包含必要的布局块', () => {
      const ids = CONTRACT_LAYOUT_BLOCKS.map(b => b.id)
      expect(ids).toContain('header')
      expect(ids).toContain('title')
      expect(ids).toContain('parties')
      expect(ids).toContain('body')
      expect(ids).toContain('signature')
    })

    it('每个块包含必要字段', () => {
      for (const block of CONTRACT_LAYOUT_BLOCKS) {
        expect(block.id).toBeTruthy()
        expect(block.label).toBeTruthy()
        expect(['text', 'table', 'image', 'signature', 'divider', 'section']).toContain(block.type)
        expect(typeof block.required).toBe('boolean')
      }
    })

    it('required 块正确标记', () => {
      const header = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === 'header')
      expect(header?.required).toBe(true)
      const body = CONTRACT_LAYOUT_BLOCKS.find(b => b.id === 'body')
      expect(body?.required).toBe(false)
    })
  })

  describe('compileContractLayout', () => {
    it('空 mapping 只返回 required 块', () => {
      const layout = compileContractLayout({})
      const required = CONTRACT_LAYOUT_BLOCKS.filter(b => b.required)
      expect(layout.length).toBe(required.length)
      expect(layout.every(b => b.required)).toBe(true)
    })

    it('true 启用非 required 块', () => {
      const layout = compileContractLayout({ body: true })
      expect(layout.some(b => b.id === 'body')).toBe(true)
    })

    it('false 不启用非 required 块', () => {
      const layout = compileContractLayout({ body: false })
      expect(layout.some(b => b.id === 'body')).toBe(false)
    })

    it('字符串值启用块', () => {
      const layout = compileContractLayout({ terms: '自定义条款内容' })
      expect(layout.some(b => b.id === 'terms')).toBe(true)
    })

    it('required 块始终包含', () => {
      const layout = compileContractLayout({ header: false })
      expect(layout.some(b => b.id === 'header')).toBe(true)
    })
  })

  describe('isContractLayoutEntity', () => {
    it('contract 类型返回 true', () => {
      expect(isContractLayoutEntity('contract')).toBe(true)
    })

    it('inspection 类型返回 true', () => {
      expect(isContractLayoutEntity('inspection')).toBe(true)
    })

    it('shipment 类型返回 true', () => {
      expect(isContractLayoutEntity('shipment')).toBe(true)
    })

    it('未知类型返回 false', () => {
      expect(isContractLayoutEntity('unknown')).toBe(false)
      expect(isContractLayoutEntity('')).toBe(false)
    })
  })

  describe('defaultLayoutIdsForEntity', () => {
    it('contract 返回 required 块 ID', () => {
      const ids = defaultLayoutIdsForEntity('contract')
      expect(ids).toContain('header')
      expect(ids).toContain('title')
      expect(ids).toContain('parties')
      expect(ids).toContain('signature')
      // 非 required 块不在默认列表中
      expect(ids).not.toContain('body')
      expect(ids).not.toContain('terms')
    })

    it('非 contract 类型返回空数组', () => {
      expect(defaultLayoutIdsForEntity('unknown')).toEqual([])
      expect(defaultLayoutIdsForEntity('')).toEqual([])
    })
  })

  describe('parseLayoutFromMapping', () => {
    it('解析有效 JSON', () => {
      const result = parseLayoutFromMapping('{"header":true,"body":"文本"}')
      expect(result).toEqual({ header: true, body: '文本' })
    })

    it('无效 JSON 返回空对象', () => {
      expect(parseLayoutFromMapping('invalid json')).toEqual({})
    })

    it('空字符串返回空对象', () => {
      expect(parseLayoutFromMapping('')).toEqual({})
    })
  })
})

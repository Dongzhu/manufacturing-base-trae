import { describe, it, expect } from 'vitest'
import { pageItems, pageTotal, asPageResult } from './pageResult'

describe('api/pageResult', () => {
  describe('pageItems', () => {
    it('从已解包的 items 数组提取', () => {
      const res = { items: [{ id: '1' }, { id: '2' }], total: 2 }
      expect(pageItems(res)).toEqual([{ id: '1' }, { id: '2' }])
    })

    it('从嵌套 data.items 数组提取', () => {
      const res = { data: { items: [{ id: '1' }] } }
      expect(pageItems(res)).toEqual([{ id: '1' }])
    })

    it('裸数组直接返回', () => {
      const res = [{ id: '1' }, { id: '2' }]
      expect(pageItems(res)).toEqual([{ id: '1' }, { id: '2' }])
    })

    it('null 返回空数组', () => {
      expect(pageItems(null)).toEqual([])
    })

    it('undefined 返回空数组', () => {
      expect(pageItems(undefined)).toEqual([])
    })

    it('无效结构返回空数组', () => {
      expect(pageItems({ foo: 'bar' })).toEqual([])
    })
  })

  describe('pageTotal', () => {
    it('从顶层 total 提取', () => {
      expect(pageTotal({ items: [], total: 5 })).toBe(5)
    })

    it('从嵌套 data.total 提取', () => {
      expect(pageTotal({ data: { items: [], total: 7 } })).toBe(7)
    })

    it('null 返回 fallback', () => {
      expect(pageTotal(null, 10)).toBe(10)
    })

    it('无 total 字段返回 fallback', () => {
      expect(pageTotal({ foo: 'bar' }, 3)).toBe(3)
    })

    it('默认 fallback 为 0', () => {
      expect(pageTotal({ foo: 'bar' })).toBe(0)
    })

    it('null 无 fallback 时返回 0', () => {
      expect(pageTotal(null)).toBe(0)
    })
  })

  describe('asPageResult', () => {
    it('归一化已解包的分页响应', () => {
      const res = { items: [{ id: '1' }], total: 1, page: 2, page_size: 10 }
      expect(asPageResult(res)).toEqual({
        items: [{ id: '1' }],
        total: 1,
        page: 2,
        page_size: 10,
      })
    })

    it('归一化嵌套 data 结构', () => {
      const res = { data: { items: [{ id: '1' }], total: 1 } }
      expect(asPageResult(res)).toEqual({
        items: [{ id: '1' }],
        total: 1,
        page: 1,
        page_size: 20,
      })
    })

    it('裸数组归一化时 total 取数组长度', () => {
      const res = [{ id: '1' }, { id: '2' }]
      expect(asPageResult(res)).toEqual({
        items: [{ id: '1' }, { id: '2' }],
        total: 2,
        page: 1,
        page_size: 20,
      })
    })

    it('null 输入返回空 PageResult', () => {
      expect(asPageResult(null)).toEqual({
        items: [],
        total: 0,
        page: 1,
        page_size: 20,
      })
    })

    it('缺 page/page_size 时使用默认值', () => {
      const res = { items: [{ id: '1' }], total: 1 }
      expect(asPageResult(res)).toEqual({
        items: [{ id: '1' }],
        total: 1,
        page: 1,
        page_size: 20,
      })
    })
  })
})

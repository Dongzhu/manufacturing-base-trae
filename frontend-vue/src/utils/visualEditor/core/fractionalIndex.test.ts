import { describe, expect, it } from 'vitest'
import { initialIndex, between, compare, sortByIndex, getInsertIndex } from './fractionalIndex'

describe('initialIndex', () => {
  it('返回初始索引 n0', () => {
    expect(initialIndex()).toBe('n0')
  })
})

describe('between', () => {
  it('两端都为 null 返回初始索引', () => {
    expect(between(null, null)).toBe('n0')
  })

  it('before 为 null 时在最前面插入', () => {
    const result = between(null, 'n0')
    expect(compare(result, 'n0')).toBe(-1)
  })

  it('after 为 null 时在最后面插入', () => {
    const result = between('n0', null)
    expect(compare('n0', result)).toBe(-1)
  })

  it('before 等于 after 时在后面插入', () => {
    const result = between('n0', 'n0')
    expect(compare('n0', result)).toBe(-1)
  })

  it('before 大于 after 时回退到在后面插入', () => {
    const result = between('z', 'a')
    expect(compare('z', result)).toBe(-1)
  })

  it('在两个索引之间生成中间索引', () => {
    const result = between('a', 'c')
    expect(compare('a', result)).toBe(-1)
    expect(compare(result, 'c')).toBe(-1)
  })

  it('连续插入保持顺序', () => {
    const idx1 = between(null, null)
    const idx2 = between(idx1, null)
    const idx3 = between(idx1, idx2)
    const idx4 = between(null, idx1)
    
    expect(compare(idx4, idx1)).toBe(-1)
    expect(compare(idx1, idx3)).toBe(-1)
    expect(compare(idx3, idx2)).toBe(-1)
  })

  it('密集插入时扩展索引长度', () => {
    let idx = 'a'
    for (let i = 0; i < 10; i++) {
      const newIdx = between(idx, null)
      expect(compare(idx, newIdx)).toBe(-1)
      idx = newIdx
    }
    expect(idx.length).toBeGreaterThan(1)
  })
})

describe('compare', () => {
  it('a < b 返回 -1', () => {
    expect(compare('a', 'b')).toBe(-1)
    expect(compare('n0', 'n1')).toBe(-1)
    expect(compare('a0', 'b0')).toBe(-1)
  })

  it('a > b 返回 1', () => {
    expect(compare('b', 'a')).toBe(1)
    expect(compare('n1', 'n0')).toBe(1)
    expect(compare('b0', 'a0')).toBe(1)
  })

  it('a == b 返回 0', () => {
    expect(compare('a', 'a')).toBe(0)
    expect(compare('n0', 'n0')).toBe(0)
    expect(compare('abc', 'abc')).toBe(0)
  })

  it('长度不同时字典序比较', () => {
    expect(compare('a', 'aa')).toBe(-1)
    expect(compare('aa', 'a')).toBe(1)
    expect(compare('n0', 'n0a')).toBe(-1)
  })
})

describe('sortByIndex', () => {
  it('按索引升序排序', () => {
    const nodes = [
      { id: '1', index: 'c' },
      { id: '2', index: 'a' },
      { id: '3', index: 'b' },
    ]
    const sorted = sortByIndex(nodes)
    expect(sorted.map(n => n.id)).toEqual(['2', '3', '1'])
  })

  it('空数组返回空数组', () => {
    expect(sortByIndex([])).toEqual([])
  })

  it('单元素数组返回原数组', () => {
    const nodes = [{ id: '1', index: 'n0' }]
    const sorted = sortByIndex(nodes)
    expect(sorted).toHaveLength(1)
    expect(sorted[0].id).toBe('1')
  })

  it('保持原数组不变', () => {
    const nodes = [
      { id: '1', index: 'c' },
      { id: '2', index: 'a' },
    ]
    const original = [...nodes]
    sortByIndex(nodes)
    expect(nodes).toEqual(original)
  })
})

describe('getInsertIndex', () => {
  it('position <= 0 返回 before: null', () => {
    const siblings = [
      { index: 'a' },
      { index: 'b' },
    ]
    const result = getInsertIndex(siblings, 0)
    expect(result.before).toBeNull()
    expect(result.after).toBe('a')
  })

  it('position >= length 返回 after: null', () => {
    const siblings = [
      { index: 'a' },
      { index: 'b' },
    ]
    const result = getInsertIndex(siblings, 5)
    expect(result.before).toBe('b')
    expect(result.after).toBeNull()
  })

  it('position 在中间返回相邻索引', () => {
    const siblings = [
      { index: 'a' },
      { index: 'b' },
      { index: 'c' },
    ]
    const result = getInsertIndex(siblings, 1)
    expect(result.before).toBe('a')
    expect(result.after).toBe('b')
  })

  it('空数组返回两端都为 null', () => {
    const result = getInsertIndex([], 0)
    expect(result.before).toBeNull()
    expect(result.after).toBeNull()
  })

  it('未排序的 siblings 会被自动排序', () => {
    const siblings = [
      { index: 'c' },
      { index: 'a' },
      { index: 'b' },
    ]
    const result = getInsertIndex(siblings, 1)
    expect(result.before).toBe('a')
    expect(result.after).toBe('b')
  })
})
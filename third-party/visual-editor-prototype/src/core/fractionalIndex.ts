/**
 * core/fractionalIndex.ts
 *
 * Fractional indexing - 参考 tldraw。
 * 用于节点排序，插入新节点时无需重排兄弟节点。
 *
 * 思路：用字符串作为排序键，新节点取前后两节点 key 之间的中间值。
 * 例如：'a' < 'b' < 'c'，在 'a' 和 'c' 之间插入 'b'。
 */

const BASE62 = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz'
const BASE = BASE62.length

/** 生成初始 index */
export function initialIndex(): string {
  return 'n0'
}

/** 在两个 index 之间生成中间 index */
export function between(before: string | null, after: string | null): string {
  if (before === null && after === null) return initialIndex()
  if (before === null) return beforeKey(after!)
  if (after === null) return afterKey(before)
  if (before === after) return afterKey(before)
  if (compare(before, after) >= 0) {
    // 顺序错误，回退
    return afterKey(before)
  }
  return midpoint(before, after)
}

function beforeKey(after: string): string {
  // 在最前面插入：取 '0' 和 after 的中间值
  return midpoint('0', after)
}

function afterKey(before: string): string {
  // 在最后面插入：在末尾追加字符
  return before + 'n0'
}

function midpoint(a: string, b: string): string {
  // 简化实现：找公共前缀，然后在第一个不同位取中间值
  let i = 0
  while (i < a.length && i < b.length && a[i] === b[i]) i++
  const aChar = i < a.length ? BASE62.indexOf(a[i]) : 0
  const bChar = i < b.length ? BASE62.indexOf(b[i]) : BASE
  if (bChar - aChar <= 1) {
    // 没有中间值，需要更长字符串
    return a.slice(0, i) + BASE62[aChar] + 'n' + midpoint('0', b.slice(i + 1) || 'z')
  }
  const mid = Math.floor((aChar + bChar) / 2)
  return a.slice(0, i) + BASE62[mid]
}

export function compare(a: string, b: string): number {
  if (a < b) return -1
  if (a > b) return 1
  return 0
}

/** 对节点列表按 index 排序 */
export function sortByIndex<T extends { index: string }>(nodes: T[]): T[] {
  return [...nodes].sort((a, b) => compare(a.index, b.index))
}

/** 在兄弟节点中找到插入位置的前后 index */
export function getInsertIndex(
  siblings: { index: string }[],
  position: number,
): { before: string | null; after: string | null } {
  const sorted = sortByIndex(siblings)
  if (position <= 0) return { before: null, after: sorted[0]?.index ?? null }
  if (position >= sorted.length)
    return { before: sorted[sorted.length - 1]?.index ?? null, after: null }
  return { before: sorted[position - 1].index, after: sorted[position].index }
}

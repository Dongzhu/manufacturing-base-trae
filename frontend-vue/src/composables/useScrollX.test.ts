import { describe, it, expect } from 'vitest'
import { defineComponent, h, ref, computed } from 'vue'
import { mount } from '@vue/test-utils'
import { calcScrollXFromColumns, useScrollX } from './useScrollX'
import type { DataTableColumns } from 'naive-ui'

describe('calcScrollXFromColumns', () => {
  it('returns minWidth for empty columns', () => {
    expect(calcScrollXFromColumns([])).toBe(720)
  })

  it('sums width + minWidth + default for mixed columns', () => {
    const cols: DataTableColumns<unknown> = [
      { type: 'selection' },
      { key: 'a', title: 'A', width: 100 },
      { key: 'b', title: 'B', minWidth: 140 },
      { key: 'c', title: 'C' },
    ]
    // selection 48 + width 100 + minWidth 140 + default 120 + tablePadding 16 = 424
    expect(calcScrollXFromColumns(cols, { minWidth: 300 })).toBe(424)
  })

  it('adds fixedRightPadding when fixed:right is present', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A', width: 200 },
      { key: 'b', title: 'B', width: 150, fixed: 'right' },
    ]
    // 200 + 150 + 32 (fixedRightPadding) + 16 (tablePadding) = 398
    expect(calcScrollXFromColumns(cols, { minWidth: 300 })).toBe(398)
  })

  it('does not add fixedRightPadding when no fixed:right column', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A', width: 200 },
      { key: 'b', title: 'B', width: 150 },
    ]
    // 200 + 150 + 0 + 16 = 366
    expect(calcScrollXFromColumns(cols, { minWidth: 300 })).toBe(366)
  })

  it('clamps to maxWidth', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A', width: 800 },
      { key: 'b', title: 'B', width: 800 },
      { key: 'c', title: 'C', width: 800 },
    ]
    expect(calcScrollXFromColumns(cols, { maxWidth: 1600 })).toBe(1600)
  })

  it('clamps to minWidth when sum is too small', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A', width: 50 },
    ]
    // 50 + 16 = 66, below minWidth 720 -> 720
    expect(calcScrollXFromColumns(cols)).toBe(720)
  })

  it('uses custom minWidth / maxWidth / defaultColWidth options', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A' },
      { key: 'b', title: 'B' },
    ]
    // 200 + 200 + 16 = 416
    expect(
      calcScrollXFromColumns(cols, { minWidth: 200, maxWidth: 1000, defaultColWidth: 200 }),
    ).toBe(416)
  })

  it('respects type-based default widths for selection/expand/index', () => {
    const cols: DataTableColumns<unknown> = [
      { type: 'selection' },
      { type: 'expand' },
      { type: 'index' },
    ]
    // 48 + 40 + 60 + 16 = 164, clamped to minWidth 720
    expect(calcScrollXFromColumns(cols)).toBe(720)
  })
})

describe('useScrollX (composable)', () => {
  it('returns a ComputedRef that sums static columns', () => {
    const cols: DataTableColumns<unknown> = [
      { key: 'a', title: 'A', width: 200 },
      { key: 'b', title: 'B', width: 240 },
    ]
    const Comp = defineComponent({
      setup() {
        return { scrollX: useScrollX(cols, { minWidth: 300 }) }
      },
      render() {
        return h('div', String(this.scrollX))
      },
    })
    const wrapper = mount(Comp)
    // 200 + 240 + 16 = 456
    expect(wrapper.text()).toBe('456')
  })

  it('recomputes when columns are reactive', async () => {
    const narrow = ref(true)
    const Comp = defineComponent({
      setup() {
        const cols = computed<DataTableColumns<unknown>>(() => {
          return narrow.value
            ? [{ key: 'a', title: 'A', width: 120 }]
            : [
                { key: 'a', title: 'A', width: 120 },
                { key: 'b', title: 'B', width: 200 },
                { key: 'c', title: 'C', width: 200, fixed: 'right' as const },
              ]
        })
        return { scrollX: useScrollX(cols), narrow }
      },
      render() {
        return h('div', String(this.scrollX))
      },
    })
    const wrapper = mount(Comp)
    // narrow: 120 + 16 = 136 -> clamped to 720
    expect(wrapper.text()).toBe('720')
    narrow.value = false
    await wrapper.vm.$nextTick()
    // 120 + 200 + 200 + 32 (fixedRightPadding) + 16 = 568 -> clamped to 720
    expect(wrapper.text()).toBe('720')
  })
})

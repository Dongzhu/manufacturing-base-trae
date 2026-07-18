import { describe, it, expect } from 'vitest'
import { nextTick } from 'vue'
import { NSelect } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import PagePaginator from '@/components/PagePaginator.vue'

describe('PagePaginator', () => {
  function getNavButton(wrapper: ReturnType<typeof mountWithPlugins>, ariaLabel: string) {
    return wrapper.find(`.nav-btn[aria-label="${ariaLabel}"]`)
  }

  function getPageButton(wrapper: ReturnType<typeof mountWithPlugins>, pageNum: number | string) {
    const buttons = wrapper.findAll('.page-btn')
    return buttons.find((b) => b.text().trim() === String(pageNum))
  }

  function getConfirmButton(wrapper: ReturnType<typeof mountWithPlugins>) {
    const buttons = wrapper.findAll('.n-button')
    return buttons.find((b) => b.text().trim() === '确定')
  }

  it('渲染总记录数文本', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 42 },
    })
    expect(wrapper.find('.total-info').exists()).toBe(true)
    expect(wrapper.text()).toContain('共 42 条记录')
  })

  it('selectedCount 大于 0 时显示已选记录数', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 42, selectedCount: 5 },
    })
    expect(wrapper.text()).toContain('已选 5 条')
  })

  it('selectedCount 为 0 时不显示已选信息', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 42, selectedCount: 0 },
    })
    expect(wrapper.text()).not.toContain('已选')
  })

  it('pageCount 大于 1 时渲染分页控件', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50 },
    })
    expect(wrapper.find('.pagination-controls').exists()).toBe(true)
    // 5 页
    expect(wrapper.findAll('.page-btn')).toHaveLength(5)
  })

  it('pageCount 为 1 时不渲染分页控件', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 5 },
    })
    expect(wrapper.find('.pagination-controls').exists()).toBe(false)
  })

  it('点击下一页按钮触发 update:page 事件', async () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50 },
    })
    const nextBtn = getNavButton(wrapper, '下一页')
    expect(nextBtn.exists()).toBe(true)
    await nextBtn.trigger('click')
    const comp = wrapper.findComponent(PagePaginator)
    expect(comp.emitted('update:page')).toBeTruthy()
    expect(comp.emitted('update:page')![0]).toEqual([2])
  })

  it('点击页码按钮触发 update:page 事件', async () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50 },
    })
    const page3Btn = getPageButton(wrapper, 3)
    expect(page3Btn).toBeTruthy()
    await page3Btn!.trigger('click')
    const comp = wrapper.findComponent(PagePaginator)
    expect(comp.emitted('update:page')).toBeTruthy()
    expect(comp.emitted('update:page')![0]).toEqual([3])
  })

  it('点击最后一页按钮触发 update:page 事件', async () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50 },
    })
    const lastBtn = getNavButton(wrapper, '最后一页')
    expect(lastBtn.exists()).toBe(true)
    await lastBtn.trigger('click')
    const comp = wrapper.findComponent(PagePaginator)
    expect(comp.emitted('update:page')).toBeTruthy()
    expect(comp.emitted('update:page')![0]).toEqual([5])
  })

  it('disabled 状态阻止翻页', async () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50, disabled: true },
    })
    const nextBtn = getNavButton(wrapper, '下一页')
    await nextBtn.trigger('click')
    const comp = wrapper.findComponent(PagePaginator)
    expect(comp.emitted('update:page')).toBeFalsy()
  })

  it('pageSize=0 时显示全部且不渲染分页控件', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 0, itemCount: 100 },
    })
    // pageCount = Math.ceil(100 / (100 || 1)) = 1
    expect(wrapper.find('.pagination-controls').exists()).toBe(false)
  })

  it('页码过多时显示省略号', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 5, pageSize: 10, itemCount: 1000 },
    })
    // 1000 / 10 = 100 页，远超 7，应显示省略号
    expect(wrapper.findAll('.ellipsis').length).toBeGreaterThan(0)
  })

  it('每页大小选择器渲染"全部"选项', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50 },
    })
    const select = wrapper.findComponent(NSelect)
    expect(select.exists()).toBe(true)
    const options = select.props('options')
    const allOption = options.find((o: { label: string; value: number }) => o.value === 0)
    expect(allOption).toBeTruthy()
    expect(allOption.label).toBe('全部')
  })

  it('切换每页大小触发 update:pageSize 和 update:page(1)', async () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 3, pageSize: 10, itemCount: 100 },
    })
    const select = wrapper.findComponent(NSelect)
    select.vm.$emit('update:value', 20)
    await nextTick()
    const comp = wrapper.findComponent(PagePaginator)
    expect(comp.emitted('update:pageSize')).toBeTruthy()
    expect(comp.emitted('update:pageSize')![0]).toEqual([20])
    expect(comp.emitted('update:page')).toBeTruthy()
    expect(comp.emitted('update:page')![0]).toEqual([1])
  })

  it('showTotal=false 时隐藏总记录数', () => {
    const wrapper = mountWithPlugins(PagePaginator, {
      props: { page: 1, pageSize: 10, itemCount: 50, showTotal: false },
    })
    expect(wrapper.find('.total-info').exists()).toBe(false)
  })
})

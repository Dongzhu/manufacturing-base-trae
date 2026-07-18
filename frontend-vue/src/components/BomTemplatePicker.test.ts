import { describe, it, expect, afterEach } from 'vitest'
import { nextTick } from 'vue'
import { mountWithPlugins } from '@/test-utils'
import BomTemplatePicker from '@/components/BomTemplatePicker.vue'

/**
 * BomTemplatePicker 使用 NModal，NModal 通过 Teleport 将内容渲染到 document.body。
 * 因此模态框内容需要在 document.body 中查找，而不是在 wrapper 的 DOM 中。
 * 事件断言则通过 wrapper.findComponent(BomTemplatePicker) 访问。
 */
describe('BomTemplatePicker', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  async function mountPicker(props?: Record<string, unknown>) {
    const wrapper = mountWithPlugins(BomTemplatePicker, {
      props: { show: true, ...props },
    })
    // 等待 NModal 内部异步渲染完成
    await nextTick()
    await nextTick()
    return wrapper
  }

  function findButtonByText(text: string): HTMLElement | null {
    const buttons = document.body.querySelectorAll('.n-button')
    for (const btn of buttons) {
      if (btn.textContent?.includes(text)) return btn as HTMLElement
    }
    return null
  }

  function getBodyHTML(): string {
    return document.body.innerHTML
  }

  it('渲染产品代码', async () => {
    await mountPicker({ productCode: 'P001' })
    expect(getBodyHTML()).toContain('P001')
  })

  it('未提供 productCode 时显示"未选择产品"', async () => {
    await mountPicker({})
    expect(getBodyHTML()).toContain('未选择产品')
  })

  it('渲染两个模板选项卡片', async () => {
    await mountPicker({ productCode: 'P001' })
    const cards = document.body.querySelectorAll('.template-card')
    expect(cards).toHaveLength(2)
    expect(getBodyHTML()).toContain('自动推荐')
    expect(getBodyHTML()).toContain('空白BOM')
  })

  it('默认选中"自动推荐"模板', async () => {
    await mountPicker({ productCode: 'P001' })
    const selectedCard = document.body.querySelector('.template-card.is-selected')
    expect(selectedCard).toBeTruthy()
    expect(selectedCard?.textContent).toContain('自动推荐')
  })

  it('点击取消按钮触发 update:show(false) 事件', async () => {
    const wrapper = await mountPicker({ productCode: 'P001' })
    const cancelBtn = findButtonByText('取消')
    expect(cancelBtn).toBeTruthy()
    cancelBtn!.click()
    await nextTick()
    const comp = wrapper.findComponent(BomTemplatePicker)
    expect(comp.emitted('update:show')).toBeTruthy()
    expect(comp.emitted('update:show')![0]).toEqual([false])
  })

  it('点击确认按钮触发 select 事件并带默认模板 id', async () => {
    const wrapper = await mountPicker({ productCode: 'P001' })
    const confirmBtn = findButtonByText('确认创建')
    expect(confirmBtn).toBeTruthy()
    confirmBtn!.click()
    await nextTick()
    const comp = wrapper.findComponent(BomTemplatePicker)
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0]).toEqual(['auto'])
  })

  it('点击确认按钮同时触发 update:show(false) 关闭弹窗', async () => {
    const wrapper = await mountPicker({ productCode: 'P001' })
    const confirmBtn = findButtonByText('确认创建')
    confirmBtn!.click()
    await nextTick()
    const comp = wrapper.findComponent(BomTemplatePicker)
    expect(comp.emitted('update:show')).toBeTruthy()
    expect(comp.emitted('update:show')![0]).toEqual([false])
  })

  it('点击空白BOM卡片切换选中后再确认，select 事件带 blank', async () => {
    const wrapper = await mountPicker({ productCode: 'P001' })
    const cards = document.body.querySelectorAll('.template-card')
    expect(cards.length).toBeGreaterThanOrEqual(2)
    // 点击第二张卡片（空白BOM）
    ;(cards[1] as HTMLElement).click()
    await nextTick()
    // 验证切换后选中状态
    const selectedCard = document.body.querySelector('.template-card.is-selected')
    expect(selectedCard?.textContent).toContain('空白BOM')
    // 点击确认
    const confirmBtn = findButtonByText('确认创建')
    confirmBtn!.click()
    await nextTick()
    const comp = wrapper.findComponent(BomTemplatePicker)
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0]).toEqual(['blank'])
  })

  it('推荐模板显示"推荐"标签', async () => {
    await mountPicker({ productCode: 'P001' })
    const cards = document.body.querySelectorAll('.template-card')
    // 第一张卡片是自动推荐，应有推荐标记
    expect(cards[0].textContent).toContain('推荐')
  })
})

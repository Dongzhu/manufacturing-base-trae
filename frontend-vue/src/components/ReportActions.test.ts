import { describe, it, expect } from 'vitest'
import ReportActions from './ReportActions.vue'
import { mountWithPlugins } from '@/test-utils'

describe('ReportActions', () => {
  it('渲染默认按钮文案', () => {
    const wrapper = mountWithPlugins(ReportActions)
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(2)
    expect(buttons[0].text()).toContain('预览报告')
    expect(buttons[1].text()).toContain('生成并导出报告')
  })

  it('自定义按钮文案', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { previewLabel: '查看', generateLabel: '导出' },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons[0].text()).toContain('查看')
    expect(buttons[1].text()).toContain('导出')
  })

  it('点击预览按钮触发 preview 事件', async () => {
    const wrapper = mountWithPlugins(ReportActions)
    await wrapper.findAll('button')[0].trigger('click')
    expect(wrapper.findComponent(ReportActions).emitted('preview')).toHaveLength(1)
  })

  it('点击生成按钮触发 generate 事件', async () => {
    const wrapper = mountWithPlugins(ReportActions)
    await wrapper.findAll('button')[1].trigger('click')
    expect(wrapper.findComponent(ReportActions).emitted('generate')).toHaveLength(1)
  })

  it('disabled 时生成按钮禁用', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { disabled: true },
    })
    const generateBtn = wrapper.findAll('button')[1]
    expect(generateBtn.attributes('disabled')).toBeDefined()
  })

  it('generating 时生成按钮显示 loading', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { generating: true },
    })
    const generateBtn = wrapper.findAll('button')[1]
    expect(generateBtn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('传入 reportUrl 时渲染「下载网页报告」链接按钮', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { reportUrl: '/report/1' },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(3)
    expect(buttons[2].text()).toContain('下载网页报告')
  })

  it('传入 pdfReportUrl 时渲染「下载版式报告」链接按钮', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { pdfReportUrl: '/report/1.pdf' },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(3)
    expect(buttons[2].text()).toContain('下载版式报告')
  })

  it('同时传入 reportUrl 和 pdfReportUrl 渲染四个按钮', () => {
    const wrapper = mountWithPlugins(ReportActions, {
      props: { reportUrl: '/r', pdfReportUrl: '/r.pdf' },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(4)
  })
})

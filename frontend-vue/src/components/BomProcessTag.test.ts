import { describe, it, expect } from 'vitest'
import { NTag } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import BomProcessTag from '@/components/BomProcessTag.vue'

describe('BomProcessTag', () => {
  it('processStage 为空时不渲染标签', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: null },
    })
    expect(wrapper.find('.n-tag').exists()).toBe(false)
  })

  it('processStage 为 undefined 时不渲染标签', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: {},
    })
    expect(wrapper.find('.n-tag').exists()).toBe(false)
  })

  it('只有主工序时仅渲染主标签', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'procurement' },
    })
    expect(wrapper.find('.n-tag').exists()).toBe(true)
    expect(wrapper.text()).toContain('采购')
    expect(wrapper.text()).not.toContain('/')
  })

  it('主工序 + 子工序时渲染"主 / 子"组合标签', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'installation', subProcess: 'VS-2' },
    })
    expect(wrapper.text()).toContain('安装')
    expect(wrapper.text()).toContain('基础施工')
    expect(wrapper.text()).toContain('/')
  })

  it('未知主工序键回退到原始值', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'unknown_stage' },
    })
    expect(wrapper.text()).toContain('unknown_stage')
  })

  it('未知子工序回退到原始值', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'production', subProcess: 'XX-1' },
    })
    expect(wrapper.text()).toContain('XX-1')
  })

  it('正确映射各主工序到中文标签', () => {
    const cases: Array<[string, string]> = [
      ['procurement', '采购'],
      ['quality_incoming', '来料检验'],
      ['production', '生产'],
      ['installation', '安装'],
      ['acceptance', '验收'],
      ['outbound', '出库'],
      ['shipping', '发货'],
    ]
    for (const [stage, label] of cases) {
      const wrapper = mountWithPlugins(BomProcessTag, {
        props: { processStage: stage },
      })
      expect(wrapper.text()).toContain(label)
    }
  })

  it('正确映射各子工序到中文标签', () => {
    const cases: Array<[string, string]> = [
      ['VS-2', '基础施工'],
      ['VS-3', '管线敷设'],
      ['VS-4', '设备安装'],
      ['VS-5', '系统调试'],
      ['VS-6', '试运行'],
      ['VS-7', '正式验收'],
    ]
    for (const [sub, label] of cases) {
      const wrapper = mountWithPlugins(BomProcessTag, {
        props: { processStage: 'installation', subProcess: sub },
      })
      expect(wrapper.text()).toContain(label)
    }
  })

  it('默认 size 传递为 small', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'procurement' },
    })
    const tag = wrapper.findComponent(NTag)
    expect(tag.props('size')).toBe('small')
  })

  it('自定义 size 传递给 NTag', () => {
    const wrapper = mountWithPlugins(BomProcessTag, {
      props: { processStage: 'procurement', size: 'tiny' },
    })
    const tag = wrapper.findComponent(NTag)
    expect(tag.props('size')).toBe('tiny')
  })
})

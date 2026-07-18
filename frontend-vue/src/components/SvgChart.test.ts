import { describe, it, expect } from 'vitest'
import SvgChart, { renderSvgChart } from './SvgChart.vue'
import { mountWithPlugins } from '@/test-utils'

describe('SvgChart', () => {
  it('渲染容器 div.svg-chart', () => {
    const wrapper = mountWithPlugins(SvgChart, { props: { data: [{ label: 'A', value: 1 }] } })
    expect(wrapper.find('.svg-chart').exists()).toBe(true)
  })

  it('渲染 svg 元素', () => {
    const wrapper = mountWithPlugins(SvgChart, { props: { data: [{ label: 'A', value: 1 }] } })
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('title prop 渲染标题', () => {
    const wrapper = mountWithPlugins(SvgChart, {
      props: { data: [{ label: 'A', value: 1 }], title: '销售趋势' },
    })
    expect(wrapper.find('.svg-chart-title').text()).toBe('销售趋势')
  })

  it('无 title 时不渲染标题', () => {
    const wrapper = mountWithPlugins(SvgChart, { props: { data: [{ label: 'A', value: 1 }] } })
    expect(wrapper.find('.svg-chart-title').exists()).toBe(false)
  })

  it('应用宽高样式', () => {
    const wrapper = mountWithPlugins(SvgChart, {
      props: { data: [{ label: 'A', value: 1 }], width: 600, height: 400 },
    })
    const style = (wrapper.find('.svg-chart').element as HTMLElement).style
    expect(style.width).toBe('600px')
    expect(style.height).toBe('400px')
  })

  it('默认 type=line', () => {
    const wrapper = mountWithPlugins(SvgChart, {
      props: { data: [{ label: 'A', value: 1 }, { label: 'B', value: 2 }] },
    })
    const svg = wrapper.find('svg')
    expect(svg.exists()).toBe(true)
    expect(svg.html()).toContain('path')
  })
})

describe('renderSvgChart 纯函数', () => {
  it('空数据返回「暂无数据」', () => {
    const svg = renderSvgChart('line', [], 200, 100)
    expect(svg).toContain('暂无数据')
  })

  it('line 类型渲染折线路径', () => {
    const svg = renderSvgChart('line', [{ label: 'A', value: 1 }, { label: 'B', value: 2 }], 200, 100)
    expect(svg).toContain('<path')
    expect(svg).toContain('M ')
    expect(svg).toContain('L ')
  })

  it('bar 类型渲染矩形', () => {
    const svg = renderSvgChart('bar', [{ label: 'A', value: 1 }, { label: 'B', value: 2 }], 200, 100)
    expect(svg).toContain('<rect')
  })

  it('donut 类型渲染路径', () => {
    const svg = renderSvgChart('donut', [{ label: 'A', value: 1 }, { label: 'B', value: 2 }], 200, 200)
    expect(svg).toContain('<path')
    expect(svg).toContain('合计')
  })

  it('默认颜色为 #165DFF', () => {
    const svg = renderSvgChart('line', [{ label: 'A', value: 1 }], 200, 100)
    expect(svg).toContain('#165DFF')
  })

  it('自定义颜色生效', () => {
    const svg = renderSvgChart('line', [{ label: 'A', value: 1 }], 200, 100, '#FF0000')
    expect(svg).toContain('#FF0000')
  })

  it('label 中特殊字符被转义', () => {
    const svg = renderSvgChart('line', [{ label: '<script>', value: 1 }], 200, 100)
    expect(svg).toContain('&lt;script&gt;')
    expect(svg).not.toContain('<script>')
  })

  it('donut 单项 100% 渲染完整圆环', () => {
    const svg = renderSvgChart('donut', [{ label: 'A', value: 10 }], 200, 200)
    expect(svg).toContain('100.0%')
  })

  it('整数数值不显示小数点', () => {
    const svg = renderSvgChart('line', [{ label: 'A', value: 5 }], 200, 100)
    expect(svg).toContain('>5<')
  })

  it('小数数值显示一位小数', () => {
    const svg = renderSvgChart('line', [{ label: 'A', value: 5.5 }], 200, 100)
    expect(svg).toContain('5.5')
  })
})

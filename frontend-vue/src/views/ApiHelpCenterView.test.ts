import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ApiHelpCenterView from './ApiHelpCenterView.vue'

describe('ApiHelpCenterView', () => {
  function mountView() {
    return mount(ApiHelpCenterView)
  }

  it('渲染 hero 区域标题与摘要', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('API 帮助中心')
    expect(text).toContain('Swagger 文档、SDK 示例与最佳实践')
    expect(text).toContain('已集成 Go 版 Swagger 文档服务')
  })

  it('渲染两个 hero 操作链接（自研 Swagger 与官方兜底）', () => {
    const wrapper = mountView()
    const heroActions = wrapper.findAll('.hero-actions a')
    expect(heroActions).toHaveLength(2)
    expect(heroActions[0].attributes('href')).toBe('/docs/swagger')
    expect(heroActions[0].attributes('target')).toBe('_blank')
    expect(heroActions[1].attributes('href')).toBe('/docs/swagger-official')
  })

  it('渲染 5 个快捷链接卡片', () => {
    const wrapper = mountView()
    const cards = wrapper.findAll('.quick-card')
    expect(cards).toHaveLength(5)
    const hrefs = cards.map((c) => c.attributes('href'))
    expect(hrefs).toContain('/docs')
    expect(hrefs).toContain('/docs/swagger')
    expect(hrefs).toContain('/docs/swagger-official')
    expect(hrefs).toContain('/openapi.yaml')
    expect(hrefs).toContain('/docs/health')
  })

  it('快捷链接卡片包含标题和描述', () => {
    const wrapper = mountView()
    const cards = wrapper.findAll('.quick-card')
    const first = cards[0]
    expect(first.find('strong').text()).toBe('自研文档门户')
    expect(first.find('span').text()).toBe('Go 版 API 文档中心首页')
  })

  it('渲染内嵌 iframe 指向 /docs', () => {
    const wrapper = mountView()
    const iframe = wrapper.find('iframe')
    expect(iframe.exists()).toBe(true)
    expect(iframe.attributes('src')).toBe('/docs')
    expect(iframe.attributes('title')).toBe('Swagger API 文档中心')
  })

  it('iframe 容器提供新窗口打开链接', () => {
    const wrapper = mountView()
    const embedTitle = wrapper.find('.embed-title')
    expect(embedTitle.exists()).toBe(true)
    const link = embedTitle.find('a')
    expect(link.attributes('href')).toBe('/docs')
    expect(link.attributes('target')).toBe('_blank')
  })

  it('渲染内嵌文档预览说明', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('内嵌文档预览')
    expect(text).toContain('默认展示 `/docs` 自研门户')
  })
})

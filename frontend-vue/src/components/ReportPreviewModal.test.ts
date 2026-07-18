import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import ReportPreviewModal from './ReportPreviewModal.vue'
import { mountWithPlugins } from '@/test-utils'
import { nextTick } from 'vue'

describe('ReportPreviewModal', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('show=true 时渲染 modal 到 body', async () => {
    mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '<p>hello</p>' },
    })
    await nextTick()
    expect(document.querySelector('.n-modal')).toBeTruthy()
  })

  it('默认标题为「报告预览」', async () => {
    mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '' },
    })
    await nextTick()
    expect(document.body.textContent ?? '').toContain('报告预览')
  })

  it('自定义标题', async () => {
    mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '', title: '质量报告预览' },
    })
    await nextTick()
    expect(document.body.textContent ?? '').toContain('质量报告预览')
  })

  it('渲染 iframe 元素', async () => {
    mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '' },
    })
    await nextTick()
    expect(document.querySelector('iframe')).toBeTruthy()
  })

  it('渲染「关闭」「下载」「打印」三个按钮', async () => {
    mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '' },
    })
    await nextTick()
    const buttons = document.querySelectorAll('.n-button')
    expect(buttons.length).toBeGreaterThanOrEqual(3)
    const texts = Array.from(buttons).map((b) => b.textContent ?? '')
    expect(texts.some((t) => t.includes('关闭'))).toBe(true)
    expect(texts.some((t) => t.includes('下载'))).toBe(true)
    expect(texts.some((t) => t.includes('打印'))).toBe(true)
  })

  it('点击关闭按钮触发 update:show=false', async () => {
    const wrapper = mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '' },
    })
    await nextTick()
    const comp = wrapper.findComponent(ReportPreviewModal)
    const closeBtn = Array.from(document.querySelectorAll('.n-button')).find((b) =>
      (b.textContent ?? '').includes('关闭'),
    ) as HTMLElement | undefined
    expect(closeBtn).toBeTruthy()
    if (closeBtn) {
      closeBtn.click()
      await nextTick()
    }
    const emitted = comp.emitted('update:show')
    expect(emitted).toBeTruthy()
    expect(emitted![0]).toEqual([false])
  })

  it('onDownload 创建 Blob 和下载链接', () => {
    const wrapper = mountWithPlugins(ReportPreviewModal, {
      props: { show: true, html: '<p>test</p>', filename: 'report.html' },
    })
    const vm = wrapper.findComponent(ReportPreviewModal).vm as any
    const blobSpy = vi.spyOn(globalThis, 'Blob').mockReturnValue({ size: 0 } as any)
    const urlSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:test' as any)
    const revokeSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    const clickSpy = vi.fn()
    const anchorMock = { click: clickSpy, href: '', download: '' }
    const createElementSpy = vi.spyOn(document, 'createElement').mockReturnValue(anchorMock as any)
    vm.onDownload()
    expect(blobSpy).toHaveBeenCalled()
    expect(urlSpy).toHaveBeenCalled()
    expect(clickSpy).toHaveBeenCalled()
    expect(revokeSpy).toHaveBeenCalled()
    blobSpy.mockRestore()
    urlSpy.mockRestore()
    revokeSpy.mockRestore()
    createElementSpy.mockRestore()
  })
})

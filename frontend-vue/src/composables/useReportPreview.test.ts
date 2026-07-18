import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { defineComponent, h } from 'vue'
import { useReportPreview } from './useReportPreview'

/**
 * useReportPreview 测试：报告预览状态管理
 *
 * 测试范围：
 * - 初始状态
 * - openReportPreview 成功路径
 * - openReportPreview 失败路径（错误消息）
 * - 自定义 title / filename / errorMessage
 */

// 用 host 组件包装 composable，让 useMessage 注入可用
function withReportPreview() {
  let result!: ReturnType<typeof useReportPreview>
  const Host = defineComponent({
    name: 'ReportPreviewHost',
    setup() {
      result = useReportPreview()
      return () => h('div')
    },
  })
  const wrapper = mountWithPlugins(Host)
  return { wrapper, result }
}

describe('useReportPreview', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('初始状态', () => {
    it('默认值正确', () => {
      const { wrapper, result } = withReportPreview()
      expect(result.showPreview.value).toBe(false)
      expect(result.previewHtml.value).toBe('')
      expect(result.previewTitle.value).toBe('报告预览')
      expect(result.previewFilename.value).toBe('report.html')
      wrapper.unmount()
    })
  })

  describe('openReportPreview 成功路径', () => {
    it('fetchHtml 返回的内容写入 previewHtml', async () => {
      const { wrapper, result } = withReportPreview()
      const fetchHtml = vi.fn().mockResolvedValue('<div>报告内容</div>')

      await result.openReportPreview(fetchHtml)

      expect(fetchHtml).toHaveBeenCalledOnce()
      expect(result.previewHtml.value).toBe('<div>报告内容</div>')
      expect(result.showPreview.value).toBe(true)
      wrapper.unmount()
    })

    it('自定义 title 和 filename', async () => {
      const { wrapper, result } = withReportPreview()
      await result.openReportPreview(vi.fn().mockResolvedValue('<html></html>'), {
        title: '采购订单报表',
        filename: 'purchase-order.html',
      })

      expect(result.previewTitle.value).toBe('采购订单报表')
      expect(result.previewFilename.value).toBe('purchase-order.html')
      wrapper.unmount()
    })

    it('未传 title/filename 时使用默认值', async () => {
      const { wrapper, result } = withReportPreview()
      await result.openReportPreview(vi.fn().mockResolvedValue('content'))

      expect(result.previewTitle.value).toBe('报告预览')
      expect(result.previewFilename.value).toBe('report.html')
      wrapper.unmount()
    })
  })

  describe('openReportPreview 失败路径', () => {
    it('fetchHtml 抛 Error 时调用 message.error 显示错误消息', async () => {
      const { wrapper, result } = withReportPreview()
      const fetchHtml = vi.fn().mockRejectedValue(new Error('网络异常'))

      await result.openReportPreview(fetchHtml)

      expect(fetchHtml).toHaveBeenCalledOnce()
      expect(result.showPreview.value).toBe(false)
      expect(wrapper.__naive?.message.error).toHaveBeenCalledWith('网络异常')
      wrapper.unmount()
    })

    it('fetchHtml 抛非 Error 时使用 errorMessage 兜底', async () => {
      const { wrapper, result } = withReportPreview()
      const fetchHtml = vi.fn().mockRejectedValue('string error')

      await result.openReportPreview(fetchHtml, { errorMessage: '预览失败' })

      expect(result.showPreview.value).toBe(false)
      expect(wrapper.__naive?.message.error).toHaveBeenCalledWith('预览失败')
      wrapper.unmount()
    })

    it('fetchHtml 抛非 Error 且无 errorMessage 时使用默认消息', async () => {
      const { wrapper, result } = withReportPreview()
      const fetchHtml = vi.fn().mockRejectedValue(null)

      await result.openReportPreview(fetchHtml)

      expect(wrapper.__naive?.message.error).toHaveBeenCalledWith('预览失败')
      wrapper.unmount()
    })

    it('失败时 showPreview 保持 false', async () => {
      const { wrapper, result } = withReportPreview()
      await result.openReportPreview(vi.fn().mockRejectedValue(new Error('fail')))
      expect(result.showPreview.value).toBe(false)
      wrapper.unmount()
    })
  })
})

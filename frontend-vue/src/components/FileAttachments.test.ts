import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import FileAttachments from './FileAttachments.vue'
import { mountWithPlugins } from '@/test-utils'

const mockListFiles = vi.fn()
const mockUploadFile = vi.fn()
vi.mock('@/api/files', () => ({
  listFiles: (...args: unknown[]) => mockListFiles(...args),
  uploadFile: (...args: unknown[]) => mockUploadFile(...args),
  getFileDownloadUrl: (id: string) => `/api/v1/files/${id}/download`,
}))

vi.mock('@/config/displayLabels', () => ({
  formatFileCategory: (c: string) => `分类:${c}`,
  formatFileSize: (s: number) => `${s}B`,
}))

beforeEach(() => {
  mockListFiles.mockReset()
  mockUploadFile.mockReset()
})

describe('FileAttachments', () => {
  it('无 entityId 时不加载文件', async () => {
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: '' },
    })
    await nextTick()
    expect(mockListFiles).not.toHaveBeenCalled()
  })

  it('有 entityId 时调用 listFiles 加载', async () => {
    mockListFiles.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListFiles).toHaveBeenCalledWith('order', 'o1')
  })

  it('加载失败时显示错误消息', async () => {
    mockListFiles.mockRejectedValue(new Error('加载失败'))
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    }) as any
    await nextTick()
    await nextTick()
    expect(wrapper.__naive.message.error).toHaveBeenCalled()
  })

  it('加载成功时渲染文件列表', async () => {
    mockListFiles.mockResolvedValue({
      data: [
        {
          id: 'f1',
          original_name: 'report.pdf',
          file_category: 'document',
          file_size: 1024,
        },
      ],
    })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('report.pdf')
    expect(wrapper.text()).toContain('分类:document')
    expect(wrapper.text()).toContain('1024B')
  })

  it('无文件时显示「暂无关联文件」', async () => {
    mockListFiles.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('暂无关联文件')
  })

  it('自定义 title 渲染', async () => {
    mockListFiles.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1', title: '合同附件' },
    })
    await nextTick()
    expect(wrapper.text()).toContain('合同附件')
  })

  it('默认 title 为「关联文件」', async () => {
    mockListFiles.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    expect(wrapper.text()).toContain('关联文件')
  })

  it('entityId 变化时重新加载', async () => {
    mockListFiles.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(FileAttachments, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListFiles).toHaveBeenCalledWith('order', 'o1')
    mockListFiles.mockClear()
    await wrapper.setProps({ entityId: 'o2' })
    await nextTick()
    expect(mockListFiles).toHaveBeenCalledWith('order', 'o2')
  })
})

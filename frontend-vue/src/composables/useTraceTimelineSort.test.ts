import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useTraceTimelineSort } from './useTraceTimelineSort'
import { TRACE_TIMELINE_SORT_PREF_KEY, TRACE_TIMELINE_SORT_OPTIONS } from '@/config/traceEvents'

/**
 * useTraceTimelineSort 测试：追溯时间轴排序偏好
 *
 * 测试范围：
 * - 初始 sortMode 从 localStorage 读取
 * - 无效 localStorage 值回退默认
 * - sortMode 变化时持久化
 * - sortOptions 直接来自配置
 * - localStorage 异常容错
 */

describe('useTraceTimelineSort', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  describe('初始 sortMode', () => {
    it('localStorage 无值时默认 time_asc', () => {
      const { sortMode } = useTraceTimelineSort()
      expect(sortMode.value).toBe('time_asc')
    })

    it('localStorage 有合法值时使用之', () => {
      localStorage.setItem(TRACE_TIMELINE_SORT_PREF_KEY, 'stage_desc')
      const { sortMode } = useTraceTimelineSort()
      expect(sortMode.value).toBe('stage_desc')
    })

    it('localStorage 有非法值时回退默认', () => {
      localStorage.setItem(TRACE_TIMELINE_SORT_PREF_KEY, 'invalid_mode')
      const { sortMode } = useTraceTimelineSort()
      expect(sortMode.value).toBe('time_asc')
    })

    it('localStorage 抛异常时回退默认', () => {
      vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
        throw new Error('storage disabled')
      })
      const { sortMode } = useTraceTimelineSort()
      expect(sortMode.value).toBe('time_asc')
    })
  })

  describe('持久化', () => {
    it('sortMode 变化时写入 localStorage', async () => {
      const { sortMode } = useTraceTimelineSort()
      sortMode.value = 'time_desc'
      // watch 触发是异步的，等一个微任务
      await Promise.resolve()
      expect(localStorage.getItem(TRACE_TIMELINE_SORT_PREF_KEY)).toBe('time_desc')
    })

    it('多次变化只保留最后值', async () => {
      const { sortMode } = useTraceTimelineSort()
      sortMode.value = 'stage_asc'
      await Promise.resolve()
      sortMode.value = 'stage_desc'
      await Promise.resolve()
      expect(localStorage.getItem(TRACE_TIMELINE_SORT_PREF_KEY)).toBe('stage_desc')
    })

    it('localStorage.setItem 抛异常时静默吞掉', async () => {
      vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
        throw new Error('quota exceeded')
      })
      const { sortMode } = useTraceTimelineSort()
      // 不应抛错
      expect(() => {
        sortMode.value = 'time_desc'
      }).not.toThrow()
      await Promise.resolve()
    })
  })

  describe('sortOptions', () => {
    it('返回配置中的排序选项', () => {
      const { sortOptions } = useTraceTimelineSort()
      expect(sortOptions).toBe(TRACE_TIMELINE_SORT_OPTIONS)
    })

    it('包含所有四种排序模式', () => {
      const { sortOptions } = useTraceTimelineSort()
      const values = sortOptions.map((o) => o.value)
      expect(values).toEqual(expect.arrayContaining(['time_asc', 'time_desc', 'stage_asc', 'stage_desc']))
      expect(values).toHaveLength(4)
    })

    it('每个选项有 label 和 value', () => {
      const { sortOptions } = useTraceTimelineSort()
      for (const opt of sortOptions) {
        expect(opt.label).toBeTruthy()
        expect(opt.value).toBeTruthy()
      }
    })
  })

  describe('跨实例共享', () => {
    it('多个 useTraceTimelineSort 实例共享同一 localStorage', async () => {
      const a = useTraceTimelineSort()
      a.sortMode.value = 'stage_asc'
      await Promise.resolve()

      // 新实例从 localStorage 读取最新值
      const b = useTraceTimelineSort()
      expect(b.sortMode.value).toBe('stage_asc')
    })
  })
})

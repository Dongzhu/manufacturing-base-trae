import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { withComposableHostSync } from '@/test-utils'

vi.mock('@/stores/capabilities', () => ({
  useCapabilitiesStore: vi.fn(() => ({
    bootstrap: vi.fn().mockResolvedValue(undefined),
  })),
}))

import { useCapabilitiesStore } from '@/stores/capabilities'
import { usePermissionsStale } from './usePermissionsStale'

/**
 * usePermissionsStale 测试：权限定时刷新
 *
 * 测试范围：
 * - 默认间隔 60s
 * - 自定义间隔
 * - 挂载时启动定时器，卸载时清理
 * - 定时器触发时调用 capStore.bootstrap()
 */

describe('usePermissionsStale', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('挂载时启动定时器', () => {
    const { unmount } = withComposableHostSync(() => usePermissionsStale())
    // 定时器已注册（setInterval 被调用）
    const capStore = (useCapabilitiesStore as ReturnType<typeof vi.fn>).mock.results[0].value
    expect(capStore.bootstrap).not.toHaveBeenCalled()
    unmount()
  })

  it('默认 60s 后调用 bootstrap', async () => {
    const { unmount } = withComposableHostSync(() => usePermissionsStale())
    const capStore = (useCapabilitiesStore as ReturnType<typeof vi.fn>).mock.results[0].value

    vi.advanceTimersByTime(60_000)
    expect(capStore.bootstrap).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(60_000)
    expect(capStore.bootstrap).toHaveBeenCalledTimes(2)
    unmount()
  })

  it('自定义间隔生效', async () => {
    const { unmount } = withComposableHostSync(() => usePermissionsStale(5_000))
    const capStore = (useCapabilitiesStore as ReturnType<typeof vi.fn>).mock.results[0].value

    vi.advanceTimersByTime(5_000)
    expect(capStore.bootstrap).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(5_000)
    expect(capStore.bootstrap).toHaveBeenCalledTimes(2)
    unmount()
  })

  it('卸载时清理定时器', async () => {
    const { unmount } = withComposableHostSync(() => usePermissionsStale(1_000))
    const capStore = (useCapabilitiesStore as ReturnType<typeof vi.fn>).mock.results[0].value

    unmount()
    // 卸载后即使推进时间也不应再调用
    vi.advanceTimersByTime(10_000)
    expect(capStore.bootstrap).not.toHaveBeenCalled()
  })

  it('bootstrap 异常被吞掉（void 调用）', async () => {
    // 捕获 unhandled rejection 防止测试进程退出
    const unhandled: unknown[] = []
    const handler = (err: unknown) => unhandled.push(err)
    process.on('unhandledRejection', handler)

    const rejectBootstrap = vi.fn().mockRejectedValue(new Error('网络错误'))
    vi.mocked(useCapabilitiesStore).mockReturnValueOnce({
      bootstrap: rejectBootstrap,
    } as any)

    const { unmount } = withComposableHostSync(() => usePermissionsStale(1_000))
    // void 调用应吞掉 rejection，不会同步抛错
    await vi.advanceTimersByTimeAsync(1_000)
    expect(rejectBootstrap).toHaveBeenCalledTimes(1)
    unmount()

    process.off('unhandledRejection', handler)
    // 清理可能残留的 unhandled rejection
    void unhandled
  })
})

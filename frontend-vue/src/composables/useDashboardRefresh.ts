import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useSettingsStore } from '@/stores/settings'

/** 驾驶舱实时刷新：定时轮询 + 手动刷新，静默更新不遮挡整页 */
export function useDashboardRefresh(
  load: (options?: { silent?: boolean; refresh?: boolean }) => Promise<void>,
  fixedIntervalSec?: number,) {
  const settingsStore = useSettingsStore()
  const lastUpdated = ref<Date | null>(null)
  const autoRefreshing = ref(false)
  let timer: ReturnType<typeof setInterval> | null = null

  // 刷新间隔（秒）：优先使用固定值，否则从系统设置读取
  const intervalSec = computed(() => {
    if (fixedIntervalSec != null) return fixedIntervalSec
    return settingsStore.getRefreshInterval()
  })

  // 刷新间隔（毫秒），0 表示关闭自动刷新
  const intervalMs = computed(() => intervalSec.value * 1000)

  // 是否启用自动刷新
  const autoRefreshEnabled = computed(() => intervalMs.value > 0)

  async function refresh(silent = false) {
    if (silent) autoRefreshing.value = true
    try {
      // 始终使用 refresh: '1' 强制获取最新数据，确保实时性
      await load({ silent, refresh: true })
      lastUpdated.value = new Date()
    } finally {
      autoRefreshing.value = false
    }
  }

  function startTimer() {
    stopTimer()
    if (!autoRefreshEnabled.value) return
    timer = setInterval(() => refresh(true), intervalMs.value)
  }

  function stopTimer() {
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }

  const lastUpdatedText = computed(() => {
    if (!lastUpdated.value) return '尚未刷新'
return lastUpdated.value.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  })

  // 刷新间隔描述文本
  const intervalText = computed(() => {
    if (!autoRefreshEnabled.value) return '已关闭自动刷新'
    const sec = intervalSec.value
    if (sec < 60) return `每 ${sec} 秒自动刷新`
    const min = Math.floor(sec / 60)
    const rem = sec % 60
    if (rem === 0) return `每 ${min} 分钟自动刷新`
    return `每 ${min} 分 ${rem} 秒自动刷新`
  })

  onMounted(() => {
    // 确保设置已加载
    if (!settingsStore.loading && Object.keys(settingsStore.settings).length === 0) {
      settingsStore.fetchSettings().catch(() => {})
    }
    startTimer()
  })

  // 监听间隔变化，重新启动定时器
  watch(intervalMs, () => {
    startTimer()
  })

  onUnmounted(() => {
    stopTimer()
  })

  return { lastUpdated, lastUpdatedText, autoRefreshing, refresh, intervalSec, intervalText, autoRefreshEnabled }
}

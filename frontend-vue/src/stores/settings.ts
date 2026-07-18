import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref } from 'vue'
import { listSettings } from '@/api/settings'

export const useSettingsStore = defineStore('settings', () => {
  // 所有设置项的键值对（后端返回的都是字符串）
  const settings = ref<Record<string, string>>({})
  const loading = ref(false)

  /**
   * 调用 listSettings() API 获取所有设置
   * 将后端返回的 SystemSetting[] 转换为 Record<string, string>
   */
  async function fetchSettings() {
    loading.value = true
    try {
      const res = await listSettings()
      settings.value = Object.fromEntries(
        (res ?? []).map((item) => [item.key, item.value]),
      )
    } catch {
      settings.value = {}
    } finally {
      loading.value = false
    }
  }

  /**
   * 获取单个设置值（原始字符串）
   * @param key 设置项的 key
   */
  function getSetting(key: string): string | undefined {
    return settings.value[key]
  }

  /**
   * 获取布尔类型设置
   * 支持 "true"/"false"、"1"/"0"、"yes"/"no" 等常见字符串形式
   * @param key 设置项的 key
   * @param defaultValue 默认值
   */
  function getBoolean(key: string, defaultValue: boolean): boolean {
    const raw = settings.value[key]
    if (raw === undefined || raw === null || raw === '') return defaultValue
    const normalized = String(raw).trim().toLowerCase()
    if (['true', '1', 'yes', 'on'].includes(normalized)) return true
    if (['false', '0', 'no', 'off'].includes(normalized)) return false
    return defaultValue
  }

  /**
   * 获取数字类型设置
   * @param key 设置项的 key
   * @param defaultValue 默认值
   */
  function getNumber(key: string, defaultValue: number): number {
    const raw = settings.value[key]
    if (raw === undefined || raw === null || raw === '') return defaultValue
    const num = Number(raw)
    return Number.isFinite(num) ? num : defaultValue
  }

  /**
   * 获取字符串类型设置
   * @param key 设置项的 key
   * @param defaultValue 默认值
   */
  function getString(key: string, defaultValue: string): string {
    const raw = settings.value[key]
    if (raw === undefined || raw === null || raw === '') return defaultValue
    return String(raw)
  }

  /**
   * 返回仪表盘刷新间隔（秒）
   * 从 dashboard.refresh_interval 设置读取，默认 30
   */
  function getRefreshInterval(): number {
    return getNumber('dashboard.refresh_interval', 30)
  }

  return {
    settings,
    loading,
    fetchSettings,
    getSetting,
    getBoolean,
    getNumber,
    getString,
    getRefreshInterval,
  }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useSettingsStore, import.meta.hot))
}

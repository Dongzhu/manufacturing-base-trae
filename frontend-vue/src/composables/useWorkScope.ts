import { computed, watch, type WatchCallback } from 'vue'
import { useWorkContextStore } from '@/stores/workContext'

/** 业务列表/驾驶舱按当前工作上下文过滤 */
export function useWorkScope() {
  const ctx = useWorkContextStore()
  const scopeParams = computed(() => ctx.scopeParams)
  const isScoped = computed(() => ctx.isScoped)
  const label = computed(() => ctx.label)
  return { ctx, scopeParams, isScoped, label }
}

/** scope 切换时自动刷新列表/驾驶舱 */
export function useScopeReload(callback: WatchCallback, options?: { immediate?: boolean }) {
  const { scopeParams } = useWorkScope()
  watch(scopeParams, callback, { deep: true, immediate: options?.immediate })
}

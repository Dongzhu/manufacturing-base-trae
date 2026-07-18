/**
 * usePermissionsStale – lightweight composable that periodically
 * re-fetches the current user's permissions so the UI stays
 * reasonably fresh without a full page reload.
 */

import { onMounted, onUnmounted } from 'vue'
import { useCapabilitiesStore } from '@/stores/capabilities'

let _timer: ReturnType<typeof setInterval> | undefined

export function usePermissionsStale(intervalMs = 60_000) {
  const capStore = useCapabilitiesStore()

  onMounted(() => {
    _timer = setInterval(() => {
      void capStore.bootstrap()
    }, intervalMs)
  })

  onUnmounted(() => {
    if (_timer !== undefined) {
      clearInterval(_timer)
      _timer = undefined
    }
  })
}

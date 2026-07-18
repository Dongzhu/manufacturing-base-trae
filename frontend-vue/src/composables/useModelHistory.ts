import { ref, computed } from 'vue'

export interface TransformSnapshot {
  position: [number, number, number]
  rotation: [number, number, number]
  scale: [number, number, number]
  timestamp: number
  label?: string
}

export interface UseModelHistoryOptions {
  maxSize?: number
}

export function useModelHistory(opts: UseModelHistoryOptions = {}) {
  const maxSize = opts.maxSize ?? 30
  const past = ref<TransformSnapshot[]>([])
  const future = ref<TransformSnapshot[]>([])

  const canUndo = computed(() => past.value.length > 0)
  const canRedo = computed(() => future.value.length > 0)

  function push(snapshot: TransformSnapshot) {
    past.value.push(snapshot)
    if (past.value.length > maxSize) {
      past.value.shift()
    }
    future.value = []
  }

  function undo(): TransformSnapshot | null {
    if (!canUndo.value) return null
    const snap = past.value.pop()!
    future.value.push(snap)
    return snap
  }

  function redo(): TransformSnapshot | null {
    if (!canRedo.value) return null
    const snap = future.value.pop()!
    past.value.push(snap)
    return snap
  }

  function clear() {
    past.value = []
    future.value = []
  }

  return {
    past,
    future,
    canUndo,
    canRedo,
    push,
    undo,
    redo,
    clear,
  }
}

import { ref, watch } from 'vue'
import {
  TRACE_TIMELINE_SORT_OPTIONS,
  TRACE_TIMELINE_SORT_PREF_KEY,
  type TraceTimelineSortMode,
} from '@/config/traceEvents'

const VALID_MODES = new Set<TraceTimelineSortMode>([
  'time_asc',
  'time_desc',
  'stage_asc',
  'stage_desc',
])

function loadSortMode(): TraceTimelineSortMode {
  try {
    const stored = localStorage.getItem(TRACE_TIMELINE_SORT_PREF_KEY)
    if (stored && VALID_MODES.has(stored as TraceTimelineSortMode)) {
      return stored as TraceTimelineSortMode
    }
  } catch {
    // ignore storage errors
  }
  return 'time_asc'
}

/** 追溯时间轴排序偏好（跨页面共享，持久化到 localStorage） */
export function useTraceTimelineSort() {
  const sortMode = ref<TraceTimelineSortMode>(loadSortMode())

  watch(sortMode, (value) => {
    try {
      localStorage.setItem(TRACE_TIMELINE_SORT_PREF_KEY, value)
    } catch {
      // ignore storage errors
    }
  })

  return {
    sortMode,
    sortOptions: TRACE_TIMELINE_SORT_OPTIONS,
  }
}

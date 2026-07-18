import { ref, onMounted, onUnmounted, computed } from 'vue'

const queries = {
  xs: '(max-width: 575px)',
  sm: '(min-width: 576px) and (max-width: 767px)',
  md: '(min-width: 768px) and (max-width: 1023px)',
  lg: '(min-width: 1024px) and (max-width: 1439px)',
  xl: '(min-width: 1440px) and (max-width: 1919px)',
  '2xl': '(min-width: 1920px)',
  mobile: '(max-width: 1023px)',
  tablet: '(min-width: 768px) and (max-width: 1023px)',
  desktop: '(min-width: 1024px)',
} as const

type BreakpointKey = keyof typeof queries

function matchQuery(q: string): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false
  return window.matchMedia(q).matches
}

export function useBreakpoints() {
  const width = ref(typeof window === 'undefined' ? 1440 : window.innerWidth)
  // 用 width 作为 Vue 响应式来源，但具体判断仍按 matchMedia 语义（向后兼容测试）
  const matchState = ref({
    mobile: matchQuery(queries.mobile),
    tablet: matchQuery(queries.tablet),
    desktop: matchQuery(queries.desktop),
  })

  const update = () => {
    width.value = window.innerWidth
    matchState.value = {
      mobile: matchQuery(queries.mobile),
      tablet: matchQuery(queries.tablet),
      desktop: matchQuery(queries.desktop),
    }
  }

  onMounted(() => {
    if (typeof window === 'undefined') return
    width.value = window.innerWidth
    update()
    window.addEventListener('resize', update, { passive: true })
  })

  onUnmounted(() => {
    if (typeof window === 'undefined') return
    window.removeEventListener('resize', update)
  })

  const is = (key: BreakpointKey) => computed(() => matchQuery(queries[key]))

  return {
    width,
    isMobile: computed(() => matchState.value.mobile),
    isTablet: computed(() => matchState.value.tablet),
    isDesktop: computed(() => matchState.value.desktop),
    is,
    columns: computed(() => {
      if (width.value < 576) return 1
      if (width.value < 768) return 2
      if (width.value < 1024) return 2
      if (width.value < 1440) return 3
      return 4
    }),
  }
}

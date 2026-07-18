import { ref, onUnmounted, nextTick, type Ref } from 'vue'

export interface HoverInfoOptions {
  enterDelay?: number
  leaveDelay?: number
  offset?: number
  cardClass?: string
  zIndex?: number
  hideOnScroll?: boolean
}

export interface HoverInfoResult<T = any> {
  hoveredItem: Ref<T | null>
  cardStyle: Ref<Record<string, string>>
  isVisible: Ref<boolean>
  handleEnter: (item: T, e: MouseEvent) => void
  handleLeave: (e?: MouseEvent) => void
  handleCardEnter: () => void
  handleCardLeave: (e?: MouseEvent) => void
  hide: () => void
  getRowProps: (item: T) => Record<string, any>
  getNodeProps: (item: T) => Record<string, any>
}

export function useHoverInfo<T = any>(options: HoverInfoOptions = {}): HoverInfoResult<T> {
  const {
    enterDelay = 80,
    leaveDelay = 180,
    offset = 14,
    cardClass = 'hover-info-card',
    zIndex = 3000,
    hideOnScroll = true,
  } = options

  const hoveredItem = ref<T | null>(null) as Ref<T | null>
  const cardStyle = ref<Record<string, string>>({})
  const isVisible = ref(false)

  let enterTimer: ReturnType<typeof setTimeout> | null = null
  let leaveTimer: ReturnType<typeof setTimeout> | null = null
  let pendingItem: T | null = null
  let pendingEvent: MouseEvent | null = null

  function clearTimers() {
    if (enterTimer) {
      clearTimeout(enterTimer)
      enterTimer = null
    }
    if (leaveTimer) {
      clearTimeout(leaveTimer)
      leaveTimer = null
    }
  }

  function isMovingToCard(e?: MouseEvent): boolean {
    if (!e?.relatedTarget) return false
    const related = e.relatedTarget as Element | null
    return !!(related?.closest?.(`.${cardClass}`))
  }

  function updatePosition(clientX: number, clientY: number) {
    const padding = 8
    const vw = window.innerWidth
    const vh = window.innerHeight

    let x = clientX + offset
    let y = clientY + offset

    const card = document.querySelector(`.${cardClass}`) as HTMLElement | null
    if (card) {
      const w = card.offsetWidth
      const h = card.offsetHeight

      if (x + w > vw - padding) {
        x = clientX - w - offset
      }
      if (y + h > vh - padding) {
        y = clientY - h - offset
      }
    }

    x = Math.max(padding, Math.min(x, vw - padding))
    y = Math.max(padding, Math.min(y, vh - padding))

    cardStyle.value = {
      position: 'fixed',
      left: `${x}px`,
      top: `${y}px`,
      zIndex: String(zIndex),
    }
  }

  function showCard(item: T, e: MouseEvent) {
    hoveredItem.value = item
    isVisible.value = true
    nextTick(() => {
      updatePosition(e.clientX, e.clientY)
      requestAnimationFrame(() => {
        updatePosition(e.clientX, e.clientY)
      })
    })
  }

  function handleEnter(item: T, e: MouseEvent) {
    clearTimers()
    pendingItem = item
    pendingEvent = e

    if (isVisible.value && hoveredItem.value === item) {
      nextTick(() => {
        updatePosition(e.clientX, e.clientY)
      })
      return
    }

    if (enterDelay > 0) {
      enterTimer = setTimeout(() => {
        enterTimer = null
        if (pendingItem && pendingEvent) {
          showCard(pendingItem, pendingEvent)
        }
      }, enterDelay)
    } else {
      showCard(item, e)
    }
  }

  function handleLeave(e?: MouseEvent) {
    if (isMovingToCard(e)) return
    clearTimers()
    pendingItem = null
    pendingEvent = null
    scheduleHide()
  }

  function scheduleHide() {
    clearTimers()
    leaveTimer = setTimeout(() => {
      isVisible.value = false
      hoveredItem.value = null
      leaveTimer = null
    }, leaveDelay)
  }

  function handleCardEnter() {
    clearTimers()
    pendingItem = null
    pendingEvent = null
  }

  function handleCardLeave(e?: MouseEvent) {
    if (isMovingToCard(e)) return
    clearTimers()
    scheduleHide()
  }

  function hide() {
    clearTimers()
    pendingItem = null
    pendingEvent = null
    isVisible.value = false
    hoveredItem.value = null
  }

  function handleScroll() {
    if (hideOnScroll && isVisible.value) {
      hide()
    }
  }

  function getRowProps(item: T) {
    return {
      onMouseenter: (e: MouseEvent) => handleEnter(item, e),
      onMouseleave: (e: MouseEvent) => handleLeave(e),
    }
  }

  function getNodeProps(item: T) {
    return {
      onMouseenter: (e: MouseEvent) => handleEnter(item, e),
      onMouseleave: (e: MouseEvent) => handleLeave(e),
    }
  }

  if (hideOnScroll) {
    window.addEventListener('scroll', handleScroll, true)
    window.addEventListener('wheel', handleScroll, { passive: true })
  }

  onUnmounted(() => {
    clearTimers()
    if (hideOnScroll) {
      window.removeEventListener('scroll', handleScroll, true)
      window.removeEventListener('wheel', handleScroll)
    }
  })

  return {
    hoveredItem,
    cardStyle,
    isVisible,
    handleEnter,
    handleLeave,
    handleCardEnter,
    handleCardLeave,
    hide,
    getRowProps,
    getNodeProps,
  }
}

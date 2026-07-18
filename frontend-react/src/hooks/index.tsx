import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useWorkContextStore } from '@/stores/workContext'

/**
 * 统一断点上下文：仅在 AppShell 挂一次 resize 监听，
 * 业务组件通过 useBreakpoints() 读取，避免每页 addEventListener('resize')。
 */
export interface Breakpoints {
  width: number
  isMobile: boolean
  isTablet: boolean
  isDesktop: boolean
  columns: number
}

const BreakpointsContext = createContext<Breakpoints | null>(null)

export function BreakpointsProvider({ children }: { children: ReactNode }) {
  const [width, setWidth] = useState(() =>
    typeof window !== 'undefined' ? window.innerWidth : 1200,
  )
  useEffect(() => {
    const onResize = () => setWidth(window.innerWidth)
    // passive 提升滚动性能
    window.addEventListener('resize', onResize, { passive: true })
    return () => window.removeEventListener('resize', onResize)
  }, [])
  const value = useMemo<Breakpoints>(
    () => ({
      width,
      isMobile: width < 768,
      isTablet: width >= 768 && width < 1024,
      isDesktop: width >= 1024,
      columns: width < 768 ? 1 : width < 1024 ? 2 : 3,
    }),
    [width],
  )
  return <BreakpointsContext.Provider value={value}>{children}</BreakpointsContext.Provider>
}

export function useBreakpoints(): Breakpoints {
  const ctx = useContext(BreakpointsContext)
  // 兜底：脱离 Provider 时返回 desktop 默认值，避免崩溃
  return ctx ?? { width: 1200, isMobile: false, isTablet: false, isDesktop: true, columns: 3 }
}

// ---------- 工作上下文 ----------
export function useWorkScope() {
  // selector 模式：仅订阅派生字段，避免无关字段变化引发重渲染
  const scopeParams = useWorkContextStore((s) => s.scopeParams)
  const isScoped = useWorkContextStore((s) => s.isScoped)
  const label = useWorkContextStore((s) => s.label)
  // 兼容旧 API：ctx 为完整工作上下文快照（CreateView 仍消费 correlation_id 等字段）
  const ctx = useWorkContextStore((s) => ({
    correlation_id: s.correlation_id,
    project_id: s.project_id,
    batch_id: s.batch_id,
    flow_line_id: s.flow_line_id,
    current_stage: s.current_stage,
    label: s.label,
    mode: s.mode,
  }))
  return { scopeParams, isScoped, label, ctx }
}

/**
 * 作用域变化时执行 callback。
 * 修复：去掉 JSON.stringify，对象本身即可作为依赖（zustand selector 已浅比较）。
 */
export function useScopeReload(callback: () => void) {
  const scopeParams = useWorkContextStore((s) => s.scopeParams)
  useEffect(() => {
    callback()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scopeParams])
}

// ---------- 通用导出 ----------
export { useEntityReport } from './useEntityReport'
export type { ReportGenerateResult } from './useEntityReport'
export { useTraceTimeline } from './useTraceTimeline'

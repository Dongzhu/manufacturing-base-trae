/** Minimal router shape for trace event navigation (framework-agnostic). */
export type RouteLocationRaw =
  | string
  | { name?: string; path?: string; query?: Record<string, string>; params?: Record<string, string> }

export interface TraceRouter {
  push: (to: RouteLocationRaw) => void | Promise<void>
}

import { defineComponent, h, defineAsyncComponent } from 'vue'
import { mount } from '@vue/test-utils'

/**
 * 在真实 Vue 组件实例上下文中运行 composable，让 onMounted / onUnmounted / provide / inject 等生命周期钩子生效。
 *
 * 背景：直接在测试中调用 `useXxx()` 时，如果 composable 内部用了 `onMounted` / `onUnmounted`，
 * Vue 会打印警告 "onMounted is called when there is no active component instance to be associated with"，
 * 钩子也不会触发。本工具用一个最小的宿主组件包装 composable 调用。
 *
 * 使用方式：
 *   import { withComposableHost } from '@/test-utils'
 *
 *   const result = await withComposableHost(() => {
 *     const refresh = useDashboardRefresh(loadFn)
 *     return { refresh }
 *   })
 *   expect(result.refresh.intervalSec.value).toBe(30)
 *
 * 返回值：setup 函数 return 的对象，所有 ref/reactive 都保留响应性，可在测试中读取 .value。
 */
export function withComposableHost<T>(
  setup: () => T,
  options: { autoUnmount?: boolean } = {},
): Promise<T> {
  const { autoUnmount = true } = options

  return new Promise<T>((resolve, reject) => {
    let resolved: T
    const Host = defineComponent({
      setup() {
        try {
          resolved = setup()
          return () => h('div', { class: 'composable-host' })
        } catch (err) {
          reject(err)
          return () => h('div')
        }
      },
      async mounted() {
        // 等待一次微任务，让内部 await onMounted 链跑完
        await Promise.resolve()
        resolve(resolved)
        if (autoUnmount) {
          // 不立即卸载，让测试可以读取响应式值；
          // 调用方需要时手动 unmount（通过返回的对象附加 wrapper）
        }
      },
    })

    const wrapper = mount(Host)
    // 把卸载方法附加到 wrapper，方便测试中需要清理时调用
    void wrapper
  })
}

/**
 * 同步版本：setup 不含异步逻辑时使用。
 * 比 withComposableHost 少一次微任务等待，更快。
 */
export function withComposableHostSync<T>(setup: () => T): { result: T; unmount: () => void } {
  let resolved!: T
  const Host = defineComponent({
    setup() {
      resolved = setup()
      return () => h('div', { class: 'composable-host' })
    },
  })
  const wrapper = mount(Host)
  return {
    get result() {
      return resolved
    },
    unmount: () => wrapper.unmount(),
  }
}

void defineAsyncComponent

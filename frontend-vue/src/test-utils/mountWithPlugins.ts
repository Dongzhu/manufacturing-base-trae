import { vi } from 'vitest'
import { defineComponent, h, provide } from 'vue'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import type { Component } from 'vue'

/**
 * naive-ui / @vue-flow 等 UI 库的 inject 上下文 mock。
 *
 * naive-ui 的 useMessage / useDialog / useNotification 依赖 NConfigProvider 提供的 inject，
 * 在测试中直接调用会拿到 undefined，组件会抛错。这里通过 provide 注入最小可用 mock。
 */
export interface NaiveMessageMock {
  success: ReturnType<typeof vi.fn>
  error: ReturnType<typeof vi.fn>
  warning: ReturnType<typeof vi.fn>
  info: ReturnType<typeof vi.fn>
  loading: ReturnType<typeof vi.fn>
  destroyAll: ReturnType<typeof vi.fn>
}

export function createNaiveMessageMock(): NaiveMessageMock {
  return {
    success: vi.fn(),
    error: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    loading: vi.fn(() => ({ close: vi.fn() })),
    destroyAll: vi.fn(),
  }
}

export function createNaiveDialogMock() {
  return {
    create: vi.fn(() => ({
      destroy: vi.fn(),
      hide: vi.fn(),
      show: vi.fn(),
    })),
    success: vi.fn(),
    warning: vi.fn(),
    error: vi.fn(),
    info: vi.fn(),
  }
}

export function createNaiveNotificationMock() {
  return {
    create: vi.fn(() => ({ destroy: vi.fn() })),
    success: vi.fn(),
    warning: vi.fn(),
    error: vi.fn(),
    info: vi.fn(),
  }
}

/**
 * 注入 naive-ui 反馈 API 的宿主组件。
 *
 * 任何被 mountWithPlugins 包装的组件内部调用 useMessage() / useDialog() /
 * useNotification() 都会拿到下面这些 mock 对象。
 */
export function createNaiveProviders() {
  const message = createNaiveMessageMock()
  const dialog = createNaiveDialogMock()
  const notification = createNaiveNotificationMock()
  return { message, dialog, notification }
}

export type NaiveProviders = ReturnType<typeof createNaiveProviders>

export interface MountWithPluginsOptions extends ComponentMountingOptions<any> {
  /** 是否安装 Pinia（默认 true） */
  pinia?: boolean | Pinia
  /** 注入 naive-ui providers（默认 true） */
  naiveProviders?: boolean | NaiveProviders
  /** stub 掉所有 naive-ui 组件（默认 true，避免真实渲染开销） */
  stubNaiveComponents?: boolean
}

/**
 * 用法：
 *
 *   import { mountWithPlugins } from '@/test-utils'
 *   import MyComponent from './MyComponent.vue'
 *
 *   const wrapper = mountWithPlugins(MyComponent, {
 *     props: { foo: 'bar' },
 *   })
 *
 *   // 访问 naive-ui mock
 *   wrapper.__naive.message.success('...')
 */
export function mountWithPlugins(
  component: Component,
  options: MountWithPluginsOptions = {},
) {
  const {
    pinia: piniaOpt = true,
    naiveProviders: providersOpt = true,
    stubNaiveComponents = true,
    ...rest
  } = options

  let pinia: Pinia | undefined
  if (piniaOpt === true) {
    pinia = createPinia()
    setActivePinia(pinia)
  } else if (piniaOpt) {
    pinia = piniaOpt
    setActivePinia(pinia)
  }

  const providers = providersOpt === true ? createNaiveProviders() : providersOpt || undefined

  // 包装组件：注入 naive-ui providers，再渲染被测组件
  const Wrapped = defineComponent({
    name: 'MountWithPluginsHost',
    setup() {
      if (providers) {
        provide('n-message-api' as any, providers.message)
        provide('n-dialog-api' as any, providers.dialog)
        provide('n-notification-api' as any, providers.notification)
      }
    },
    render() {
      return h(component as any, this.$attrs as any, this.$slots as any)
    },
  })

  // n-button 字符串 stub：直接渲染为原生 <button>，方便测试用 findAll('button') 找元素
  const stubs: Record<string, any> = stubNaiveComponents
    ? {
        'n-button': { template: '<button v-bind="$attrs"><slot /></button>' },
        'n-input': { template: '<input v-bind="$attrs" />' },
        'n-modal': { template: '<div v-if="$attrs.show !== false" class="n-modal-stub"><slot /></div>' },
        'n-form-item': { template: '<div class="n-form-item-stub"><label v-if="$attrs.label">{{ $attrs.label }}</label><slot /></div>' },
        'n-popconfirm': { template: '<div><slot name="trigger" /></div>' },
        'n-icon': { template: '<span v-bind="$attrs"><slot /></span>' },
        'n-text': { template: '<span v-bind="$attrs"><slot /></span>' },
        'n-tag': { template: '<span v-bind="$attrs"><slot /></span>' },
        'n-space': { template: '<div v-bind="$attrs"><slot /></div>' },
        'n-divider': { template: '<hr v-bind="$attrs" />' },
        // 复杂组件 true stub（不渲染）
        'n-form': true,
        'n-select': true,
        'n-data-table': true,
        'n-card': true,
        'n-tabs': true,
        'n-tab': true,
        'n-pagination': true,
        'n-date-picker': true,
        'n-checkbox': true,
        'n-radio': true,
        'n-radio-group': true,
        'n-switch': true,
        'n-popover': true,
        'n-tooltip': true,
        'n-tree': true,
        'n-tree-select': true,
        'n-config-provider': true,
        'n-message-provider': true,
        'n-dialog-provider': true,
        'n-notification-provider': true,
        'n-loading-provider': true,
        'n-drawer': true,
        'n-dropdown': true,
        'n-menu': true,
        'n-layout': true,
        'n-layout-sider': true,
        'n-layout-content': true,
        'n-layout-header': true,
        'n-badge': true,
        'n-progress': true,
        'n-steps': true,
        'n-step': true,
        'n-collapse': true,
        'n-collapse-item': true,
        'n-empty': true,
        'n-alert': true,
        'n-breadcrumb': true,
        'n-breadcrumb-item': true,
        'n-upload': true,
        'n-spin': true,
        'n-grid': true,
        'n-grid-item': true,
        'n-statistic': true,
      }
    : {}

  const wrapper = mount(Wrapped as Component, {
    ...rest,
    global: {
      ...rest.global,
      stubs: {
        ...stubs,
        ...((rest.global?.stubs as Record<string, boolean>) || {}),
      },
      plugins: [...(rest.global?.plugins || []), ...(pinia ? [pinia] : [])],
    },
  })

  const wrapperWithExtras = wrapper as typeof wrapper & {
    __naive?: NaiveProviders
    __pinia?: Pinia
  }
  if (providers) wrapperWithExtras.__naive = providers
  if (pinia) wrapperWithExtras.__pinia = pinia

  return wrapperWithExtras
}

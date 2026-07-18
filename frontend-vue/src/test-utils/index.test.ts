import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, h, ref, onMounted, onUnmounted } from 'vue'
import {
  createMockStorage,
  stubStorage,
  mockApiData,
  mockApiList,
  mockApiArray,
  mockApiReject,
  mockApiSet,
  createNaiveProviders,
  mountWithPlugins,
  withComposableHost,
  withComposableHostSync,
} from './index'

describe('test-utils/mockStorage', () => {
  it('createMockStorage 提供完整 Storage 接口', () => {
    const s = createMockStorage({ a: '1' })
    expect(s.getItem('a')).toBe('1')
    expect(s.getItem('missing')).toBe(null)
    expect(s.getItem).toHaveBeenCalledWith('a')

    s.setItem('b', '2')
    expect(s.getItem('b')).toBe('2')

    s.removeItem('a')
    expect(s.getItem('a')).toBe(null)

    expect(Object.keys(s.store)).toHaveLength(1)
    s.reset()
    expect(Object.keys(s.store)).toHaveLength(0)

    s.clear()
    expect(s.store).toEqual({})
  })

  it('stubStorage 替换全局 localStorage / sessionStorage', () => {
    const ls = stubStorage('localStorage', { token: 'abc' })
    expect(globalThis.localStorage.getItem('token')).toBe('abc')
    expect(ls.store).toEqual({ token: 'abc' })

    const ss = stubStorage('sessionStorage', { sid: 'xyz' })
    expect(globalThis.sessionStorage.getItem('sid')).toBe('xyz')
    expect(ss.store).toEqual({ sid: 'xyz' })
  })

  it('setItem 强制字符串化', () => {
    const s = createMockStorage()
    // @ts-expect-error 测试容错
    s.setItem('num', 123 as any)
    expect(s.store.num).toBe('123')
  })
})

describe('test-utils/mockApi', () => {
  it('mockApiData 包裹单值', () => {
    const r = mockApiData({ id: 1, name: 'foo' })
    expect(r.data).toEqual({ id: 1, name: 'foo' })
  })

  it('mockApiList 包裹分页', () => {
    const r = mockApiList([{ id: 1 }, { id: 2 }])
    expect(r.data.items).toHaveLength(2)
    expect(r.data.total).toBe(2)

    const r2 = mockApiList([{ id: 1 }], 99)
    expect(r2.data.total).toBe(99)
  })

  it('mockApiArray 包裹裸数组', () => {
    const r = mockApiArray([1, 2, 3])
    expect(Array.isArray(r.data)).toBe(true)
    expect(r.data).toHaveLength(3)
  })

  it('mockApiReject 构造类 Axios 错误', () => {
    const err = mockApiReject('网络错误', 500, { code: 'ERR_INTERNAL' })
    expect(err).toBeInstanceOf(Error)
    expect(err.message).toBe('网络错误')
    expect(err.isAxiosError).toBe(true)
    expect(err.response.status).toBe(500)
    expect(err.code).toBe('ERR_INTERNAL')
  })

  it('mockApiReject 不带 status 时不附 response', () => {
    const err = mockApiReject('基础错误')
    expect(err.response).toBeUndefined()
    expect(err.isAxiosError).toBe(true)
  })

  it('mockApiSet 一次性创建多个 mock', async () => {
    const api = mockApiSet({
      getUser: { id: 1, name: 'Alice' },
      listOrders: [{ id: 'o1' }, { id: 'o2' }],
    })
    expect(api.getUser).toBeTypeOf('function')
    expect(api.listOrders).toBeTypeOf('function')

    const userRes = await api.getUser()
    expect(userRes.data).toEqual({ id: 1, name: 'Alice' })

    const ordersRes = await api.listOrders()
    expect(ordersRes.data).toEqual([{ id: 'o1' }, { id: 'o2' }])
  })
})

describe('test-utils/mountWithPlugins', () => {
  it('挂载组件并自动安装 Pinia', () => {
    const Comp = defineComponent({
      name: 'TestComp',
      setup() {
        return () => h('div', { class: 'test-comp' }, 'hello')
      },
    })

    const wrapper = mountWithPlugins(Comp)
    expect(wrapper.find('.test-comp').exists()).toBe(true)
    expect(wrapper.text()).toContain('hello')
    expect(wrapper.__pinia).toBeDefined()
    expect(wrapper.__naive).toBeDefined()
  })

  it('naive-ui mock 可在测试中读取', () => {
    const Comp = defineComponent({
      name: 'TestComp',
      setup() {
        return () => h('div')
      },
    })
    const wrapper = mountWithPlugins(Comp)
    expect(wrapper.__naive?.message.success).toBeTypeOf('function')
    wrapper.__naive?.message.success('ok')
    expect(wrapper.__naive?.message.success).toHaveBeenCalledWith('ok')
  })

  it('可禁用 Pinia 和 naive providers', () => {
    const Comp = defineComponent({
      name: 'TestComp',
      setup() {
        return () => h('div')
      },
    })
    const wrapper = mountWithPlugins(Comp, {
      pinia: false,
      naiveProviders: false,
    })
    expect(wrapper.__pinia).toBeUndefined()
    expect(wrapper.__naive).toBeUndefined()
  })

  it('stub naive-ui 组件默认开启', () => {
    const Comp = defineComponent({
      name: 'TestComp',
      template: `
        <div>
          <n-button>Click</n-button>
          <n-input v-model:value="val" />
        </div>
      `,
      data() {
        return { val: 'foo' }
      },
    })
    const wrapper = mountWithPlugins(Comp)
    // n-button / n-input 应该被 stub（渲染为 stub 标签）
    expect(wrapper.html()).toContain('n-button-stub')
    expect(wrapper.html()).toContain('n-input-stub')
  })

  it('可禁用 naive 组件 stub', () => {
    const Comp = defineComponent({
      name: 'TestComp',
      template: '<div><n-button>Click</n-button></div>',
    })
    const wrapper = mountWithPlugins(Comp, { stubNaiveComponents: false })
    // 不 stub 时会渲染真实 n-button（这里只验证不抛错）
    expect(wrapper.find('div').exists()).toBe(true)
  })
})

describe('test-utils/withComposableHost', () => {
  it('让 onMounted 钩子生效', async () => {
    const mounted = vi.fn()
    const unmounted = vi.fn()

    const result = await withComposableHost(() => {
      onMounted(mounted)
      onUnmounted(unmounted)
      const count = ref(0)
      return { count }
    })

    expect(mounted).toHaveBeenCalledTimes(1)
    expect(result.count.value).toBe(0)
    // onUnmounted 不会自动触发，因为 host 仍挂载
    expect(unmounted).not.toHaveBeenCalled()
  })

  it('setup 抛错时 reject', async () => {
    await expect(
      withComposableHost(() => {
        throw new Error('boom')
      }),
    ).rejects.toThrow('boom')
  })
})

describe('test-utils/withComposableHostSync', () => {
  it('同步版本不返回 Promise', () => {
    const { result, unmount } = withComposableHostSync(() => {
      const val = ref(42)
      return { val }
    })
    expect(result.val.value).toBe(42)
    unmount()
  })

  it('unmount 触发 onUnmounted', () => {
    const unmounted = vi.fn()
    const { unmount } = withComposableHostSync(() => {
      onUnmounted(unmounted)
      return {}
    })
    expect(unmounted).not.toHaveBeenCalled()
    unmount()
    expect(unmounted).toHaveBeenCalledTimes(1)
  })
})

describe('test-utils/createNaiveProviders', () => {
  it('返回 message / dialog / notification 三套 mock', () => {
    const p = createNaiveProviders()
    expect(p.message.success).toBeTypeOf('function')
    expect(p.dialog.create).toBeTypeOf('function')
    expect(p.notification.info).toBeTypeOf('function')

    // loading 返回带 close 的 handle
    const handle = p.message.loading('loading')
    expect(handle.close).toBeTypeOf('function')
  })
})

describe('setup.ts 全局环境', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('localStorage 默认可用', () => {
    localStorage.setItem('foo', 'bar')
    expect(localStorage.getItem('foo')).toBe('bar')
  })

  it('matchMedia 可调用', () => {
    const mql = window.matchMedia('(min-width: 768px)')
    expect(mql).toBeDefined()
    expect(mql.matches).toBe(false)
  })

  it('IntersectionObserver 可实例化', () => {
    const obs = new IntersectionObserver(() => {})
    expect(obs.observe).toBeTypeOf('function')
    expect(obs.unobserve).toBeTypeOf('function')
    obs.observe(document.createElement('div'))
    expect(obs.observe).toHaveBeenCalled()
  })

  it('URL.createObjectURL 可调用', () => {
    const url = URL.createObjectURL(new Blob(['x']))
    expect(url).toBe('blob:mock')
  })

  it('window.scrollTo 可调用', () => {
    expect(() => window.scrollTo(0, 100)).not.toThrow()
  })
})

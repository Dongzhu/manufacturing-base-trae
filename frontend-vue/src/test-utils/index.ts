/**
 * 测试工具集合入口。
 *
 * 用法：
 *   import { mountWithPlugins, mockApiData, withComposableHost } from '@/test-utils'
 *
 * 设计原则：
 *  - 工具函数纯函数化，不在内部维护全局状态（除 setup.ts 外）
 *  - mock 工厂返回带 vi.fn 的对象，调用方可直接断言
 *  - 不替代 @vue/test-utils，只是封装常用配置
 */

export * from './mockStorage'
export * from './mockApi'
export * from './mountWithPlugins'
export * from './withComposableHost'

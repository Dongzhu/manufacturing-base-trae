import { handleDemoGet } from './store'
import { shouldUseDemoAdapter } from './adapter'

/** Demo 模式下通过 store 返回 HTML；否则走真实 fetch */
export async function fetchDemoAwarePreview(path: string, fallback: () => Promise<string>): Promise<string> {
  if (shouldUseDemoAdapter()) {
    const html = handleDemoGet(path.replace(/^\//, ''))
    if (typeof html !== 'string') throw new Error('预览失败')
    return html
  }
  return fallback()
}

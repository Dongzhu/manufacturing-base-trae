/**
 * core/registry.ts
 *
 * Schema 与 Plugin 注册表。
 * 参考 Gutenberg registerBlockType / TipTap Extension / Formily Designer。
 */

import type { NodeSchema, Plugin, EditorType } from './types'

class Registry {
  private schemas = new Map<string, NodeSchema>()
  private plugins: Plugin[] = []
  private editorSchemas = new Map<EditorType, string[]>() // 编辑器类型 → 节点类型列表

  /** 注册节点 Schema */
  registerSchema(schema: NodeSchema) {
    this.schemas.set(schema.type, schema)
  }

  /** 注册多个 Schema */
  registerSchemas(schemas: NodeSchema[]) {
    schemas.forEach((s) => this.registerSchema(s))
  }

  /** 获取 Schema */
  getSchema(type: string): NodeSchema | undefined {
    return this.schemas.get(type)
  }

  /** 获取所有 Schema */
  getAllSchemas(): NodeSchema[] {
    return Array.from(this.schemas.values())
  }

  /** 获取某分组下显示在组件库的 Schema */
  getPaletteSchemas(editorType?: EditorType): NodeSchema[] {
    const types = editorType ? this.editorSchemas.get(editorType) ?? [] : null
    return this.getAllSchemas().filter((s) => {
      if (s.hidden) return false
      if (types && !types.includes(s.type)) return false
      return true
    })
  }

  /** 注册编辑器类型对应的节点类型 */
  registerEditorSchemas(editorType: EditorType, types: string[]) {
    this.editorSchemas.set(editorType, types)
  }

  /** 注册插件 */
  registerPlugin(plugin: Plugin) {
    this.plugins.push(plugin)
    if (plugin.nodeSchemas) this.registerSchemas(plugin.nodeSchemas)
  }

  /** 获取所有插件 */
  getPlugins(): Plugin[] {
    return this.plugins
  }

  /** 获取所有命令 */
  getCommands(): Record<string, (ctx: any, ...args: any[]) => void> {
    const commands: Record<string, (ctx: any, ...args: any[]) => void> = {}
    this.plugins.forEach((p) => {
      if (p.commands) Object.assign(commands, p.commands)
    })
    return commands
  }

  /** 获取所有快捷键 */
  getKeymap(): Record<string, string> {
    const keymap: Record<string, string> = {}
    this.plugins.forEach((p) => {
      if (p.keymap) Object.assign(keymap, p.keymap)
    })
    return keymap
  }

  /** 清空（测试用） */
  clear() {
    this.schemas.clear()
    this.plugins = []
    this.editorSchemas.clear()
  }
}

export const registry = new Registry()

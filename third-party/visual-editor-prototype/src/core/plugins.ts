/**
 * core/plugins.ts
 *
 * 核心插件：注册通用命令与快捷键。
 * 参考 TipTap Extension / ProseMirror Plugin。
 */

import type { Plugin } from './types'
import { store } from './store'
import { registry } from './registry'
import { copyToClipboard, pasteFromClipboard, hasClipboard } from './clipboard'

export const corePlugin: Plugin = {
  name: 'core',
  commands: {
    undo: () => store.undo(),
    redo: () => store.redo(),
    delete: () => {
      const ids = store.selectedIds
      ids.forEach((id) => store.deleteNode(id))
    },
    duplicate: () => {
      const ids = store.selectedIds
      const clones: string[] = []
      ids.forEach((id) => {
        const clone = store.duplicateNode(id)
        if (clone) clones.push(clone.id)
      })
      if (clones.length) store.select(clones)
    },
    copy: () => {
      const nodes = store.copySelected()
      if (nodes.length) copyToClipboard(nodes)
    },
    paste: () => {
      if (!hasClipboard() || !store.doc) return
      const nodes = pasteFromClipboard()
      if (!nodes || !nodes.length) return
      const root = store.doc.nodes[store.doc.rootId]
      const newIds = store.pasteNodes(nodes, root.id)
      if (newIds.length) store.select(newIds)
    },
    selectAll: () => {
      const doc = store.doc
      if (!doc) return
      const root = doc.nodes[doc.rootId]
      if (root) store.select(root.children)
    },
    escape: () => store.clearSelection(),
    moveUp: () => {
      const ids = store.selectedIds
      ids.forEach((id) => {
        const node = store.getNode(id)
        if (node?.position) store.updateNodePosition(id, node.position.x, node.position.y - 1)
      })
    },
    moveDown: () => {
      const ids = store.selectedIds
      ids.forEach((id) => {
        const node = store.getNode(id)
        if (node?.position) store.updateNodePosition(id, node.position.x, node.position.y + 1)
      })
    },
    moveLeft: () => {
      const ids = store.selectedIds
      ids.forEach((id) => {
        const node = store.getNode(id)
        if (node?.position) store.updateNodePosition(id, node.position.x - 1, node.position.y)
      })
    },
    moveRight: () => {
      const ids = store.selectedIds
      ids.forEach((id) => {
        const node = store.getNode(id)
        if (node?.position) store.updateNodePosition(id, node.position.x + 1, node.position.y)
      })
    },
  },
  keymap: {
    'mod+z': 'undo',
    'mod+y': 'redo',
    'mod+shift+z': 'redo',
    'delete': 'delete',
    'backspace': 'delete',
    'mod+d': 'duplicate',
    'mod+c': 'copy',
    'mod+v': 'paste',
    'mod+a': 'selectAll',
    'escape': 'escape',
    'arrowup': 'moveUp',
    'arrowdown': 'moveDown',
    'arrowleft': 'moveLeft',
    'arrowright': 'moveRight',
  },
}

export function registerCorePlugin() {
  if (!registry.getPlugins().find((p: Plugin) => p.name === 'core')) {
    registry.registerPlugin(corePlugin)
  }
}

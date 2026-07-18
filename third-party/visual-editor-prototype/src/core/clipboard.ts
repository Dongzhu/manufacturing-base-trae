/**
 * core/clipboard.ts
 *
 * 剪贴板：复制/粘贴节点。
 * 参考 Gutenberg copy/paste、Figma clipboard。
 *
 * 内部剪贴板（不污染系统剪贴板），存 JSON。
 */

import type { VisualNode } from './types'

let clipboard: { nodes: VisualNode[]; sourceEditorType?: string } | null = null

export function copyToClipboard(nodes: VisualNode[]) {
  if (!nodes.length) return
  clipboard = {
    nodes: JSON.parse(JSON.stringify(nodes)),
    sourceEditorType: undefined,
  }
}

export function hasClipboard(): boolean {
  return clipboard !== null
}

export function pasteFromClipboard(): VisualNode[] | null {
  if (!clipboard) return null
  return JSON.parse(JSON.stringify(clipboard.nodes))
}

export function clearClipboard() {
  clipboard = null
}

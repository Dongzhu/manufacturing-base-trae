/**
 * core/store.ts
 *
 * 编辑器状态管理（响应式）。
 * 综合 tldraw Store + ProseMirror EditorState + Vue Flow useVueFlow。
 *
 * 职责：
 * 1. 持有 EditorDocument（扁平节点表）
 * 2. 持有 Selection
 * 3. 应用 Patch（自动入历史栈）
 * 4. 撤销/重做
 * 5. 提供 EditorContext
 * 6. 提供 Node CRUD 便捷方法
 */

import { reactive, computed } from 'vue'
import type {
  EditorDocument,
  EditorContext,
  Patch,
  Selection,
  VisualNode,
  NodeSchema,
} from './types'
import { History } from './history'
import { registry } from './registry'
import { between, sortByIndex, getInsertIndex } from './fractionalIndex'

let idCounter = 0
export function genId(prefix = 'n'): string {
  idCounter++
  return `${prefix}_${Date.now().toString(36)}_${idCounter.toString(36)}`
}

export class EditorStore {
  state = reactive<{
    document: EditorDocument | null
    selection: Selection
    mode: 'edit' | 'preview'
    hoverId: string | null
  }>({
    document: null,
    selection: { kind: 'none' },
    mode: 'edit',
    hoverId: null,
  })

  private history = new History()

  /** 加载文档 */
  loadDocument(doc: EditorDocument) {
    // 深拷贝并转为响应式（确保新对象触发响应式）
    this.state.document = JSON.parse(JSON.stringify(doc))
    this.state.selection = { kind: 'none' }
    this.history.clear()
  }

  /** 新建文档 */
  createDocument(type: EditorDocument['type'], title = '未命名'): EditorDocument {
    const rootId = genId('root')
    const root: VisualNode = {
      id: rootId,
      type: this.getRootType(type),
      parentId: null,
      index: 'n0',
      props: {},
      children: [],
    }
    const doc: EditorDocument = {
      id: genId('doc'),
      type,
      nodes: { [rootId]: root },
      rootId,
      meta: {
        title,
        background: type === 'canvas' || type === 'flow' ? '#f5f6f7' : '#ffffff',
        zoom: 1,
        scrollX: 0,
        scrollY: 0,
        canvasWidth: type === 'canvas' ? 960 : undefined,
        canvasHeight: type === 'canvas' ? 540 : undefined,
        device: 'free',
      },
    }
    this.loadDocument(doc)
    return this.doc!
  }

  private getRootType(editorType: EditorDocument['type']): string {
    switch (editorType) {
      case 'document':
        return 'doc'
      case 'canvas':
        return 'canvas'
      case 'flow':
        return 'flowGraph'
      case 'form':
        return 'form'
      case 'mindmap':
        return 'mindmapRoot'
      case 'architecture':
        return 'archDiagram'
      default:
        return 'root'
    }
  }

  // ============ 节点查询 ============
  get doc(): EditorDocument | null {
    return this.state.document
  }

  getNode(id: string): VisualNode | undefined {
    return this.doc?.nodes[id]
  }

  getParent(id: string): VisualNode | undefined {
    const node = this.getNode(id)
    return node?.parentId ? this.getNode(node.parentId) : undefined
  }

  getChildren(id: string): VisualNode[] {
    const node = this.getNode(id)
    if (!node) return []
    return sortByIndex(node.children.map((cid) => this.getNode(cid)!).filter(Boolean))
  }

  getSchema(type: string): NodeSchema | undefined {
    return registry.getSchema(type)
  }

  // ============ 选区 ============
  setSelection(sel: Selection) {
    this.state.selection = sel
  }

  get selection(): Selection {
    return this.state.selection
  }

  get selectedIds(): string[] {
    if (this.state.selection.kind === 'node') return this.state.selection.ids
    if (this.state.selection.kind === 'edge') return this.state.selection.ids
    if (this.state.selection.kind === 'text') return [this.state.selection.nodeId]
    return []
  }

  select(id: string | string[], additive = false) {
    const ids = Array.isArray(id) ? id : [id]
    if (additive && this.state.selection.kind === 'node') {
      const set = new Set([...this.state.selection.ids, ...ids])
      this.setSelection({ kind: 'node', ids: Array.from(set) })
    } else {
      this.setSelection({ kind: 'node', ids })
    }
  }

  clearSelection() {
    this.setSelection({ kind: 'none' })
  }

  // ============ Patch 应用 ============
  /** 应用 patches（自动入历史栈） */
  apply(patches: Patch[], label = '修改') {
    if (!this.doc) return
    // 正向应用
    patches.forEach((p) => this.applyPatch(p))
    // 入栈
    this.history.push({
      id: genId('cmd'),
      label,
      patches: patches.map((p) => ({ ...p })),
    })
    // 通知插件
    registry.getPlugins().forEach((plugin) => {
      plugin.onChange?.(this.getContext(), patches)
    })
  }

  /** 撤销 */
  undo() {
    const patches = this.history.undo()
    if (!patches) return
    // 反向应用（用 oldValue）
    patches.forEach((p) => this.applyPatch({ ...p, op: this.inverseOp(p.op), value: p.oldValue }))
  }

  /** 重做 */
  redo() {
    const patches = this.history.redo()
    if (!patches) return
    patches.forEach((p) => this.applyPatch(p))
  }

  canUndo(): boolean {
    return this.history.canUndo()
  }

  canRedo(): boolean {
    return this.history.canRedo()
  }

  private inverseOp(op: Patch['op']): Patch['op'] {
    switch (op) {
      case 'add':
        return 'remove'
      case 'remove':
        return 'add'
      case 'replace':
        return 'replace'
      case 'move':
        return 'move'
    }
  }

  /** 应用单个 patch 到 document */
  private applyPatch(patch: Patch) {
    if (!this.doc) return
    const parts = patch.path.split('/').filter(Boolean)
    // /nodes/abc/props/text → ['nodes', 'abc', 'props', 'text']
    if (parts[0] !== 'nodes') return
    const nodeId = parts[1]
    const node = this.doc.nodes[nodeId]
    if (!node) return

    if (parts.length === 2) {
      // 整个节点 add/remove
      if (patch.op === 'add' && patch.value) {
        this.doc.nodes[nodeId] = patch.value
      } else if (patch.op === 'remove') {
        delete this.doc.nodes[nodeId]
      }
      return
    }

    // 子路径：props/text, children, position/x 等
    let target: any = node
    for (let i = 2; i < parts.length - 1; i++) {
      target = target[parts[i]]
      if (target == null) return
    }
    const lastKey = parts[parts.length - 1]

    switch (patch.op) {
      case 'add':
      case 'replace':
        target[lastKey] = patch.value
        break
      case 'remove':
        delete target[lastKey]
        break
      case 'move':
        // move 用于排序：直接替换 index
        if (lastKey === 'index') target[lastKey] = patch.value
        break
    }
  }

  // ============ Node CRUD 便捷方法 ============
  /** 创建节点 */
  createNode(
    type: string,
    parentId: string,
    options: {
      props?: Record<string, any>
      position?: { x: number; y: number }
      size?: { width: number; height: number }
      index?: number // 插入位置（在兄弟中的位置）
    } = {},
  ): VisualNode {
    const schema = this.getSchema(type)
    if (!schema) throw new Error(`未知节点类型: ${type}`)

    const parent = this.getNode(parentId)
    if (!parent) throw new Error(`父节点不存在: ${parentId}`)

    // 计算 index
    const siblings = this.getChildren(parentId)
    const { before, after } = getInsertIndex(
      siblings,
      options.index ?? siblings.length,
    )
    const index = between(before, after)

    const id = genId(type)
    const node: VisualNode = {
      id,
      type,
      parentId,
      index,
      props: { ...(schema.defaultProps || {}), ...(options.props || {}) },
      children: [],
    }
    if (options.position) node.position = options.position
    if (options.size) node.size = options.size
    else if (schema.defaultSize) node.size = schema.defaultSize

    // 生成 patches
    const patches: Patch[] = [
      { op: 'add', path: `/nodes/${id}`, value: node },
      {
        op: 'replace',
        path: `/nodes/${parentId}/children`,
        oldValue: [...parent.children],
        value: [...parent.children, id],
      },
    ]

    this.apply(patches, `添加 ${schema.title}`)
    return node
  }

  /** 创建边（流程图/画布箭头） */
  createEdge(
    sourceId: string,
    targetId: string,
    options: { sourceHandle?: string; targetHandle?: string; type?: string } = {},
  ): VisualNode | null {
    if (!this.doc) return null
    const id = genId('edge')
    const edge: VisualNode = {
      id,
      type: options.type || 'edge',
      parentId: this.doc.rootId,
      index: 'n0',
      props: {},
      children: [],
      source: sourceId,
      target: targetId,
      sourceHandle: options.sourceHandle,
      targetHandle: options.targetHandle,
    }
    this.apply([{ op: 'add', path: `/nodes/${id}`, value: edge }], '连接')
    return edge
  }

  /** 更新节点 props */
  updateNodeProps(id: string, props: Record<string, any>, label = '修改属性') {
    const node = this.getNode(id)
    if (!node) return
    const patches: Patch[] = Object.entries(props).map(([key, value]) => ({
      op: 'replace' as const,
      path: `/nodes/${id}/props/${key}`,
      oldValue: node.props[key],
      value,
    }))
    this.apply(patches, label)
  }

  /** 更新节点位置（不入历史栈，拖拽中频繁调用） */
  updateNodePosition(id: string, x: number, y: number) {
    const node = this.getNode(id)
    if (!node) return
    if (!node.position) node.position = { x: 0, y: 0 }
    node.position.x = x
    node.position.y = y
  }

  /** 更新节点尺寸（不入历史栈） */
  updateNodeSize(id: string, width: number, height: number) {
    const node = this.getNode(id)
    if (!node) return
    if (!node.size) node.size = { width: 0, height: 0 }
    node.size.width = width
    node.size.height = height
  }

  /** 删除节点 */
  deleteNode(id: string) {
    const node = this.getNode(id)
    if (!node) return
    const patches: Patch[] = []

    // 递归收集所有子孙节点
    const collect = (nid: string) => {
      const n = this.getNode(nid)
      if (!n) return
      n.children.forEach(collect)
      patches.push({ op: 'remove', path: `/nodes/${nid}` })
    }
    collect(id)

    // 从父节点的 children 中移除
    if (node.parentId) {
      const parent = this.getNode(node.parentId)
      if (parent) {
        patches.push({
          op: 'replace',
          path: `/nodes/${node.parentId}/children`,
          oldValue: [...parent.children],
          value: parent.children.filter((cid) => cid !== id),
        })
      }
    }

    // 删除关联的边
    if (this.doc) {
      Object.values(this.doc.nodes).forEach((n) => {
        if (n.source === id || n.target === id) {
          patches.push({ op: 'remove', path: `/nodes/${n.id}` })
        }
      })
    }

    this.apply(patches, '删除')
    this.clearSelection()
  }

  /** 移动节点（改 parent 和 index） */
  moveNode(id: string, newParentId: string, position: number) {
    const node = this.getNode(id)
    if (!node) return
    const oldParentId = node.parentId
    if (oldParentId === newParentId) {
      // 同父移动：调整 index
      const siblings = this.getChildren(newParentId).filter((n) => n.id !== id)
      const { before, after } = getInsertIndex(siblings, position)
      const newIndex = between(before, after)
      this.apply(
        [
          {
            op: 'replace',
            path: `/nodes/${id}/index`,
            oldValue: node.index,
            value: newIndex,
          },
        ],
        '移动',
      )
    } else {
      // 跨父移动
      const oldParent = oldParentId ? this.getNode(oldParentId) : null
      const newParent = this.getNode(newParentId)
      if (!newParent) return
      const siblings = this.getChildren(newParentId)
      const { before, after } = getInsertIndex(siblings, position)
      const newIndex = between(before, after)

      const patches: Patch[] = [
        {
          op: 'replace',
          path: `/nodes/${id}/parentId`,
          oldValue: oldParentId,
          value: newParentId,
        },
        {
          op: 'replace',
          path: `/nodes/${id}/index`,
          oldValue: node.index,
          value: newIndex,
        },
      ]
      if (oldParent) {
        patches.push({
          op: 'replace',
          path: `/nodes/${oldParentId}/children`,
          oldValue: [...oldParent.children],
          value: oldParent.children.filter((cid) => cid !== id),
        })
      }
      patches.push({
        op: 'replace',
        path: `/nodes/${newParentId}/children`,
        oldValue: [...newParent.children],
        value: [...newParent.children, id],
      })
      this.apply(patches, '移动')
    }
  }

  /** 复制节点 */
  duplicateNode(id: string): VisualNode | null {
    const node = this.getNode(id)
    if (!node || !node.parentId) return null
    const siblings = this.getChildren(node.parentId)
    const idx = siblings.findIndex((n) => n.id === id)
    const { before, after } = getInsertIndex(siblings, idx + 1)
    const newIndex = between(before, after)

    const cloneSubtree = (n: VisualNode, parentId: string, index: string): VisualNode => {
      const newId = genId(n.type)
      const clone: VisualNode = {
        ...n,
        id: newId,
        parentId,
        index,
        props: JSON.parse(JSON.stringify(n.props)),
        children: [],
        position: n.position ? { ...n.position, x: n.position.x + 20, y: n.position.y + 20 } : undefined,
      }
      this.doc!.nodes[newId] = clone
      n.children.forEach((cid) => {
        const child = this.getNode(cid)
        if (child) {
          const childClone = cloneSubtree(child, newId, child.index)
          clone.children.push(childClone.id)
        }
      })
      return clone
    }

    const clone = cloneSubtree(node, node.parentId, newIndex)
    const parent = this.getNode(node.parentId)
    if (parent) {
      parent.children.push(clone.id)
    }
    // 由于直接修改了 doc，需要手动触发响应式
    this.apply([], '复制')
    return clone
  }

  /** 复制选中节点到剪贴板 */
  copySelected(): VisualNode[] {
    const ids = this.selectedIds
    const nodes = ids.map((id) => this.getNode(id)).filter(Boolean) as VisualNode[]
    return nodes
  }

  /** 粘贴节点（到指定父节点，位置偏移） */
  pasteNodes(nodes: VisualNode[], parentId: string, offset = { x: 20, y: 20 }): string[] {
    const parent = this.getNode(parentId)
    if (!parent) return []
    const newIds: string[] = []
    const patches: Patch[] = []

    const cloneSubtree = (n: VisualNode, newParentId: string): string => {
      const newId = genId(n.type)
      const siblings = this.getChildren(newParentId)
      const newIndex = between(
        siblings[siblings.length - 1]?.index ?? null,
        null,
      )
      const clone: VisualNode = {
        ...n,
        id: newId,
        parentId: newParentId,
        index: newIndex,
        props: JSON.parse(JSON.stringify(n.props)),
        children: [],
        position: n.position
          ? { x: n.position.x + offset.x, y: n.position.y + offset.y }
          : undefined,
        source: undefined,
        target: undefined,
      }
      patches.push({ op: 'add', path: `/nodes/${newId}`, value: clone })
      const parentChildren = this.getChildren(newParentId)
      patches.push({
        op: 'replace',
        path: `/nodes/${newParentId}/children`,
        oldValue: parentChildren.map((c) => c.id),
        value: [...parentChildren.map((c) => c.id), newId],
      })
      n.children.forEach((cid) => {
        const child = this.getNode(cid)
        if (child) {
          const childId = cloneSubtree(child, newId)
          clone.children.push(childId)
        }
      })
      // 更新 clone.children 到 patches
      const lastPatch = patches[patches.length - 2]
      if (lastPatch && lastPatch.op === 'add') {
        ;(lastPatch.value as VisualNode).children = [...clone.children]
      }
      return newId
    }

    nodes.forEach((n) => {
      const newId = cloneSubtree(n, parentId)
      newIds.push(newId)
    })

    this.apply(patches, '粘贴')
    return newIds
  }

  // ============ Context ============
  getContext(): EditorContext {
    return {
      document: this.doc!,
      selection: this.state.selection,
      getNode: (id) => this.getNode(id),
      getParent: (id) => this.getParent(id),
      getChildren: (id) => this.getChildren(id),
      getSchema: (type) => this.getSchema(type),
      apply: (patches, label) => this.apply(patches, label),
      undo: () => this.undo(),
      redo: () => this.redo(),
      setSelection: (sel) => this.setSelection(sel),
      exec: (name, ...args) => {
        const commands = registry.getCommands()
        if (commands[name]) commands[name](this.getContext(), ...args)
      },
    }
  }
}

/** 全局单例 store */
export const store = new EditorStore()

/** 当前编辑器类型 */
export const currentEditorType = computed(() => store.doc?.type ?? null)

/** 当前选中节点 */
export const selectedNodes = computed(() => {
  if (store.selection.kind !== 'node') return []
  return store.selection.ids.map((id) => store.getNode(id)).filter(Boolean) as VisualNode[]
})

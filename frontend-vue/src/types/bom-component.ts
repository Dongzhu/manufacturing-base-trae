/**
 * BOM 组件化数据模型定义
 * 支持组件化拆分、自定义字段、3D模型定义、2D/3D 位置信息
 */

export interface BOMCategory {
  id: string
  name: string
  icon: string
}

export interface BOMComponent3DModel {
  type: 'box' | 'cylinder' | 'sphere' | 'torus' | 'cone'
  size: number[]
}

export interface BOMComponent {
  id: string
  code: string
  name: string
  category: string
  spec: string
  unit: string
  price: number
  icon: string
  color: string
  customFields: Record<string, string | number | boolean>
  model3d?: BOMComponent3DModel
}

export interface BOMTreeNode {
  id: string
  compId?: string
  name: string
  code?: string
  qty: number
  unit?: string
  category?: string
  isKey?: boolean
  position?: { x: number; y: number }
  position3d?: [number, number, number]
  children?: BOMTreeNode[]
}

export interface BOMData {
  id: string
  code: string
  name: string
  version: string
  status: 'active' | 'draft' | 'deprecated'
  root: BOMTreeNode
}

export interface BOMStudioState {
  currentBomId: string
  currentView: 'tree' | '2d' | '3d'
  selectedNodeId: string | null
  currentCategory: string
  isExploded: boolean
  isWireframe: boolean
  isAssembling: boolean
  animationSpeed: number
}

export const BOM_CATEGORIES: BOMCategory[] = [
  { id: 'all', name: '全部', icon: '📦'},
  { id: 'frontend', name: '前端采集', icon: '📷'},
  { id: 'sensor', name: '传感件', icon: '🌡️'},
  { id: 'center', name: '中心设备', icon: '🖥️'},
  { id: 'storage', name: '存储设备', icon: '💾'},
  { id: 'network', name: '传输设备', icon: '🌐'},
  { id: 'intel', name: '智能化设备', icon: '🤖'},
  { id: 'electronic', name: '电子件', icon: '🔌'},
  { id: 'info', name: '信息化设备', icon: '📊'},
  { id: 'accessory', name: '配件', icon: '🔧'},
  { id: 'protection', name: '防雷设备', icon: '⚡'},
]

export function countBOMItems(node: BOMTreeNode): number {
  let count = 1
  if (node.children) {
    node.children.forEach(child => {
      count += countBOMItems(child)
    })
  }
  return count
}

export function getBOMMaxLevel(node: BOMTreeNode, level = 1): number {
  if (!node.children || node.children.length === 0) return level
  return Math.max(...node.children.map(c => getBOMMaxLevel(c, level + 1)))
}

export function countKeyParts(node: BOMTreeNode): number {
  let count = node.isKey ? 1 : 0
  if (node.children) {
    node.children.forEach(child => {
      count += countKeyParts(child)
    })
  }
  return count
}

export function calcTotalCost(node: BOMTreeNode, components: BOMComponent[]): number {
  let total = 0
const comp = node.compId ? components.find(c => c.id === node.compId)  : null
  if (comp) {
    total += comp.price * node.qty
  }
  if (node.children) {
    node.children.forEach(child => {
      total += calcTotalCost(child, components)
    })
  }
  return total
}

export function findBOMNode(root: BOMTreeNode, nodeId: string): BOMTreeNode | null {
  if (root.id === nodeId) return root
  if (root.children) {
    for (const child of root.children) {
      const found = findBOMNode(child, nodeId)
      if (found) return found
    }
  }
  return null
}

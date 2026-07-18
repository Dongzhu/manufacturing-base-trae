/**
 * @deprecated 此文件将在后续版本废弃。
 * BOM 树数据已迁移到后端 API（GET /production/boms/:id/tree）。
 * BomTreePanel 组件现在优先使用 API 返回的 treeData prop。
 * 保留此文件仅作为 VS 产品旧版兼容入口。
 */
import type { BOM } from '@/api/production'

export const VS_BOM_PRODUCT_CODE = 'PRD-VS-001'

export type BomTreeLevel = 'L1' | 'L2' | 'L3' | 'L4'

export interface BomTreeNode {
  key: string
  label: string
  level: BomTreeLevel
  quantity?: number
  unit?: string
  spec?: string
  children?: BomTreeNode[]
}

/** 物料编码 → 子系统 / 设备层级（优化02 第五节 BOM 映射） */
const VS_MATERIAL_HIERARCHY: Record<
  string,
  { subsystem: string; device: string; parts?: { name: string; spec: string; qtyPerDevice: number }[] }
> = {
  'HW-A-PTZ': {
    subsystem: '前端采集子系统',
    device: '高清网络球型摄像机',
    parts: [
      { name: '球机电源适配器', spec: 'DC24V/3A', qtyPerDevice: 1 },
      { name: '球型摄像机支架', spec: '壁装/吊装', qtyPerDevice: 1 },
      { name: '网络水晶头', spec: 'RJ45超五类', qtyPerDevice: 4 },
    ],
  },
  'HW-A-BUL': {
    subsystem: '前端采集子系统',
    device: '高清网络枪型摄像机',
    parts: [
      { name: '枪机电源适配器', spec: 'DC12V/2A', qtyPerDevice: 1 },
      { name: '鸭嘴支架/壁装支架', spec: '定制', qtyPerDevice: 1 },
      { name: '室外独立防雨箱', spec: '不锈钢450×350×200', qtyPerDevice: 1 },
    ],
  },
  'HW-A-DOM': {
    subsystem: '前端采集子系统',
    device: '高清网络半球摄像机',
    parts: [{ name: '半球支架', spec: '吸顶/壁装', qtyPerDevice: 1 }],
  },
  'HW-B-POLE': {
    subsystem: '前端采集子系统',
    device: '监控立杆',
    parts: [
      { name: '立杆地笼', spec: 'Q235-BF 800×800×1500mm', qtyPerDevice: 1 },
      { name: '避雷针', spec: '铜质高度≥1m', qtyPerDevice: 1 },
    ],
  },
  'HW-C-SW': {
    subsystem: '传输网络子系统',
    device: '工业以太网交换机',
    parts: [
      { name: '光纤收发器', spec: '千兆单模', qtyPerDevice: 3 },
      { name: '光纤跳线', spec: '3m LC-LC', qtyPerDevice: 6 },
    ],
  },
  'HW-A-NVR': {
    subsystem: '存储管理子系统',
    device: '网络硬盘录像机（NVR）',
    parts: [{ name: '机架式安装套件', spec: '标准19英寸', qtyPerDevice: 1 }],
  },
  'HW-A-SVR': {
    subsystem: '存储管理子系统',
    device: '视频监控服务器',
    parts: [{ name: '服务器机柜', spec: '42U标准机柜', qtyPerDevice: 1 }],
  },
  'HW-D-HDD': {
    subsystem: '存储管理子系统',
    device: '监控级存储硬盘',
    parts: [{ name: '硬盘托架', spec: '适配NVR', qtyPerDevice: 1 }],
  },
  'HW-A-SPD': {
    subsystem: '供电防雷子系统',
    device: '三合一防雷器',
    parts: [{ name: '接地线', spec: 'BV6', qtyPerDevice: 13 }],
  },
  'SW-A-VMS': {
    subsystem: '监控中心子系统',
    device: '监控管理平台软件',
    parts: [{ name: '软件授权', spec: '含100路授权', qtyPerDevice: 1 }],
  },
  'HW-A-MON': {
    subsystem: '前端采集子系统',
    device: '视频在线监测装置',
    parts: [
      { name: '4G通信模块', spec: '工业级', qtyPerDevice: 1 },
      { name: '太阳能板', spec: '60W', qtyPerDevice: 1 },
    ],
  },
}

function upsertChild(parent: BomTreeNode, key: string, factory: () => BomTreeNode): BomTreeNode {
  if (!parent.children) parent.children = []
  let node = parent.children.find((c) => c.key === key)
  if (!node) {
    node = factory()
    parent.children.push(node)
  }
  return node
}

/**
 * 将扁平 BOM 明细构建为四级树：成品 → 子系统 → 设备 → 物料/配件
 */
export function buildVsBomTree(
  productName: string,
  bom: BOM | null | undefined,
): BomTreeNode[] {
  const root: BomTreeNode = {
    key: 'l1-root',
    label: productName || '110kV变电站视频监控系统',
    level: 'L1',
    children: [],
  }

  if (!bom?.items?.length) {
    return [root]
  }

  for (const item of bom.items) {
    const code = item.material?.code ?? ''
    const meta = VS_MATERIAL_HIERARCHY[code]
    const qty = item.quantity ?? 0
    const unit = 'pcs'
    const deviceName = meta?.device ?? item.material?.name ?? code
    const subsystem = meta?.subsystem ?? '其他子系统'

    const l2 = upsertChild(root, `l2-${subsystem}`, () => ({
      key: `l2-${subsystem}`,
      label: subsystem,
      level: 'L2',
      children: [],
    }))

    const l3Key = `l3-${subsystem}-${deviceName}`
    const l3 = upsertChild(l2, l3Key, () => ({
      key: l3Key,
      label: deviceName,
      level: 'L3',
      quantity: qty,
      unit,
      children: [],
    }))

    if (meta?.parts?.length) {
      for (const part of meta.parts) {
        const partQty = part.qtyPerDevice * qty
        const l4Key = `l4-${l3Key}-${part.name}`
        upsertChild(l3, l4Key, () => ({
          key: l4Key,
          label: part.name,
          level: 'L4',
          quantity: partQty,
          unit: 'pcs',
          spec: part.spec,
        }))
      }
    } else if (!meta) {
      upsertChild(l3, `l4-${l3Key}-self`, () => ({
        key: `l4-${l3Key}-self`,
        label: item.material?.name ?? '物料',
        level: 'L4',
        quantity: qty,
        unit,
      }))
    }
  }

  return [root]
}

export function countBomTreeNodes(nodes: BomTreeNode[]): number {
  let n = 0
  for (const node of nodes) {
    n += 1
    if (node.children?.length) n += countBomTreeNodes(node.children)
  }
  return n
}

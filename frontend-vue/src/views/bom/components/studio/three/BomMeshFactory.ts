import * as THREE from 'three'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { DRACOLoader } from 'three/examples/jsm/loaders/DRACOLoader.js'
import type { BOMItemTreeNode } from '@/stores/bomStudio'
import { loadModelAuto, type LoadedModelResult } from './FormatConverters'

export interface NodeMeshConfig {
  size?: number
  color?: number
  showLabel?: boolean
  modelUrl?: string
  modelFormat?: string
}

export interface MeshEntry {
  node: BOMItemTreeNode
  group: THREE.Group
  mesh: THREE.Mesh | THREE.Object3D
  outlineMesh?: THREE.Mesh
  labelSprite?: THREE.Sprite
  glowMesh?: THREE.Mesh
  glowRings?: THREE.Mesh[]
  baseMaterial?: THREE.Material | THREE.Material[]
  shellMesh?: THREE.Mesh
  coreMesh?: THREE.Mesh
  connectorGlow?: THREE.Mesh
  isProcedural: boolean
  loaded: boolean
}

// Q弹高饱和配色：糖果霓虹风，层级间色相差大、自带发光
const LEVEL_COLORS: Record<string, { primary: number; glow: number; accent: number }> = {
  root:      { primary: 0x06d6ff, glow: 0x00b8e6, accent: 0x9be7ff }, // 亮电青（青蓝霓虹）
  subsystem: { primary: 0xb46bff, glow: 0x9333ea, accent: 0xe4c5ff }, // 鲜紫晶
  item:      { primary: 0x34f5c5, glow: 0x10d9a0, accent: 0xa7ffe2 }, // 薄荷荧光绿
  part:      { primary: 0xff5ca8, glow: 0xec3d8b, accent: 0xffc2dc }, // 桃粉霓虹
  package:   { primary: 0xffd23f, glow: 0xf59e0b, accent: 0xfff0a3 }, // 暖阳光黄
}

const KEY_COLORS = { primary: 0xff8a3d, glow: 0xff6b1a, accent: 0xffd2a8 }       // 暖橘，自带金边
const CRITICAL_COLORS = { primary: 0xff3d6e, glow: 0xe11d48, accent: 0xffb3c4 }   // 玫红警示

const NODE_SIZES: Record<string, number> = {
  root: 2.4,
  subsystem: 1.8,
  item: 1.4,
  part: 1.2,
  package: 1.6,
}

let gltfLoader: GLTFLoader | null = null
let dracoLoader: DRACOLoader | null = null
// 注：GLTFLoader/DRACOLoader 实例保留以便将来按需扩展为占位几何之外的 GLTF 加载路径
// 当前 FormatConverters 已统一管理 GLTF/OBJ/FBX 加载，本文件不再直接使用
void gltfLoader
void dracoLoader
const modelCache = new Map<string, Promise<THREE.Group>>()


/**
 * 从 URL 中推断 3D 模型格式
 * 优先级：显式 format 参数 > URL 后缀 > 默认 'glb'
 */
export function detectModelFormat(url: string, explicitFormat?: string): string {
  if (explicitFormat) return explicitFormat.toLowerCase()
  const u = url.split('?')[0].split('#')[0].toLowerCase()
  if (u.endsWith('.gltf')) return 'gltf'
  if (u.endsWith('.glb')) return 'glb'
  if (u.endsWith('.obj')) return 'obj'
  if (u.endsWith('.fbx')) return 'fbx'
  if (u.endsWith('.stp') || u.endsWith('.step')) return 'step'
  if (u.endsWith('.igs') || u.endsWith('.iges')) return 'iges'
  return 'glb'
}

/**
 * 预加载 3D 模型（支持 GLB/GLTF/OBJ/FBX 多种格式）
 * - 优先使用 FormatConverters.loadModelAuto 进行多格式解析
 * - 同时保持缓存以避免重复加载
 */
export function preloadModel(url: string, format?: string): Promise<THREE.Group> {
  const cacheKey = `${format || 'auto'}::${url}`
  if (modelCache.has(cacheKey)) return modelCache.get(cacheKey)!
  const fmt = detectModelFormat(url, format)
  const promise = loadModelAuto(url, fmt)
    .then((result: LoadedModelResult) => {
      const model = result.group
      const box = new THREE.Box3().setFromObject(model)
      const size = box.getSize(new THREE.Vector3())
      const maxDim = Math.max(size.x, size.y, size.z)
      if (maxDim > 0) {
        const scale = 1 / maxDim
        model.scale.setScalar(scale)
      }
      const center = box.getCenter(new THREE.Vector3())
      model.position.sub(center.multiplyScalar(1 / Math.max(maxDim, 1)))
      return model
    })
  modelCache.set(cacheKey, promise)
  return promise
}

function effectiveNodeType(node: BOMItemTreeNode): string {
  if (node.is_virtual && node.is_auxiliary) return 'package'
  return node.node_type
}

function getNodeColors(node: BOMItemTreeNode): { primary: number; glow: number; accent: number } {
  if (node.is_critical) return CRITICAL_COLORS
  if (node.is_key_part) return KEY_COLORS
  if (node.is_virtual && node.is_auxiliary) return LEVEL_COLORS.package
  const type = effectiveNodeType(node)
  return LEVEL_COLORS[type] ?? { primary: 0xc084fc, glow: 0xa855f7, accent: 0xe9d5ff }
}

export function getNodeColor(node: BOMItemTreeNode): number {
  return getNodeColors(node).primary
}

export function getNodeSize(node: BOMItemTreeNode): number {
  const type = effectiveNodeType(node)
  let s = NODE_SIZES[type] ?? 0.24
  if (node.is_critical) s *= 1.25
  else if (node.is_key_part) s *= 1.15
  return s
}

export function createCoreGeometry(node: BOMItemTreeNode, size: number): THREE.BufferGeometry {
  const type = effectiveNodeType(node)
  if (node.is_critical) return new THREE.OctahedronGeometry(size * 0.5, 0)
  if (node.is_key_part) return new THREE.IcosahedronGeometry(size * 0.42, 0)
  switch (type) {
    case 'root': return new THREE.IcosahedronGeometry(size * 0.45, 1)
    case 'subsystem': return new THREE.DodecahedronGeometry(size * 0.38, 0)
    case 'package': return new THREE.BoxGeometry(size * 0.6, size * 0.6, size * 0.6)
    case 'item': return new THREE.SphereGeometry(size * 0.32, 12, 12)
    case 'part':
    default: return new THREE.SphereGeometry(size * 0.28, 10, 10)
  }
}

export function createShellGeometry(node: BOMItemTreeNode, size: number): THREE.BufferGeometry {
  const type = effectiveNodeType(node)
  if (node.is_critical) return new THREE.OctahedronGeometry(size * 0.7, 0)
  if (node.is_key_part) return new THREE.IcosahedronGeometry(size * 0.58, 1)
  switch (type) {
    case 'root': {
      const geo = new THREE.IcosahedronGeometry(size * 0.65, 1)
      return geo
    }
    case 'subsystem': {
      return new THREE.DodecahedronGeometry(size * 0.55, 0)
    }
    case 'package': return new THREE.BoxGeometry(size * 0.85, size * 0.85, size * 0.85)
    case 'item': return new THREE.SphereGeometry(size * 0.5, 12, 12)
    case 'part':
    default: return new THREE.SphereGeometry(size * 0.44, 10, 10)
  }
}

type DeviceCategory =
  | 'ptz_camera' | 'bullet_camera' | 'dome_camera' | 'thermal_camera'
  | 'switch' | 'nvr' | 'server' | 'hdd'
  | 'pole' | 'surge_protector' | 'monitor_device'
  | 'power_adapter' | 'bracket' | 'weather_box'
  | 'fiber_transceiver' | 'patch_cord' | 'cabinet'
  | 'hdd_tray' | 'ground_wire' | 'foundation'
  | 'lightning_rod' | 'solar_panel' | 'module_small'
  | 'rj45' | 'software'
  | 'robot_chassis' | 'robotic_arm' | 'lidar' | 'radar'
  | 'battery' | 'motor' | 'driver' | 'wheel' | 'track'
  | 'main_controller' | 'sensor' | 'antenna' | 'alarm'
  | 'led_light' | 'display' | 'joystick' | 'bearing'
  | 'gear' | 'bearing_housing' | 'coupling' | 'cable'
  | 'circuit_board' | 'connector' | 'fastener' | 'gasket'
  | 'spring' | 'bearing_small' | 'pipe' | 'enclosure'
  | 'generic_chip' | 'generic_box' | 'generic_cylinder'
  | 'generic_ring' | 'generic_panel' | 'generic_complex'

function classifyDevice(node: BOMItemTreeNode): DeviceCategory {
  const name = (node.name || '').toLowerCase()
  const code = (node.code || '').toLowerCase()
  const spec = (node.spec || '').toLowerCase()
  const text = `${name} ${code} ${spec}`
  const nodeType = effectiveNodeType(node)

  if (/球机|球型|ptz|高速球|云台.*摄像/.test(text)) return 'ptz_camera'
  if (/枪机|枪型|bullet|筒型|筒机/.test(text)) return 'bullet_camera'
  if (/半球|dome|海螺/.test(text)) return 'dome_camera'
  if (/热像|热成像|红外.*摄像|thermal|ir.cam/.test(text)) return 'thermal_camera'
  if (/交换机|switch|以太网交换/.test(text)) return 'switch'
  if (/nvr|硬盘录|录像机|dvr/.test(text)) return 'nvr'
  if (/服务器|server|vms|管理平台|工作站|工控机|industrial.pc|ipc/.test(text)) return 'server'
  if (/硬盘|hdd|存储盘|ssd|固态/.test(text)) return 'hdd'
  if (/立杆|pole|监控杆|立柱/.test(text)) return 'pole'
  if (/防雷|避雷|浪涌|spd|避雷器/.test(text)) return 'lightning_rod'
  if (/监测装置|在线监测|摄像机.*在线|智能监测/.test(text)) return 'monitor_device'
  if (/电源|适配器|power|adapter|供电模块|电源模块/.test(text)) return 'power_adapter'
  if (/支架|bracket|鸭嘴|壁装|吊装|吸顶|安装支架|固定架/.test(text)) return 'bracket'
  if (/防雨箱|防水箱|配电箱|weather|接线箱|防护箱/.test(text)) return 'weather_box'
  if (/光纤收发|收发器|media.conv|光电转换/.test(text)) return 'fiber_transceiver'
  if (/跳线|patch.cord|光纤跳|网线|跳纤|连接线缆|信号线缆/.test(text)) return 'patch_cord'
  if (/机柜|cabinet|42u|机架|控制柜|配电柜/.test(text)) return 'cabinet'
  if (/托架|硬盘托|tray/.test(text)) return 'hdd_tray'
  if (/接地线|接地|ground/.test(text)) return 'ground_wire'
  if (/地笼|基础|foundation|水泥基础/.test(text)) return 'foundation'
  if (/避雷针|lightning.rod/.test(text)) return 'lightning_rod'
  if (/太阳能|solar|光伏/.test(text)) return 'solar_panel'
  if (/水晶头|rj45|connector.*plug|水晶头/.test(text)) return 'rj45'
  if (/授权|license|软件|系统平台|算法/.test(text)) return 'software'

  if (/机器人.*底盘|chassis|移动底盘|底盘总成|行走底盘/.test(text)) return 'robot_chassis'
  if (/机械臂|robotic.arm|机械手|关节臂|arm.*joint/.test(text)) return 'robotic_arm'
  if (/激光雷达|lidar|激光扫描|laser.radar|测距雷达/.test(text)) return 'lidar'
  if (/雷达|radar|毫米波|超声波雷达/.test(text)) return 'radar'
  if (/电池|battery|锂电池|蓄电池|动力电池|电池组/.test(text)) return 'battery'
  if (/电机|motor|伺服电机|驱动电机|步进电机|马达/.test(text)) return 'motor'
  if (/驱动器|driver|电机驱动|伺服驱动|调速器/.test(text)) return 'driver'
  if (/轮组|轮子|wheel|行走轮|驱动轮|麦克纳姆|轮胎/.test(text)) return 'wheel'
  if (/履带|track|crawler|履带底盘/.test(text)) return 'track'
  if (/主控|控制器|controller|控制板|主控板|core.board|main.board|主板|cpu板|核心板/.test(text)) return 'main_controller'
  if (/传感器|sensor|传感|红外传感|温湿度|气体传感|烟雾|位移传感|倾角/.test(text)) return 'sensor'
  if (/天线|antenna|通信天线|5g天线|4g天线|gps天线|wifi天线/.test(text)) return 'antenna'
  if (/报警|alarm|声光|警灯|警号|扬声器|喇叭|siren/.test(text)) return 'alarm'
  if (/照明灯|light|补光灯|照明|led灯|工作灯|探照灯|警示灯/.test(text)) return 'led_light'
  if (/显示屏|display|lcd|oled|触摸屏|显示屏模组|屏幕/.test(text)) return 'display'
  if (/摇杆|joystick|操作手柄|操纵杆/.test(text)) return 'joystick'
  if (/轴承|bearing/.test(text)) return 'bearing'
  if (/齿轮|gear|齿轮组|减速齿轮|传动齿轮/.test(text)) return 'gear'
  if (/联轴器|coupling|连轴器/.test(text)) return 'coupling'
  if (/线缆|cable|电缆|电线|线束|电源线|控制线/.test(text)) return 'cable'
  if (/电路板|pcb|线路板|电路板|控制板|驱动板|接口板|采集板|电源板/.test(text)) return 'circuit_board'
  if (/连接器|connector|接插件|插头|插座|航空插头|接线端子|端子/.test(text)) return 'connector'
  if (/螺丝|螺栓|螺钉|fastener|螺母|washer|紧固件|螺栓组/.test(text)) return 'fastener'
  if (/密封垫|gasket|密封圈|密封件|o型圈|o-ring|防水圈/.test(text)) return 'gasket'
  if (/弹簧|spring|压簧|拉簧|弹簧组|减震弹簧/.test(text)) return 'spring'
  if (/管材|pipe|管道|管|穿线管|波纹管/.test(text)) return 'pipe'
  if (/外壳|enclosure|壳体|外罩|防护壳|机箱|盒体|箱体/.test(text)) return 'enclosure'
  if (/4g|通信模块|模块|module|chip|通信模组|wifi模块|蓝牙模块|gps模块|定位模块/.test(text)) return 'module_small'

  if (nodeType === 'root') return 'generic_complex'
  if (nodeType === 'subsystem') return 'generic_complex'
  if (nodeType === 'package') return 'generic_box'

  const hash = hashCode(text)
  const variants: DeviceCategory[] = ['generic_chip', 'generic_box', 'generic_cylinder', 'generic_ring', 'generic_panel', 'generic_complex']
  return variants[Math.abs(hash) % variants.length]
}

function hashCode(str: string): number {
  let hash = 0
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i)
    hash = ((hash << 5) - hash) + char
    hash = hash | 0
  }
  return hash
}

function createDeviceMesh(category: DeviceCategory, size: number, colors: { primary: number; glow: number; accent: number }, isKey: boolean, isCritical: boolean): THREE.Group {
  const group = new THREE.Group()
  const s = size

  const primaryMat = new THREE.MeshStandardMaterial({
    color: colors.primary,
    metalness: 0.4,
    roughness: 0.35,
    emissive: new THREE.Color(colors.glow),
    emissiveIntensity: isKey ? 0.5 : (isCritical ? 0.6 : 0.25),
  })
  const darkMat = new THREE.MeshStandardMaterial({
    color: 0x1e293b,
    metalness: 0.6,
    roughness: 0.3,
    emissive: new THREE.Color(0x0f172a),
    emissiveIntensity: 0.1,
  })
  const accentMat = new THREE.MeshStandardMaterial({
    color: colors.accent,
    metalness: 0.3,
    roughness: 0.3,
    emissive: new THREE.Color(colors.accent),
    emissiveIntensity: 0.3,
  })
  const lensMat = new THREE.MeshStandardMaterial({
    color: 0x0c1222,
    metalness: 0.9,
    roughness: 0.1,
    emissive: new THREE.Color(colors.primary),
    emissiveIntensity: 0.4,
  })

  switch (category) {
    case 'ptz_camera': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.45, s * 0.5, s * 0.2, 16), darkMat)
      base.position.y = -s * 0.35
      group.add(base)
      const bracket = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.08, s * 0.3, 8), darkMat)
      bracket.position.y = -s * 0.1
      group.add(bracket)
      const dome = new THREE.Mesh(new THREE.SphereGeometry(s * 0.5, 20, 16, 0, Math.PI * 2, 0, Math.PI * 0.6), darkMat)
      dome.position.y = s * 0.1
      group.add(dome)
      const ball = new THREE.Mesh(new THREE.SphereGeometry(s * 0.38, 16, 16), primaryMat)
      ball.position.y = s * 0.15
      group.add(ball)
      const lens = new THREE.Mesh(new THREE.CircleGeometry(s * 0.22, 20), lensMat)
      lens.position.set(0, s * 0.15, s * 0.38)
      group.add(lens)
      const lensRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.22, s * 0.03, 8, 20), accentMat)
      lensRing.position.set(0, s * 0.15, s * 0.38)
      group.add(lensRing)
      const irRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.3, s * 0.015, 6, 16), new THREE.MeshBasicMaterial({ color: 0xef4444, transparent: true, opacity: 0.4 }))
      irRing.position.set(0, s * 0.15, s * 0.35)
      group.add(irRing)
      break
    }
    case 'bullet_camera': {
      const body = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.22, s * 1.0, 12), primaryMat)
      body.rotation.x = Math.PI / 2
      body.position.z = s * 0.1
      group.add(body)
      const sunShield = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.24, s * 0.24, s * 0.8, 12, 1, true, Math.PI * 0.3, Math.PI * 1.4), darkMat)
      sunShield.rotation.x = Math.PI / 2
      sunShield.position.set(0, s * 0.22, s * 0.05)
      group.add(sunShield)
      const lens = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.16, s * 0.18, s * 0.15, 12), lensMat)
      lens.rotation.x = Math.PI / 2
      lens.position.z = s * 0.65
      group.add(lens)
      const lensRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.17, s * 0.025, 8, 20), accentMat)
      lensRing.position.z = s * 0.58
      group.add(lensRing)
      const mount = new THREE.Mesh(new THREE.BoxGeometry(s * 0.25, s * 0.2, s * 0.2), darkMat)
      mount.position.set(0, -s * 0.3, -s * 0.3)
      group.add(mount)
      const tail = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.15, s * 0.2, 8), darkMat)
      tail.rotation.x = Math.PI / 2
      tail.position.z = -s * 0.45
      group.add(tail)
      const cableGland = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.08, 8), darkMat)
      cableGland.rotation.x = Math.PI / 2
      cableGland.position.z = -s * 0.58
      group.add(cableGland)
      break
    }
    case 'dome_camera': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.55, s * 0.5, s * 0.15, 20), darkMat)
      base.position.y = s * 0.2
      group.add(base)
      const dome = new THREE.Mesh(new THREE.SphereGeometry(s * 0.5, 20, 16, 0, Math.PI * 2, Math.PI * 0.35, Math.PI * 0.65), accentMat)
      group.add(dome)
      const inner = new THREE.Mesh(new THREE.SphereGeometry(s * 0.38, 16, 12), darkMat)
      inner.position.y = -s * 0.02
      group.add(inner)
      const lens = new THREE.Mesh(new THREE.SphereGeometry(s * 0.15, 10, 10), lensMat)
      lens.position.set(s * 0.1, -s * 0.1, s * 0.2)
      group.add(lens)
      const screw1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.05, 6), darkMat)
      screw1.position.set(s * 0.35, s * 0.25, 0)
      group.add(screw1)
      const screw2 = screw1.clone()
      screw2.position.x = -s * 0.35
      group.add(screw2)
      break
    }
    case 'switch': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 1.2, s * 0.25, s * 0.6), primaryMat)
      group.add(body)
      const topVent = new THREE.Mesh(new THREE.BoxGeometry(s * 1.1, s * 0.01, s * 0.5), darkMat)
      topVent.position.y = s * 0.13
      group.add(topVent)
      for (let i = 0; i < 8; i++) {
        const port = new THREE.Mesh(new THREE.BoxGeometry(s * 0.08, s * 0.1, s * 0.02), darkMat)
        port.position.set(-s * 0.45 + i * s * 0.13, 0, s * 0.31)
        group.add(port)
        const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.01), new THREE.MeshBasicMaterial({ color: i % 2 === 0 ? 0x22c55e : 0xfbbf24 }))
        led.position.set(-s * 0.45 + i * s * 0.13, s * 0.08, s * 0.31)
        group.add(led)
      }
      const uplinkPort = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.12, s * 0.02), new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.5, roughness: 0.3 }))
      uplinkPort.position.set(s * 0.5, 0, s * 0.31)
      group.add(uplinkPort)
      const brand = new THREE.Mesh(new THREE.BoxGeometry(s * 0.3, s * 0.02, s * 0.01), accentMat)
      brand.position.set(0, s * 0.11, s * 0.31)
      group.add(brand)
      break
    }
    case 'nvr':
    case 'server': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 1.1, s * 0.5, s * 0.8), primaryMat)
      group.add(body)
      const front = new THREE.Mesh(new THREE.BoxGeometry(s * 1.05, s * 0.42, s * 0.02), darkMat)
      front.position.z = s * 0.41
      group.add(front)
      for (let i = 0; i < 4; i++) {
        const hddBay = new THREE.Mesh(new THREE.BoxGeometry(s * 0.22, s * 0.12, s * 0.02), accentMat)
        hddBay.position.set(-s * 0.38 + i * s * 0.25, s * 0.05, s * 0.42)
        group.add(hddBay)
        const hddLed = new THREE.Mesh(new THREE.BoxGeometry(s * 0.015, s * 0.015, s * 0.005), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
        hddLed.position.set(-s * 0.38 + i * s * 0.25, s * 0.1, s * 0.43)
        group.add(hddLed)
      }
      const powerLed = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.03, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      powerLed.position.set(s * 0.45, s * 0.15, s * 0.42)
      group.add(powerLed)
      const statusLed = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x38bdf8 }))
      statusLed.position.set(s * 0.4, s * 0.15, s * 0.42)
      group.add(statusLed)
      const powerButton = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.02, 12), darkMat)
      powerButton.rotation.x = Math.PI / 2
      powerButton.position.set(s * 0.45, -s * 0.12, s * 0.42)
      group.add(powerButton)
      for (let i = 0; i < 6; i++) {
        const vent = new THREE.Mesh(new THREE.BoxGeometry(s * 0.8, s * 0.008, s * 0.008), darkMat)
        vent.position.set(0, -s * 0.08 - i * s * 0.04, s * 0.42)
        group.add(vent)
      }
      break
    }
    case 'hdd': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.8, s * 0.15, s * 0.55), primaryMat)
      group.add(body)
      const label = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.1, s * 0.01), new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.8 }))
      label.position.set(0, s * 0.08, s * 0.28)
      group.add(label)
      const board = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.02, s * 0.2), darkMat)
      board.position.set(-s * 0.15, -s * 0.09, 0)
      group.add(board)
      const chip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.02, s * 0.08), accentMat)
      chip.position.set(s * 0.1, -s * 0.08, 0)
      group.add(chip)
      const screw1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.04, 6), darkMat)
      screw1.position.set(s * 0.3, s * 0.08, s * 0.2)
      group.add(screw1)
      const screw2 = screw1.clone(); screw2.position.x = -s * 0.3; group.add(screw2)
      const screw3 = screw1.clone(); screw3.position.z = -s * 0.2; group.add(screw3)
      const screw4 = screw1.clone(); screw4.position.set(-s * 0.3, s * 0.08, -s * 0.2); group.add(screw4)
      break
    }
    case 'pole': {
      const pole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.12, s * 2.5, 10), primaryMat)
      pole.position.y = 0
      group.add(pole)
      const arm = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.8, 8), darkMat)
      arm.rotation.z = Math.PI / 2
      arm.position.set(s * 0.4, s * 0.8, 0)
      group.add(arm)
      const armBrace = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.5, 6), darkMat)
      armBrace.position.set(s * 0.25, s * 0.6, 0)
      armBrace.rotation.z = -Math.PI / 4
      group.add(armBrace)
      const cap = new THREE.Mesh(new THREE.SphereGeometry(s * 0.1, 8, 8), accentMat)
      cap.position.y = s * 1.25
      group.add(cap)
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.2, s * 0.15, 10), darkMat)
      base.position.y = -s * 1.2
      group.add(base)
      const flange = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.25, s * 0.04, 12), darkMat)
      flange.position.y = -s * 1.1
      group.add(flange)
      break
    }
    case 'surge_protector': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.4, s * 0.6, s * 0.25), primaryMat)
      group.add(body)
      const din = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.05, s * 0.2), darkMat)
      din.position.y = -s * 0.3
      group.add(din)
      const indicator = new THREE.Mesh(new THREE.CircleGeometry(s * 0.05, 12), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      indicator.position.set(0, s * 0.1, s * 0.13)
      group.add(indicator)
      const faultLed = new THREE.Mesh(new THREE.CircleGeometry(s * 0.03, 8), new THREE.MeshBasicMaterial({ color: 0xef4444 }))
      faultLed.position.set(-s * 0.1, s * 0.1, s * 0.13)
      group.add(faultLed)
      const labelArea = new THREE.Mesh(new THREE.BoxGeometry(s * 0.3, s * 0.15, s * 0.01), new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.8 }))
      labelArea.position.set(0, -s * 0.1, s * 0.13)
      group.add(labelArea)
      const terminal1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.15, 6), darkMat)
      terminal1.position.set(-s * 0.1, s * 0.35, 0)
      group.add(terminal1)
      const terminal2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.15, 6), darkMat)
      terminal2.position.set(s * 0.1, s * 0.35, 0)
      group.add(terminal2)
      const terminal3 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.15, 6), darkMat)
      terminal3.position.set(0, s * 0.35, 0)
      group.add(terminal3)
      break
    }
    case 'monitor_device': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.4, s * 0.3), primaryMat)
      group.add(body)
      const camLens = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.15, 12), lensMat)
      camLens.rotation.x = Math.PI / 2
      camLens.position.set(0, 0, s * 0.22)
      group.add(camLens)
      const antenna = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.015, s * 0.015, s * 0.4, 6), darkMat)
      antenna.position.set(s * 0.3, s * 0.3, 0)
      group.add(antenna)
      const antennaTip = new THREE.Mesh(new THREE.SphereGeometry(s * 0.04, 8, 8), accentMat)
      antennaTip.position.set(s * 0.3, s * 0.52, 0)
      group.add(antennaTip)
      const antenna2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.015, s * 0.015, s * 0.35, 6), darkMat)
      antenna2.position.set(s * 0.22, s * 0.28, 0)
      antenna2.rotation.z = 0.2
      group.add(antenna2)
      const solarMount = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.3, s * 0.05), darkMat)
      solarMount.position.set(-s * 0.35, s * 0.1, 0)
      solarMount.rotation.z = -0.3
      group.add(solarMount)
      const statusScreen = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.1, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x0c1929 }))
      statusScreen.position.set(-s * 0.15, s * 0.05, s * 0.16)
      group.add(statusScreen)
      break
    }
    case 'power_adapter': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.3, s * 0.35), primaryMat)
      group.add(body)
      const plug = new THREE.Mesh(new THREE.BoxGeometry(s * 0.12, s * 0.2, s * 0.08), darkMat)
      plug.position.set(s * 0.31, 0, 0)
      group.add(plug)
      const pin1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.15, s * 0.02), accentMat)
      pin1.position.set(s * 0.37, 0, s * 0.03)
      group.add(pin1)
      const pin2 = pin1.clone(); pin2.position.z = -s * 0.03; group.add(pin2)
      const cable = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.5, 6), darkMat)
      cable.rotation.z = Math.PI / 3
      cable.position.set(-s * 0.4, -s * 0.15, 0)
      group.add(cable)
      const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.03, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      led.position.set(-s * 0.15, s * 0.16, s * 0.18)
      group.add(led)
      break
    }
    case 'bracket': {
      const base = new THREE.Mesh(new THREE.BoxGeometry(s * 0.4, s * 0.1, s * 0.3), darkMat)
      group.add(base)
      const arm = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.5, s * 0.1), primaryMat)
      arm.position.set(s * 0.15, s * 0.25, 0)
      arm.rotation.z = -0.3
      group.add(arm)
      const head = new THREE.Mesh(new THREE.BoxGeometry(s * 0.25, s * 0.1, s * 0.2), accentMat)
      head.position.set(s * 0.35, s * 0.45, 0)
      group.add(head)
      const swivel = new THREE.Mesh(new THREE.SphereGeometry(s * 0.08, 10, 10), darkMat)
      swivel.position.set(s * 0.25, s * 0.35, 0)
      group.add(swivel)
      const hole1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.12, 8), darkMat)
      hole1.rotation.x = Math.PI / 2
      hole1.position.set(-s * 0.1, 0, s * 0.1)
      group.add(hole1)
      const hole2 = hole1.clone()
      hole2.position.z = -s * 0.1
      group.add(hole2)
      const hole3 = hole1.clone(); hole3.position.set(s * 0.1, 0, 0); group.add(hole3)
      break
    }
    case 'weather_box': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.5, s * 0.4), primaryMat)
      group.add(body)
      const lid = new THREE.Mesh(new THREE.BoxGeometry(s * 0.72, s * 0.05, s * 0.42), accentMat)
      lid.position.y = s * 0.27
      group.add(lid)
      const seal = new THREE.Mesh(new THREE.BoxGeometry(s * 0.68, s * 0.01, s * 0.38), darkMat)
      seal.position.y = s * 0.23
      group.add(seal)
      const lock = new THREE.Mesh(new THREE.BoxGeometry(s * 0.08, s * 0.1, s * 0.03), darkMat)
      lock.position.set(s * 0.3, 0, s * 0.22)
      group.add(lock)
      const hinge = new THREE.Mesh(new THREE.BoxGeometry(s * 0.05, s * 0.3, s * 0.05), darkMat)
      hinge.position.set(-s * 0.35, 0, 0)
      group.add(hinge)
      for (let i = 0; i < 2; i++) {
        const port = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.06, 8), darkMat)
        port.position.set(-s * 0.2 + i * s * 0.4, -s * 0.22, s * 0.2)
        group.add(port)
      }
      break
    }
    case 'fiber_transceiver': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.2, s * 0.35), primaryMat)
      group.add(body)
      for (let i = 0; i < 2; i++) {
        const port = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.05, s * 0.05, 8), darkMat)
        port.rotation.x = Math.PI / 2
        port.position.set(-s * 0.1 + i * s * 0.2, 0, s * 0.2)
        group.add(port)
        const portGlow = new THREE.Mesh(new THREE.CircleGeometry(s * 0.04, 8), new THREE.MeshBasicMaterial({ color: 0xef4444, transparent: true, opacity: 0.3 }))
        portGlow.position.set(-s * 0.1 + i * s * 0.2, 0, s * 0.23)
        group.add(portGlow)
      }
      for (let i = 0; i < 4; i++) {
        const ethPort = new THREE.Mesh(new THREE.BoxGeometry(s * 0.06, s * 0.08, s * 0.02), darkMat)
        ethPort.position.set(-s * 0.18 + i * s * 0.12, -s * 0.06, s * 0.18)
        group.add(ethPort)
      }
      for (let i = 0; i < 6; i++) {
        const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.015, s * 0.015, s * 0.008), new THREE.MeshBasicMaterial({ color: i < 2 ? 0x22c55e : (i < 4 ? 0xfbbf24 : 0x38bdf8) }))
        led.position.set(-s * 0.18 + i * s * 0.075, s * 0.07, s * 0.18)
        group.add(led)
      }
      break
    }
    case 'patch_cord': {
      const cablePoints: THREE.Vector3[] = []
      for (let i = 0; i <= 20; i++) {
        const t = i / 20
        const x = -s * 0.5 + t * s
        const y = Math.sin(t * Math.PI) * s * 0.15
        cablePoints.push(new THREE.Vector3(x, y, 0))
      }
      const cableCurve = new THREE.CatmullRomCurve3(cablePoints)
      const cableGeo = new THREE.TubeGeometry(cableCurve, 20, s * 0.025, 6, false)
      const cable = new THREE.Mesh(cableGeo, accentMat)
      group.add(cable)
      const head1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.08, s * 0.06), darkMat)
      head1.position.set(s * 0.55, 0, 0)
      group.add(head1)
      const boot1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.035, s * 0.028, s * 0.1, 8), accentMat)
      boot1.rotation.z = Math.PI / 2
      boot1.position.set(s * 0.48, 0, 0)
      group.add(boot1)
      const head2 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.08, s * 0.06), darkMat)
      head2.position.set(-s * 0.55, 0, 0)
      head2.rotation.y = Math.PI
      group.add(head2)
      const boot2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.035, s * 0.028, s * 0.1, 8), accentMat)
      boot2.rotation.z = -Math.PI / 2
      boot2.position.set(-s * 0.48, 0, 0)
      group.add(boot2)
      break
    }
    case 'cabinet': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.8, s * 1.5, s * 0.7), darkMat)
      group.add(body)
      const door = new THREE.Mesh(new THREE.BoxGeometry(s * 0.75, s * 1.45, s * 0.02), primaryMat)
      door.position.z = s * 0.36
      group.add(door)
      const glass = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 1.0, s * 0.01), new THREE.MeshPhysicalMaterial({ color: 0x1e293b, metalness: 0.1, roughness: 0.1, transparent: true, opacity: 0.3 }))
      glass.position.set(0, s * 0.1, s * 0.37)
      group.add(glass)
      for (let i = 0; i < 20; i++) {
        const u = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.01, s * 0.005), new THREE.MeshStandardMaterial({ color: 0x334155, roughness: 0.5 }))
        u.position.set(0, s * 0.65 - i * s * 0.07, s * 0.37)
        group.add(u)
      }
      const handle = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.2, s * 0.03), accentMat)
      handle.position.set(s * 0.3, 0, s * 0.38)
      group.add(handle)
      const lock = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.04, 8), darkMat)
      lock.rotation.x = Math.PI / 2
      lock.position.set(s * 0.3, -s * 0.2, s * 0.39)
      group.add(lock)
      const ventTop = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.05, s * 0.6), darkMat)
      ventTop.position.y = s * 0.75
      group.add(ventTop)
      const fan1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.02, 12), accentMat)
      fan1.position.set(-s * 0.15, -s * 0.7, 0)
      group.add(fan1)
      const fan2 = fan1.clone(); fan2.position.x = s * 0.15; group.add(fan2)
      break
    }
    case 'hdd_tray': {
      const tray = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.05, s * 0.35), primaryMat)
      group.add(tray)
      const rail1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.55, s * 0.03, s * 0.03), darkMat)
      rail1.position.set(0, 0, s * 0.18)
      group.add(rail1)
      const rail2 = rail1.clone()
      rail2.position.z = -s * 0.18
      group.add(rail2)
      const handle = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.04, s * 0.02), accentMat)
      handle.position.set(s * 0.25, s * 0.03, 0)
      group.add(handle)
      const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      led.position.set(s * 0.15, s * 0.04, s * 0.15)
      group.add(led)
      break
    }
    case 'ground_wire': {
      const wirePoints: THREE.Vector3[] = []
      for (let i = 0; i <= 16; i++) {
        const t = i / 16
        wirePoints.push(new THREE.Vector3(
          Math.sin(t * Math.PI * 2) * s * 0.05,
          -s * 0.5 + t * s,
          Math.cos(t * Math.PI * 2) * s * 0.03
        ))
      }
      const wireCurve = new THREE.CatmullRomCurve3(wirePoints)
      const wireGeo = new THREE.TubeGeometry(wireCurve, 16, s * 0.02, 6, false)
      const cable = new THREE.Mesh(wireGeo, new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.8, roughness: 0.25, emissive: 0xf59e0b, emissiveIntensity: 0.15 }))
      group.add(cable)
      const clip1 = new THREE.Mesh(new THREE.TorusGeometry(s * 0.06, s * 0.015, 6, 12), accentMat)
      clip1.position.y = s * 0.45
      group.add(clip1)
      const terminal1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.05, s * 0.04, 8), darkMat)
      terminal1.position.y = s * 0.5
      group.add(terminal1)
      const clip2 = clip1.clone()
      clip2.position.y = -s * 0.45
      group.add(clip2)
      const terminal2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.05, s * 0.04, 8), darkMat)
      terminal2.position.y = -s * 0.5
      group.add(terminal2)
      break
    }
    case 'foundation': {
      const cage = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.15, s * 0.6), darkMat)
      group.add(cage)
      const rebarFrame = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.08, s * 0.5), new THREE.MeshStandardMaterial({ color: 0x64748b, metalness: 0.7, roughness: 0.4 }))
      group.add(rebarFrame)
      for (let i = 0; i < 4; i++) {
        const bolt = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.03, s * 0.5, 6), accentMat)
        const angle = (i / 4) * Math.PI * 2 + Math.PI / 4
        bolt.position.set(Math.cos(angle) * s * 0.25, s * 0.25, Math.sin(angle) * s * 0.25)
        group.add(bolt)
        const nut = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.05, s * 0.04, 6), darkMat)
        nut.position.set(Math.cos(angle) * s * 0.25, s * 0.4, Math.sin(angle) * s * 0.25)
        group.add(nut)
      }
      break
    }
    case 'lightning_rod': {
      const rod = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.04, s * 1.2, 8), accentMat)
      group.add(rod)
      const tip = new THREE.Mesh(new THREE.ConeGeometry(s * 0.06, s * 0.25, 8), new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.9, roughness: 0.15, emissive: 0xf59e0b, emissiveIntensity: 0.25 }))
      tip.position.y = s * 0.72
      group.add(tip)
      const tipGlow = new THREE.Mesh(new THREE.SphereGeometry(s * 0.08, 8, 8), new THREE.MeshBasicMaterial({ color: 0xfbbf24, transparent: true, opacity: 0.2 }))
      tipGlow.position.y = s * 0.72
      group.add(tipGlow)
      const ball = new THREE.Mesh(new THREE.SphereGeometry(s * 0.06, 10, 10), primaryMat)
      ball.position.y = s * 0.2
      group.add(ball)
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.1, s * 0.1, 8), darkMat)
      base.position.y = -s * 0.6
      group.add(base)
      const mountPlate = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.03, 10), darkMat)
      mountPlate.position.y = -s * 0.65
      group.add(mountPlate)
      break
    }
    case 'solar_panel': {
      const panel = new THREE.Mesh(new THREE.BoxGeometry(s * 0.9, s * 0.05, s * 0.6), new THREE.MeshStandardMaterial({ color: 0x1e3a5f, metalness: 0.5, roughness: 0.3, emissive: 0x0c1929, emissiveIntensity: 0.15 }))
      panel.rotation.z = -0.4
      group.add(panel)
      const frame = new THREE.Mesh(new THREE.BoxGeometry(s * 0.95, s * 0.04, s * 0.65), darkMat)
      frame.rotation.z = -0.4
      group.add(frame)
      for (let row = 0; row < 4; row++) {
        for (let col = 0; col < 3; col++) {
          const cell = new THREE.Mesh(new THREE.BoxGeometry(s * 0.2, s * 0.005, s * 0.13), new THREE.MeshStandardMaterial({ color: 0x2563eb, metalness: 0.6, roughness: 0.2, emissive: 0x1d4ed8, emissiveIntensity: 0.1 }))
          cell.rotation.z = -0.4
          cell.position.set(-s * 0.28 + col * s * 0.28, s * 0.03, -s * 0.22 + row * s * 0.15)
          group.add(cell)
        }
      }
      const junctionBox = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.04, s * 0.1), darkMat)
      junctionBox.rotation.z = -0.4
      junctionBox.position.set(0, -s * 0.03, 0)
      group.add(junctionBox)
      const pole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.04, s * 0.5, 6), darkMat)
      pole.position.set(-s * 0.3, -s * 0.3, 0)
      group.add(pole)
      const bracket = new THREE.Mesh(new THREE.BoxGeometry(s * 0.04, s * 0.25, s * 0.04), darkMat)
      bracket.rotation.z = 0.8
      bracket.position.set(-s * 0.2, -s * 0.1, 0)
      group.add(bracket)
      break
    }
    case 'module_small': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.2, s * 0.25), primaryMat)
      group.add(body)
      const shield = new THREE.Mesh(new THREE.BoxGeometry(s * 0.32, s * 0.01, s * 0.22), new THREE.MeshStandardMaterial({ color: 0x64748b, metalness: 0.8, roughness: 0.3 }))
      shield.position.y = s * 0.1
      group.add(shield)
      const chip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.2, s * 0.03, s * 0.15), darkMat)
      chip.position.y = s * 0.06
      group.add(chip)
      const chipDie = new THREE.Mesh(new THREE.BoxGeometry(s * 0.12, s * 0.01, s * 0.08), accentMat)
      chipDie.position.y = s * 0.08
      group.add(chipDie)
      for (let i = 0; i < 4; i++) {
        const cap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.05, 6), accentMat)
        cap.position.set(-s * 0.1 + i * s * 0.07, s * 0.08, s * 0.08)
        group.add(cap)
      }
      for (let i = 0; i < 5; i++) {
        const pin = new THREE.Mesh(new THREE.BoxGeometry(s * 0.015, s * 0.08, s * 0.015), accentMat)
        pin.position.set(-s * 0.14 + i * s * 0.07, -s * 0.12, s * 0.13)
        group.add(pin)
        const pin2 = pin.clone()
        pin2.position.z = -s * 0.13
        group.add(pin2)
      }
      break
    }
    case 'rj45': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.12, s * 0.15, s * 0.2), primaryMat)
      group.add(body)
      const clip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.02, s * 0.08), accentMat)
      clip.position.set(0, s * 0.09, -s * 0.02)
      group.add(clip)
      const boot = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.025, s * 0.1, 8), darkMat)
      boot.rotation.x = Math.PI / 2
      boot.position.z = -s * 0.15
      group.add(boot)
      const cable = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.15, 6), darkMat)
      cable.rotation.x = Math.PI / 2
      cable.position.z = -s * 0.25
      group.add(cable)
      for (let i = 0; i < 8; i++) {
        const pin = new THREE.Mesh(new THREE.BoxGeometry(s * 0.01, s * 0.012, s * 0.02), new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.9, roughness: 0.2 }))
        pin.position.set(-s * 0.04 + i * s * 0.011, -s * 0.05, s * 0.11)
        group.add(pin)
      }
      break
    }
    case 'software': {
      const disc = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.4, s * 0.4, s * 0.04, 32), accentMat)
      group.add(disc)
      const innerHole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.08, s * 0.05, 16), darkMat)
      group.add(innerHole)
      const disc2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.38, s * 0.38, s * 0.01, 32), primaryMat)
      disc2.position.y = s * 0.025
      group.add(disc2)
      const dataRing = new THREE.Mesh(new THREE.RingGeometry(s * 0.12, s * 0.35, 32), new THREE.MeshBasicMaterial({ color: colors.glow, transparent: true, opacity: 0.3, side: THREE.DoubleSide }))
      dataRing.rotation.x = -Math.PI / 2
      dataRing.position.y = s * 0.031
      group.add(dataRing)
      const shine = new THREE.Mesh(new THREE.CircleGeometry(s * 0.38, 32, 0, Math.PI * 0.3), new THREE.MeshBasicMaterial({ color: 0xffffff, transparent: true, opacity: 0.08 }))
      shine.rotation.x = -Math.PI / 2
      shine.position.y = s * 0.035
      shine.rotation.z = 0.5
      group.add(shine)
      break
    }
    case 'thermal_camera': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.4, s * 0.55), primaryMat)
      group.add(body)
      const lensHood = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.25, s * 0.25, 16), darkMat)
      lensHood.rotation.x = Math.PI / 2
      lensHood.position.z = s * 0.35
      group.add(lensHood)
      const thermalLens = new THREE.Mesh(new THREE.CircleGeometry(s * 0.18, 20), new THREE.MeshStandardMaterial({ color: 0xef4444, metalness: 0.3, roughness: 0.2, emissive: 0xef4444, emissiveIntensity: 0.5 }))
      thermalLens.position.z = s * 0.48
      group.add(thermalLens)
      const lensGlow = new THREE.Mesh(new THREE.RingGeometry(s * 0.1, s * 0.18, 20), new THREE.MeshBasicMaterial({ color: 0xf97316, transparent: true, opacity: 0.3, side: THREE.DoubleSide }))
      lensGlow.position.z = s * 0.485
      group.add(lensGlow)
      const topShield = new THREE.Mesh(new THREE.BoxGeometry(s * 0.55, s * 0.06, s * 0.5), darkMat)
      topShield.position.y = s * 0.23
      group.add(topShield)
      const mountBracket = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.2, s * 0.1), darkMat)
      mountBracket.position.set(0, -s * 0.3, -s * 0.2)
      group.add(mountBracket)
      break
    }
    case 'robot_chassis': {
      const base = new THREE.Mesh(new THREE.BoxGeometry(s * 1.2, s * 0.2, s * 0.9), primaryMat)
      group.add(base)
      const topPlate = new THREE.Mesh(new THREE.BoxGeometry(s * 1.1, s * 0.05, s * 0.8), accentMat)
      topPlate.position.y = s * 0.12
      group.add(topPlate)
      for (let i = 0; i < 4; i++) {
        const wheel = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.2, s * 0.12, 16), darkMat)
        wheel.rotation.z = Math.PI / 2
        const wx = i < 2 ? -s * 0.45 : s * 0.45
        const wz = i % 2 === 0 ? -s * 0.3 : s * 0.3
        wheel.position.set(wx, -s * 0.15, wz)
        group.add(wheel)
        const tire = new THREE.Mesh(new THREE.TorusGeometry(s * 0.2, s * 0.05, 8, 16), new THREE.MeshStandardMaterial({ color: 0x0f172a, roughness: 0.9 }))
        tire.rotation.y = Math.PI / 2
        tire.position.set(wx, -s * 0.15, wz)
        group.add(tire)
      }
      const sensorDome = new THREE.Mesh(new THREE.SphereGeometry(s * 0.15, 16, 12, 0, Math.PI * 2, 0, Math.PI / 2), darkMat)
      sensorDome.position.set(0, s * 0.15, -s * 0.2)
      group.add(sensorDome)
      const frontBumper = new THREE.Mesh(new THREE.BoxGeometry(s * 1.15, s * 0.08, s * 0.08), accentMat)
      frontBumper.position.set(0, -s * 0.05, s * 0.45)
      group.add(frontBumper)
      break
    }
    case 'robotic_arm': {
      const basePivot = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.3, s * 0.15, 16), darkMat)
      basePivot.position.y = -s * 0.3
      group.add(basePivot)
      const joint1 = new THREE.Mesh(new THREE.SphereGeometry(s * 0.15, 12, 12), accentMat)
      joint1.position.y = -s * 0.15
      group.add(joint1)
      const arm1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.12, s * 0.6, s * 0.1), primaryMat)
      arm1.position.set(0, s * 0.15, 0)
      arm1.rotation.z = -0.3
      group.add(arm1)
      const joint2 = new THREE.Mesh(new THREE.SphereGeometry(s * 0.12, 12, 12), accentMat)
      joint2.position.set(s * 0.15, s * 0.4, 0)
      group.add(joint2)
      const arm2 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.5, s * 0.08), primaryMat)
      arm2.position.set(s * 0.3, s * 0.5, 0)
      arm2.rotation.z = 0.5
      group.add(arm2)
      const wrist = new THREE.Mesh(new THREE.SphereGeometry(s * 0.08, 10, 10), accentMat)
      wrist.position.set(s * 0.05, s * 0.65, 0)
      group.add(wrist)
      const gripperBase = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.06, s * 0.08), darkMat)
      gripperBase.position.set(-s * 0.05, s * 0.75, 0)
      group.add(gripperBase)
      const finger1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.15, s * 0.02), accentMat)
      finger1.position.set(-s * 0.1, s * 0.82, s * 0.03)
      group.add(finger1)
      const finger2 = finger1.clone()
      finger2.position.z = -s * 0.03
      group.add(finger2)
      break
    }
    case 'lidar': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.35, s * 0.4, s * 0.15, 24), darkMat)
      base.position.y = -s * 0.15
      group.add(base)
      const rotatingHead = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.3, s * 0.3, s * 0.2, 24), primaryMat)
      rotatingHead.position.y = s * 0.02
      group.add(rotatingHead)
      const lensRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.3, s * 0.04, 8, 32), accentMat)
      lensRing.rotation.x = Math.PI / 2
      lensRing.position.y = s * 0.02
      group.add(lensRing)
      const laserWindow = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.28, s * 0.28, s * 0.12, 32, 1, true), new THREE.MeshPhysicalMaterial({ color: 0x0ea5e9, metalness: 0.2, roughness: 0.1, transparent: true, opacity: 0.4, emissive: 0x0ea5e9, emissiveIntensity: 0.3 }))
      laserWindow.position.y = s * 0.02
      group.add(laserWindow)
      const topCap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.3, s * 0.08, 24), accentMat)
      topCap.position.y = s * 0.16
      group.add(topCap)
      const centerEmitter = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.05, s * 0.02, 12), new THREE.MeshBasicMaterial({ color: 0xef4444 }))
      centerEmitter.position.y = s * 0.21
      group.add(centerEmitter)
      break
    }
    case 'radar': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.4, s * 0.2), primaryMat)
      group.add(body)
      const dome = new THREE.Mesh(new THREE.SphereGeometry(s * 0.3, 16, 12, 0, Math.PI * 2, 0, Math.PI / 2), accentMat)
      dome.position.z = s * 0.1
      dome.scale.z = 0.5
      group.add(dome)
      const feedhorn = new THREE.Mesh(new THREE.ConeGeometry(s * 0.08, s * 0.2, 8), darkMat)
      feedhorn.rotation.x = -Math.PI / 2
      feedhorn.position.z = s * 0.25
      group.add(feedhorn)
      const mount = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.3, s * 0.1), darkMat)
      mount.position.set(0, -s * 0.35, -s * 0.05)
      group.add(mount)
      const cableConn = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.1, 8), darkMat)
      cableConn.rotation.x = Math.PI / 2
      cableConn.position.set(0, -s * 0.1, -s * 0.15)
      group.add(cableConn)
      break
    }
    case 'battery': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.7, s * 0.3), primaryMat)
      group.add(body)
      const topCap = new THREE.Mesh(new THREE.BoxGeometry(s * 0.48, s * 0.06, s * 0.28), darkMat)
      topCap.position.y = s * 0.38
      group.add(topCap)
      const terminal1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.06, s * 0.08, 8), new THREE.MeshStandardMaterial({ color: 0xef4444, metalness: 0.8, roughness: 0.2 }))
      terminal1.position.set(-s * 0.12, s * 0.42, 0)
      group.add(terminal1)
      const terminal2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.06, s * 0.08, 8), new THREE.MeshStandardMaterial({ color: 0x1e293b, metalness: 0.8, roughness: 0.2 }))
      terminal2.position.set(s * 0.12, s * 0.42, 0)
      group.add(terminal2)
      const label = new THREE.Mesh(new THREE.BoxGeometry(s * 0.3, s * 0.25, s * 0.01), new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.8 }))
      label.position.set(0, 0, s * 0.16)
      group.add(label)
      const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.025, s * 0.025, s * 0.008), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      led.position.set(s * 0.18, s * 0.2, s * 0.16)
      group.add(led)
      const ventLines = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.005, s * 0.005), darkMat)
      for (let i = 0; i < 4; i++) {
        const vent = ventLines.clone()
        vent.position.set(0, -s * 0.2 + i * s * 0.1, s * 0.16)
        group.add(vent)
      }
      break
    }
    case 'motor': {
      const body = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.25, s * 0.5, 16), primaryMat)
      body.rotation.x = Math.PI / 2
      group.add(body)
      const frontFlange = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.3, s * 0.3, s * 0.06, 16), darkMat)
      frontFlange.rotation.x = Math.PI / 2
      frontFlange.position.z = s * 0.28
      group.add(frontFlange)
      const shaft = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.2, 12), accentMat)
      shaft.rotation.x = Math.PI / 2
      shaft.position.z = s * 0.38
      group.add(shaft)
      const rearCap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.22, s * 0.25, s * 0.12, 16), darkMat)
      rearCap.rotation.x = Math.PI / 2
      rearCap.position.z = -s * 0.3
      group.add(rearCap)
      const fin1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.4, s * 0.04), darkMat)
      for (let i = 0; i < 12; i++) {
        const fin = fin1.clone()
        const angle = (i / 12) * Math.PI * 2
        fin.position.set(Math.cos(angle) * s * 0.26, Math.sin(angle) * s * 0.26, 0)
        fin.rotation.z = angle
        group.add(fin)
      }
      const junctionBox = new THREE.Mesh(new THREE.BoxGeometry(s * 0.12, s * 0.15, s * 0.1), accentMat)
      junctionBox.position.set(s * 0.3, s * 0.15, 0)
      group.add(junctionBox)
      break
    }
    case 'driver': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.3, s * 0.4), primaryMat)
      group.add(body)
      const heatSink = new THREE.Mesh(new THREE.BoxGeometry(s * 0.45, s * 0.25, s * 0.08), darkMat)
      heatSink.position.z = -s * 0.24
      group.add(heatSink)
      for (let i = 0; i < 8; i++) {
        const fin = new THREE.Mesh(new THREE.BoxGeometry(s * 0.4, s * 0.2, s * 0.01), new THREE.MeshStandardMaterial({ color: 0x334155, metalness: 0.7, roughness: 0.4 }))
        fin.position.set(0, 0, -s * 0.28 - i * s * 0.015)
        group.add(fin)
      }
      for (let i = 0; i < 6; i++) {
        const terminal = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.08, 6), accentMat)
        terminal.position.set(-s * 0.18 + i * s * 0.07, s * 0.19, 0)
        group.add(terminal)
      }
      const statusLed1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.005), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      statusLed1.position.set(s * 0.18, s * 0.1, s * 0.21)
      group.add(statusLed1)
      const statusLed2 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.005), new THREE.MeshBasicMaterial({ color: 0xfbbf24 }))
      statusLed2.position.set(s * 0.18, s * 0.05, s * 0.21)
      group.add(statusLed2)
      break
    }
    case 'wheel': {
      const tire = new THREE.Mesh(new THREE.TorusGeometry(s * 0.35, s * 0.12, 12, 24), new THREE.MeshStandardMaterial({ color: 0x0f172a, roughness: 0.9 }))
      group.add(tire)
      const rim = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.25, s * 0.1, 20), primaryMat)
      rim.rotation.x = Math.PI / 2
      group.add(rim)
      const hub = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.1, s * 0.1, s * 0.12, 16), accentMat)
      hub.rotation.x = Math.PI / 2
      group.add(hub)
      for (let i = 0; i < 6; i++) {
        const spoke = new THREE.Mesh(new THREE.BoxGeometry(s * 0.04, s * 0.2, s * 0.03), darkMat)
        spoke.rotation.z = (i / 6) * Math.PI * 2
        spoke.position.set(Math.cos((i / 6) * Math.PI * 2) * s * 0.15, Math.sin((i / 6) * Math.PI * 2) * s * 0.15, 0)
        group.add(spoke)
      }
      for (let i = 0; i < 5; i++) {
        const bolt = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.14, 6), darkMat)
        bolt.rotation.x = Math.PI / 2
        const angle = (i / 5) * Math.PI * 2
        bolt.position.set(Math.cos(angle) * s * 0.15, Math.sin(angle) * s * 0.15, 0)
        group.add(bolt)
      }
      break
    }
    case 'track': {
      const trackBody = new THREE.Mesh(new THREE.BoxGeometry(s * 0.8, s * 0.15, s * 0.3), darkMat)
      group.add(trackBody)
      for (let i = 0; i < 12; i++) {
        const lug = new THREE.Mesh(new THREE.BoxGeometry(s * 0.05, s * 0.05, s * 0.28), primaryMat)
        lug.position.set(-s * 0.35 + i * s * 0.065, -s * 0.08, 0)
        group.add(lug)
      }
      const idlerWheel = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.32, 16), accentMat)
      idlerWheel.rotation.x = Math.PI / 2
      idlerWheel.position.set(-s * 0.3, 0, 0)
      group.add(idlerWheel)
      const driveWheel = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.32, 16), accentMat)
      driveWheel.rotation.x = Math.PI / 2
      driveWheel.position.set(s * 0.3, 0, 0)
      group.add(driveWheel)
      for (let i = 0; i < 3; i++) {
        const roadWheel = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.08, s * 0.3, 12), darkMat)
        roadWheel.rotation.x = Math.PI / 2
        roadWheel.position.set(-s * 0.15 + i * s * 0.15, -s * 0.1, 0)
        group.add(roadWheel)
      }
      break
    }
    case 'main_controller': {
      const board = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.05, s * 0.5), new THREE.MeshStandardMaterial({ color: 0x065f46, roughness: 0.6 }))
      group.add(board)
      const cpuSocket = new THREE.Mesh(new THREE.BoxGeometry(s * 0.2, s * 0.02, s * 0.2), darkMat)
      cpuSocket.position.y = s * 0.035
      group.add(cpuSocket)
      const cpuDie = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.03, s * 0.15), primaryMat)
      cpuDie.position.y = s * 0.055
      group.add(cpuDie)
      const cpuLabel = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.005, s * 0.08), new THREE.MeshBasicMaterial({ color: colors.glow }))
      cpuLabel.position.y = s * 0.07
      group.add(cpuLabel)
      const heatSpreader = new THREE.Mesh(new THREE.BoxGeometry(s * 0.25, s * 0.04, s * 0.25), accentMat)
      heatSpreader.position.y = s * 0.08
      group.add(heatSpreader)
      for (let i = 0; i < 4; i++) {
        const ram = new THREE.Mesh(new THREE.BoxGeometry(s * 0.04, s * 0.08, s * 0.25), darkMat)
        ram.position.set(-s * 0.2 + i * s * 0.13, s * 0.04, 0)
        group.add(ram)
      }
      for (let i = 0; i < 8; i++) {
        const cap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.06, 6), accentMat)
        cap.position.set(-s * 0.25 + (i % 4) * s * 0.12, s * 0.04, -s * 0.15 + Math.floor(i / 4) * s * 0.1)
        group.add(cap)
      }
      for (let i = 0; i < 20; i++) {
        const chip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.04, s * 0.015, s * 0.03), darkMat)
        chip.position.set(-s * 0.28 + (i % 10) * s * 0.06, s * 0.025, -s * 0.08 + Math.floor(i / 10) * s * 0.12)
        group.add(chip)
      }
      const ioShield = new THREE.Mesh(new THREE.BoxGeometry(s * 0.72, s * 0.06, s * 0.02), darkMat)
      ioShield.position.set(0, s * 0.02, -s * 0.26)
      group.add(ioShield)
      break
    }
    case 'sensor': {
      const body = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.22, s * 0.4, 12), primaryMat)
      group.add(body)
      const sensingFace = new THREE.Mesh(new THREE.CircleGeometry(s * 0.18, 16), new THREE.MeshStandardMaterial({ color: colors.accent, metalness: 0.2, roughness: 0.2, emissive: colors.glow, emissiveIntensity: 0.4 }))
      sensingFace.position.y = s * 0.22
      sensingFace.rotation.x = -Math.PI / 2
      group.add(sensingFace)
      const lens = new THREE.Mesh(new THREE.CircleGeometry(s * 0.1, 16), lensMat)
      lens.position.y = s * 0.225
      lens.rotation.x = -Math.PI / 2
      group.add(lens)
      const thread = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.18, s * 0.18, s * 0.08, 12), darkMat)
      thread.position.y = -s * 0.18
      group.add(thread)
      for (let i = 0; i < 3; i++) {
        const wire = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.015, s * 0.015, s * 0.15, 6), darkMat)
        wire.position.y = -s * 0.3
        wire.rotation.z = (i - 1) * 0.3
        group.add(wire)
      }
      const led = new THREE.Mesh(new THREE.BoxGeometry(s * 0.02, s * 0.02, s * 0.01), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      led.position.set(s * 0.15, s * 0.15, 0)
      group.add(led)
      break
    }
    case 'antenna': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.15, s * 0.1, 12), darkMat)
      base.position.y = -s * 0.35
      group.add(base)
      const mast = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.03, s * 0.02, s * 0.7, 8), primaryMat)
      mast.position.y = 0
      group.add(mast)
      const radome = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.06, s * 0.3, 12), accentMat)
      radome.position.y = s * 0.3
      group.add(radome)
      const tip = new THREE.Mesh(new THREE.SphereGeometry(s * 0.06, 10, 10), new THREE.MeshStandardMaterial({ color: colors.accent, emissive: colors.glow, emissiveIntensity: 0.3 }))
      tip.position.y = s * 0.5
      group.add(tip)
      const connector = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.08, 8), darkMat)
      connector.position.y = -s * 0.42
      group.add(connector)
      break
    }
    case 'alarm': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.3, s * 0.12, 16), darkMat)
      base.position.y = -s * 0.2
      group.add(base)
      const beacon = new THREE.Mesh(new THREE.SphereGeometry(s * 0.25, 16, 12, 0, Math.PI * 2, 0, Math.PI / 2), new THREE.MeshStandardMaterial({ color: 0xef4444, transparent: true, opacity: 0.7, emissive: 0xef4444, emissiveIntensity: isKey ? 0.8 : 0.5 }))
      beacon.position.y = -s * 0.1
      group.add(beacon)
      const beaconGlow = new THREE.Mesh(new THREE.SphereGeometry(s * 0.3, 12, 8), new THREE.MeshBasicMaterial({ color: 0xef4444, transparent: true, opacity: 0.15, blending: THREE.AdditiveBlending }))
      beaconGlow.position.y = -s * 0.1
      group.add(beaconGlow)
      const reflector = new THREE.Mesh(new THREE.ConeGeometry(s * 0.15, s * 0.2, 16), accentMat)
      reflector.position.y = s * 0.05
      reflector.rotation.x = Math.PI
      group.add(reflector)
      const horn = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.15, s * 0.25, s * 0.15, 12), darkMat)
      horn.position.set(-s * 0.3, -s * 0.15, 0)
      horn.rotation.z = Math.PI / 2
      group.add(horn)
      break
    }
    case 'led_light': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.15, s * 0.3), primaryMat)
      group.add(body)
      const lensArray = new THREE.Mesh(new THREE.BoxGeometry(s * 0.45, s * 0.02, s * 0.25), new THREE.MeshPhysicalMaterial({ color: 0xfef3c7, transparent: true, opacity: 0.6, emissive: 0xfbbf24, emissiveIntensity: 0.4 }))
      lensArray.position.y = -s * 0.09
      group.add(lensArray)
      for (let i = 0; i < 6; i++) {
        const ledChip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.05, s * 0.01, s * 0.05), new THREE.MeshBasicMaterial({ color: 0xfef08a }))
        ledChip.position.set(-s * 0.18 + (i % 3) * s * 0.18, -s * 0.08, -s * 0.08 + Math.floor(i / 3) * s * 0.16)
        group.add(ledChip)
      }
      const bracket = new THREE.Mesh(new THREE.BoxGeometry(s * 0.08, s * 0.2, s * 0.08), darkMat)
      bracket.position.set(0, -s * 0.2, -s * 0.15)
      bracket.rotation.x = 0.4
      group.add(bracket)
      const mount = new THREE.Mesh(new THREE.BoxGeometry(s * 0.25, s * 0.05, s * 0.1), darkMat)
      mount.position.set(0, -s * 0.3, -s * 0.2)
      group.add(mount)
      break
    }
    case 'display': {
      const bezel = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.45, s * 0.05), darkMat)
      group.add(bezel)
      const screen = new THREE.Mesh(new THREE.BoxGeometry(s * 0.62, s * 0.37, s * 0.01), new THREE.MeshStandardMaterial({ color: 0x0c1929, emissive: 0x1e3a8a, emissiveIntensity: 0.3 }))
      screen.position.z = s * 0.03
      group.add(screen)
      const screenGlow = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.35, s * 0.005), new THREE.MeshBasicMaterial({ color: colors.glow, transparent: true, opacity: 0.1 }))
      screenGlow.position.z = s * 0.035
      group.add(screenGlow)
      const stand = new THREE.Mesh(new THREE.BoxGeometry(s * 0.1, s * 0.15, s * 0.05), darkMat)
      stand.position.set(0, -s * 0.3, 0)
      group.add(stand)
      const base = new THREE.Mesh(new THREE.BoxGeometry(s * 0.3, s * 0.03, s * 0.15), darkMat)
      base.position.set(0, -s * 0.38, 0)
      group.add(base)
      const powerLed = new THREE.Mesh(new THREE.BoxGeometry(s * 0.015, s * 0.015, s * 0.005), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
      powerLed.position.set(s * 0.28, -s * 0.18, s * 0.03)
      group.add(powerLed)
      break
    }
    case 'joystick': {
      const base = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.25, s * 0.08, 16), darkMat)
      base.position.y = -s * 0.15
      group.add(base)
      const pivot = new THREE.Mesh(new THREE.SphereGeometry(s * 0.12, 12, 12), accentMat)
      pivot.position.y = -s * 0.05
      group.add(pivot)
      const shaft = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.05, s * 0.3, 10), primaryMat)
      shaft.position.y = s * 0.1
      shaft.rotation.z = 0.1
      group.add(shaft)
      const grip = new THREE.Mesh(new THREE.SphereGeometry(s * 0.1, 12, 12), accentMat)
      grip.position.set(s * 0.05, s * 0.28, 0)
      group.add(grip)
      const button1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.02, 8), new THREE.MeshBasicMaterial({ color: 0xef4444 }))
      button1.position.set(s * 0.05, s * 0.35, 0)
      group.add(button1)
      const boot = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.13, s * 0.1, s * 0.06, 12), new THREE.MeshStandardMaterial({ color: 0x1e293b, roughness: 0.8 }))
      boot.position.y = -s * 0.08
      group.add(boot)
      break
    }
    case 'bearing': {
      const outerRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.3, s * 0.06, 12, 32), darkMat)
      group.add(outerRing)
      const innerRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.15, s * 0.05, 12, 28), accentMat)
      group.add(innerRing)
      for (let i = 0; i < 10; i++) {
        const ball = new THREE.Mesh(new THREE.SphereGeometry(s * 0.04, 8, 8), primaryMat)
        const angle = (i / 10) * Math.PI * 2
        ball.position.set(Math.cos(angle) * s * 0.22, Math.sin(angle) * s * 0.22, 0)
        group.add(ball)
      }
      const cage = new THREE.Mesh(new THREE.RingGeometry(s * 0.16, s * 0.28, 32), new THREE.MeshStandardMaterial({ color: 0x334155, roughness: 0.7, transparent: true, opacity: 0.5, side: THREE.DoubleSide }))
      group.add(cage)
      break
    }
    case 'gear': {
      const teeth = 16
      const gearShape = new THREE.Shape()
      const rootR = s * 0.25
      const tipR = s * 0.35
      const toothWidth = Math.PI * 2 / teeth / 2.5
      for (let i = 0; i < teeth; i++) {
        const a = (i / teeth) * Math.PI * 2
        gearShape.moveTo(Math.cos(a - toothWidth) * rootR, Math.sin(a - toothWidth) * rootR)
        gearShape.lineTo(Math.cos(a - toothWidth * 0.8) * tipR, Math.sin(a - toothWidth * 0.8) * tipR)
        gearShape.lineTo(Math.cos(a + toothWidth * 0.8) * tipR, Math.sin(a + toothWidth * 0.8) * tipR)
        gearShape.lineTo(Math.cos(a + toothWidth) * rootR, Math.sin(a + toothWidth) * rootR)
      }
      const gearGeo = new THREE.ExtrudeGeometry(gearShape, { depth: s * 0.12, bevelEnabled: false })
      gearGeo.center()
      const gearMesh = new THREE.Mesh(gearGeo, primaryMat)
      group.add(gearMesh)
      const hub = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.08, s * 0.14, 12), darkMat)
      group.add(hub)
      const hole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.04, s * 0.16, 8), accentMat)
      group.add(hole)
      break
    }
    case 'coupling': {
      const body = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.2, s * 0.2, s * 0.4, 16), primaryMat)
      body.rotation.x = Math.PI / 2
      group.add(body)
      const flange1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.28, s * 0.28, s * 0.05, 16), darkMat)
      flange1.rotation.x = Math.PI / 2
      flange1.position.z = s * 0.22
      group.add(flange1)
      const flange2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.28, s * 0.28, s * 0.05, 16), darkMat)
      flange2.rotation.x = Math.PI / 2
      flange2.position.z = -s * 0.22
      group.add(flange2)
      for (let i = 0; i < 6; i++) {
        const bolt = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.08, 6), accentMat)
        bolt.rotation.x = Math.PI / 2
        const angle = (i / 6) * Math.PI * 2
        bolt.position.set(Math.cos(angle) * s * 0.22, Math.sin(angle) * s * 0.22, s * 0.22)
        group.add(bolt)
      }
      const bore1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.06, 10), darkMat)
      bore1.rotation.x = Math.PI / 2
      bore1.position.z = s * 0.28
      group.add(bore1)
      const bore2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.06, 10), darkMat)
      bore2.rotation.x = Math.PI / 2
      bore2.position.z = -s * 0.28
      group.add(bore2)
      break
    }
    case 'cable': {
      const cablePoints: THREE.Vector3[] = []
      for (let i = 0; i <= 24; i++) {
        const t = i / 24
        cablePoints.push(new THREE.Vector3(
          -s * 0.5 + t * s,
          Math.sin(t * Math.PI * 1.5) * s * 0.12 + Math.cos(t * Math.PI * 3) * s * 0.03,
          Math.sin(t * Math.PI * 2) * s * 0.06
        ))
      }
      const cableCurve = new THREE.CatmullRomCurve3(cablePoints)
      const cableGeo = new THREE.TubeGeometry(cableCurve, 24, s * 0.04, 8, false)
      const cableMat = new THREE.MeshStandardMaterial({ color: colors.primary, roughness: 0.7 })
      const cable = new THREE.Mesh(cableGeo, cableMat)
      group.add(cable)
      const connector1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.05, s * 0.12, 8), darkMat)
      connector1.rotation.z = -Math.PI / 2
      connector1.position.set(s * 0.55, 0, 0)
      group.add(connector1)
      const connector2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.05, s * 0.12, 8), darkMat)
      connector2.rotation.z = Math.PI / 2
      connector2.position.set(-s * 0.55, 0, 0)
      group.add(connector2)
      break
    }
    case 'circuit_board': {
      const pcb = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.04, s * 0.45), new THREE.MeshStandardMaterial({ color: 0x065f46, roughness: 0.5 }))
      group.add(pcb)
      for (let i = 0; i < 15; i++) {
        const smd = new THREE.Mesh(new THREE.BoxGeometry(
          s * (0.03 + Math.random() * 0.06),
          s * 0.02,
          s * (0.02 + Math.random() * 0.04)
        ), darkMat)
        smd.position.set(
          -s * 0.25 + Math.random() * s * 0.5,
          s * 0.03,
          -s * 0.18 + Math.random() * s * 0.36
        )
        group.add(smd)
      }
      const mainChip = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.03, s * 0.12), primaryMat)
      mainChip.position.y = s * 0.035
      group.add(mainChip)
      for (let i = 0; i < 6; i++) {
        const cap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.06, 6), accentMat)
        cap.position.set(-s * 0.2 + i * s * 0.08, s * 0.04, -s * 0.15)
        group.add(cap)
      }
      for (let i = 0; i < 4; i++) {
        const hole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.015, s * 0.015, s * 0.06, 6), darkMat)
        const hx = i < 2 ? -s * 0.25 : s * 0.25
        const hz = i % 2 === 0 ? -s * 0.18 : s * 0.18
        hole.position.set(hx, 0, hz)
        group.add(hole)
      }
      break
    }
    case 'connector': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.2, s * 0.15, s * 0.3), primaryMat)
      group.add(body)
      const insert = new THREE.Mesh(new THREE.BoxGeometry(s * 0.15, s * 0.1, s * 0.12), darkMat)
      insert.position.z = s * 0.21
      group.add(insert)
      for (let i = 0; i < 9; i++) {
        const pin = new THREE.Mesh(new THREE.BoxGeometry(s * 0.01, s * 0.01, s * 0.06), new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.9, roughness: 0.2 }))
        pin.position.set(-s * 0.05 + (i % 3) * s * 0.05, s * 0.02 - Math.floor(i / 3) * s * 0.04, s * 0.28)
        group.add(pin)
      }
      const cableEntry = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.04, s * 0.05, s * 0.1, 8), darkMat)
      cableEntry.rotation.x = Math.PI / 2
      cableEntry.position.z = -s * 0.2
      group.add(cableEntry)
      const lockTab = new THREE.Mesh(new THREE.BoxGeometry(s * 0.06, s * 0.02, s * 0.08), accentMat)
      lockTab.position.set(0, s * 0.08, s * 0.05)
      group.add(lockTab)
      break
    }
    case 'fastener': {
      const head = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.12, s * 0.12, s * 0.06, 6), primaryMat)
      head.position.y = s * 0.2
      group.add(head)
      const shaft = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.35, 8), accentMat)
      shaft.position.y = -s * 0.02
      group.add(shaft)
      for (let i = 0; i < 8; i++) {
        const thread = new THREE.Mesh(new THREE.TorusGeometry(s * 0.062, s * 0.008, 4, 8), darkMat)
        thread.position.y = -s * 0.05 - i * s * 0.03
        group.add(thread)
      }
      const driver = new THREE.Mesh(new THREE.BoxGeometry(s * 0.08, s * 0.01, s * 0.02), darkMat)
      driver.position.y = s * 0.23
      group.add(driver)
      break
    }
    case 'gasket': {
      const outerRing = new THREE.Mesh(new THREE.TorusGeometry(s * 0.25, s * 0.04, 8, 32), new THREE.MeshStandardMaterial({ color: colors.primary, roughness: 0.8 }))
      group.add(outerRing)
      const innerHole = new THREE.Mesh(new THREE.TorusGeometry(s * 0.1, s * 0.03, 8, 24), new THREE.MeshStandardMaterial({ color: colors.accent, roughness: 0.7 }))
      group.add(innerHole)
      const face = new THREE.Mesh(new THREE.RingGeometry(s * 0.08, s * 0.27, 32), new THREE.MeshStandardMaterial({ color: colors.primary, roughness: 0.9, side: THREE.DoubleSide }))
      face.rotation.x = -Math.PI / 2
      face.position.y = s * 0.01
      group.add(face)
      break
    }
    case 'spring': {
      const springPoints: THREE.Vector3[] = []
      const coils = 6
      const coilR = s * 0.12
      const height = s * 0.5
      for (let i = 0; i <= coils * 16; i++) {
        const t = i / (coils * 16)
        const angle = t * coils * Math.PI * 2
        springPoints.push(new THREE.Vector3(
          Math.cos(angle) * coilR,
          -height / 2 + t * height,
          Math.sin(angle) * coilR
        ))
      }
      const springCurve = new THREE.CatmullRomCurve3(springPoints)
      const springGeo = new THREE.TubeGeometry(springCurve, coils * 16, s * 0.02, 8, false)
      const springMesh = new THREE.Mesh(springGeo, primaryMat)
      group.add(springMesh)
      const end1 = new THREE.Mesh(new THREE.TorusGeometry(s * 0.12, s * 0.015, 6, 16), accentMat)
      end1.rotation.x = Math.PI / 2
      end1.position.y = s * 0.25
      group.add(end1)
      const end2 = new THREE.Mesh(new THREE.TorusGeometry(s * 0.12, s * 0.015, 6, 16), accentMat)
      end2.rotation.x = Math.PI / 2
      end2.position.y = -s * 0.25
      group.add(end2)
      break
    }
    case 'pipe': {
      const pipeCurve = new THREE.CatmullRomCurve3([
        new THREE.Vector3(-s * 0.5, 0, 0),
        new THREE.Vector3(-s * 0.2, s * 0.1, 0),
        new THREE.Vector3(s * 0.1, s * 0.05, s * 0.1),
        new THREE.Vector3(s * 0.5, 0, 0),
      ])
      const pipeGeo = new THREE.TubeGeometry(pipeCurve, 32, s * 0.08, 12, false)
      const pipeMesh = new THREE.Mesh(pipeGeo, primaryMat)
      group.add(pipeMesh)
      const flange1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.14, s * 0.14, s * 0.04, 12), darkMat)
      flange1.position.set(-s * 0.5, 0, 0)
      flange1.rotation.z = Math.PI / 2
      group.add(flange1)
      const flange2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.14, s * 0.14, s * 0.04, 12), darkMat)
      flange2.position.set(s * 0.5, 0, 0)
      flange2.rotation.z = Math.PI / 2
      group.add(flange2)
      break
    }
    case 'enclosure': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.7, s * 0.5, s * 0.5), primaryMat)
      group.add(body)
      const lid = new THREE.Mesh(new THREE.BoxGeometry(s * 0.72, s * 0.04, s * 0.52), accentMat)
      lid.position.y = s * 0.27
      group.add(lid)
      for (let i = 0; i < 4; i++) {
        const screw = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.025, s * 0.025, s * 0.06, 6), darkMat)
        const sx = i < 2 ? -s * 0.28 : s * 0.28
        const sz = i % 2 === 0 ? -s * 0.18 : s * 0.18
        screw.position.set(sx, s * 0.27, sz)
        group.add(screw)
      }
      const label = new THREE.Mesh(new THREE.BoxGeometry(s * 0.3, s * 0.15, s * 0.005), new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.8 }))
      label.position.set(0, s * 0.05, s * 0.26)
      group.add(label)
      break
    }
    case 'generic_chip': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.1, s * 0.3), primaryMat)
      group.add(body)
      const die = new THREE.Mesh(new THREE.BoxGeometry(s * 0.2, s * 0.02, s * 0.15), accentMat)
      die.position.y = s * 0.06
      group.add(die)
      for (let i = 0; i < 6; i++) {
        const pin = new THREE.Mesh(new THREE.BoxGeometry(s * 0.015, s * 0.06, s * 0.015), darkMat)
        pin.position.set(-s * 0.15 + i * s * 0.06, -s * 0.08, s * 0.16)
        group.add(pin)
        const pin2 = pin.clone()
        pin2.position.z = -s * 0.16
        group.add(pin2)
      }
      const dot = new THREE.Mesh(new THREE.SphereGeometry(s * 0.02, 8, 8), new THREE.MeshBasicMaterial({ color: 0xffffff }))
      dot.position.set(-s * 0.12, s * 0.06, -s * 0.1)
      group.add(dot)
      break
    }
    case 'generic_box': {
      const body = new THREE.Mesh(new THREE.BoxGeometry(s * 0.5, s * 0.4, s * 0.4), primaryMat)
      group.add(body)
      const topEdge = new THREE.Mesh(new THREE.BoxGeometry(s * 0.52, s * 0.02, s * 0.42), accentMat)
      topEdge.position.y = s * 0.21
      group.add(topEdge)
      const bottomEdge = new THREE.Mesh(new THREE.BoxGeometry(s * 0.52, s * 0.02, s * 0.42), accentMat)
      bottomEdge.position.y = -s * 0.21
      group.add(bottomEdge)
      const seam = new THREE.Mesh(new THREE.BoxGeometry(s * 0.51, s * 0.005, s * 0.005), darkMat)
      seam.position.set(0, 0, s * 0.205)
      group.add(seam)
      const corner1 = new THREE.Mesh(new THREE.SphereGeometry(s * 0.03, 6, 6), darkMat)
      corner1.position.set(s * 0.22, s * 0.18, s * 0.18)
      group.add(corner1)
      const corner2 = corner1.clone(); corner2.position.x = -s * 0.22; group.add(corner2)
      const corner3 = corner1.clone(); corner3.position.z = -s * 0.18; group.add(corner3)
      const corner4 = corner1.clone(); corner4.position.set(-s * 0.22, s * 0.18, -s * 0.18); group.add(corner4)
      break
    }
    case 'generic_cylinder': {
      const body = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.28, s * 0.5, 16), primaryMat)
      group.add(body)
      const topCap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.25, s * 0.25, s * 0.04, 16), accentMat)
      topCap.position.y = s * 0.27
      group.add(topCap)
      const bottomCap = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.28, s * 0.28, s * 0.04, 16), darkMat)
      bottomCap.position.y = -s * 0.27
      group.add(bottomCap)
      const port = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.05, s * 0.05, s * 0.08, 8), accentMat)
      port.position.set(s * 0.22, s * 0.1, 0)
      port.rotation.z = Math.PI / 2
      group.add(port)
      break
    }
    case 'generic_ring': {
      const outer = new THREE.Mesh(new THREE.TorusGeometry(s * 0.3, s * 0.06, 10, 24), primaryMat)
      group.add(outer)
      const inner = new THREE.Mesh(new THREE.TorusGeometry(s * 0.15, s * 0.04, 8, 20), accentMat)
      group.add(inner)
      const crossBar1 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.03, s * 0.04), darkMat)
      group.add(crossBar1)
      const crossBar2 = new THREE.Mesh(new THREE.BoxGeometry(s * 0.03, s * 0.03, s * 0.6), darkMat)
      group.add(crossBar2)
      const centerHub = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.08, s * 0.08, s * 0.06, 10), accentMat)
      group.add(centerHub)
      break
    }
    case 'generic_panel': {
      const panel = new THREE.Mesh(new THREE.BoxGeometry(s * 0.6, s * 0.4, s * 0.04), primaryMat)
      group.add(panel)
      const frame = new THREE.Mesh(new THREE.BoxGeometry(s * 0.65, s * 0.45, s * 0.02), darkMat)
      frame.position.z = -s * 0.03
      group.add(frame)
      for (let i = 0; i < 4; i++) {
        const mountHole = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.02, s * 0.02, s * 0.06, 6), darkMat)
        const mx = i < 2 ? -s * 0.25 : s * 0.25
        const my = i % 2 === 0 ? -s * 0.15 : s * 0.15
        mountHole.position.set(mx, my, 0)
        mountHole.rotation.x = Math.PI / 2
        group.add(mountHole)
      }
      const labelArea = new THREE.Mesh(new THREE.BoxGeometry(s * 0.35, s * 0.1, s * 0.005), new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.7 }))
      labelArea.position.set(0, s * 0.1, s * 0.025)
      group.add(labelArea)
      break
    }
    case 'generic_complex':
    default: {
      const core = new THREE.Mesh(new THREE.IcosahedronGeometry(s * 0.35, 1), primaryMat)
      group.add(core)
      const shell = new THREE.Mesh(new THREE.IcosahedronGeometry(s * 0.5, 0), new THREE.MeshStandardMaterial({ color: colors.accent, metalness: 0.2, roughness: 0.3, transparent: true, opacity: 0.15, emissive: colors.glow, emissiveIntensity: 0.1 }))
      group.add(shell)
      const ring1 = new THREE.Mesh(new THREE.TorusGeometry(s * 0.45, s * 0.025, 8, 24), accentMat)
      ring1.rotation.x = Math.PI / 3
      group.add(ring1)
      const ring2 = new THREE.Mesh(new THREE.TorusGeometry(s * 0.4, s * 0.02, 6, 20), darkMat)
      ring2.rotation.x = -Math.PI / 4
      ring2.rotation.z = Math.PI / 6
      group.add(ring2)
      const innerGlow = new THREE.Mesh(new THREE.IcosahedronGeometry(s * 0.2, 0), new THREE.MeshBasicMaterial({ color: colors.glow, transparent: true, opacity: 0.3 }))
      group.add(innerGlow)
      const connector1 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.15, 8), accentMat)
      connector1.position.set(s * 0.35, 0, 0)
      connector1.rotation.z = -Math.PI / 2
      group.add(connector1)
      const connector2 = new THREE.Mesh(new THREE.CylinderGeometry(s * 0.06, s * 0.06, s * 0.15, 8), accentMat)
      connector2.position.set(-s * 0.35, s * 0.1, s * 0.1)
      connector2.rotation.x = Math.PI / 4
      group.add(connector2)
      break
    }
  }

  group.userData.deviceCategory = category

  return group
}

function createHaloDisc(radius: number, innerRadius: number, color: number, opacity: number): THREE.Mesh {
  const geo = new THREE.RingGeometry(innerRadius, radius, 32)
  const mat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity,
    side: THREE.DoubleSide,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
  })
  const mesh = new THREE.Mesh(geo, mat)
  mesh.rotation.x = -Math.PI / 2
  return mesh
}

function createGlowRing(radius: number, color: number, tubeRadius: number): THREE.Mesh {
  const geo = new THREE.TorusGeometry(radius, tubeRadius, 8, 32)
  const mat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: 0.5,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
  })
  const mesh = new THREE.Mesh(geo, mat)
  mesh.rotation.x = Math.PI / 2
  return mesh
}

export function createNodeMaterial(node: BOMItemTreeNode): THREE.MeshStandardMaterial {
  const colors = getNodeColors(node)
  const type = effectiveNodeType(node)
  const isKey = node.is_key_part || node.is_critical
  const isAux = node.is_virtual && node.is_auxiliary
  const isRoot = type === 'root'

  return new THREE.MeshStandardMaterial({
    color: colors.primary,
    metalness: isKey ? 0.55 : (isRoot ? 0.45 : 0.35),
    roughness: isKey ? 0.2 : (isRoot ? 0.25 : 0.32),
    emissive: new THREE.Color(colors.glow),
    emissiveIntensity: isKey ? 0.85 : (isRoot ? 0.7 : 0.45),
    transparent: isAux,
    opacity: isAux ? 0.85 : 1.0,
  })
}

function createShellMaterial(node: BOMItemTreeNode): THREE.MeshStandardMaterial {
  const colors = getNodeColors(node)
  const type = effectiveNodeType(node)
  const isRoot = type === 'root'
  const isKey = node.is_key_part || node.is_critical

  return new THREE.MeshStandardMaterial({
    color: colors.accent,
    metalness: 0.15,
    roughness: 0.18,
    emissive: new THREE.Color(colors.glow),
    emissiveIntensity: isKey ? 0.35 : (isRoot ? 0.28 : 0.18),
    transparent: true,
    opacity: 0.22,
    depthWrite: false,
  })
}

function createLabelSprite(text: string, color: number): THREE.Sprite {
  const canvas = document.createElement('canvas')
  const ctx = canvas.getContext('2d')!
  const dpr = 2
  const fontSize = Math.round(28 * dpr)
  const padding = Math.round(10 * dpr)

  ctx.font = `600 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`
  const metrics = ctx.measureText(text)
  const textWidth = metrics.width
  const bgH = fontSize + padding * 2
  const bgW = textWidth + padding * 2

  canvas.width = bgW + Math.round(6 * dpr)
  canvas.height = bgH + Math.round(12 * dpr)

  ctx.font = `600 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`

  const r1 = ((color >> 16) & 255), g1 = ((color >> 8) & 255), b1 = (color & 255)
  const cx = canvas.width / 2

  ctx.shadowColor = `rgba(${r1},${g1},${b1},0.5)`
  ctx.shadowBlur = 10 * dpr

  const grad = ctx.createLinearGradient(0, 0, 0, bgH)
  grad.addColorStop(0, `rgba(${Math.round(r1*0.25)},${Math.round(g1*0.25)},${Math.round(b1*0.25)},0.85)`)
  grad.addColorStop(1, `rgba(${Math.round(r1*0.12)},${Math.round(g1*0.12)},${Math.round(b1*0.12)},0.9)`)

  const r = Math.round(8 * dpr)
  const x = (canvas.width - bgW) / 2, y = 0, w = bgW, h = bgH
  ctx.fillStyle = grad
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
  ctx.fill()

  ctx.shadowColor = 'transparent'
  ctx.shadowBlur = 0

  ctx.strokeStyle = `rgba(${r1},${g1},${b1},0.5)`
  ctx.lineWidth = Math.round(1.5 * dpr)
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
  ctx.stroke()

  ctx.fillStyle = '#ffffff'
  ctx.textBaseline = 'middle'
  ctx.textAlign = 'center'
  ctx.shadowColor = `rgba(${r1},${g1},${b1},0.6)`
  ctx.shadowBlur = 4 * dpr
  ctx.fillText(text, cx, y + h / 2 + 1)
  ctx.shadowColor = 'transparent'
  ctx.shadowBlur = 0

  const texture = new THREE.CanvasTexture(canvas)
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  const material = new THREE.SpriteMaterial({
    map: texture,
    depthTest: false,
    depthWrite: false,
    transparent: true,
  })
  const sprite = new THREE.Sprite(material)
  const scale = 0.006
  sprite.scale.set(canvas.width * scale, canvas.height * scale, 1)
  sprite.renderOrder = 999
  return sprite
}

function createOutlineMesh(geometry: THREE.BufferGeometry, scale: number = 1.25): THREE.Mesh {
  const outlineMat = new THREE.MeshBasicMaterial({
    color: 0xffffff,
    side: THREE.BackSide,
    transparent: true,
    opacity: 0.0,
    depthWrite: false,
  })
  const outline = new THREE.Mesh(geometry, outlineMat)
  outline.scale.setScalar(scale)
  outline.visible = false
  return outline
}

export interface CreateNodeMeshOptions {
  dark?: boolean
  showLabel?: boolean
  modelUrl?: string
  modelFormat?: string
  bindingTransform?: {
    position?: [number, number, number]
    rotation?: [number, number, number]
    scale?: [number, number, number]
  }
  /** 颜色覆盖（来自 bom_item_models.color_override），#RRGGBB 格式 */
  colorOverride?: string
  /** 加载完成回调（成功或失败都会调用） */
  onLoad?: (entry: MeshEntry) => void
  /** 加载失败回调 */
  onError?: (entry: MeshEntry, err: Error) => void
}

export function createNodeMesh(
  node: BOMItemTreeNode,
  options: CreateNodeMeshOptions = {}
): MeshEntry {
  const { showLabel = true } = options
  const size = getNodeSize(node)
  const colors = getNodeColors(node)
  const type = effectiveNodeType(node)
  const isAux = node.is_virtual && node.is_auxiliary
  const isKey = node.is_key_part
  const isCritical = node.is_critical
  const isRoot = type === 'root'

  const group = new THREE.Group()
  group.userData.bomItemId = node.id
  group.userData.nodeId = node.id
  group.userData.node = node
  group.userData.isBomNode = true

  const deviceCategory = classifyDevice(node)
  const deviceMesh = createDeviceMesh(deviceCategory, size, colors, isKey, isCritical)
  
  let deviceBox = new THREE.Box3().setFromObject(deviceMesh)
  const deviceCenter = deviceBox.getCenter(new THREE.Vector3())
  deviceMesh.position.sub(deviceCenter)

  deviceBox = new THREE.Box3().setFromObject(deviceMesh)
  const deviceBottom = deviceBox.min.y
  const deviceTop = deviceBox.max.y

  const coreMesh = deviceMesh as THREE.Object3D
  const shellMesh = new THREE.Mesh(
    new THREE.IcosahedronGeometry(size * 0.55, 0),
    createShellMaterial(node)
  )
  shellMesh.visible = false
  shellMesh.userData.bomItemId = node.id
  shellMesh.userData.node = node

  if (isAux) {
    const edges = new THREE.EdgesGeometry(new THREE.IcosahedronGeometry(size * 0.5, 0), 30)
    const wireMat = new THREE.LineBasicMaterial({ color: colors.glow, transparent: true, opacity: 0.6 })
    const wireframe = new THREE.LineSegments(edges, wireMat)
    deviceMesh.add(wireframe)
  }

  const glowRings: THREE.Mesh[] = []

  if (isRoot) {
    const disc1 = createHaloDisc(size * 1.8, size * 0.7, colors.glow, 0.08)
    disc1.position.y = deviceBottom - size * 0.25
    group.add(disc1)
    glowRings.push(disc1)

    const ring1 = createGlowRing(size * 1.4, colors.accent, size * 0.02)
    ring1.position.y = deviceBottom - size * 0.2
    ;(ring1.material as THREE.MeshBasicMaterial).opacity = 0.2
    group.add(ring1)
    glowRings.push(ring1)
  } else {
    const disc1 = createHaloDisc(size * 1.3, size * 0.5, colors.glow, 0.04)
    disc1.position.y = deviceBottom - size * 0.2
    group.add(disc1)
    glowRings.push(disc1)
  }

  if (isKey || isCritical) {
    const glowColor = isCritical ? CRITICAL_COLORS.glow : KEY_COLORS.glow
    const pulseRing = createGlowRing(size * 1.4, glowColor, size * 0.02)
    pulseRing.position.y = deviceBottom - size * 0.2
    ;(pulseRing.material as THREE.MeshBasicMaterial).opacity = 0.2
    group.add(pulseRing)
    glowRings.push(pulseRing)
  }

  const outline = createOutlineMesh(new THREE.IcosahedronGeometry(size * 0.55, 0), isAux ? 1.3 : 1.2)
  shellMesh.add(outline)

  group.add(shellMesh)
  group.add(deviceMesh)

  // 若已绑定 3D 模型，添加底部发光环标识（青色脉冲光晕）
  if (options.modelUrl) {
    const boundIndicator = createGlowRing(size * 1.25, 0x22d3ee, size * 0.015)
    boundIndicator.position.y = deviceBottom - size * 0.18
    ;(boundIndicator.material as THREE.MeshBasicMaterial).opacity = 0.55
    boundIndicator.userData.isBoundIndicator = true
    group.add(boundIndicator)
    glowRings.push(boundIndicator)
  }

  let labelSprite: THREE.Sprite | undefined
  if (showLabel) {
    const rawText = node.name || node.code || node.id
    const labelText = rawText.length > 8 ? rawText.substring(0, 7) + '…' : rawText
    labelSprite = createLabelSprite(labelText, colors.glow)
    const labelY = deviceTop + size * 0.5
    labelSprite.position.y = labelY
    group.add(labelSprite)

    // 绑定模型时在标签上添加"📦"角标
    if (options.modelUrl) {
      labelSprite.userData.hasModelBinding = true
    }
  }

  const coreMat = createNodeMaterial(node)

  const entry: MeshEntry = {
    node,
    group,
    mesh: coreMesh,
    outlineMesh: outline,
    labelSprite,
    glowRings,
    coreMesh: coreMesh as THREE.Mesh,
    shellMesh,
    baseMaterial: coreMat,
    isProcedural: true,
    loaded: true,
  }

  coreMat.dispose()

  if (options.modelUrl) {
    entry.isProcedural = false
    entry.loaded = false
    preloadModel(options.modelUrl, options.modelFormat).then(model => {
      // 异步回调：若 group 已被 dispose（场景已重建），则跳过替换
      if (!group.parent) {
        model.traverse((child: THREE.Object3D) => {
          if (child instanceof THREE.Mesh) {
            child.geometry?.dispose()
            if (Array.isArray(child.material)) child.material.forEach(m => m.dispose())
            else child.material?.dispose()
          }
        })
        return
      }
      group.remove(deviceMesh)
      group.remove(shellMesh)
      deviceMesh.traverse((child) => {
        if (child instanceof THREE.Mesh) {
          child.geometry?.dispose()
          if (Array.isArray(child.material)) child.material.forEach(m => m.dispose())
          else child.material?.dispose()
        }
      })
      const clonedModel = model.clone(true)
      clonedModel.traverse(child => {
        if (child instanceof THREE.Mesh) {
          child.castShadow = true
          child.receiveShadow = true
          child.userData.bomItemId = node.id
          child.userData.node = node
          child.userData.isBomNode = true
        }
      })

      // 应用颜色覆盖（来自 bom_item_models.color_override）
      if (options.colorOverride) {
        try {
          const color = new THREE.Color(options.colorOverride)
          clonedModel.traverse(child => {
            if (child instanceof THREE.Mesh) {
              const mat = child.material
              if (Array.isArray(mat)) {
                mat.forEach(m => { if (m && 'color' in m) (m as any).color = color.clone() })
              } else if (mat && 'color' in (mat as any)) {
                (mat as any).color = color.clone()
              }
            }
          })
        } catch (e) {
          console.warn('[BomMeshFactory] Invalid colorOverride:', options.colorOverride, e)
        }
      }

      const modelBox = new THREE.Box3().setFromObject(clonedModel)
      const modelSize = modelBox.getSize(new THREE.Vector3())
      const maxDim = Math.max(modelSize.x, modelSize.y, modelSize.z)
      let effectiveScale = 1
      if (maxDim > 0) {
        effectiveScale = size / maxDim * 0.8
        clonedModel.scale.setScalar(effectiveScale)
      }
      const modelCenter = modelBox.getCenter(new THREE.Vector3()).multiplyScalar(effectiveScale)
      clonedModel.position.sub(modelCenter)

      // 应用绑定变换（来自 bom_item_models）
      if (options.bindingTransform) {
        const { position, rotation, scale } = options.bindingTransform
        if (position) clonedModel.position.set(position[0], position[1], position[2])
        if (rotation) clonedModel.rotation.set(rotation[0], rotation[1], rotation[2])
        if (scale) clonedModel.scale.set(scale[0], scale[1], scale[2])
      }

      group.add(clonedModel)
      entry.mesh = clonedModel
      entry.loaded = true
      options.onLoad?.(entry)
    }).catch(err => {
      console.warn('[BomMeshFactory] Failed to load model:', options.modelUrl, err)
      entry.loaded = true
      entry.isProcedural = true  // 退回占位几何
      const loadError = err instanceof Error ? err : new Error(String(err))
      options.onError?.(entry, loadError)
      options.onLoad?.(entry)
    })
  }

  return entry
}

function createCleanIndustrialCurve(from: THREE.Vector3, to: THREE.Vector3): THREE.QuadraticBezierCurve3 {
  const dir = to.clone().sub(from)
  const dist = dir.length()
  const horizDist = Math.sqrt(dir.x * dir.x + dir.z * dir.z)
  const vertDist = to.y - from.y

  const bulge = Math.min(horizDist * 0.04, 0.6)
  const midPoint = new THREE.Vector3(
    (from.x + to.x) / 2,
    (from.y + to.y) / 2 - Math.max(0, -vertDist) * 0.15,
    (from.z + to.z) / 2
  )

  if (vertDist < 0) {
    midPoint.y -= bulge * 0.6
  } else if (Math.abs(vertDist) < dist * 0.1) {
    midPoint.y += bulge
  }

  const curve = new THREE.QuadraticBezierCurve3(from, midPoint, to)
  return curve
}

export type ConnectionCurveStyle = 'clean'

export function createConnectionLine(
  from: THREE.Vector3,
  to: THREE.Vector3,
  dark: boolean = true,
  dashed: boolean = false,
  opacity: number = 0.5,
  color?: number,
  _curveStyle: ConnectionCurveStyle = 'clean',
  _variationSeed: number = 0
): THREE.Line {
  const fromAdj = from.clone().add(new THREE.Vector3(0, 0.08, 0))
  const toAdj = to.clone().add(new THREE.Vector3(0, 0.08, 0))
  const curve = createCleanIndustrialCurve(fromAdj, toAdj)
  const points = curve.getPoints(32)

  const geom = new THREE.BufferGeometry().setFromPoints(points)
  const lineColor = color ?? (dark ? 0x38bdf8 : 0x0ea5e9)
  const mat = dashed
    ? new THREE.LineDashedMaterial({ color: lineColor, opacity, transparent: true, dashSize: 0.2, gapSize: 0.1, linewidth: 1 })
    : new THREE.LineBasicMaterial({ color: lineColor, opacity, transparent: true, linewidth: 1 })

  const line = new THREE.Line(geom, mat)
  line.computeLineDistances()
  return line
}

export function createConnectionTube(
  from: THREE.Vector3,
  to: THREE.Vector3,
  dark: boolean = true,
  color: number = 0x38bdf8,
  radius: number = 0.035,
  _curveStyle: ConnectionCurveStyle = 'clean',
  _variationSeed: number = 0
): THREE.Group {
  const group = new THREE.Group()
  const fromAdj = from.clone().add(new THREE.Vector3(0, 0.08, 0))
  const toAdj = to.clone().add(new THREE.Vector3(0, 0.08, 0))
  const curve = createCleanIndustrialCurve(fromAdj, toAdj)
  const dist = fromAdj.distanceTo(toAdj)
  const segments = Math.max(20, Math.min(40, Math.floor(dist * 3)))

  const lineMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.6 : 0.5,
    depthWrite: false,
  })
  const lineGeo = new THREE.TubeGeometry(curve, segments, radius, 8, false)
  const line = new THREE.Mesh(lineGeo, lineMat)
  group.add(line)

  const glowMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.12 : 0.08,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
  })
  const glowGeo = new THREE.TubeGeometry(curve, segments, radius * 2.5, 8, false)
  const glow = new THREE.Mesh(glowGeo, glowMat)
  group.add(glow)

  const tipPos = curve.getPointAt(0.92)
  const tipTangent = curve.getTangentAt(0.93)
  const arrowSize = Math.max(radius * 3.5, 0.22)
  const arrow = createCleanArrowhead(tipPos, tipTangent, color, arrowSize, dark)
  group.add(arrow)

  const startDot = createConnectionDot(fromAdj, color, radius * 2.5, dark)
  group.add(startDot)

  return group
}

function createCleanArrowhead(
  position: THREE.Vector3,
  direction: THREE.Vector3,
  color: number,
  size: number,
  dark: boolean
): THREE.Group {
  const group = new THREE.Group()
  const dir = direction.clone().normalize()
  const up = new THREE.Vector3(0, 1, 0)
  const quat = new THREE.Quaternion().setFromUnitVectors(up, dir)
  group.position.copy(position)
  group.quaternion.copy(quat)

  const coneGeo = new THREE.ConeGeometry(size * 0.4, size * 0.9, 8)
  const coneMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.8 : 0.7,
    depthWrite: false,
  })
  const cone = new THREE.Mesh(coneGeo, coneMat)
  cone.rotation.x = Math.PI
  group.add(cone)

  return group
}

function createConnectionDot(
  position: THREE.Vector3,
  color: number,
  size: number,
  dark: boolean
): THREE.Mesh {
  const geo = new THREE.RingGeometry(size * 0.6, size, 16)
  const mat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.5 : 0.4,
    depthWrite: false,
    side: THREE.DoubleSide,
  })
  const ring = new THREE.Mesh(geo, mat)
  ring.position.copy(position)
  ring.lookAt(position.clone().add(new THREE.Vector3(0, 1, 0)))
  return ring
}

export interface FastConnection {
  group: THREE.Group
  update: (from: THREE.Vector3, to: THREE.Vector3, seed?: number, style?: ConnectionCurveStyle) => void
  dispose: () => void
}

const _fcDir = new THREE.Vector3()
const _fcFrom = new THREE.Vector3()
const _fcTo = new THREE.Vector3()

export function createFastConnection(
  dark: boolean = true,
  color: number = 0x38bdf8,
  radius: number = 0.028,
  _variationSeed: number = 0,
  _curveStyle: ConnectionCurveStyle = 'clean'
): FastConnection {
  const group = new THREE.Group()

  const lineMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.6 : 0.5,
    depthWrite: false,
  })
  const glowMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.12 : 0.08,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
  })

  let currentTube: THREE.Mesh | null = null
  let currentGlow: THREE.Mesh | null = null
  let currentArrow: THREE.Group | null = null
  let currentStartDot: THREE.Mesh | null = null

  function buildClean(fromAdj: THREE.Vector3, toAdj: THREE.Vector3): { curve: THREE.QuadraticBezierCurve3; dist: number } {
    return { curve: createCleanIndustrialCurve(fromAdj, toAdj), dist: fromAdj.distanceTo(toAdj) }
  }

  function update(from: THREE.Vector3, to: THREE.Vector3, _seed?: number, _style?: ConnectionCurveStyle) {
    _fcFrom.copy(from).add(new THREE.Vector3(0, 0.08, 0))
    _fcTo.copy(to).add(new THREE.Vector3(0, 0.08, 0))
    _fcDir.copy(_fcTo).sub(_fcFrom)
    const dist = _fcDir.length()
    if (dist < 0.001) {
      group.visible = false
      return
    }
    group.visible = true

    if (currentTube) { currentTube.geometry.dispose(); group.remove(currentTube) }
    if (currentGlow) { currentGlow.geometry.dispose(); group.remove(currentGlow) }
    if (currentArrow) { group.remove(currentArrow); currentArrow.traverse(c => { if (c instanceof THREE.Mesh) { c.geometry.dispose(); (c.material as THREE.Material).dispose() } }) }
    if (currentStartDot) { currentStartDot.geometry.dispose(); group.remove(currentStartDot) }

    const { curve } = buildClean(_fcFrom, _fcTo)
    const segments = Math.max(16, Math.min(32, Math.floor(dist * 2.5)))

    const tubeGeo = new THREE.TubeGeometry(curve, segments, radius, 6, false)
    currentTube = new THREE.Mesh(tubeGeo, lineMat)
    group.add(currentTube)

    const glowGeo = new THREE.TubeGeometry(curve, segments, radius * 2.5, 6, false)
    currentGlow = new THREE.Mesh(glowGeo, glowMat)
    group.add(currentGlow)

    const tipPos = curve.getPointAt(0.92)
    const tipTangent = curve.getTangentAt(0.93)
    const arrowSize = Math.max(radius * 3, 0.18)
    currentArrow = createCleanArrowhead(tipPos, tipTangent, color, arrowSize, dark)
    group.add(currentArrow)

    currentStartDot = createConnectionDot(_fcFrom, color, radius * 2.5, dark)
    group.add(currentStartDot)
  }

  function dispose() {
    lineMat.dispose()
    glowMat.dispose()
    if (currentTube) currentTube.geometry.dispose()
    if (currentGlow) currentGlow.geometry.dispose()
  }

  return { group, update, dispose }
}

export function setMeshSelected(entry: MeshEntry, selected: boolean) {
  const colors = getNodeColors(entry.node)
  if (entry.outlineMesh) {
    entry.outlineMesh.visible = selected
    const mat = entry.outlineMesh.material as THREE.MeshBasicMaterial
    mat.color.setHex(selected ? colors.accent : 0xffffff)
    mat.opacity = selected ? 0.55 : 0.0
  }
  if (entry.coreMesh) {
    const mat = entry.coreMesh.material
    if (mat instanceof THREE.MeshStandardMaterial || mat instanceof THREE.MeshPhysicalMaterial) {
      if (selected) {
        mat.emissive = new THREE.Color(colors.glow)
        mat.emissiveIntensity = 1.2
      } else {
        mat.emissive = new THREE.Color(colors.glow)
        const isKey = entry.node.is_key_part || entry.node.is_critical
        const isRoot = effectiveNodeType(entry.node) === 'root'
        mat.emissiveIntensity = isKey ? 0.85 : (isRoot ? 0.7 : 0.45)
      }
    }
  }
  if (entry.shellMesh) {
    const mat = entry.shellMesh.material as THREE.MeshStandardMaterial
    mat.opacity = selected ? 0.45 : 0.22
  }
  const targetScale = selected ? 1.14 : 1.0
  entry.group.scale.setScalar(targetScale)
  if (entry.glowRings) {
    entry.glowRings.forEach((ring, i) => {
      const m = ring.material as THREE.MeshBasicMaterial
      const isRoot = isRootType(entry)
      const baseOp = i === 0 ? (isRoot ? 0.12 : 0.06) : (isRoot ? 0.3 : 0.28)
      m.opacity = selected ? Math.min(baseOp * 3, 0.55) : baseOp
    })
  }
}

function isRootType(entry: MeshEntry): boolean {
  return effectiveNodeType(entry.node) === 'root'
}

export function setMeshHover(entry: MeshEntry, hovered: boolean) {
  const colors = getNodeColors(entry.node)
  if (entry.outlineMesh && !entry.outlineMesh.visible) {
    const mat = entry.outlineMesh.material as THREE.MeshBasicMaterial
    mat.color.setHex(hovered ? colors.accent : 0xffffff)
    mat.opacity = hovered ? 0.35 : 0.0
    entry.outlineMesh.visible = hovered
  }
  if (entry.coreMesh) {
    const mat = entry.coreMesh.material
    if (mat instanceof THREE.MeshStandardMaterial || mat instanceof THREE.MeshPhysicalMaterial) {
      const isKey = entry.node.is_key_part || entry.node.is_critical
      const isRoot = effectiveNodeType(entry.node) === 'root'
      const baseIntensity = isKey ? 0.85 : (isRoot ? 0.7 : 0.45)
      mat.emissiveIntensity = hovered ? baseIntensity * 1.5 : baseIntensity
    }
  }
  if (entry.shellMesh) {
    const mat = entry.shellMesh.material as THREE.MeshStandardMaterial
    mat.opacity = hovered ? 0.35 : 0.22
  }
}

export function setMeshHighlightColor(entry: MeshEntry, color: number, intensity: number = 0.5) {
  if (entry.coreMesh) {
    const mat = entry.coreMesh.material
    if (mat instanceof THREE.MeshStandardMaterial || mat instanceof THREE.MeshPhysicalMaterial) {
      mat.emissive = new THREE.Color(color)
      mat.emissiveIntensity = intensity
    }
  }
}

export function clearModelCache() {
  modelCache.clear()
}

export function disposeMeshEntry(entry: MeshEntry) {
  if (entry.labelSprite) {
    const mat = entry.labelSprite.material as THREE.SpriteMaterial
    mat.map?.dispose()
    mat.dispose()
  }
  entry.group.traverse(child => {
    if (child instanceof THREE.Mesh) {
      child.geometry?.dispose()
      const m = child.material
      if (Array.isArray(m)) m.forEach(mm => mm.dispose())
      else if (m) m.dispose()
    } else if (child instanceof THREE.Line || child instanceof THREE.LineSegments) {
      child.geometry?.dispose()
      const m = child.material as THREE.Material | THREE.Material[]
      if (Array.isArray(m)) m.forEach(mm => mm.dispose())
      else if (m) m.dispose()
    }
  })
}

export interface TreeLayoutNode {
  node: BOMItemTreeNode
  position: THREE.Vector3
  parentId: string | null
  depth: number
}

export function calculateTreeLayout(root: BOMItemTreeNode): TreeLayoutNode[] {
  const result: TreeLayoutNode[] = []

  // Y轴层级间距拉大：层级感更强，纵向"层"更分明
  const levelHeight = 18.0

  function countLeaves(node: BOMItemTreeNode): number {
    if (!node.children?.length) return 1
    return node.children.reduce((sum, c) => sum + countLeaves(c), 0)
  }

  function getMaxDepth(node: BOMItemTreeNode, currentDepth: number = 0): number {
    if (!node.children?.length) return currentDepth
    return Math.max(...node.children.map(c => getMaxDepth(c, currentDepth + 1)))
  }

  function layout(
    node: BOMItemTreeNode,
    pos: THREE.Vector3,
    depth: number,
    parentId: string | null,
    parentAngle: number,
    angularSpread: number
  ) {
    result.push({ node, position: pos.clone(), parentId, depth })
    if (!node.children?.length) return

    const childCount = node.children.length
    const cy = pos.y - levelHeight

    // 根节点的子节点圆形全展开；深层节点限制角宽
    if (depth === 0) {
      const totalLeaves = countLeaves(node)
      const rootRingRadius = 11.0 + Math.min(totalLeaves * 0.4, 10.0)
      node.children.forEach((child, i) => {
        const angle = (i / childCount) * Math.PI * 2 + Math.sin(child.id.charCodeAt(0) * 0.7) * 0.18
        const cx = pos.x + Math.cos(angle) * rootRingRadius
        const cz = pos.z + Math.sin(angle) * rootRingRadius
        const cp = new THREE.Vector3(cx, cy, cz)
        layout(child, cp, depth + 1, node.id, angle, Math.PI * 1.4)
      })
      return
    }

    if (childCount === 1) {
      const child = node.children[0]
      const leafCount = countLeaves(child)
      const spread = Math.min(1.6 + leafCount * 0.3, 3.5)
      const offset = spread * (Math.sin(child.id.charCodeAt(0) * 0.7) * 0.5)
      const cp = new THREE.Vector3(
        pos.x + Math.cos(parentAngle) * offset,
        cy,
        pos.z + Math.sin(parentAngle) * offset
      )
      const childSpread = Math.min(angularSpread * 0.8, Math.PI * 1.3)
      layout(child, cp, depth + 1, node.id, parentAngle, childSpread)
      return
    }

    const totalLeaves = countLeaves(node)
    // 同层圆环半径：紧凑、避免外圈爆开
    const baseRadius = 3.2 + depth * 1.4 + Math.min(totalLeaves * 0.18, 3.0)
    const startAngle = parentAngle - angularSpread / 2

    let cumulativeLeaves = 0
    node.children.forEach((child, i) => {
      const leafCount = countLeaves(child)
      const weight = childCount > 1
        ? (cumulativeLeaves + leafCount / 2) / Math.max(totalLeaves - 1, 1)
        : 0.5
      cumulativeLeaves += leafCount

      const wobble = Math.sin(child.id.charCodeAt(0) * 1.3 + depth * 2.1) * 0.08
      const finalAngle = startAngle + angularSpread * weight + wobble

      const radius = baseRadius * (1 + Math.sin(i * 2.3 + depth) * 0.1)
      const cx = pos.x + Math.cos(finalAngle) * radius
      const cz = pos.z + Math.sin(finalAngle) * radius

      const childSpread = Math.min(
        angularSpread * (0.55 + leafCount / Math.max(totalLeaves, 1) * 0.5),
        Math.PI * 1.2
      )
      const cp = new THREE.Vector3(cx, cy, cz)
      layout(child, cp, depth + 1, node.id, finalAngle, childSpread)
    })
  }

  const maxDepth = getMaxDepth(root)
  const rootY = maxDepth * levelHeight * 0.5 + 10
  layout(root, new THREE.Vector3(0, rootY, 0), 0, null, Math.PI / 2, Math.PI * 2.0)

  // 整体居中，底部留出 padding
  const box = new THREE.Box3()
  result.forEach(n => box.expandByPoint(n.position))
  const center = box.getCenter(new THREE.Vector3())
  const padding = 10
  result.forEach(n => {
    n.position.x -= center.x
    n.position.z -= center.z
    n.position.y -= box.min.y - padding
  })

  return result
}

// 层级颜色（与节点层级配色一致）
export const LEVEL_COLOR_MAP: Record<number, number> = {
  0: 0x06d6ff, // 亮电青（根）
  1: 0xb46bff, // 鲜紫晶（子系统）
  2: 0x34f5c5, // 薄荷荧光绿（组件）
  3: 0xff5ca8, // 桃粉霓虹（零件）
  4: 0xffd23f, // 暖阳光黄（辅材包）
}

// 层级平台：简洁的工业风圆环标识层级
export function createLevelPlatform(depth: number, radius: number, dark: boolean): THREE.Group {
  const group = new THREE.Group()
  group.userData.isLevelPlatform = true

  const color = LEVEL_COLOR_MAP[depth] ?? 0x6b7cff

  const ringGeo = new THREE.RingGeometry(radius * 0.85, radius, 64)
  const ringMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.35 : 0.45,
    side: THREE.DoubleSide,
    depthWrite: false,
  })
  const ring = new THREE.Mesh(ringGeo, ringMat)
  ring.rotation.x = -Math.PI / 2
  group.add(ring)

  const diskGeo = new THREE.CircleGeometry(radius * 0.85, 48)
  const diskMat = new THREE.MeshBasicMaterial({
    color,
    transparent: true,
    opacity: dark ? 0.06 : 0.08,
    side: THREE.DoubleSide,
    depthWrite: false,
  })
  const disk = new THREE.Mesh(diskGeo, diskMat)
  disk.rotation.x = -Math.PI / 2
  disk.position.y = -0.03
  group.add(disk)

  return group
}

// 层级徽章：在节点旁显示 "L0"、"L1" 等深度标记
export function createLevelBadge(depth: number, color: number, dark: boolean): THREE.Sprite {
  const canvas = document.createElement('canvas')
  const ctx = canvas.getContext('2d')!
  const dpr = 2
  const fontSize = Math.round(28 * dpr)
  const padding = Math.round(10 * dpr)

  const text = `L${depth}`
  ctx.font = `800 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`
  const metrics = ctx.measureText(text)
  const textWidth = metrics.width
  const bgH = fontSize + padding * 2
  const bgW = textWidth + padding * 2

  canvas.width = bgW + Math.round(8 * dpr)
  canvas.height = bgH + Math.round(8 * dpr)

  ctx.font = `800 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`

  const r1 = ((color >> 16) & 255), g1 = ((color >> 8) & 255), b1 = (color & 255)
  const cx = canvas.width / 2

  // 背景圆角矩形
  const grad = ctx.createLinearGradient(0, 0, 0, bgH)
  grad.addColorStop(0, dark ? `rgba(15, 23, 42, 0.95)` : `rgba(255, 255, 255, 0.95)`)
  grad.addColorStop(1, dark ? `rgba(30, 41, 59, 0.92)` : `rgba(248, 250, 252, 0.92)`)

  const r = Math.round(10 * dpr)
  const x = (canvas.width - bgW) / 2, y = 0, w = bgW, h = bgH
  ctx.fillStyle = grad
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
  ctx.fill()

  // 彩色边
  ctx.strokeStyle = `rgba(${r1},${g1},${b1},1)`
  ctx.lineWidth = Math.round(3 * dpr)
  ctx.stroke()

  // 文字
  ctx.fillStyle = `rgb(${r1},${g1},${b1})`
  ctx.textBaseline = 'middle'
  ctx.textAlign = 'center'
  ctx.fillText(text, cx, y + h / 2 + 1)

  const texture = new THREE.CanvasTexture(canvas)
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  const material = new THREE.SpriteMaterial({
    map: texture,
    depthTest: false,
    depthWrite: false,
    transparent: true,
  })
  const sprite = new THREE.Sprite(material)
  const scale = 0.018
  sprite.scale.set(canvas.width * scale, canvas.height * scale, 1)
  sprite.renderOrder = 999
  return sprite
}

// 层级标签：在画布左侧显示"第 N 层"提示
export function createLevelLabel(text: string, color: number, dark: boolean): THREE.Sprite {
  const canvas = document.createElement('canvas')
  const ctx = canvas.getContext('2d')!
  const dpr = 2
  const fontSize = Math.round(32 * dpr)
  const padding = Math.round(14 * dpr)

  ctx.font = `700 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`
  const metrics = ctx.measureText(text)
  const textWidth = metrics.width
  const bgH = fontSize + padding * 2
  const bgW = textWidth + padding * 2

  canvas.width = bgW + Math.round(8 * dpr)
  canvas.height = bgH + Math.round(8 * dpr)

  ctx.font = `700 ${fontSize}px -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`

  const r1 = ((color >> 16) & 255), g1 = ((color >> 8) & 255), b1 = (color & 255)
  const cx = canvas.width / 2

  // 背景：深色玻璃感
  const grad = ctx.createLinearGradient(0, 0, 0, bgH)
  grad.addColorStop(0, dark ? `rgba(15, 23, 42, 0.92)` : `rgba(255, 255, 255, 0.92)`)
  grad.addColorStop(1, dark ? `rgba(30, 41, 59, 0.88)` : `rgba(248, 250, 252, 0.88)`)

  const r = Math.round(10 * dpr)
  const x = (canvas.width - bgW) / 2, y = 0, w = bgW, h = bgH
  ctx.fillStyle = grad
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
  ctx.fill()

  // 彩色边
  ctx.strokeStyle = `rgba(${r1},${g1},${b1},0.9)`
  ctx.lineWidth = Math.round(2.5 * dpr)
  ctx.stroke()

  // 文字
  ctx.fillStyle = `rgb(${r1},${g1},${b1})`
  ctx.textBaseline = 'middle'
  ctx.textAlign = 'center'
  ctx.fillText(text, cx, y + h / 2 + 1)

  const texture = new THREE.CanvasTexture(canvas)
  texture.minFilter = THREE.LinearFilter
  texture.magFilter = THREE.LinearFilter
  const material = new THREE.SpriteMaterial({
    map: texture,
    depthTest: false,
    depthWrite: false,
    transparent: true,
  })
  const sprite = new THREE.Sprite(material)
  const scale = 0.012
  sprite.scale.set(canvas.width * scale, canvas.height * scale, 1)
  sprite.renderOrder = 998
  return sprite
}

// 层级深度尺：在画布侧面显示一根垂直的"深度标尺"
export function createDepthRuler(maxDepth: number, yStep: number, dark: boolean): THREE.Group {
  const group = new THREE.Group()
  group.userData.isDepthRuler = true

  const levelColorMap: Record<number, number> = {
    0: 0x06d6ff,
    1: 0xb46bff,
    2: 0x34f5c5,
    3: 0xff5ca8,
    4: 0xffd23f,
  }

  const x = -38
  for (let d = 0; d <= maxDepth; d++) {
    const y = d * yStep
    const color = levelColorMap[d] ?? 0x6b7cff

    // 标尺刻度线（小竖线）
    const tickGeo = new THREE.CylinderGeometry(0.08, 0.08, 1.2, 8)
    const tickMat = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: dark ? 0.8 : 0.9,
      depthWrite: false,
    })
    const tick = new THREE.Mesh(tickGeo, tickMat)
    tick.position.set(x, y, 0)
    group.add(tick)

    const nodeGeo = new THREE.RingGeometry(0.25, 0.38, 24)
    const nodeMat = new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: dark ? 0.75 : 0.85,
      side: THREE.DoubleSide,
      depthWrite: false,
    })
    const nodeRing = new THREE.Mesh(nodeGeo, nodeMat)
    nodeRing.position.set(x - 1.2, y, 0)
    nodeRing.rotation.y = Math.PI / 2
    group.add(nodeRing)
  }

  // 标尺主线（贯穿）
  if (maxDepth > 0) {
    const lineGeo = new THREE.CylinderGeometry(0.04, 0.04, maxDepth * yStep, 8)
    const lineMat = new THREE.MeshBasicMaterial({
      color: 0x64748b,
      transparent: true,
      opacity: dark ? 0.4 : 0.5,
      depthWrite: false,
    })
    const line = new THREE.Mesh(lineGeo, lineMat)
    line.position.set(x, (maxDepth * yStep) / 2, 0)
    group.add(line)
  }

  return group
}

export interface ExplodeLayoutNode extends TreeLayoutNode {
  explodePos: THREE.Vector3
  basePos: THREE.Vector3
}

export function calculateExplodeLayout(root: BOMItemTreeNode, factor: number = 1): TreeLayoutNode[] {
  const treeLayout = calculateTreeLayout(root)
  const nodeMap = new Map<string, TreeLayoutNode>()
  treeLayout.forEach(n => nodeMap.set(n.node.id, n))

  return treeLayout.map(n => {
    let pos = n.position.clone()

    if (n.parentId) {
      const parent = nodeMap.get(n.parentId)
      if (parent) {
        const fromParent = n.position.clone().sub(parent.position)
        const dist = fromParent.length()
        if (dist > 0.01) {
          const dir = fromParent.clone().normalize()
          const explodeOffset = (1.5 + n.depth * 0.8) * factor
          pos = parent.position.clone().add(dir.multiplyScalar(dist + explodeOffset))
          pos.y += (n.depth * 0.6) * factor
        }
      }
    } else {
      pos.y += 0.5 * factor
    }

    return {
      node: n.node,
      position: pos,
      parentId: n.parentId,
      depth: n.depth,
    }
  })
}

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, shallowRef, h, computed, nextTick } from 'vue'
import {
  NButton, NTag, NSpace, NIcon, NSlider, NSpin,
  NInputNumber, NInput, NColorPicker,
  NCard, NGrid, NGi, NDivider, NUpload,
  NModal, NForm, NFormItem, NSelect,
  NScrollbar, NAlert, NText,
  useMessage, useDialog
} from 'naive-ui'
import ViewState from '../components/ViewState.vue'
import { useBomStudioStore } from '@/stores/bomStudio'
import { useBomItemModelStore } from '@/stores/bomItemModel'
import { modelAssetsAPI, type ModelAsset, type ModelFile, type BomItemModelBinding } from '@/api/model-assets'
import * as THREE from 'three'
import { useThreeEngine } from '../three/useThreeEngine'
import { useTransformControls, type TransformMode } from '../three/useTransformControls'
import { useWebXR } from '../three/useWebXR'
import {
  createNodeMesh, createConnectionLine, calculateTreeLayout,
  calculateExplodeLayout, setMeshSelected, setMeshHover,
  disposeMeshEntry, type MeshEntry
} from '../three/BomMeshFactory'
import { disposeAllBlobUrls } from '../three/FormatConverters'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'
import { bomScopeAPI } from '@/api/bom-scope'

const store = useBomStudioStore()
const bimStore = useBomItemModelStore()
const message = useMessage()
const dialog = useDialog()

const loading = ref(false)
const error = ref('')
const graphRendered = ref(false)
const hoverInfo = ref('')
const explodeFactor = ref(0)
const isAnimating = ref(false)
const showGrid = ref(true)
const showLabels = ref(true)
const showConnections = ref(true)
const wireframeMode = ref(false)
const selectedMeshEntry = shallowRef<MeshEntry | null>(null)
const sceneStats = ref({ meshes: 0, vertices: 0, triangles: 0, fps: 0 })
const customPropColor = ref('#6366f1')
const showShortcutsHelp = ref(false)
let initAttempts = 0
let initRetryTimer: ReturnType<typeof setTimeout> | null = null
let fpsFrames = 0
let fpsLastTime = performance.now()

const containerRef = ref<HTMLDivElement | null>(null)
const {
  scene, camera, renderer, controls,
  init: initEngine, dispose: disposeEngine,
  zoomToFit, focusOnObject, screenToWorld,
  addRenderHook, setGridVisible, setTheme,
  clearScene, getDomElement, isInitialized
} = useThreeEngine(containerRef)

const transformCtrls = useTransformControls(
  camera,
  () => getDomElement(),
  controls
)

// 监听 3D 编辑器的变换变化，自动同步到 bom_item_models（仅针对已绑定模型的物料）
let transformSyncTimer: ReturnType<typeof setTimeout> | null = null
watch(transformCtrls.hasChanges, (changed) => {
  if (!changed) return
  const obj = transformCtrls.selectedObject.value
  if (!obj) return
  const nodeId = obj.userData?.bomItemId
  if (!nodeId) return
  // 仅当该物料存在模型绑定时才回写
  const binding = localBindingCache.get(nodeId)
  if (!binding || !binding.is_active) return
  if (transformSyncTimer) clearTimeout(transformSyncTimer)
  // 防抖 800ms：用户停止拖拽后再写库，避免拖拽过程中频繁请求
  transformSyncTimer = setTimeout(() => {
    void commitTransformToBinding(nodeId, obj)
  }, 800)
})

async function commitTransformToBinding(nodeId: string, obj: THREE.Object3D) {
  const pwd = window.prompt('检测到该物料已绑定 3D 模型，是否将当前变换写回 bom_item_models？\n（需要二次密码）') || ''
  if (!pwd) return
  try {
    const position: [number, number, number] = [obj.position.x, obj.position.y, obj.position.z]
    const rotation: [number, number, number] = [obj.rotation.x, obj.rotation.y, obj.rotation.z]
    const scale: [number, number, number] = [obj.scale.x, obj.scale.y, obj.scale.z]
    await bimStore.updateTransform(nodeId, position, rotation, scale, pwd)
    // 同步本地缓存
    const binding = localBindingCache.get(nodeId)
    if (binding) {
      localBindingCache.set(nodeId, { ...binding, position, rotation, scale })
    }
    message.success('变换已写入数据库')
  } catch (e: any) {
    message.error(e?.message || '写回失败')
  }
}

const xr = useWebXR(renderer, scene, camera)

let meshEntries: MeshEntry[] = []
const entryMap = new Map<string, MeshEntry>()
let connectionLines: { line: THREE.Line; fromEntry: MeshEntry; toEntry: MeshEntry }[] = []
let basePositions = new Map<string, THREE.Vector3>()
let explodePositions = new Map<string, THREE.Vector3>()
let parentMap = new Map<string, string | null>()
let depthMap = new Map<string, number>()
let removeRenderHook: (() => void) | null = null
let vrButtonContainer: HTMLDivElement | null = null

const IconCube = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }),
  h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])
const IconMove = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '5 9 2 12 5 15' }),
  h('polyline', { points: '9 5 12 2 15 5' }),
  h('polyline', { points: '15 19 12 22 9 19' }),
  h('polyline', { points: '19 9 22 12 19 15' }),
  h('line', { x1: '2', y1: '12', x2: '22', y2: '12' }),
  h('line', { x1: '12', y1: '2', x2: '12', y2: '22' }),
])
const IconRotate = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.12-9.36L23 10' }),
])
const IconScale = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '15 3 21 3 21 9' }),
  h('polyline', { points: '9 21 3 21 3 15' }),
  h('line', { x1: '21', y1: '3', x2: '14', y2: '10' }),
  h('line', { x1: '3', y1: '21', x2: '10', y2: '14' }),
])
const IconZoomIn = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }), h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
  h('line', { x1: '11', y1: '8', x2: '11', y2: '14' }), h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])
const IconZoomOut = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }), h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }),
  h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])
const IconReset = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }), h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])
const IconFit = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M15 3h6v6' }), h('path', { d: 'M9 21H3v-6' }),
  h('path', { d: 'M21 3l-7 7' }), h('path', { d: 'M3 21l7-7' }),
])
const IconPlay = () => h('svg', { viewBox: '0 0 24 24', fill: 'currentColor', stroke: 'none' }, [h('polygon', { points: '5 3 19 12 5 21 5 3' })])
const IconPause = () => h('svg', { viewBox: '0 0 24 24', fill: 'currentColor', stroke: 'none' }, [
  h('rect', { x: '6', y: '4', width: '4', height: '16' }), h('rect', { x: '14', y: '4', width: '4', height: '16' }),
])
const IconGrid = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '3', y: '3', width: '18', height: '18', rx: '2' }),
  h('path', { d: 'M3 9h18M3 15h18M9 3v18M15 3v18' }),
])
const IconLayers = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polygon', { points: '12 2 22 8.5 22 15.5 12 22 2 15.5 2 8.5 12 2' }),
  h('line', { x1: '12', y1: '22', x2: '12', y2: '15.5' }),
  h('polyline', { points: '22 8.5 12 15.5 2 8.5' }),
  h('polyline', { points: '2 15.5 12 8.5 22 15.5' }),
])
const IconTrash = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '3 6 5 6 21 6' }),
  h('path', { d: 'M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2' }),
])
const IconAddCube = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('line', { x1: '12', y1: '22', x2: '12', y2: '12' }),
  h('line', { x1: '12', y1: '12', x2: '12.01', y2: '12' }),
  h('line', { x1: '17', y1: '7', x2: '17', y2: '11' }),
  h('line', { x1: '15', y1: '9', x2: '19', y2: '9' }),
])
const IconSave = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z' }),
  h('polyline', { points: '17 21 17 13 7 13 7 21' }),
  h('polyline', { points: '7 3 7 8 15 8' }),
])
const IconCloud = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M18 10h-1.26A8 8 0 1 0 9 20h9a5 5 0 0 0 0-10z' }),
])
const IconUndo = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }),
  h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])
const IconRedo = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.12-9.36L23 10' }),
])
const IconCopy = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('rect', { x: '9', y: '9', width: '13', height: '13', rx: '2', ry: '2' }),
  h('path', { d: 'M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1' }),
])
const IconWorld = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '10' }),
  h('line', { x1: '2', y1: '12', x2: '22', y2: '12' }),
  h('path', { d: 'M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z' }),
])
const IconLocal = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M3 3l7.07 16.97 2.51-7.39 7.39-2.51L3 3z' }),
  h('path', { d: 'M13 13l6 6' }),
])
const IconMagnet = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'm6 15-4-4 6.75-6.77a7.79 7.79 0 0 1 11 11L13 22l-4-4 6.39-6.36a2.83 2.83 0 0 0-4-4L6 15Z' }),
  h('line', { x1: '2', y1: '16', x2: '6', y2: '20' }),
  h('line', { x1: '18', y1: '16', x2: '22', y2: '20' }),
])
const IconHelp = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '10' }),
  h('path', { d: 'M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3' }),
  h('line', { x1: '12', y1: '17', x2: '12.01', y2: '17' }),
])

function isDarkTheme(): boolean {
  return document.documentElement.getAttribute('data-theme') !== 'light'
}

function formatLastSaved(ts: number): string {
  if (!ts) return ''
  const diff = Date.now() - ts
  if (diff < 60_000) return '刚刚'
  if (diff < 3600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff < 86400_000) return `${Math.floor(diff / 3600_000)} 小时前`
  const d = new Date(ts)
  return `${d.getMonth() + 1}-${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
}

useAutoRefreshBomData('model-editor3d-view', () => {
  if (store.bomItemTree && store.viewMode === 'model-editor') {
    load3DView()
  }
})

function ensureSandboxMode(): boolean {
  if (!store.sandboxSessionId) {
    message.warning('请先在工具栏进入沙箱编辑模式，所有修改必须在沙箱中进行并经二级密码验证后方可写回主数据')
    if (store.currentBomId) {
      store.enterSandbox(store.currentBomId, store.scope)
    }
    return false
  }
  return true
}

function disposeAllMeshes() {
  meshEntries.forEach(e => disposeMeshEntry(e))
  meshEntries = []
  entryMap.clear()
  connectionLines.forEach(({ line }) => {
    line.geometry.dispose()
    const mat = line.material as THREE.Material | THREE.Material[]
    if (Array.isArray(mat)) mat.forEach(m => m.dispose())
    else mat.dispose()
  })
  connectionLines = []
  basePositions.clear()
  explodePositions.clear()
  parentMap.clear()
  depthMap.clear()
}

function updateMeshPositions(factor: number) {
  meshEntries.forEach(entry => {
    const basePos = basePositions.get(entry.node.id)
    const explodePos = explodePositions.get(entry.node.id)
    if (basePos && explodePos) {
      entry.group.position.lerpVectors(basePos, explodePos, factor)
    }
  })
  updateConnectionLinePositions()
}

function updateConnectionLinePositions() {
  for (const { line, fromEntry, toEntry } of connectionLines) {
    const points = line.geometry.attributes.position
    const fP = fromEntry.group.position
    const tP = toEntry.group.position
    points.setXYZ(0, fP.x, fP.y + 0.2, fP.z)
    points.setXYZ(1, tP.x, tP.y + 0.2, tP.z)
    points.needsUpdate = true
  }
}

function updateConnectionLines() {
  connectionLines.forEach(({ line }) => {
    scene.value?.remove(line)
    line.geometry.dispose()
    const mat = line.material as THREE.Material | THREE.Material[]
    if (Array.isArray(mat)) mat.forEach(m => m.dispose())
    else mat.dispose()
  })
  connectionLines = []
  if (!showConnections.value) return
  const dark = isDarkTheme()
  for (const entry of meshEntries) {
    const parentId = parentMap.get(entry.node.id)
    if (parentId) {
      const parentEntry = entryMap.get(parentId)
      if (parentEntry) {
        const line = createConnectionLine(
          parentEntry.group.position.clone().add(new THREE.Vector3(0, 0.2, 0)),
          entry.group.position.clone().add(new THREE.Vector3(0, 0.2, 0)),
          dark,
          true,
          0.35
        )
        scene.value?.add(line)
        connectionLines.push({ line, fromEntry: parentEntry, toEntry: entry })
      }
    }
  }
}

function zoomToFitAll() {
  const objects = meshEntries.map(e => e.group)
  if (objects.length > 0) {
    zoomToFit(objects, { padding: 1.8 })
  }
}

function zoomIn() {
  const cam = camera.value
  const ctrls = controls.value
  if (!cam || !ctrls) return
  const dir = ctrls.target.clone().sub(cam.position).normalize()
  cam.position.add(dir.multiplyScalar(2))
  ctrls.update()
}

function zoomOut() {
  const cam = camera.value
  const ctrls = controls.value
  if (!cam || !ctrls) return
  const dir = cam.position.clone().sub(ctrls.target).normalize()
  cam.position.add(dir.multiplyScalar(2))
  ctrls.update()
}

function animateToFactor(targetFactor: number) {
  isAnimating.value = true
  const startFactor = explodeFactor.value
  const duration = 1000
  const startTime = performance.now()
  const easeCubicInOut = (t: number): number => t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2
  const animate = (currentTime: number) => {
    const elapsed = currentTime - startTime
    const progress = Math.min(elapsed / duration, 1)
    const eased = easeCubicInOut(progress)
    explodeFactor.value = startFactor + (targetFactor - startFactor) * eased
    updateMeshPositions(explodeFactor.value)
    if (progress < 1) {
      requestAnimationFrame(animate)
    } else {
      explodeFactor.value = targetFactor
      updateMeshPositions(targetFactor)
      isAnimating.value = false
      nextTick(() => zoomToFitAll())
    }
  }
  requestAnimationFrame(animate)
}

function toggleAssembleExplode() {
  if (isAnimating.value) return
  animateToFactor(explodeFactor.value < 0.5 ? 1 : 0)
}

function selectEntry(entry: MeshEntry | null) {
  meshEntries.forEach(e => setMeshSelected(e, e === entry))
  selectedMeshEntry.value = entry
  if (entry) {
    transformCtrls.selectAndAttach(entry.group)
    store.selectItem(entry.node.id)
  } else {
    transformCtrls.detach()
    store.selectedItemId = null
  }
}

function updateStats() {
  let vertices = 0, triangles = 0
  meshEntries.forEach(entry => {
    entry.group.traverse(child => {
      if (child instanceof THREE.Mesh && child.geometry) {
        const pos = child.geometry.attributes.position
        if (pos) vertices += pos.count
        if (child.geometry.index) triangles += child.geometry.index.count / 3
        else if (pos) triangles += pos.count / 3
      }
    })
  })
  sceneStats.value = {
    meshes: meshEntries.length,
    vertices: Math.round(vertices),
    triangles: Math.round(triangles),
    fps: sceneStats.value.fps
  }
}

// =============================================================================
// v4.7: 模型库集成（Phase 4）— 从 bom_item_models 加载真实模型替换占位几何
// =============================================================================

/**
 * 加载当前 BOM 树所有 bom_item 关联的模型资产
 * 并将 (bomItemId, assetId) 索引到 localAssetCache 以便快速查询
 */
const localAssetCache = new Map<string, ModelAsset>()  // model_asset_id -> ModelAsset
const localFileFormatCache = new Map<string, string>() // model_asset_id -> format
const localBindingCache = new Map<string, BomItemModelBinding>() // bom_item_id -> binding
let bindingsLoading = false

async function loadAllBindingsForCurrentBOM() {
  const bomId = store.currentBomId
  if (!bomId) {
    localBindingCache.clear()
    return
  }
  if (bindingsLoading) return
  bindingsLoading = true
  try {
    const list = await bimStore.fetchAllBindings(bomId)
    localBindingCache.clear()
    list.forEach(b => localBindingCache.set(b.bom_item_id, b))
    // 收集所有引用的 model_asset_id，批量获取 asset 详情
    const assetIds = Array.from(new Set(list.map(b => b.model_asset_id)))
    await Promise.all(assetIds.map(async (id) => {
      if (localAssetCache.has(id)) return
      try {
        const detail: any = await modelAssetsAPI.get(id)
        if (detail?.asset) {
          localAssetCache.set(id, detail.asset)
          const files: ModelFile[] = detail.files || []
          const activeFile = files.find(f => f.version === detail.asset.current_version) || files[files.length - 1]
          if (activeFile) localFileFormatCache.set(id, activeFile.format)
        }
      } catch (e) {
        console.warn('[ModelEditor3D] 加载模型资产详情失败:', id, e)
      }
    }))
  } finally {
    bindingsLoading = false
  }
}

/**
 * 构建节点的 modelUrl/modelFormat/bindingTransform 选项
 * 若该 bom_item 绑定了模型资产，则返回对应 URL 和绑定变换
 */
function buildModelOptionsForNode(node: { id: string; node_type?: string; is_virtual?: boolean; is_auxiliary?: boolean }) {
  const binding = localBindingCache.get(node.id)
  if (!binding || !binding.is_active) return {}
  const asset = localAssetCache.get(binding.model_asset_id)
  if (!asset) return {}
  const format = localFileFormatCache.get(binding.model_asset_id) || 'glb'
  return {
    modelUrl: modelAssetsAPI.fileUrl(binding.model_asset_id, binding.version),
    modelFormat: format,
    colorOverride: binding.color_override,
    bindingTransform: {
      position: binding.position,
      rotation: binding.rotation,
      scale: binding.scale,
    },
  }
}

// 记录模型加载失败次数（用于错误提示）
let modelLoadFailures = 0
let modelLoadSuccesses = 0

function buildSceneFromBOM() {
  if (!store.bomItemTree || !scene.value) return
  disposeAllMeshes()
  clearScene()

  modelLoadFailures = 0
  modelLoadSuccesses = 0

  const dark = isDarkTheme()
  const layoutNodes = calculateTreeLayout(store.bomItemTree)

  layoutNodes.forEach(n => {
    basePositions.set(n.node.id, n.position.clone())
    parentMap.set(n.node.id, n.parentId)
    depthMap.set(n.node.id, n.depth)
  })
  const explodeLayout = calculateExplodeLayout(store.bomItemTree, 1)
  explodeLayout.forEach(n => explodePositions.set(n.node.id, n.position.clone()))

  for (const nodeData of layoutNodes) {
    const modelOpts = buildModelOptionsForNode(nodeData.node as any)
    const hasBinding = !!modelOpts.modelUrl
    const entry = createNodeMesh(nodeData.node, {
      dark,
      showLabel: showLabels.value,
      ...modelOpts,
      onLoad: (e) => {
        if (e.isProcedural && hasBinding) {
          // 加载失败回退到占位
          modelLoadFailures++
        } else if (!e.isProcedural) {
          modelLoadSuccesses++
        }
      },
      onError: (e, err) => {
        modelLoadFailures++
        console.warn(`[ModelEditor3D] 模型加载失败 (物料: ${e.node.name || e.node.code}):`, err)
      },
    })
    entry.group.position.copy(nodeData.position)
    if (hasBinding) {
      entry.group.userData.hasModelBinding = true
    }
    scene.value.add(entry.group)
    meshEntries.push(entry)
    entryMap.set(entry.node.id, entry)
  }

  updateConnectionLines()
  updateMeshPositions(explodeFactor.value)
  updateStats()

  // 异步报告加载结果（全部完成后再提示）
  setTimeout(() => {
    if (modelLoadFailures > 0 && modelLoadSuccesses === 0) {
      message.warning(`${modelLoadFailures} 个 3D 模型加载失败，已退回占位几何`)
    } else if (modelLoadFailures > 0) {
      message.warning(`部分模型加载失败 (${modelLoadFailures}/${modelLoadFailures + modelLoadSuccesses})`)
    }
  }, 1500)
}

function handleClick(event: MouseEvent) {
  if (!isInitialized() || transformCtrls.isTransforming.value) return
  const result = screenToWorld(event)
  if (result.intersects.length > 0) {
    let hit = result.intersects[0].object
    while (hit && !hit.userData.isBomNode && hit.parent) hit = hit.parent
    if (hit && hit.userData.nodeId) {
      const entry = entryMap.get(hit.userData.nodeId)
      if (entry) {
        selectEntry(entry)
        focusOnObject(entry.group, { duration: 400 })
        return
      }
    }
  }
  selectEntry(null)
}

function handlePointerMove(event: PointerEvent) {
  if (!containerRef.value || !isInitialized()) return
  const result = screenToWorld(event)
  if (result.intersects.length > 0) {
    let hit = result.intersects[0].object
    while (hit && !hit.userData.isBomNode && hit.parent) hit = hit.parent
    if (hit && hit.userData.nodeId) {
      const entry = entryMap.get(hit.userData.nodeId)
      if (entry) {
        meshEntries.forEach(e => setMeshHover(e, e === entry))
        const node = entry.node
        const parts = [node.name || node.code]
        if (node.spec) parts.push(node.spec)
        parts.push(`×${node.quantity}${node.unit || ''}`)
        hoverInfo.value = parts.join(' · ')
        containerRef.value.style.cursor = 'pointer'
        return
      }
    }
  }
  meshEntries.forEach(e => setMeshHover(e, false))
  hoverInfo.value = ''
  if (containerRef.value) containerRef.value.style.cursor = ''
}

function setTransformMode(mode: TransformMode) {
  transformCtrls.setMode(mode)
}

function toggleTransformSpace() {
  transformCtrls.toggleSpace()
}

function toggleSnap() {
  transformCtrls.toggleSnap()
}

function undoTransform() {
  transformCtrls.undo()
  message.info('已撤销', { duration: 1200 })
}

function redoTransform() {
  transformCtrls.redo()
  message.info('已重做', { duration: 1200 })
}

function duplicateSelectedObject() {
  if (!selectedMeshEntry.value || !scene.value) return
  const origEntry = selectedMeshEntry.value
  const clone = transformCtrls.duplicateSelected(scene.value)
  if (clone) {
    let clonedMesh: THREE.Object3D | null = null
    clone.traverse((child) => {
      if (!clonedMesh && child instanceof THREE.Mesh && !child.userData._isOutline) {
        clonedMesh = child
      }
    })
    if (!clonedMesh) clonedMesh = clone
    const fakeNode: any = {
      id: clone.userData.nodeId || clone.uuid,
      node_type: 'custom',
      code: `COPY-${origEntry.node.code}`,
      name: `${origEntry.node.name || origEntry.node.code} (副本)`,
      spec: origEntry.node.spec || '',
      quantity: 1,
      unit: 'pcs',
      is_critical: false,
      is_key_part: false,
    }
    const newEntry: MeshEntry = {
      group: clone as THREE.Group,
      mesh: clonedMesh,
      node: fakeNode,
      outlineMesh: undefined,
      isProcedural: origEntry.isProcedural,
      loaded: true,
    }
    meshEntries.push(newEntry)
    entryMap.set(clone.userData.nodeId || clone.uuid, newEntry)
    basePositions.set(clone.userData.nodeId || clone.uuid, clone.position.clone())
    depthMap.set(clone.userData.nodeId || clone.uuid, depthMap.get(origEntry.node.id) ?? 0)
    updateConnectionLines()
    updateStats()
    selectEntry(newEntry)
    scheduleSaveToBackend(300)
    message.success('已复制选中对象')
  }
}

function resetSelectedTransform() {
  if (!selectedMeshEntry.value) return
  const basePos = basePositions.get(selectedMeshEntry.value.node.id)
  if (basePos) {
    selectedMeshEntry.value.group.position.copy(basePos)
    selectedMeshEntry.value.group.rotation.set(0, 0, 0)
    selectedMeshEntry.value.group.scale.setScalar(1)
  }
}

function toggleShortcutsHelp() {
  showShortcutsHelp.value = !showShortcutsHelp.value
}

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (showShortcutsHelp.value) {
      showShortcutsHelp.value = false
      return
    }
  }
  if (document.activeElement?.tagName === 'INPUT' || document.activeElement?.tagName === 'TEXTAREA') return
  const key = e.key.toLowerCase()
  if (!e.ctrlKey && !e.metaKey && !e.altKey) {
    if (key === 'h') { e.preventDefault(); toggleShortcutsHelp(); return }
    if (key === 'w') { e.preventDefault(); setTransformMode('translate'); return }
    if (key === 'e') { e.preventDefault(); setTransformMode('rotate'); return }
    if (key === 'r') { e.preventDefault(); setTransformMode('scale'); return }
    if (key === 'g') { e.preventDefault(); toggleSnap(); return }
    if (key === 'x') { e.preventDefault(); toggleTransformSpace(); return }
    if (key === 'delete' || key === 'backspace') { e.preventDefault(); deleteSelected(); return }
  }
  if ((e.ctrlKey || e.metaKey) && !e.shiftKey && key === 'z') {
    e.preventDefault()
    undoTransform()
  }
  if ((e.ctrlKey || e.metaKey) && e.shiftKey && key === 'z') {
    e.preventDefault()
    redoTransform()
  }
  if ((e.ctrlKey || e.metaKey) && key === 'd') {
    e.preventDefault()
    duplicateSelectedObject()
  }
}

function deleteSelected() {
  if (!selectedMeshEntry.value) return
  dialog.warning({
    title: '确认删除',
    content: `确定要从3D场景中移除「${selectedMeshEntry.value.node.name || selectedMeshEntry.value.node.code}」吗？(不会删除BOM数据)`,
    positiveText: '移除',
    negativeText: '取消',
    onPositiveClick: () => {
      const entry = selectedMeshEntry.value
      if (entry) {
        scene.value?.remove(entry.group)
        disposeMeshEntry(entry)
        meshEntries = meshEntries.filter(e => e !== entry)
        entryMap.delete(entry.node.id)
        basePositions.delete(entry.node.id)
        depthMap.delete(entry.node.id)
        selectEntry(null)
        updateConnectionLines()
        updateStats()
        scheduleSaveToBackend(300)
        message.success('已从场景移除')
      }
    }
  })
}

// =============================================================================
// v4.7: 后端持久化 — 3D 编辑器场景状态保存到数据库
// =============================================================================

const savingToBackend = ref(false)
const lastSavedAt = ref<number | null>(null)
let saveDebounceTimer: ReturnType<typeof setTimeout> | null = null
const SUPPRESS_SAVE = { value: false }

interface PersistedSceneState {
  version: string
  bomId: string
  explodeFactor: number
  cameraPosition: [number, number, number] | null
  cameraTarget: [number, number, number] | null
  transforms: Array<{ nodeId: string; position: [number, number, number]; rotation: [number, number, number]; scale: [number, number, number] }>
  colors: Record<string, string>
  hiddenNodes: string[]
  customMeshes?: Array<{ id: string; code: string; name: string; spec: string; shape: string; color: string; size: number; position: [number, number, number]; rotation: [number, number, number]; scale: [number, number, number] }>
}

function snapshotSceneState(): PersistedSceneState {
  const states = transformCtrls.getAllTransformStates()
  const colors: Record<string, string> = {}
  meshEntries.forEach(entry => {
    const mesh = entry.mesh
    if (mesh instanceof THREE.Mesh) {
      const mat = mesh.material as THREE.MeshStandardMaterial
      if (mat.color) {
        colors[entry.node.id] = '#' + mat.color.getHexString()
      }
    }
  })
  const customMeshes: PersistedSceneState['customMeshes'] = []
  meshEntries.forEach(entry => {
    if (entry.group.userData?._isStandalone) {
      const c = entry.group.position
      const r = entry.group.rotation
      const s = entry.group.scale
      customMeshes!.push({
        id: entry.node.id,
        code: entry.node.code,
        name: entry.node.name,
        spec: entry.node.spec || '',
        shape: (entry.mesh as any)?.userData?.shape || 'box',
        color: (entry.mesh as any)?.material?.color ? '#' + (entry.mesh as any).material.color.getHexString() : '#6366f1',
        size: 1,
        position: [c.x, c.y, c.z],
        rotation: [r.x, r.y, r.z],
        scale: [s.x, s.y, s.z],
      })
    }
  })
  return {
    version: '1.0',
    bomId: store.currentBomId || '',
    explodeFactor: explodeFactor.value,
    cameraPosition: camera.value ? [camera.value.position.x, camera.value.position.y, camera.value.position.z] : null,
    cameraTarget: controls.value ? [controls.value.target.x, controls.value.target.y, controls.value.target.z] : null,
    transforms: states as any,
    colors,
    hiddenNodes: [],
    customMeshes,
  }
}

function applyPersistedState(state: PersistedSceneState) {
  if (!state) return
  SUPPRESS_SAVE.value = true
  try {
    if (state.customMeshes && state.customMeshes.length) {
      state.customMeshes.forEach(cm => {
        if (entryMap.has(cm.id)) return
        const meshObj = buildStandaloneMesh({ code: cm.code, name: cm.name, spec: cm.spec, shape: cm.shape, color: cm.color, size: cm.size } as any)
        ;(meshObj as any).userData = { isBomNode: true, nodeId: cm.id, _isStandalone: true, shape: cm.shape }
        const group = new THREE.Group()
        group.name = cm.name
        group.add(meshObj)
        group.userData = { isBomNode: true, nodeId: cm.id, _isStandalone: true }
        group.position.set(cm.position[0], cm.position[1], cm.position[2])
        group.rotation.set(cm.rotation[0], cm.rotation[1], cm.rotation[2])
        group.scale.set(cm.scale[0], cm.scale[1], cm.scale[2])
        scene.value?.add(group)
        const fakeNode: any = { id: cm.id, node_type: 'part', code: cm.code, name: cm.name, spec: cm.spec, quantity: 1, unit: 'pcs', is_critical: false, is_key_part: false }
        const entry: MeshEntry = { group, mesh: meshObj as any, node: fakeNode, outlineMesh: undefined, isProcedural: true, loaded: true }
        meshEntries.push(entry)
        entryMap.set(cm.id, entry)
        basePositions.set(cm.id, group.position.clone())
        depthMap.set(cm.id, 0)
      })
    }
    if (typeof state.explodeFactor === 'number') {
      explodeFactor.value = state.explodeFactor
      updateMeshPositions(state.explodeFactor)
    }
    if (state.cameraPosition && camera.value) {
      camera.value.position.set(state.cameraPosition[0], state.cameraPosition[1], state.cameraPosition[2])
    }
    if (state.cameraTarget && controls.value) {
      controls.value.target.set(state.cameraTarget[0], state.cameraTarget[1], state.cameraTarget[2])
    }
    if (controls.value) controls.value.update()
    if (state.transforms && Array.isArray(state.transforms)) {
      transformCtrls.restoreTransformStates(state.transforms)
      meshEntries.forEach(entry => {
        transformCtrls.applyStoredTransform(entry.node.id, entry.group)
      })
    }
    if (state.colors) {
      Object.entries(state.colors).forEach(([nodeId, hex]) => {
        const entry = entryMap.get(nodeId)
        if (entry) {
          entry.group.traverse(child => {
            if (child instanceof THREE.Mesh && !child.userData._isOutline) {
              const mat = child.material as THREE.MeshStandardMaterial
              if (mat && mat.color) mat.color.set(hex)
            }
          })
        }
      })
    }
  } finally {
    nextTick(() => { SUPPRESS_SAVE.value = false })
  }
}

async function saveSceneToBackend() {
  if (!store.currentBomId || SUPPRESS_SAVE.value) return
  if (!ensureSandboxMode()) return
  savingToBackend.value = true
  try {
    const state = snapshotSceneState()
    await bomScopeAPI.save3DEditorState(store.currentBomId, state)
    lastSavedAt.value = Date.now()
  } catch (e: any) {
    console.warn('[ModelEditor3D] 后端保存失败:', e?.message)
  } finally {
    savingToBackend.value = false
  }
}

function scheduleSaveToBackend(delay = 1200) {
  if (!store.sandboxSessionId) return
  if (saveDebounceTimer) clearTimeout(saveDebounceTimer)
  saveDebounceTimer = setTimeout(() => { saveSceneToBackend() }, delay)
}

async function loadSceneFromBackend() {
  if (!store.currentBomId) return
  try {
    const r: any = await bomScopeAPI.get3DEditorState(store.currentBomId)
    const data: any = r?.scene_state !== undefined ? r : (r?.data || null)
    if (data?.scene_state && typeof data.scene_state === 'object') {
      applyPersistedState(data.scene_state as PersistedSceneState)
      lastSavedAt.value = data.updated_at ? new Date(data.updated_at).getTime() : Date.now()
    }
  } catch (e: any) {
    console.warn('[ModelEditor3D] 后端加载失败:', e?.message)
  }
}

// =============================================================================
// v4.7: 新增网格（占位零件），仅保存到 3D 场景状态（不写 BOM）
// =============================================================================

const showAddMeshModal = ref(false)
const addMeshForm = ref({
  code: '',
  name: '',
  spec: '',
  shape: 'box',
  color: '#6366f1',
  size: 1.0,
})

const shapeOptions = [
  { label: '立方体 (Box)', value: 'box' },
  { label: '球体 (Sphere)', value: 'sphere' },
  { label: '圆柱 (Cylinder)', value: 'cylinder' },
  { label: '圆锥 (Cone)', value: 'cone' },
  { label: '圆环 (Torus)', value: 'torus' },
  { label: '八面体 (Octahedron)', value: 'octahedron' },
]

function openAddMeshDialog() {
  addMeshForm.value = {
    code: `M-${Date.now().toString(36).toUpperCase()}`,
    name: `新零件 ${meshEntries.length + 1}`,
    spec: '',
    shape: 'box',
    color: '#6366f1',
    size: 1.0,
  }
  showAddMeshModal.value = true
}

function buildStandaloneMesh(form: typeof addMeshForm.value): THREE.Object3D {
  const size = Math.max(0.2, Number(form.size) || 1)
  const color = new THREE.Color(form.color)
  const mat = new THREE.MeshStandardMaterial({ color, metalness: 0.3, roughness: 0.6 })
  let geom: THREE.BufferGeometry
  switch (form.shape) {
    case 'sphere': geom = new THREE.SphereGeometry(size * 0.6, 32, 32); break
    case 'cylinder': geom = new THREE.CylinderGeometry(size * 0.5, size * 0.5, size, 32); break
    case 'cone': geom = new THREE.ConeGeometry(size * 0.6, size, 32); break
    case 'torus': geom = new THREE.TorusGeometry(size * 0.5, size * 0.18, 16, 64); break
    case 'octahedron': geom = new THREE.OctahedronGeometry(size * 0.6); break
    case 'box':
    default: geom = new THREE.BoxGeometry(size, size, size); break
  }
  const mesh = new THREE.Mesh(geom, mat)
  mesh.castShadow = true
  mesh.receiveShadow = true
  return mesh
}

function confirmAddMesh() {
  if (!scene.value) return
  if (!addMeshForm.value.name?.trim()) {
    message.warning('请输入零件名称')
    return
  }
  const id = `custom_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
  const group = new THREE.Group()
  group.name = addMeshForm.value.name
  const meshObj = buildStandaloneMesh(addMeshForm.value)
  ;(meshObj as any).userData = { isBomNode: true, nodeId: id, _isStandalone: true, shape: addMeshForm.value.shape }
  group.add(meshObj)
  group.userData = { isBomNode: true, nodeId: id, _isStandalone: true }
  group.position.set(
    (Math.random() - 0.5) * 4,
    0.5,
    (Math.random() - 0.5) * 4
  )

  const fakeNode: any = {
    id,
    node_type: 'part',
    code: addMeshForm.value.code,
    name: addMeshForm.value.name,
    spec: addMeshForm.value.spec,
    quantity: 1,
    unit: 'pcs',
    is_critical: false,
    is_key_part: false,
  }
  const entry: MeshEntry = {
    group,
    mesh: meshObj as any,
    node: fakeNode,
    outlineMesh: undefined,
    isProcedural: true,
    loaded: true,
  }
  scene.value.add(group)
  meshEntries.push(entry)
  entryMap.set(id, entry)
  basePositions.set(id, group.position.clone())
  depthMap.set(id, 0)
  selectEntry(entry)
  updateStats()
  scheduleSaveToBackend(300)
  showAddMeshModal.value = false
  message.success(`已添加网格「${addMeshForm.value.name}」`)
}

function saveScene() {
  const states = transformCtrls.getAllTransformStates()
  const sceneData = {
    version: '1.0',
    timestamp: Date.now(),
    bomId: store.currentBomId,
    explodeFactor: explodeFactor.value,
    cameraPosition: camera.value ? [camera.value.position.x, camera.value.position.y, camera.value.position.z] : null,
    cameraTarget: controls.value ? [controls.value.target.x, controls.value.target.y, controls.value.target.z] : null,
    transforms: states,
    colors: {} as Record<string, string>,
  }
  meshEntries.forEach(entry => {
    const mesh = entry.mesh
    if (mesh instanceof THREE.Mesh) {
      const mat = mesh.material as THREE.MeshStandardMaterial
      if (mat.color) {
        sceneData.colors[entry.node.id] = '#' + mat.color.getHexString()
      }
    }
  })
  const json = JSON.stringify(sceneData, null, 2)
  const blob = new Blob([json], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `bom-scene-${store.currentBomNode?.bom.bom_no || 'export'}.json`
  a.click()
  URL.revokeObjectURL(url)
  message.success('场景已保存')
}

function loadSceneFromFile(file: File) {
  const reader = new FileReader()
  reader.onload = (e) => {
    try {
      const data = JSON.parse(e.target?.result as string)
      explodeFactor.value = data.explodeFactor ?? 0
      updateMeshPositions(explodeFactor.value)
      if (data.transforms) {
        transformCtrls.restoreTransformStates(data.transforms)
        meshEntries.forEach(entry => {
          transformCtrls.applyStoredTransform(entry.node.id, entry.group)
        })
      }
      message.success('场景已加载')
    } catch (err) {
      message.error('场景文件格式错误')
    }
  }
  reader.readAsText(file)
}

function toggleWireframe() {
  wireframeMode.value = !wireframeMode.value
  meshEntries.forEach(entry => {
    entry.group.traverse(child => {
      if (child instanceof THREE.Mesh) {
        const mat = child.material
        if (Array.isArray(mat)) mat.forEach(m => { (m as any).wireframe = wireframeMode.value })
        else if (mat) (mat as any).wireframe = wireframeMode.value
      }
    })
  })
}

function setSelectedPartColor(hex: string) {
  if (!selectedMeshEntry.value) return
  const entry = selectedMeshEntry.value
  entry.group.traverse(child => {
    if (child instanceof THREE.Mesh && !child.userData._isOutline) {
      const mat = child.material
      const color = new THREE.Color(hex)
      if (Array.isArray(mat)) mat.forEach(m => { if ((m as any).color) (m as any).color.copy(color) })
      else if (mat && (mat as any).color) (mat as any).color.copy(color)
    }
  })
  scheduleSaveToBackend(800)
}

async function initScene() {
  if (!containerRef.value) {
    if (initAttempts < 30) { initAttempts++; initRetryTimer = setTimeout(initScene, 120) }
    return
  }
  const w = containerRef.value.clientWidth
  const h = containerRef.value.clientHeight
  if (w < 20 || h < 20) {
    if (initAttempts < 30) { initAttempts++; initRetryTimer = setTimeout(initScene, 120) }
    return
  }
  initAttempts = 0
  if (initRetryTimer) { clearTimeout(initRetryTimer); initRetryTimer = null }

  try {
    const success = initEngine({
      cameraPosition: new THREE.Vector3(12, 10, 12),
      minDistance: 2, maxDistance: 100,
      gridSize: 50, gridDivisions: 100,
    })
    if (!success) {
      if (initAttempts < 20) { initAttempts++; initRetryTimer = setTimeout(initScene, 150) }
      return
    }

    if (scene.value) {
      transformCtrls.attachToScene(scene.value)
    }

    const domEl = getDomElement()
    if (domEl) {
      domEl.addEventListener('click', handleClick)
      domEl.addEventListener('pointermove', handlePointerMove)
    }

    window.addEventListener('keydown', handleKeyDown)

    removeRenderHook = addRenderHook((_delta) => {
      fpsFrames++
      const now = performance.now()
      if (now - fpsLastTime >= 1000) {
        sceneStats.value.fps = Math.round(fpsFrames * 1000 / (now - fpsLastTime))
        fpsFrames = 0
        fpsLastTime = now
      }
    })

    if (store.bomItemTree) {
      buildSceneFromBOM()
    }

    await loadSceneFromBackend()

    if (xr.vrSupported.value) {
      vrButtonContainer = document.createElement('div')
      vrButtonContainer.style.cssText = 'position:absolute;bottom:60px;right:16px;z-index:100;'
      containerRef.value.appendChild(vrButtonContainer)
      xr.createVRButton(vrButtonContainer)
    }

    graphRendered.value = true
    nextTick(() => zoomToFitAll())
  } catch (e: any) {
    console.error('[ModelEditor3D] init failed:', e)
    error.value = e?.message || '3D 编辑器初始化失败'
    graphRendered.value = false
  }
}

async function load3DView() {
  if (!store.currentBomId) { error.value = '请先选择 BOM'; return }
  loading.value = true
  error.value = ''
  try {
    if (!store.bomItemTree) {
      await store.loadBOMItemTree(store.currentBomId)
    }
    // 预加载模型绑定信息（构建 3D 场景前必须完成）
    await loadAllBindingsForCurrentBOM()
    await nextTick()
    initScene()
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

// =============================================================================
// 模型替换弹窗（Phase 4）— 在 3D 编辑器中直接选择/替换/解绑模型资产
// =============================================================================

const showReplaceModal = ref(false)
const replaceList = ref<ModelAsset[]>([])
const replaceSearch = ref('')
const replaceLoading = ref(false)
const replaceSelectedId = ref<string | null>(null)
const replacePassword = ref('')
const replaceVerifying = ref(false)
const replaceErrorMsg = ref('')

const filteredReplaceList = computed(() => {
  const kw = replaceSearch.value.trim().toLowerCase()
  if (!kw) return replaceList.value
  return replaceList.value.filter(a =>
    a.name.toLowerCase().includes(kw) ||
    a.asset_no.toLowerCase().includes(kw) ||
    (a.manufacturer || '').toLowerCase().includes(kw)
  )
})

async function openReplaceModal() {
  if (!selectedNode.value) {
    message.warning('请先在 3D 场景中选择一个物料')
    return
  }
  showReplaceModal.value = true
  replaceSelectedId.value = null
  replaceSearch.value = ''
  replacePassword.value = ''
  replaceErrorMsg.value = ''
  replaceLoading.value = true
  try {
    const res: any = await modelAssetsAPI.list({ page: 1, page_size: 200 })
    replaceList.value = res.list || []
  } catch (e: any) {
    message.error(e?.message || '加载模型库失败')
    replaceList.value = []
  } finally {
    replaceLoading.value = false
  }
}

async function confirmReplaceModel() {
  if (!selectedNode.value || !replaceSelectedId.value) return
  if (!replacePassword.value) {
    replaceErrorMsg.value = '请输入二次密码'
    return
  }
  replaceVerifying.value = true
  replaceErrorMsg.value = ''
  try {
    await bimStore.bind(selectedNode.value.id, {
      model_asset_id: replaceSelectedId.value,
    }, replacePassword.value)
    // 重新加载绑定并刷新场景
    showReplaceModal.value = false
    message.success('模型已替换，正在重新加载场景...')
    await loadAllBindingsForCurrentBOM()
    buildSceneFromBOM()
    // 重新应用场景状态（如果存在）
    await loadSceneFromBackend()
  } catch (e: any) {
    replaceErrorMsg.value = e?.message || '替换失败'
  } finally {
    replaceVerifying.value = false
  }
}

async function unbindSelectedModel() {
  if (!selectedNode.value) return
  try {
    const pwd = window.prompt('请输入二次密码以解绑模型：') || ''
    if (!pwd) return
    await bimStore.unbind(selectedNode.value.id, pwd)
    message.success('已解绑模型')
    await loadAllBindingsForCurrentBOM()
    buildSceneFromBOM()
    await loadSceneFromBackend()
  } catch (e: any) {
    message.error(e?.message || '解绑失败')
  }
}

const showLoading = computed(() => loading.value || (!graphRendered.value && !error.value))
const showEmpty = computed(() => !store.currentBomId)
const showError = computed(() => !!error.value)
const selectedNode = computed(() => selectedMeshEntry.value?.node || null)

// 当前选中节点的模型绑定信息
const selectedNodeBinding = computed<BomItemModelBinding | undefined>(() => {
  if (!selectedNode.value) return undefined
  return localBindingCache.get(selectedNode.value.id)
})
const selectedNodeBindingAsset = computed<ModelAsset | undefined>(() => {
  const b = selectedNodeBinding.value
  if (!b) return undefined
  return localAssetCache.get(b.model_asset_id)
})
const bindingsCount = computed(() => localBindingCache.size)

watch(explodeFactor, (val) => {
  if (graphRendered.value && !isAnimating.value) {
    updateMeshPositions(val)
    scheduleSaveToBackend()
  }
})
watch(showGrid, (val) => setGridVisible(val))
watch(showLabels, () => {
  if (graphRendered.value) load3DView()
})
watch(showConnections, () => updateConnectionLines())
watch(() => store.currentBomId, () => load3DView())
watch(() => store.bomItemTree, () => {
  if (store.currentBomId && store.viewMode === 'model-editor') nextTick(() => initScene())
})
watch(() => store.crossViewSelectedItemId, (newId) => {
  if (newId && entryMap.size > 0) {
    const m = entryMap.get(newId)
    if (m) { selectEntry(m); focusOnObject(m.group) }
  }
})
watch(() => isDarkTheme(), () => setTheme())

onMounted(() => { setTimeout(load3DView, 200) })
onBeforeUnmount(() => {
  if (initRetryTimer) clearTimeout(initRetryTimer)
  if (transformSyncTimer) clearTimeout(transformSyncTimer)
  if (removeRenderHook) removeRenderHook()
  const domEl = getDomElement()
  if (domEl) {
    domEl.removeEventListener('click', handleClick)
    domEl.removeEventListener('pointermove', handlePointerMove)
  }
  window.removeEventListener('keydown', handleKeyDown)
  if (vrButtonContainer?.parentNode) vrButtonContainer.parentNode.removeChild(vrButtonContainer)
  xr.dispose()
  transformCtrls.dispose()
  disposeAllMeshes()
  disposeEngine()
  // 释放所有 blob URL（防止内存泄漏）
  try { disposeAllBlobUrls() } catch (_) { /* ignore */ }
  // 清空本地缓存
  localAssetCache.clear()
  localFileFormatCache.clear()
  localBindingCache.clear()
})
</script>

<template>
  <div class="model-editor3d-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" class="view-title-icon"><IconCube /></NIcon>
        3D 模型编辑器
        <NTag v-if="xr.vrSupported" size="tiny" type="success" :bordered="false" style="margin-left:8px">VR就绪</NTag>
      </span>
      <NSpace :size="6" :wrap-item="false">
        <NTag v-if="store.currentBomNode" size="small" type="info" :bordered="false">{{ store.currentBomNode.bom.bom_no }}</NTag>
        <NTag size="small" :bordered="false">部件 {{ sceneStats.meshes }}</NTag>
        <NTag v-if="bindingsCount > 0" size="small" :bordered="false" type="info">已绑定 {{ bindingsCount }} 个模型</NTag>
        <NTag size="small" :bordered="false" type="success">{{ sceneStats.fps }} FPS</NTag>
      </NSpace>
      <div class="header-actions">
        <NTag v-if="savingToBackend" size="tiny" type="info" :bordered="false">保存中...</NTag>
        <NTag v-else-if="lastSavedAt" size="tiny" type="success" :bordered="false">
          <template #icon><NIcon size="10"><IconCloud /></NIcon></template>
          已同步 {{ formatLastSaved(lastSavedAt) }}
        </NTag>
        <NButton size="tiny" quaternary @click="openAddMeshDialog" title="添加网格">
          <template #icon><NIcon size="12"><IconAddCube /></NIcon></template>
        </NButton>
        <NButton size="tiny" quaternary @click="saveSceneToBackend" title="保存到数据库" :loading="savingToBackend">
          <template #icon><NIcon size="12"><IconCloud /></NIcon></template>
        </NButton>
        <NButton size="tiny" quaternary @click="saveScene" title="下载场景文件"><template #icon><NIcon size="12"><IconSave /></NIcon></template></NButton>
        <NButton size="tiny" quaternary @click="zoomOut" title="缩小"><template #icon><NIcon size="12"><IconZoomOut /></NIcon></template></NButton>
        <NButton size="tiny" quaternary @click="zoomIn" title="放大"><template #icon><NIcon size="12"><IconZoomIn /></NIcon></template></NButton>
        <NButton size="tiny" quaternary @click="zoomToFitAll" title="适配视图"><template #icon><NIcon size="12"><IconFit /></NIcon></template>适配</NButton>
        <NButton size="tiny" quaternary @click="() => { explodeFactor=0; updateMeshPositions(0); zoomToFitAll(); selectEntry(null) }" title="重置视图"><template #icon><NIcon size="12"><IconReset /></NIcon></template></NButton>
        <span class="toolbar-divider" style="height:16px;margin:0 4px" />
        <NButton size="tiny" quaternary :disabled="!transformCtrls.canUndo.value" @click="undoTransform" title="撤销 (Ctrl+Z)">
          <template #icon><NIcon size="12"><IconUndo /></NIcon></template>
        </NButton>
        <NButton size="tiny" quaternary :disabled="!transformCtrls.canRedo.value" @click="redoTransform" title="重做 (Ctrl+Shift+Z)">
          <template #icon><NIcon size="12"><IconRedo /></NIcon></template>
        </NButton>
        <span class="toolbar-divider" style="height:16px;margin:0 4px" />
        <NButton size="tiny" type="primary" @click="toggleAssembleExplode" :loading="isAnimating">
          <template #icon v-if="!isAnimating"><NIcon size="12"><IconPlay v-if="explodeFactor<0.5" /><IconPause v-else /></NIcon></template>
          {{ explodeFactor < 0.5 ? '一键拆解' : '一键组装' }}
        </NButton>
      </div>
    </div>

    <div class="view-toolbar">
      <NSpace :size="8" align="center" :wrap="false">
        <span class="toolbar-label">变换工具</span>
        <NButton size="tiny" :type="transformCtrls.transformMode.value==='translate'?'primary':'default'" @click="setTransformMode('translate')">
          <template #icon><NIcon size="12"><IconMove /></NIcon></template>移动
        </NButton>
        <NButton size="tiny" :type="transformCtrls.transformMode.value==='rotate'?'primary':'default'" @click="setTransformMode('rotate')">
          <template #icon><NIcon size="12"><IconRotate /></NIcon></template>旋转
        </NButton>
        <NButton size="tiny" :type="transformCtrls.transformMode.value==='scale'?'primary':'default'" @click="setTransformMode('scale')">
          <template #icon><NIcon size="12"><IconScale /></NIcon></template>缩放
        </NButton>
        <span class="toolbar-divider" />
        <NButton size="tiny" quaternary :type="transformCtrls.transformSpace.value==='local'?'primary':'default'" @click="toggleTransformSpace" :title="transformCtrls.transformSpace.value==='local'?'本地坐标 (X)':'世界坐标 (X)'">
          <template #icon><NIcon size="12"><IconLocal v-if="transformCtrls.transformSpace.value==='local'" /><IconWorld v-else /></NIcon></template>
          {{ transformCtrls.transformSpace.value==='local'?'本地':'世界' }}
        </NButton>
        <NButton size="tiny" quaternary :type="transformCtrls.snapEnabled.value?'primary':'default'" @click="toggleSnap" title="吸附开关 (G)">
          <template #icon><NIcon size="12"><IconMagnet /></NIcon></template>
        </NButton>
        <span class="toolbar-divider" />
        <NButton size="tiny" quaternary :disabled="!selectedMeshEntry" @click="duplicateSelectedObject" title="复制选中 (Ctrl+D)">
          <template #icon><NIcon size="12"><IconCopy /></NIcon></template>复制
        </NButton>
        <NButton size="tiny" quaternary type="error" :disabled="!selectedMeshEntry" @click="deleteSelected" title="删除选中 (Delete)">
          <template #icon><NIcon size="12"><IconTrash /></NIcon></template>删除
        </NButton>
        <span class="toolbar-divider" />
        <NButton size="tiny" quaternary :type="showGrid?'primary':'default'" @click="showGrid=!showGrid" title="显示/隐藏网格"><template #icon><NIcon size="12"><IconGrid /></NIcon></template></NButton>
        <NButton size="tiny" quaternary :type="wireframeMode?'primary':'default'" @click="toggleWireframe" title="线框模式"><template #icon><NIcon size="12"><IconLayers /></NIcon></template></NButton>
        <span class="toolbar-divider" />
        <NButton size="tiny" quaternary @click="toggleShortcutsHelp" title="快捷键帮助 (H)">
          <template #icon><NIcon size="12"><IconHelp /></NIcon></template>?
        </NButton>
        <span class="toolbar-divider" />
        <span class="control-label" style="margin-left:8px">拆解</span>
        <NSlider v-model:value="explodeFactor" :min="0" :max="1" :step="0.02" :show-input="false" :disabled="isAnimating" style="width:140px" />
        <span class="control-value">{{ Math.round(explodeFactor*100) }}%</span>
      </NSpace>
    </div>

    <div class="view-body">
      <div class="canvas-area">
        <div ref="containerRef" class="view-canvas">
          <div v-if="showEmpty" class="view-state-wrapper">
            <ViewState :empty="true" empty-description="请先选择 BOM 加载 3D 编辑器" :loading="false" :error="null" />
          </div>
          <div v-else-if="showError" class="view-state-wrapper">
            <ViewState :error="error" :loading="false" :empty="false" @retry="load3DView" />
          </div>
          <div v-else-if="showLoading" class="view-state-wrapper">
            <div class="loading-content">
              <NSpin size="large" />
              <span class="canvas-loading-text">3D 模型编辑器加载中...</span>
            </div>
          </div>
          <template v-else>
            <div v-if="hoverInfo" class="hover-info">{{ hoverInfo }}</div>
            <div class="stats-overlay">
              <NSpace vertical :size="4">
                <span class="stats-item">顶点: {{ sceneStats.vertices.toLocaleString() }}</span>
                <span class="stats-item">三角面: {{ sceneStats.triangles.toLocaleString() }}</span>
              </NSpace>
            </div>
            <div class="hint-overlay">🖱️ 左键旋转 · 滚轮缩放 · 右键平移 · 点击选择 · Ctrl+Z撤销 · Ctrl+D复制 · X坐标空间 · G吸附</div>
          </template>
        </div>
      </div>

      <div class="properties-panel" v-if="selectedNode">
        <NCard size="small" title="部件属性" :bordered="false" class="prop-card">
          <template #header-extra>
            <NButton size="tiny" quaternary type="error" @click="deleteSelected"><template #icon><NIcon size="12"><IconTrash /></NIcon></template></NButton>
          </template>
          <NGrid :cols="1" :x-gap="8" :y-gap="10">
            <NGi>
              <div class="prop-field">
                <label class="prop-label">名称</label>
                <NInput size="tiny" :value="selectedNode.name || ''" readonly />
              </div>
            </NGi>
            <NGi>
              <div class="prop-field">
                <label class="prop-label">编码</label>
                <NInput size="tiny" :value="selectedNode.code" readonly />
              </div>
            </NGi>
            <NGi>
              <NGrid :cols="2" :x-gap="8">
                <NGi>
                  <div class="prop-field">
                    <label class="prop-label">数量</label>
                    <NInputNumber size="tiny" :value="selectedNode.quantity" readonly style="width:100%" />
                  </div>
                </NGi>
                <NGi>
                  <div class="prop-field">
                    <label class="prop-label">单位</label>
                    <NInput size="tiny" :value="selectedNode.unit || ''" readonly />
                  </div>
                </NGi>
              </NGrid>
            </NGi>
            <NGi>
              <div class="prop-field">
                <label class="prop-label">规格</label>
                <NInput size="tiny" :value="selectedNode.spec || '—'" readonly />
              </div>
            </NGi>
            <NGi>
              <NDivider style="margin:8px 0" />
              <div class="prop-field">
                <label class="prop-label">3D 模型绑定</label>
                <div v-if="selectedNodeBindingAsset" class="model-binding-card">
                  <div class="model-binding-thumb">
                    <img v-if="selectedNodeBindingAsset.thumbnail_url" :src="selectedNodeBindingAsset.thumbnail_url" :alt="selectedNodeBindingAsset.name" />
                    <div v-else class="model-binding-thumb-fallback">🧊</div>
                  </div>
                  <div class="model-binding-info">
                    <div class="model-binding-name" :title="selectedNodeBindingAsset.name">{{ selectedNodeBindingAsset.name }}</div>
                    <div class="model-binding-no" :title="selectedNodeBindingAsset.asset_no">{{ selectedNodeBindingAsset.asset_no }}</div>
                    <NSpace :size="4" :wrap-item="false" style="margin-top:4px">
                      <NTag size="tiny" :bordered="false" type="info">{{ selectedNodeBindingAsset.category }}</NTag>
                      <NTag v-if="selectedNodeBindingAsset.manufacturer" size="tiny" :bordered="false">{{ selectedNodeBindingAsset.manufacturer }}</NTag>
                      <NTag size="tiny" :bordered="false" type="success">v{{ selectedNodeBinding?.version }}</NTag>
                    </NSpace>
                  </div>
                </div>
                <div v-else class="model-binding-empty">
                  <div class="model-binding-empty-icon">📦</div>
                  <div class="model-binding-empty-text">该物料暂未绑定 3D 模型</div>
                </div>
                <NSpace vertical :size="6" style="margin-top:8px">
                  <NButton size="tiny" block type="primary" @click="openReplaceModal">
                    <template #icon><span>🔄</span></template>
                    {{ selectedNodeBindingAsset ? '替换模型' : '绑定模型' }}
                  </NButton>
                  <NButton v-if="selectedNodeBindingAsset" size="tiny" block type="error" :ghost="true" @click="unbindSelectedModel">
                    <template #icon><span>🔓</span></template>
                    解绑模型
                  </NButton>
                </NSpace>
              </div>
            </NGi>
            <NGi>
              <div class="prop-field">
                <label class="prop-label">显示颜色</label>
                <NColorPicker v-model:value="customPropColor" :show-alpha="false" @update:value="setSelectedPartColor" />
              </div>
            </NGi>
            <NGi>
              <div class="prop-field">
                <label class="prop-label">变换</label>
                <NSpace :size="4" vertical style="width:100%">
                  <NButton size="tiny" block @click="resetSelectedTransform">重置位置/旋转/缩放</NButton>
                </NSpace>
              </div>
            </NGi>
            <NGi v-if="selectedNode.material_type || selectedNode.make_or_buy">
              <NSpace :size="4" :wrap="false">
                <NTag v-if="selectedNode.is_key_part" size="tiny" type="warning" :bordered="false">关键件</NTag>
                <NTag v-if="selectedNode.is_critical" size="tiny" type="error" :bordered="false">关键</NTag>
                <NTag v-if="selectedNode.material_type" size="tiny" :bordered="false">{{ selectedNode.material_type }}</NTag>
                <NTag v-if="selectedNode.make_or_buy" size="tiny" :bordered="false">{{ selectedNode.make_or_buy === 'make' ? '自制' : '外购' }}</NTag>
              </NSpace>
            </NGi>
          </NGrid>
        </NCard>
        <div class="scene-actions">
          <NButton size="small" block @click="saveScene" type="primary">
            <template #icon><NIcon size="14"><IconSave /></NIcon></template>
            保存场景文件
          </NButton>
          <NUpload
            :show-file-list="false"
            accept=".json"
            :custom-request="({ file }) => { loadSceneFromFile(file.file as File) }"
          >
            <NButton size="small" block style="margin-top:8px">加载场景文件</NButton>
          </NUpload>
        </div>
      </div>
    </div>

    <!-- 新增网格弹窗 -->
    <NModal v-model:show="showAddMeshModal" preset="card" title="添加 3D 网格（占位零件）" style="width: 480px">
      <NForm :model="addMeshForm" label-placement="top">
        <NFormItem label="编码" :rule="[{ required: true, message: '请输入编码' }]">
          <NInput v-model:value="addMeshForm.code" placeholder="例如 M-CUSTOM-01" />
        </NFormItem>
        <NFormItem label="名称" :rule="[{ required: true, message: '请输入名称' }]">
          <NInput v-model:value="addMeshForm.name" placeholder="例如 支架" />
        </NFormItem>
        <NFormItem label="规格">
          <NInput v-model:value="addMeshForm.spec" placeholder="选填" />
        </NFormItem>
        <NFormItem label="几何形状">
          <NSelect v-model:value="addMeshForm.shape" :options="shapeOptions" />
        </NFormItem>
        <NGrid :cols="2" :x-gap="12">
          <NGi>
            <NFormItem label="尺寸">
              <NInputNumber v-model:value="addMeshForm.size" :min="0.2" :max="20" :step="0.1" style="width:100%" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="颜色">
              <NColorPicker v-model:value="addMeshForm.color" :show-alpha="false" />
            </NFormItem>
          </NGi>
        </NGrid>
        <div style="font-size: 12px; color: var(--text-tertiary); padding: 8px 0 0 0;">
          <NText depth="3" style="font-size: 12px">
            提示：此网格将随 3D 场景状态一并保存到数据库（不写入 BOM 物料项数据）。可在场景中自由变换、旋转、缩放。
          </NText>
        </div>
      </NForm>
      <template #action>
        <NSpace>
          <NButton size="small" @click="showAddMeshModal = false">取消</NButton>
          <NButton size="small" type="primary" @click="confirmAddMesh">添加到场景</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 快捷键帮助面板 -->
    <NModal v-model:show="showShortcutsHelp" preset="card" title="键盘快捷键" style="width: 480px" mask-closable>
      <div class="shortcuts-help">
        <div class="shortcut-group">
          <div class="shortcut-group-title">编辑操作</div>
          <div class="shortcut-item"><kbd>Ctrl</kbd>+<kbd>Z</kbd><span>撤销</span></div>
          <div class="shortcut-item"><kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd><span>重做</span></div>
          <div class="shortcut-item"><kbd>Ctrl</kbd>+<kbd>D</kbd><span>复制选中对象</span></div>
          <div class="shortcut-item"><kbd>Delete</kbd> / <kbd>Backspace</kbd><span>删除选中对象</span></div>
        </div>
        <div class="shortcut-group">
          <div class="shortcut-group-title">变换控制</div>
          <div class="shortcut-item"><kbd>W</kbd><span>切换到移动模式</span></div>
          <div class="shortcut-item"><kbd>E</kbd><span>切换到旋转模式</span></div>
          <div class="shortcut-item"><kbd>R</kbd><span>切换到缩放模式</span></div>
          <div class="shortcut-item"><kbd>X</kbd><span>切换局部/世界坐标系</span></div>
          <div class="shortcut-item"><kbd>G</kbd><span>切换吸附</span></div>
        </div>
        <div class="shortcut-group">
          <div class="shortcut-group-title">视图控制</div>
          <div class="shortcut-item"><kbd>鼠标左键</kbd><span>选择对象</span></div>
          <div class="shortcut-item"><kbd>鼠标右键拖拽</kbd><span>旋转视角</span></div>
          <div class="shortcut-item"><kbd>鼠标中键拖拽</kbd><span>平移视角</span></div>
          <div class="shortcut-item"><kbd>滚轮</kbd><span>缩放视角</span></div>
          <div class="shortcut-item"><kbd>H</kbd><span>显示/隐藏快捷键帮助</span></div>
          <div class="shortcut-item"><kbd>Esc</kbd><span>关闭弹窗</span></div>
        </div>
      </div>
    </NModal>

    <!-- 模型替换弹窗 -->
    <NModal v-model:show="showReplaceModal" preset="card" title="选择 3D 模型" style="width: 720px">
      <NSpace vertical :size="12">
        <NInput v-model:value="replaceSearch" placeholder="搜索模型名称、编号、厂商…" clearable />
        <NScrollbar style="max-height: 380px">
          <NSpin :show="replaceLoading">
            <div class="replace-grid">
              <div
                v-for="asset in filteredReplaceList"
                :key="asset.id"
                class="replace-card"
                :class="{ active: replaceSelectedId === asset.id }"
                @click="replaceSelectedId = asset.id"
              >
                <div class="replace-thumb">
                  <img v-if="asset.thumbnail_url" :src="asset.thumbnail_url" :alt="asset.name" />
                  <div v-else class="replace-thumb-fallback">🧊</div>
                </div>
                <div class="replace-info">
                  <div class="replace-name" :title="asset.name">{{ asset.name }}</div>
                  <div class="replace-no">{{ asset.asset_no }}</div>
                  <NSpace :size="2" :wrap="true" style="margin-top:2px">
                    <NTag size="tiny" :bordered="false" type="info">{{ asset.category }}</NTag>
                    <NTag v-if="asset.manufacturer" size="tiny" :bordered="false">{{ asset.manufacturer }}</NTag>
                  </NSpace>
                </div>
              </div>
              <div v-if="!replaceLoading && filteredReplaceList.length === 0" class="replace-empty">
                暂无可用模型
              </div>
            </div>
          </NSpin>
        </NScrollbar>
        <NFormItem label="二次密码" :show-feedback="false">
          <NInput v-model:value="replacePassword" type="password" placeholder="绑定操作需要二次密码验证" :status="replaceErrorMsg ? 'error' : undefined" />
        </NFormItem>
        <NAlert v-if="replaceErrorMsg" type="error" :show-icon="true" :bordered="false">{{ replaceErrorMsg }}</NAlert>
        <div class="replace-target">
          <NText depth="3" style="font-size:12px">目标物料：{{ selectedNode?.name || selectedNode?.code }}</NText>
        </div>
      </NSpace>
      <template #action>
        <NSpace>
          <NButton size="small" @click="showReplaceModal = false">取消</NButton>
          <NButton size="small" type="primary" :loading="replaceVerifying" :disabled="!replaceSelectedId" @click="confirmReplaceModel">
            确认绑定
          </NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.model-editor3d-view {
  flex: 1 1 auto;
  height: 0;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-base);
  overflow: hidden;
  position: relative;
}

.view-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
  position: relative;
  z-index: 100;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  white-space: nowrap;
}

.view-title-icon { margin-right: 6px; vertical-align: -2px; color: #8b5cf6; }
.header-actions { display: flex; gap: 2px; margin-left: auto; align-items: center; }

.view-toolbar {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  background: var(--color-bg-surface);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  gap: 12px;
  flex-wrap: wrap;
}

.toolbar-label { font-weight: 600; font-size: 12px; color: var(--text-secondary); white-space: nowrap; }
.toolbar-divider { width: 1px; height: 20px; background: var(--border-color); margin: 0 4px; }
.control-label { font-weight: 500; color: var(--text-secondary); font-size: 12px; }
.control-value { font-weight: 600; color: var(--text-primary); min-width: 40px; text-align: right; font-variant-numeric: tabular-nums; font-size: 12px; }

.view-body {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.canvas-area {
  flex: 1 1 auto;
  min-width: 0;
  position: relative;
}

.view-canvas {
  width: 100%;
  height: 100%;
  background: #0f172a;
  position: relative;
  cursor: grab;
  user-select: none;
  overflow: hidden;
}
html[data-theme="light"] .view-canvas { background: #f8fafc; }

.properties-panel {
  width: 280px;
  flex-shrink: 0;
  border-left: 1px solid var(--border-color);
  background: var(--color-bg-elevated);
  overflow-y: auto;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.prop-card :deep(.n-card__header) { padding: 10px 12px; }
.prop-card :deep(.n-card__content) { padding: 8px 12px 12px; }

.prop-field { display: flex; flex-direction: column; gap: 4px; }
.prop-label { font-size: 11px; font-weight: 500; color: var(--text-tertiary); text-transform: uppercase; letter-spacing: 0.03em; }

.scene-actions { margin-top: auto; padding-top: 12px; border-top: 1px solid var(--border-color); }

.view-state-wrapper {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-bg-base);
  z-index: 5;
}

.loading-content { display: flex; flex-direction: column; align-items: center; gap: 12px; }
.canvas-loading-text { font-size: 13px; color: var(--text-secondary); }

.hover-info {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 6px 12px;
  background: var(--color-bg-elevated);
  color: var(--text-primary);
  font-size: 12px;
  border-radius: 6px;
  border: 1px solid var(--border-color);
  pointer-events: none;
  z-index: 10;
  box-shadow: var(--shadow-md);
  max-width: 60%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.stats-overlay {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 8px 10px;
  background: rgba(15, 23, 42, 0.8);
  border-radius: 6px;
  z-index: 10;
  backdrop-filter: blur(4px);
}
.stats-item { font-size: 11px; color: rgba(255,255,255,0.8); font-family: ui-monospace, monospace; }
html[data-theme="light"] .stats-overlay { background: rgba(255,255,255,0.9); }
html[data-theme="light"] .stats-item { color: var(--text-secondary); }

.hint-overlay {
  position: absolute;
  bottom: 12px;
  left: 50%;
  transform: translateX(-50%);
  padding: 6px 14px;
  background: rgba(15, 23, 42, 0.75);
  color: rgba(255,255,255,0.9);
  font-size: 11px;
  border-radius: 20px;
  pointer-events: none;
  z-index: 10;
  font-weight: 500;
  backdrop-filter: blur(4px);
}
html[data-theme="light"] .hint-overlay { background: rgba(255,255,255,0.9); color: var(--text-secondary); }

/* 模型绑定（属性面板） */
.model-binding-card {
  display: flex;
  gap: 10px;
  padding: 8px;
  background: var(--color-bg-surface, rgba(99, 102, 241, 0.06));
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 6px;
  margin-top: 4px;
}
.model-binding-thumb {
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  background: rgba(99, 102, 241, 0.12);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.model-binding-thumb img { width: 100%; height: 100%; object-fit: cover; }
.model-binding-thumb-fallback { font-size: 22px; opacity: 0.6; }
.model-binding-info { flex: 1 1 auto; min-width: 0; display: flex; flex-direction: column; justify-content: center; }
.model-binding-name { font-size: 12px; font-weight: 600; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.model-binding-no { font-size: 10px; color: var(--text-tertiary); font-family: ui-monospace, monospace; margin-top: 2px; }
.model-binding-empty {
  padding: 16px 8px;
  text-align: center;
  background: var(--color-bg-surface, rgba(99, 102, 241, 0.04));
  border: 1px dashed var(--border-color, #cbd5e1);
  border-radius: 6px;
  margin-top: 4px;
}
.model-binding-empty-icon { font-size: 26px; opacity: 0.5; }
.model-binding-empty-text { font-size: 11px; color: var(--text-tertiary); margin-top: 4px; }

/* 模型替换弹窗 */
.replace-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 10px;
  padding: 4px 0;
}
.replace-card {
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 6px;
  background: var(--color-bg-elevated);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  transition: all 0.15s ease;
}
.replace-card:hover { border-color: #6366f1; transform: translateY(-1px); box-shadow: 0 2px 8px rgba(99, 102, 241, 0.18); }
.replace-card.active { border-color: #6366f1; background: rgba(99, 102, 241, 0.08); box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.3); }
.replace-thumb {
  width: 100%;
  aspect-ratio: 16 / 10;
  background: rgba(99, 102, 241, 0.08);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.replace-thumb img { width: 100%; height: 100%; object-fit: cover; }
.replace-thumb-fallback { font-size: 30px; opacity: 0.5; }
.replace-info { padding: 6px 8px; }
.replace-name { font-size: 12px; font-weight: 600; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.replace-no { font-size: 10px; color: var(--text-tertiary); font-family: ui-monospace, monospace; margin-top: 2px; }
.replace-empty { padding: 30px 0; text-align: center; color: var(--text-tertiary); font-size: 12px; }
.replace-target { padding-top: 4px; }

/* 快捷键帮助面板 */
.shortcuts-help {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.shortcut-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.shortcut-group-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary, #64748b);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 4px;
  padding-bottom: 4px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.shortcut-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-primary);
}
.shortcut-item kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 24px;
  height: 24px;
  padding: 0 6px;
  background: var(--color-bg-surface, #f1f5f9);
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 4px;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  font-weight: 600;
  color: var(--text-primary);
  box-shadow: 0 1px 0 var(--border-color, #cbd5e1);
}
html[data-theme="dark"] .shortcut-item kbd {
  background: rgba(148, 163, 184, 0.15);
  border-color: rgba(148, 163, 184, 0.3);
  box-shadow: 0 1px 0 rgba(148, 163, 184, 0.2);
}
.shortcut-item span {
  color: var(--text-secondary, #64748b);
}

@media (max-width: 900px) {
  .properties-panel { display: none; }
}
@media (max-width: 768px) {
  .view-header { padding: 8px 12px; }
  .view-toolbar { padding: 6px 12px; }
  .hint-overlay { display: none; }
  .replace-grid { grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); }
}
</style>

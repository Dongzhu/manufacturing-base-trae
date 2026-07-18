<script setup lang="ts">
import { ref, h, onMounted, onBeforeUnmount, watch, computed, nextTick, shallowRef } from 'vue'
import { NButton, NTag, NSpace, NIcon, NSpin, NButtonGroup } from 'naive-ui'
import ViewState from '../components/ViewState.vue'
import { useBomStudioStore } from '@/stores/bomStudio'
import type { BOMItemTreeNode } from '@/stores/bomStudio'
import * as THREE from 'three'
import { useThreeEngine } from '../three/useThreeEngine'
import {
  createNodeMesh,
  createConnectionTube,
  calculateTreeLayout,
  setMeshSelected,
  setMeshHover,
  disposeMeshEntry,
  getNodeColor,
  createLevelPlatform,
  createLevelLabel,
  createLevelBadge,
  createDepthRuler,
  LEVEL_COLOR_MAP,
  type MeshEntry,
} from '../three/BomMeshFactory'
import { useTransformControls } from '../three/useTransformControls'
import { useWebXR } from '../three/useWebXR'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'

const store = useBomStudioStore()

const loading = ref(false)
const error = ref('')
const graphRendered = ref(false)
const selectedEntry = shallowRef<MeshEntry | null>(null)
const hoveredEntry = shallowRef<MeshEntry | null>(null)
const editMode = ref(false)
const labelsVisible = ref(true)
const gridVisible = ref(true)
const fps = ref(0)
let initAttempts = 0
let initRetryTimer: ReturnType<typeof setTimeout> | null = null
let fpsFrames = 0
let fpsLastTime = performance.now()

store.load3DStateFromLocalStorage()

const containerRef = ref<HTMLDivElement | null>(null)

const engine = useThreeEngine(containerRef)
const transformCtrl = useTransformControls(engine.camera, () => engine.getDomElement(), engine.controls)
const xr = useWebXR(engine.renderer, engine.scene, engine.camera)

const meshEntries: MeshEntry[] = []
const entryMap = new Map<string, MeshEntry>()
const connectors: THREE.Object3D[] = []
const nodeMap = new Map<string, BOMItemTreeNode>()
const levelPlatforms: THREE.Group[] = []
const levelLabels: THREE.Sprite[] = []
const levelBadges: THREE.Sprite[] = []
let depthRulerObj: THREE.Group | null = null
let pointerMoveHandler: ((e: PointerEvent) => void) | null = null
let clickHandler: ((e: MouseEvent) => void) | null = null

const IconCube = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }),
  h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])
const IconZoomIn = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }), h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }), h('line', { x1: '11', y1: '8', x2: '11', y2: '14' }), h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])
const IconZoomOut = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '11', cy: '11', r: '8' }), h('line', { x1: '21', y1: '21', x2: '16.65', y2: '16.65' }), h('line', { x1: '8', y1: '11', x2: '14', y2: '11' }),
])
const IconReset = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }), h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])
const IconFit = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M15 3h6v6' }), h('path', { d: 'M9 21H3v-6' }), h('path', { d: 'M21 3l-7 7' }), h('path', { d: 'M3 21l7-7' }),
])
const IconEdit = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M12 20h9' }), h('path', { d: 'M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z' }),
])
const IconVR = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M2 8a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-4l-2-3h-4l-2 3H4a2 2 0 0 1-2-2V8z' }), h('circle', { cx: '8', cy: '12', r: '2' }), h('circle', { cx: '16', cy: '12', r: '2' }),
])
const IconMove = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '5 9 2 12 5 15' }), h('polyline', { points: '9 5 12 2 15 5' }), h('polyline', { points: '15 19 12 22 9 19' }), h('polyline', { points: '19 9 22 12 19 15' }), h('line', { x1: '2', y1: '12', x2: '22', y2: '12' }), h('line', { x1: '12', y1: '2', x2: '12', y2: '22' }),
])

useAutoRefreshBomData('view3d-view', () => {
  if (store.bomItemTree && store.viewMode === 'view3d') load3DView()
})

function clearScene() {
  meshEntries.forEach(e => disposeMeshEntry(e))
  meshEntries.length = 0
  entryMap.clear()
  connectors.forEach(c => {
    engine.scene.value?.remove(c)
    engine.disposeObject(c)
  })
  connectors.length = 0
  nodeMap.clear()
  levelPlatforms.forEach(p => {
    engine.scene.value?.remove(p)
    engine.disposeObject(p)
  })
  levelPlatforms.length = 0
  levelLabels.forEach(l => {
    engine.scene.value?.remove(l)
    engine.disposeObject(l)
  })
  levelLabels.length = 0
  levelBadges.forEach(b => {
    engine.scene.value?.remove(b)
    engine.disposeObject(b)
  })
  levelBadges.length = 0
  if (depthRulerObj) {
    engine.scene.value?.remove(depthRulerObj)
    engine.disposeObject(depthRulerObj)
    depthRulerObj = null
  }
}

function buildScene() {
  const scn = engine.scene.value
  if (!scn || !store.bomItemTree) return
  const dark = document.documentElement.getAttribute('data-theme') !== 'light'
  clearScene()

  const layout = calculateTreeLayout(store.bomItemTree)
  const posMap = new Map<string, THREE.Vector3>()
  const transformMap = new Map<string, { pos: [number, number, number]; rot: [number, number, number]; scl: [number, number, number] }>()

  const depthMap = new Map<string, number>()
  const rootDepth = 0
  for (const nodeData of layout) {
    let depth = rootDepth
    if (nodeData.parentId) {
      depth = (depthMap.get(nodeData.parentId) ?? 0) + 1
    }
    depthMap.set(nodeData.node.id, depth)
  }

  // ====== 层级可视化：平台 + 深度尺 + 层级标签 ======
  const LEVEL_HEIGHT = 18.0
  const levelColorMap: Record<number, number> = {
    0: 0x06d6ff, 1: 0xb46bff, 2: 0x34f5c5, 3: 0xff5ca8, 4: 0xffd23f,
  }
  const levelNames: Record<number, string> = {
    0: 'L0 · 项目根', 1: 'L1 · 子系统', 2: 'L2 · 组件', 3: 'L3 · 零件', 4: 'L4 · 辅材',
  }

  // 收集每层节点的半径范围
  const depthGroups = new Map<number, { count: number; maxRadiusXZ: number }>()
  for (const n of layout) {
    const d = n.depth
    if (!depthGroups.has(d)) depthGroups.set(d, { count: 0, maxRadiusXZ: 0 })
    const g = depthGroups.get(d)!
    g.count++
    g.maxRadiusXZ = Math.max(g.maxRadiusXZ, Math.hypot(n.position.x, n.position.z))
  }
  const maxDepth = Math.max(...Array.from(depthGroups.keys()), 0)

  // 渲染每层的发光圆环平台（在节点下方）
  for (const [depth, info] of depthGroups.entries()) {
    const platformRadius = Math.max(info.maxRadiusXZ + 3, 6)
    const platformY = layout.find(n => n.depth === depth)!.position.y
    const platform = createLevelPlatform(depth, platformRadius, dark)
    platform.position.y = platformY - 1.6
    scn.add(platform)
    levelPlatforms.push(platform)
  }

  // 深度尺（侧面）
  const ruler = createDepthRuler(maxDepth, LEVEL_HEIGHT, dark)
  // 把深度尺放到画布最左侧（X 偏移会基于 layout 中心）
  const layoutMinX = Math.min(...layout.map(n => n.position.x))
  ruler.position.set(layoutMinX - 14, 0, 0)
  scn.add(ruler)
  depthRulerObj = ruler

  // 层级文字标签（左侧）
  for (let d = 0; d <= maxDepth; d++) {
    const info = depthGroups.get(d)
    if (!info) continue
    const yPos = (() => {
      const nodesAtDepth = layout.filter(n => n.depth === d)
      return nodesAtDepth.reduce((s, n) => s + n.position.y, 0) / nodesAtDepth.length
    })()
    const labelText = levelNames[d] ?? `L${d}`
    const color = levelColorMap[d] ?? 0x6b7cff
    const label = createLevelLabel(labelText, color, dark)
    label.position.set(layoutMinX - 22, yPos, 0)
    scn.add(label)
    levelLabels.push(label)
  }

  // ====== 节点 + 连接线 ======
  for (const nodeData of layout) {
    nodeMap.set(nodeData.node.id, nodeData.node)
    const entry = createNodeMesh(nodeData.node, { dark, showLabel: labelsVisible.value })
    entry.group.position.copy(nodeData.position)
    if (transformMap.has(nodeData.node.id)) {
      const t = transformMap.get(nodeData.node.id)!
      entry.group.position.set(...t.pos)
      entry.group.rotation.set(...t.rot)
      entry.group.scale.set(...t.scl)
    }
    scn.add(entry.group)
    meshEntries.push(entry)
    entryMap.set(entry.node.id, entry)
    posMap.set(nodeData.node.id, entry.group.position.clone())

    // 在节点上方添加层级徽章 L0/L1/L2/...
    const nodeDepth = depthMap.get(nodeData.node.id) ?? 0
    const badgeColor = LEVEL_COLOR_MAP[nodeDepth] ?? 0x6b7cff
    const badge = createLevelBadge(nodeDepth, badgeColor, dark)
    // 节点位置 + 上方偏移（半径约 2-3，偏移 4-5）
    const size = (entry.group.children[0] as any)?.scale?.x ?? 2
    badge.position.set(nodeData.position.x, nodeData.position.y + size + 2.2, nodeData.position.z)
    scn.add(badge)
    levelBadges.push(badge)
  }

  for (const nodeData of layout) {
    if (nodeData.parentId) {
      const parentNode = nodeMap.get(nodeData.parentId)
      const parentPos = posMap.get(nodeData.parentId)
      const childPos = posMap.get(nodeData.node.id)
      if (parentPos && childPos && parentNode) {
        const connColor = getNodeColor(parentNode)
        const tube = createConnectionTube(parentPos, childPos, dark, connColor, 0.03, 'clean', 0)
        tube.traverse(child => {
          if (child instanceof THREE.Mesh) {
            child.castShadow = false
            child.receiveShadow = false
          }
        })
        scn.add(tube)
        connectors.push(tube)
      }
    }
  }

  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      const allObjects = [
        ...meshEntries.map(e => e.group),
        ...connectors,
        ...levelPlatforms,
        ...levelLabels,
        ...levelBadges,
        depthRulerObj,
      ].filter(Boolean) as THREE.Object3D[]
      engine.zoomToFit(allObjects, { direction: new THREE.Vector3(0.55, 0.72, 0.55).normalize(), padding: 1.4 })
      graphRendered.value = true
    })
  })
}

function initScene() {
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
    const ok = engine.init()
    if (!ok) {
      if (initAttempts < 30) { initAttempts++; initRetryTimer = setTimeout(initScene, 120) }
      return
    }

    const scn = engine.scene.value!
    transformCtrl.attachToScene(scn)

    const dom = engine.getDomElement()
    if (dom) {
      pointerMoveHandler = (e: PointerEvent) => {
        if (transformCtrl.isTransforming.value) return
        const { intersects } = engine.screenToWorld(e)
        let found: MeshEntry | null = null
        for (const hit of intersects) {
          let obj: THREE.Object3D | null = hit.object
          while (obj) {
            const id = obj.userData.nodeId || obj.userData.bomItemId
            if (id) {
              found = entryMap.get(id) || null
              if (found) break
            }
            obj = obj.parent
          }
          if (found) break
        }
        if (hoveredEntry.value !== found) {
          if (hoveredEntry.value) setMeshHover(hoveredEntry.value, false)
          hoveredEntry.value = found
          if (found) setMeshHover(found, true)
        }
        if (containerRef.value) containerRef.value.style.cursor = found ? 'pointer' : ''
      }
      clickHandler = (e: MouseEvent) => {
        if (transformCtrl.isTransforming.value) return
        const { intersects } = engine.screenToWorld(e)
        let foundId: string | null = null
        for (const hit of intersects) {
          let obj: THREE.Object3D | null = hit.object
          while (obj) {
            if (obj.userData.bomItemId) { foundId = obj.userData.bomItemId; break }
            obj = obj.parent
          }
          if (foundId) break
        }
        selectPart(foundId)
      }
      dom.addEventListener('pointermove', pointerMoveHandler)
      dom.addEventListener('click', clickHandler)
    }

    engine.addRenderHook(() => {
      fpsFrames++
      const now = performance.now()
      if (now - fpsLastTime >= 1000) {
        fps.value = Math.round(fpsFrames * 1000 / (now - fpsLastTime))
        fpsFrames = 0
        fpsLastTime = now
      }
    })

    engine.controls.value?.addEventListener('change', () => {
      const cam = engine.camera.value
      const ctrls = engine.controls.value
      if (cam && ctrls) {
        store.setCameraState(
          [cam.position.x, cam.position.y, cam.position.z],
          [ctrls.target.x, ctrls.target.y, ctrls.target.z]
        )
      }
    })

    if (xr.vrSupported.value && containerRef.value) {
      xr.createVRButton(containerRef.value)
    }

    buildScene()
  } catch (e: any) {
    console.error('[View3D] init failed:', e)
    error.value = e?.message || '3D 渲染初始化失败'
    graphRendered.value = false
  }
}

function selectPart(id: string | null) {
  if (selectedEntry.value) setMeshSelected(selectedEntry.value, false)
  selectedEntry.value = id ? entryMap.get(id) || null : null
  if (selectedEntry.value) {
    setMeshSelected(selectedEntry.value, true)
    store.selectItem(id)
    if (editMode.value) {
      transformCtrl.selectAndAttach(selectedEntry.value.group)
    }
    engine.focusOnObject(selectedEntry.value.group)
  } else {
    transformCtrl.detach()
    store.selectItem(null)
  }
}

function resetView() {
  buildScene()
  transformCtrl.detach()
  selectedEntry.value = null
}

function zoomIn() {
  const cam = engine.camera.value
  const ctrls = engine.controls.value
  if (!cam || !ctrls) return
  const dir = ctrls.target.clone().sub(cam.position).normalize()
  cam.position.add(dir.multiplyScalar(5))
  ctrls.update()
}
function zoomOut() {
  const cam = engine.camera.value
  const ctrls = engine.controls.value
  if (!cam || !ctrls) return
  const dir = cam.position.clone().sub(ctrls.target).normalize()
  cam.position.add(dir.multiplyScalar(5))
  ctrls.update()
}

function toggleEditMode() {
  editMode.value = !editMode.value
  if (!editMode.value) {
    transformCtrl.detach()
    const states = meshEntries
      .filter(e => {
        const p = e.group.position
        const r = e.group.rotation
        const s = e.group.scale
        return Math.abs(p.x) > 0.01 || Math.abs(p.y) > 0.01 || Math.abs(p.z) > 0.01 ||
               Math.abs(r.x) > 0.01 || Math.abs(r.y) > 0.01 || Math.abs(r.z) > 0.01 ||
               Math.abs(s.x - 1) > 0.01 || Math.abs(s.y - 1) > 0.01 || Math.abs(s.z - 1) > 0.01
      })
      .map(e => ({
        nodeId: e.node.id,
        position: [e.group.position.x, e.group.position.y, e.group.position.z] as [number, number, number],
        rotation: [e.group.rotation.x, e.group.rotation.y, e.group.rotation.z] as [number, number, number],
        scale: [e.group.scale.x, e.group.scale.y, e.group.scale.z] as [number, number, number],
      }))
    store.setNodeTransforms(states)
  }
}

function toggleLabels() {
  labelsVisible.value = !labelsVisible.value
  meshEntries.forEach(e => {
    if (e.labelSprite) e.labelSprite.visible = labelsVisible.value
  })
  store.setScene3DState({ labelsVisible: labelsVisible.value })
}

function toggleGrid() {
  gridVisible.value = !gridVisible.value
  engine.setGridVisible(gridVisible.value)
  store.setScene3DState({ gridVisible: gridVisible.value })
}

async function load3DView() {
  if (!store.currentBomId) { error.value = '请先选择 BOM'; return }
  loading.value = true
  error.value = ''
  try {
    if (!store.bomItemTree) await store.loadBOMItemTree(store.currentBomId)
    await nextTick()
    initScene()
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

const stats = computed(() => {
  if (!store.bomItemTree) return { total: 0, keyParts: 0, critical: 0, subsystem: 0, depth: 0 }
  let total = 0, keyParts = 0, critical = 0, subsystem = 0, maxDepth = 0
  const walk = (node: BOMItemTreeNode, depth: number) => {
    total++; maxDepth = Math.max(maxDepth, depth)
    if (node.is_key_part) keyParts++
    if (node.is_critical) critical++
    if (node.node_type === 'subsystem') subsystem++
    node.children?.forEach(c => walk(c, depth + 1))
  }
  walk(store.bomItemTree, 0)
  return { total, keyParts, critical, subsystem, depth: maxDepth + 1 }
})

const showLoading = computed(() => loading.value || (!graphRendered.value && !error.value))
const showEmpty = computed(() => !store.currentBomId)
const showError = computed(() => !!error.value)
const hoverInfo = computed(() => hoveredEntry.value ? `${hoveredEntry.value.node.name || hoveredEntry.value.node.code} · ×${hoveredEntry.value.node.quantity}${hoveredEntry.value.node.unit || ''}` : '')

watch(() => store.currentBomId, () => load3DView())
watch(() => store.bomDataRevision, () => { if (store.currentBomId) nextTick(() => { clearScene(); buildScene() }) })

onMounted(() => {
  const saved = store.getScene3DState()
  if (saved.labelsVisible !== undefined) labelsVisible.value = saved.labelsVisible
  if (saved.gridVisible !== undefined) gridVisible.value = saved.gridVisible
  setTimeout(load3DView, 200)
})

onBeforeUnmount(() => {
  store.save3DStateToLocalStorage()
  if (pointerMoveHandler && engine.getDomElement()) engine.getDomElement()!.removeEventListener('pointermove', pointerMoveHandler)
  if (clickHandler && engine.getDomElement()) engine.getDomElement()!.removeEventListener('click', clickHandler)
  transformCtrl.dispose()
  xr.dispose()
  clearScene()
  engine.dispose()
  if (initRetryTimer) clearTimeout(initRetryTimer)
})

watch(() => store.crossViewSelectedItemId, (newId) => {
  if (newId && meshEntries.length > 0) selectPart(newId)
})
</script>

<template>
  <div class="view3d-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" class="view-title-icon"><IconCube /></NIcon>
        3D 组装视图
      </span>
      <NSpace :size="6" :wrap-item="false">
        <NTag v-if="store.currentBomNode" size="small" type="info" :bordered="false">{{ store.currentBomNode.bom.bom_no }}</NTag>
        <NTag size="small" :bordered="false">部件 {{ stats.total }}</NTag>
        <NTag v-if="stats.subsystem" size="small" :bordered="false" class="legend-subsystem">子系统 {{ stats.subsystem }}</NTag>
        <NTag v-if="stats.keyParts" size="small" type="warning" :bordered="false">关键件 {{ stats.keyParts }}</NTag>
        <NTag v-if="stats.critical" size="small" type="error" :bordered="false">关键 {{ stats.critical }}</NTag>
        <NTag v-if="stats.depth > 0" size="small" :bordered="false">层级 {{ stats.depth }}</NTag>
        <NTag v-if="fps > 0" size="tiny" :bordered="false" class="fps-tag">{{ fps }} FPS</NTag>
      </NSpace>
      <div class="header-actions">
        <NButtonGroup size="tiny">
          <NButton quaternary @click="zoomOut" title="缩小"><template #icon><NIcon size="12"><IconZoomOut /></NIcon></template></NButton>
          <NButton quaternary @click="zoomIn" title="放大"><template #icon><NIcon size="12"><IconZoomIn /></NIcon></template></NButton>
          <NButton quaternary @click="resetView" title="适配视图"><template #icon><NIcon size="12"><IconFit /></NIcon></template>适配</NButton>
          <NButton quaternary @click="load3DView" title="重置"><template #icon><NIcon size="12"><IconReset /></NIcon></template></NButton>
        </NButtonGroup>
        <NButtonGroup size="tiny" style="margin-left: 6px">
          <NButton quaternary :type="editMode ? 'primary' : 'default'" @click="toggleEditMode" title="编辑模式（移动/旋转/缩放零件）"><template #icon><NIcon size="12"><IconEdit /></NIcon></template>编辑</NButton>
          <NButton quaternary :type="labelsVisible ? 'primary' : 'default'" @click="toggleLabels" title="切换标签"><template #icon><NIcon size="12"><IconMove /></NIcon></template>标签</NButton>
          <NButton quaternary :type="gridVisible ? 'primary' : 'default'" @click="toggleGrid">网格</NButton>
          <NButton v-if="xr.vrSupported.value" quaternary @click="() => {}" title="VR 沉浸模式"><template #icon><NIcon size="12"><IconVR /></NIcon></template>VR</NButton>
        </NButtonGroup>
      </div>
    </div>

    <div class="view-legend">
      <NSpace :size="14" :wrap="false" align="center">
        <span class="legend-item"><span class="legend-dot legend-dot-core" style="background:#38bdf8" />BOM根</span>
        <span class="legend-item"><span class="legend-dot legend-dot-core" style="background:#a78bfa" />子系统</span>
        <span class="legend-item"><span class="legend-dot" style="background:#38bdf8" />组件</span>
        <span class="legend-item"><span class="legend-dot legend-dot-sphere" style="background:#818cf8" />零件</span>
        <span class="legend-item"><span class="legend-dot legend-dot-sphere" style="background:#fbbf24" />关键件</span>
        <span class="legend-item"><span class="legend-dot legend-dot-pkg" />辅材包</span>
        <span class="hint">🖱️ 拖动旋转 · 滚轮缩放 · 点击选中 · 右键平移</span>
      </NSpace>
    </div>

    <div ref="containerRef" class="view-canvas">
      <div v-if="showEmpty" class="view-state-wrapper">
        <ViewState :empty="true" empty-description="请先选择 BOM 加载 3D 组装视图" :loading="false" :error="null" />
      </div>
      <div v-else-if="showError" class="view-state-wrapper">
        <ViewState :error="error" :loading="false" :empty="false" @retry="load3DView" />
      </div>
      <div v-else-if="showLoading" class="view-state-wrapper">
        <div class="loading-content">
          <NSpin size="large" />
          <span class="canvas-loading-text">3D 组装视图加载中...</span>
        </div>
      </div>
      <template v-else>
        <div v-if="hoverInfo" class="hover-info">{{ hoverInfo }}</div>
        <div v-if="editMode" class="edit-mode-banner">编辑模式：拖拽坐标轴移动零件 · W=移动 E=旋转 R=缩放</div>
        <div v-if="selectedEntry" class="selected-info">
          <div class="info-header">
            <span class="info-name">{{ selectedEntry.node.name || selectedEntry.node.code }}</span>
            <NTag v-if="selectedEntry.node.node_type === 'root'" size="tiny" type="primary" :bordered="false">根节点</NTag>
            <NTag v-else-if="selectedEntry.node.node_type === 'subsystem'" size="tiny" class="legend-subsystem" :bordered="false">子系统</NTag>
            <NTag v-if="selectedEntry.node.is_key_part" size="tiny" type="warning" :bordered="false">关键件</NTag>
            <NTag v-if="selectedEntry.node.is_critical" size="tiny" type="error" :bordered="false">关键</NTag>
          </div>
          <div class="info-grid">
            <div><span class="info-label">编码</span><span :title="selectedEntry.node.code">{{ selectedEntry.node.code }}</span></div>
            <div><span class="info-label">规格</span><span :title="selectedEntry.node.spec || '—'">{{ selectedEntry.node.spec || '—' }}</span></div>
            <div><span class="info-label">数量</span><span>{{ selectedEntry.node.quantity }} {{ selectedEntry.node.unit }}</span></div>
            <div><span class="info-label">类型</span><span>{{ selectedEntry.node.material_type || selectedEntry.node.node_type }}</span></div>
            <div><span class="info-label">制作</span><span>{{ selectedEntry.node.make_or_buy || '—' }}</span></div>
            <div><span class="info-label">位号</span><span :title="selectedEntry.node.position_no || '—'">{{ selectedEntry.node.position_no || '—' }}</span></div>
            <div v-if="selectedEntry.node.process_stage"><span class="info-label">工序</span><span>{{ selectedEntry.node.process_stage }}</span></div>
            <div v-if="selectedEntry.node.workstation"><span class="info-label">工位</span><span>{{ selectedEntry.node.workstation }}</span></div>
            <div v-if="selectedEntry.isProcedural === false && !selectedEntry.loaded"><span class="info-label">模型</span><span style="color:#f59e0b">加载中...</span></div>
            <div v-else-if="selectedEntry.isProcedural === false"><span class="info-label">模型</span><span style="color:#10b981">已加载</span></div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.view3d-view { flex: 1 1 auto; height: 0; min-height: 0; width: 100%; display: flex; flex-direction: column; background: var(--color-bg-base); overflow: hidden; position: relative; }
.view-header { display: flex; align-items: center; justify-content: space-between; padding: 8px 16px; background: var(--color-bg-elevated); border-bottom: 1px solid var(--border-color); flex-shrink: 0; gap: 12px; flex-wrap: wrap; position: relative; z-index: 100; }
.view-title { font-size: 14px; font-weight: 600; color: var(--text-primary); display: flex; align-items: center; white-space: nowrap; }
.view-title-icon { margin-right: 6px; vertical-align: -2px; color: var(--color-primary); }
.header-actions { display: flex; gap: 4px; margin-left: auto; align-items: center; }
.view-legend { display: flex; align-items: center; padding: 6px 16px; background: var(--color-bg-elevated); border-bottom: 1px solid var(--border-color); flex-shrink: 0; gap: 14px; flex-wrap: wrap; }
.legend-item { display: inline-flex; align-items: center; gap: 5px; font-weight: 500; font-size: 12px; color: var(--text-secondary); white-space: nowrap; }
.legend-dot { width: 10px; height: 10px; border-radius: 3px; flex-shrink: 0; }
.legend-dot-core { border-radius: 50%; box-shadow: 0 0 6px currentColor; }
.legend-dot-hex { border-radius: 2px; clip-path: polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%); }
.legend-dot-sphere { border-radius: 50%; }
.legend-dot-pkg { width: 12px; height: 10px; border-radius: 2px; border: 1.5px dashed #fbbf24; background: rgba(251,191,36,0.15); }
.legend-subsystem { background: rgba(167,139,250,0.2); color: #a78bfa; }
html[data-theme="dark"] .legend-subsystem, html:not([data-theme="light"]) .legend-subsystem { background: rgba(167,139,250,0.2); color: #c4b5fd; }
.fps-tag { background: rgba(16,185,129,0.15); color: #10b981; font-variant-numeric: tabular-nums; }
.hint { margin-left: auto; color: var(--text-tertiary); font-size: 12px; font-weight: 500; white-space: nowrap; }
.view-canvas { flex: 1 1 auto; min-height: 0; overflow: hidden; background: #060b18; position: relative; cursor: grab; user-select: none; }
html[data-theme="light"] .view-canvas { background: #f1f5f9; }
.view-state-wrapper { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; background: var(--color-bg-base); z-index: 5; }
.loading-content { display: flex; flex-direction: column; align-items: center; gap: 12px; }
.canvas-loading-text { font-size: 13px; color: var(--text-secondary); }
.hover-info { position: absolute; top: 12px; left: 12px; padding: 6px 12px; background: var(--color-bg-elevated); color: var(--text-primary); font-size: 12px; border-radius: 6px; border: 1px solid var(--border-color); pointer-events: none; z-index: 10; box-shadow: var(--shadow-md); max-width: 60%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.edit-mode-banner { position: absolute; top: 12px; right: 12px; padding: 6px 14px; background: rgba(99,102,241,0.9); color: #fff; font-size: 12px; font-weight: 600; border-radius: 6px; pointer-events: none; z-index: 10; }
.selected-info { position: absolute; bottom: 16px; left: 16px; padding: 12px; background: var(--color-bg-elevated); border-radius: 8px; box-shadow: var(--shadow-lg); border: 1px solid var(--border-color); min-width: 260px; max-width: 360px; z-index: 10; }
.info-header { display: flex; align-items: center; gap: 6px; margin-bottom: 10px; flex-wrap: wrap; }
.info-name { font-size: 13px; font-weight: 600; color: var(--text-primary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 180px; }
.info-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 6px 12px; font-size: 11px; }
.info-grid > div { display: flex; flex-direction: column; gap: 1px; min-width: 0; }
.info-label { color: var(--text-tertiary); font-size: 11px; font-weight: 500; }
.info-grid span:last-child { color: var(--text-primary); font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
@media (max-width: 768px) {
  .view-header { padding: 8px 12px; }
  .hint { display: none; }
  .selected-info { min-width: auto; width: calc(100% - 32px); max-width: none; left: 16px; right: 16px; }
}
</style>

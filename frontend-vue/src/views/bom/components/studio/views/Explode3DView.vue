<script setup lang="ts">
import { ref, h, computed, watch, onMounted, onBeforeUnmount, nextTick, shallowRef } from 'vue'
import { NButton, NIcon, NSlider, NTag, NSpace, NSpin, NButtonGroup } from 'naive-ui'
import ViewState from '../components/ViewState.vue'
import { useBomStudioStore } from '@/stores/bomStudio'
import type { BOMItemTreeNode } from '@/stores/bomStudio'
import * as THREE from 'three'
import { useThreeEngine } from '../three/useThreeEngine'
import {
  createNodeMesh,
  calculateExplodeLayout,
  setMeshSelected,
  setMeshHover,
  disposeMeshEntry,
  getNodeColor,
  createFastConnection,
  createLevelPlatform,
  createLevelLabel,
  createLevelBadge,
  createDepthRuler,
  LEVEL_COLOR_MAP,
  type MeshEntry,
  type FastConnection,
} from '../three/BomMeshFactory'
import { useTransformControls } from '../three/useTransformControls'
import { useAutoRefreshBomData } from '@/composables/useBomDataSync'

const store = useBomStudioStore()

const loading = ref(false)
const error = ref('')
const graphRendered = ref(false)
const explodeFactor = ref(1)
const animating = ref(false)
const selectedEntry = shallowRef<MeshEntry | null>(null)
const hoveredEntry = shallowRef<MeshEntry | null>(null)
const editMode = ref(false)
const fps = ref(0)
let fpsFrames = 0
let fpsLastTime = performance.now()
let initAttempts = 0
let initRetryTimer: ReturnType<typeof setTimeout> | null = null
let animationFrameId = 0

const containerRef = ref<HTMLDivElement | null>(null)
const engine = useThreeEngine(containerRef)
const transformCtrl = useTransformControls(engine.camera, () => engine.getDomElement(), engine.controls)

const meshEntries: MeshEntry[] = []
const entryMap = new Map<string, MeshEntry>()
const levelPlatforms: THREE.Group[] = []
const levelLabels: THREE.Sprite[] = []
const levelBadges: THREE.Sprite[] = []
let depthRulerObj: THREE.Group | null = null
interface ConnectorLink { conn: FastConnection; fromId: string; toId: string }

const connectors: ConnectorLink[] = []
let pointerMoveHandler: ((e: PointerEvent) => void) | null = null
let clickHandler: ((e: MouseEvent) => void) | null = null
let assembledPositions = new Map<string, THREE.Vector3>()
let explodedPositions = new Map<string, THREE.Vector3>()

const IconCube = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z' }),
  h('polyline', { points: '3.27 6.96 12 12.01 20.73 6.96' }), h('line', { x1: '12', y1: '22.08', x2: '12', y2: '12' }),
])
const IconExpand = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '15 3 21 3 21 9' }), h('polyline', { points: '9 21 3 21 3 15' }), h('line', { x1: '21', y1: '3', x2: '14', y2: '10' }), h('line', { x1: '3', y1: '21', x2: '10', y2: '14' }),
])
const IconCompress = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '4 14 10 14 10 20' }), h('polyline', { points: '20 10 14 10 14 4' }), h('line', { x1: '14', y1: '10', x2: '21', y2: '3' }), h('line', { x1: '3', y1: '21', x2: '10', y2: '14' }),
])
const IconPlay = () => h('svg', { viewBox: '0 0 24 24', fill: 'currentColor', stroke: 'none' }, [h('polygon', { points: '5,3 19,12 5,21' })])
const IconReset = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '1 4 1 10 7 10' }), h('path', { d: 'M3.51 15a9 9 0 1 0 2.13-9.36L1 10' }),
])
const IconEdit = () => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('path', { d: 'M12 20h9' }), h('path', { d: 'M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z' }),
])

useAutoRefreshBomData('explode-3d-view', () => {
  if (store.bomItemTree && store.viewMode === 'explode-3d') load3DView()
})

function easeInOutCubic(t: number) { return t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2 }

function clearScene() {
  cancelAnimationFrame(animationFrameId)
  animating.value = false
  meshEntries.forEach(e => disposeMeshEntry(e))
  meshEntries.length = 0
  entryMap.clear()
  connectors.forEach(c => {
    engine.scene.value?.remove(c.conn.group)
    c.conn.dispose()
  })
  connectors.length = 0
  assembledPositions.clear()
  explodedPositions.clear()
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

function updateMeshPositions(factor: number) {
  for (const entry of meshEntries) {
    const assemblePos = assembledPositions.get(entry.node.id)
    const explodePos = explodedPositions.get(entry.node.id)
    if (assemblePos && explodePos) {
      entry.group.position.lerpVectors(assemblePos, explodePos, factor)
    }
  }
  for (const { conn, fromId, toId } of connectors) {
    const fromEntry = entryMap.get(fromId)
    const toEntry = entryMap.get(toId)
    if (fromEntry && toEntry) {
      conn.update(fromEntry.group.position, toEntry.group.position)
    }
  }
}

function buildScene() {
  const scn = engine.scene.value
  if (!scn || !store.bomItemTree) return
  const dark = document.documentElement.getAttribute('data-theme') !== 'light'
  clearScene()

  const assembleLayout = calculateExplodeLayout(store.bomItemTree, 0)
  const explodeLayout = calculateExplodeLayout(store.bomItemTree, explodeFactor.value)

  const transformMap = new Map<string, { pos: [number, number, number]; rot: [number, number, number]; scl: [number, number, number] }>()

  const depthMap = new Map<string, number>()
  for (const nodeData of explodeLayout) {
    let depth = 0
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
  const depthGroups = new Map<number, { count: number; maxRadiusXZ: number; avgY: number }>()
  for (const n of explodeLayout) {
    const d = n.depth
    if (!depthGroups.has(d)) depthGroups.set(d, { count: 0, maxRadiusXZ: 0, avgY: 0 })
    const g = depthGroups.get(d)!
    g.count++
    g.maxRadiusXZ = Math.max(g.maxRadiusXZ, Math.hypot(n.position.x, n.position.z))
    g.avgY += n.position.y
  }
  for (const g of depthGroups.values()) g.avgY /= g.count
  const maxDepth = Math.max(...Array.from(depthGroups.keys()), 0)

  for (const [depth, info] of depthGroups.entries()) {
    const platformRadius = Math.max(info.maxRadiusXZ + 3, 6)
    const platform = createLevelPlatform(depth, platformRadius, dark)
    platform.position.y = info.avgY - 1.6
    scn.add(platform)
    levelPlatforms.push(platform)
  }

  const layoutMinX = Math.min(...explodeLayout.map(n => n.position.x))
  const ruler = createDepthRuler(maxDepth, LEVEL_HEIGHT, dark)
  ruler.position.set(layoutMinX - 14, 0, 0)
  scn.add(ruler)
  depthRulerObj = ruler

  for (let d = 0; d <= maxDepth; d++) {
    const info = depthGroups.get(d)
    if (!info) continue
    const labelText = levelNames[d] ?? `L${d}`
    const color = levelColorMap[d] ?? 0x6b7cff
    const label = createLevelLabel(labelText, color, dark)
    label.position.set(layoutMinX - 22, info.avgY, 0)
    scn.add(label)
    levelLabels.push(label)
  }

  // ====== 节点 + 连接线 ======
  for (let i = 0; i < assembleLayout.length; i++) {
    const aPos = assembleLayout[i].position
    const ePos = explodeLayout[i].position
    const node = assembleLayout[i].node
    const nodeDepth = depthMap.get(node.id) ?? 0
    const entry = createNodeMesh(node, { dark, showLabel: true })
    entry.group.position.copy(ePos)
    if (transformMap.has(node.id)) {
      const t = transformMap.get(node.id)!
      entry.group.position.set(...t.pos)
      entry.group.rotation.set(...t.rot)
      entry.group.scale.set(...t.scl)
    }
    scn.add(entry.group)
    meshEntries.push(entry)
    entryMap.set(node.id, entry)
    assembledPositions.set(node.id, aPos.clone())
    explodedPositions.set(node.id, ePos.clone())

    // 层级徽章 L0/L1/L2/...
    const badgeColor = LEVEL_COLOR_MAP[nodeDepth] ?? 0x6b7cff
    const badge = createLevelBadge(nodeDepth, badgeColor, dark)
    badge.position.set(ePos.x, ePos.y + 3.2, ePos.z)
    scn.add(badge)
    levelBadges.push(badge)
  }

  for (const nodeData of explodeLayout) {
    if (nodeData.parentId) {
      const fromEntry = entryMap.get(nodeData.parentId)
      const toEntry = entryMap.get(nodeData.node.id)
      if (fromEntry && toEntry) {
        const connColor = getNodeColor(fromEntry.node)
        const conn = createFastConnection(dark, connColor, 0.028, 0, 'clean')
        conn.update(fromEntry.group.position, toEntry.group.position)
        scn.add(conn.group)
        connectors.push({ conn, fromId: nodeData.parentId, toId: nodeData.node.id })
      }
    }
  }

  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      const allObjs = [
        ...meshEntries.map(e => e.group),
        ...connectors.map(c => c.conn.group),
        ...levelPlatforms,
        ...levelLabels,
        ...levelBadges,
        depthRulerObj,
      ].filter(Boolean) as THREE.Object3D[]
      engine.zoomToFit(allObjs, { direction: new THREE.Vector3(0.55, 0.72, 0.55).normalize(), padding: 1.4 })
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
            const id = obj.userData.bomItemId
            if (id) { found = entryMap.get(id) || null; break }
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
          while (obj) { if (obj.userData.bomItemId) { foundId = obj.userData.bomItemId; break } obj = obj.parent }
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

    buildScene()
  } catch (e: any) {
    console.error('[Explode3D] init failed:', e)
    error.value = e?.message || '3D 拆解视图初始化失败'
    graphRendered.value = false
  }
}

function selectPart(id: string | null) {
  if (selectedEntry.value) setMeshSelected(selectedEntry.value, false)
  selectedEntry.value = id ? entryMap.get(id) || null : null
  if (selectedEntry.value) {
    setMeshSelected(selectedEntry.value, true)
    store.selectItem(id)
    if (editMode.value) transformCtrl.selectAndAttach(selectedEntry.value.group)
    engine.focusOnObject(selectedEntry.value.group)
  } else {
    transformCtrl.detach()
    store.selectItem(null)
  }
}

function setExplode(val: number) {
  explodeFactor.value = val
  store.setExplodeFactor(val)
  if (!animating.value) updateMeshPositions(val)
}

function animateExplode(target: number) {
  cancelAnimationFrame(animationFrameId)
  animating.value = true
  const start = explodeFactor.value
  const startTime = performance.now()
  const duration = 600
  const step = () => {
    const elapsed = performance.now() - startTime
    const t = Math.min(1, elapsed / duration)
    const eased = easeInOutCubic(t)
    const val = start + (target - start) * eased
    explodeFactor.value = val
    updateMeshPositions(val)
    if (t < 1) {
      animationFrameId = requestAnimationFrame(step)
    } else {
      animating.value = false
      explodeFactor.value = target
      updateMeshPositions(target)
      store.setExplodeFactor(target)
    }
  }
  animationFrameId = requestAnimationFrame(step)
}

function resetView() {
  buildScene()
  transformCtrl.detach()
  selectedEntry.value = null
}

function toggleEditMode() {
  editMode.value = !editMode.value
  if (!editMode.value) {
    transformCtrl.detach()
    const states = meshEntries
      .filter(e => {
        const p = e.group.position, r = e.group.rotation, s = e.group.scale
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

async function load3DView() {
  if (!store.currentBomId) { error.value = '请先选择 BOM'; return }
  loading.value = true
  error.value = ''
  try {
    if (!store.bomItemTree) await store.loadBOMItemTree(store.currentBomId)
    const saved = store.getScene3DState()
    if (saved.explodeFactor !== undefined) explodeFactor.value = saved.explodeFactor
    await nextTick()
    initScene()
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

const stats = computed(() => {
  if (!store.bomItemTree) return { total: 0, keyParts: 0, critical: 0 }
  let total = 0, keyParts = 0, critical = 0
  const walk = (node: BOMItemTreeNode) => {
    total++
    if (node.is_key_part) keyParts++
    if (node.is_critical) critical++
    node.children?.forEach(c => walk(c))
  }
  walk(store.bomItemTree)
  return { total, keyParts, critical }
})

const showLoading = computed(() => loading.value || (!graphRendered.value && !error.value))
const showEmpty = computed(() => !store.currentBomId)
const showError = computed(() => !!error.value)
const hoverInfo = computed(() => hoveredEntry.value ? `${hoveredEntry.value.node.name || hoveredEntry.value.node.code} · ×${hoveredEntry.value.node.quantity}${hoveredEntry.value.node.unit || ''}` : '')

watch(() => store.currentBomId, () => load3DView())
watch(() => store.bomDataRevision, () => { if (store.currentBomId) nextTick(() => { clearScene(); buildScene() }) })
watch(() => store.crossViewSelectedItemId, (newId) => {
  if (newId && meshEntries.length > 0) selectPart(newId)
})

onMounted(() => setTimeout(load3DView, 200))

onBeforeUnmount(() => {
  store.save3DStateToLocalStorage()
  cancelAnimationFrame(animationFrameId)
  if (pointerMoveHandler && engine.getDomElement()) engine.getDomElement()!.removeEventListener('pointermove', pointerMoveHandler)
  if (clickHandler && engine.getDomElement()) engine.getDomElement()!.removeEventListener('click', clickHandler)
  transformCtrl.dispose()
  clearScene()
  engine.dispose()
  if (initRetryTimer) clearTimeout(initRetryTimer)
})
</script>

<template>
  <div class="explode-3d-view">
    <div class="view-header">
      <span class="view-title">
        <NIcon size="16" class="view-title-icon"><IconCube /></NIcon>
        3D 拆解视图
      </span>
      <NSpace :size="6" :wrap-item="false">
        <NTag v-if="store.currentBomNode" size="small" type="info" :bordered="false">{{ store.currentBomNode.bom.bom_no }}</NTag>
        <NTag size="small" :bordered="false">部件 {{ stats.total }}</NTag>
        <NTag v-if="stats.keyParts" size="small" type="warning" :bordered="false">关键件 {{ stats.keyParts }}</NTag>
        <NTag v-if="stats.critical" size="small" type="error" :bordered="false">关键 {{ stats.critical }}</NTag>
        <NTag v-if="fps > 0" size="tiny" :bordered="false" class="fps-tag">{{ fps }} FPS</NTag>
      </NSpace>
      <div class="header-actions">
        <NButtonGroup size="tiny">
          <NButton quaternary @click="animateExplode(0)" title="一键组装"><template #icon><NIcon size="12"><IconCompress /></NIcon></template>组装</NButton>
          <NButton quaternary @click="animateExplode(1)" title="一键拆解"><template #icon><NIcon size="12"><IconExpand /></NIcon></template>拆解</NButton>
          <NButton quaternary @click="() => { animateExplode(explodeFactor > 0.5 ? 0 : 1) }" title="播放拆解动画"><template #icon><NIcon size="12"><IconPlay /></NIcon></template>播放</NButton>
          <NButton quaternary @click="resetView" title="重置"><template #icon><NIcon size="12"><IconReset /></NIcon></template></NButton>
        </NButtonGroup>
        <NButtonGroup size="tiny" style="margin-left:6px">
          <NButton quaternary :type="editMode ? 'primary' : 'default'" @click="toggleEditMode" title="编辑模式"><template #icon><NIcon size="12"><IconEdit /></NIcon></template>编辑</NButton>
        </NButtonGroup>
      </div>
    </div>

    <div class="slider-bar">
      <NIcon size="14" class="slider-icon slider-icon-assemble"><IconCompress /></NIcon>
      <NSlider v-model:value="explodeFactor" :min="0" :max="1" :step="0.01" :disabled="animating" @update:value="setExplode" class="explode-slider" :tooltip="false" />
      <NIcon size="14" class="slider-icon slider-icon-explode"><IconExpand /></NIcon>
      <span class="factor-label">{{ Math.round(explodeFactor * 100) }}%</span>
    </div>

    <div ref="containerRef" class="view-canvas">
      <div v-if="showEmpty" class="view-state-wrapper">
        <ViewState :empty="true" empty-description="请先选择 BOM 加载 3D 拆解视图" :loading="false" :error="null" />
      </div>
      <div v-else-if="showError" class="view-state-wrapper">
        <ViewState :error="error" :loading="false" :empty="false" @retry="load3DView" />
      </div>
      <div v-else-if="showLoading" class="view-state-wrapper">
        <div class="loading-content"><NSpin size="large" /><span class="canvas-loading-text">3D 拆解视图加载中...</span></div>
      </div>
      <template v-else>
        <div v-if="hoverInfo" class="hover-info">{{ hoverInfo }}</div>
        <div v-if="animating" class="anim-banner">动画播放中...</div>
        <div v-if="editMode" class="edit-mode-banner">编辑模式：拖拽坐标轴移动零件 · W=移动 E=旋转 R=缩放</div>
        <div v-if="selectedEntry" class="selected-info">
          <div class="info-header">
            <span class="info-name">{{ selectedEntry.node.name || selectedEntry.node.code }}</span>
            <NTag v-if="selectedEntry.node.is_key_part" size="tiny" type="warning" :bordered="false">关键件</NTag>
          </div>
          <div class="info-grid">
            <div><span class="info-label">编码</span><span :title="selectedEntry.node.code">{{ selectedEntry.node.code }}</span></div>
            <div><span class="info-label">数量</span><span>{{ selectedEntry.node.quantity }} {{ selectedEntry.node.unit }}</span></div>
            <div><span class="info-label">规格</span><span :title="selectedEntry.node.spec || '—'">{{ selectedEntry.node.spec || '—' }}</span></div>
            <div><span class="info-label">类型</span><span>{{ selectedEntry.node.material_type || '—' }}</span></div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.explode-3d-view { flex:1 1 auto; height:0; min-height:0; width:100%; display:flex; flex-direction:column; background:var(--color-bg-base); overflow:hidden; position:relative; }
.view-header { display:flex; align-items:center; justify-content:space-between; padding:8px 16px; background:var(--color-bg-elevated); border-bottom:1px solid var(--border-color); flex-shrink:0; gap:12px; flex-wrap:wrap; position:relative; z-index:100; }
.view-title { font-size:14px; font-weight:600; color:var(--text-primary); display:flex; align-items:center; white-space:nowrap; }
.view-title-icon { margin-right:6px; vertical-align:-2px; color:var(--color-primary); }
.header-actions { display:flex; gap:4px; margin-left:auto; }
.slider-bar { display:flex; align-items:center; gap:10px; padding:8px 16px; background:var(--color-bg-elevated); border-bottom:1px solid var(--border-color); flex-shrink:0; }
.slider-icon { color:var(--text-secondary); flex-shrink:0; }
.slider-icon-assemble { color:#22c55e; }
.slider-icon-explode { color:#f59e0b; }
.explode-slider { flex:1; }
.factor-label { font-size:12px; font-weight:600; color:var(--text-secondary); min-width:40px; text-align:right; font-variant-numeric:tabular-nums; }
.fps-tag { background:rgba(16,185,129,0.15); color:#10b981; font-variant-numeric:tabular-nums; }
.view-canvas { flex:1 1 auto; min-height:0; overflow:hidden; background:#060b18; position:relative; cursor:grab; user-select:none; }
html[data-theme="light"] .view-canvas { background:#f8fafc; }
.view-state-wrapper { position:absolute; inset:0; display:flex; align-items:center; justify-content:center; background:var(--color-bg-base); z-index:5; }
.loading-content { display:flex; flex-direction:column; align-items:center; gap:12px; }
.canvas-loading-text { font-size:13px; color:var(--text-secondary); }
.hover-info { position:absolute; top:12px; left:12px; padding:6px 12px; background:var(--color-bg-elevated); color:var(--text-primary); font-size:12px; border-radius:6px; border:1px solid var(--border-color); pointer-events:none; z-index:10; box-shadow:var(--shadow-md); max-width:60%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.anim-banner { position:absolute; top:12px; right:12px; padding:6px 14px; background:rgba(245,158,11,0.9); color:#fff; font-size:12px; font-weight:600; border-radius:6px; pointer-events:none; z-index:10; }
.edit-mode-banner { position:absolute; top:44px; right:12px; padding:6px 14px; background:rgba(99,102,241,0.9); color:#fff; font-size:12px; font-weight:600; border-radius:6px; pointer-events:none; z-index:10; }
.selected-info { position:absolute; bottom:16px; left:16px; padding:12px; background:var(--color-bg-elevated); border-radius:8px; box-shadow:var(--shadow-lg); border:1px solid var(--border-color); min-width:220px; max-width:320px; z-index:10; }
.info-header { display:flex; align-items:center; gap:6px; margin-bottom:8px; }
.info-name { font-size:13px; font-weight:600; color:var(--text-primary); overflow:hidden; text-overflow:ellipsis; white-space:nowrap; max-width:160px; }
.info-grid { display:grid; grid-template-columns:repeat(2,1fr); gap:6px 12px; font-size:11px; }
.info-grid > div { display:flex; flex-direction:column; gap:1px; min-width:0; }
.info-label { color:var(--text-tertiary); font-size:11px; font-weight:500; }
.info-grid span:last-child { color:var(--text-primary); font-weight:500; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
@media (max-width:768px) {
  .view-header { padding:8px 12px; }
  .selected-info { min-width:auto; width:calc(100% - 32px); max-width:none; left:16px; right:16px; }
}
</style>

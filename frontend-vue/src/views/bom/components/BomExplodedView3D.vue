<script setup lang="ts">
/**
 * BomExplodedView3D.vue
 * BOM 拆解图 3D 视图（基于 Three.js 真实数据，自动降级 SVG 平面投影）
 * 用法：<BomExplodedView3D :bom-id="bid" @select="onSelect" />
 */
import { ref, onMounted, onBeforeUnmount, watch, shallowRef, markRaw } from 'vue'
import { NSpin, NButton, NTag, NEmpty, NSlider } from 'naive-ui'
import { bomVisualAPI, type ExplodedResult, type ExplodedPart } from '@/api/bom-visual'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

const props = defineProps<{ bomId: string }>()
const emit = defineEmits<{ select: [bomItemId: string] }>()

const loading = ref(false)
const error = ref('')
const result = ref<ExplodedResult | null>(null)
const explodeFactor = ref(0)
const selectedId = ref<string | null>(null)
const useFallback = ref(false)
const hoverInfo = ref('')

const canvasRef = ref<HTMLCanvasElement | null>(null)
const containerRef = ref<HTMLDivElement | null>(null)

// shallowRef + markRaw 防止 Vue 响应式系统包裹 THREE 对象
const sceneRef = shallowRef<THREE.Scene | null>(null)
const rendererRef = shallowRef<THREE.WebGLRenderer | null>(null)
const cameraRef = shallowRef<THREE.PerspectiveCamera | null>(null)
const controlsRef = shallowRef<OrbitControls | null>(null)
const meshesRef = shallowRef<Array<{ mesh: THREE.Mesh; basePos: THREE.Vector3; dir: THREE.Vector3; part: ExplodedPart }>>([])
let animationId = 0
let raycaster: THREE.Raycaster | null = null
let mouse: THREE.Vector2 | null = null

async function load() {
  if (!props.bomId) return
  loading.value = true
  error.value = ''
  try {
    const res = await bomVisualAPI.getExplodedParts(props.bomId)
    const data = res
    if (!data || !data.parts || !Array.isArray(data.parts)) {
      throw new Error('未获取到拆解数据')
    }
    result.value = data
    await nextFrame()
    if (!useFallback.value) initScene()
  } catch (e: any) {
    error.value = e?.message || '加载失败'
    result.value = null
  } finally {
    loading.value = false
  }
}

function nextFrame() {
  return new Promise<void>(r => requestAnimationFrame(() => r()))
}

function disposeMesh(m: THREE.Mesh) {
  m.geometry.dispose()
  const mat = m.material
  if (Array.isArray(mat)) mat.forEach(x => x.dispose())
  else mat.dispose()
}

function disposeScene() {
  if (animationId) cancelAnimationFrame(animationId)
  animationId = 0
  if (controlsRef.value) { controlsRef.value.dispose(); controlsRef.value = null }
  meshesRef.value.forEach(({ mesh }) => disposeMesh(mesh))
  meshesRef.value = []
  if (rendererRef.value) {
    rendererRef.value.dispose()
    rendererRef.value.forceContextLoss()
    rendererRef.value = null
  }
  sceneRef.value = null
  cameraRef.value = null
  raycaster = null
  mouse = null
}

function initScene() {
  if (!canvasRef.value || !containerRef.value || !result.value) return
  try {
    const w = containerRef.value.clientWidth || 600
    const h = containerRef.value.clientHeight || 400

    const scene = new THREE.Scene()
    scene.background = new THREE.Color(0xf8fafc)
    const camera = new THREE.PerspectiveCamera(60, w / h, 0.1, 1000)
    camera.position.set(6, 6, 6)
    camera.lookAt(0, 0, 0)

    const renderer = new THREE.WebGLRenderer({ canvas: canvasRef.value, antialias: true, alpha: false })
    renderer.setSize(w, h)
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))

    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enableDamping = true
    controls.dampingFactor = 0.08
    controls.minDistance = 2
    controls.maxDistance = 20

    // 光源
    scene.add(new THREE.AmbientLight(0xffffff, 0.6))
    const dirLight = new THREE.DirectionalLight(0xffffff, 0.8)
    dirLight.position.set(5, 10, 7)
    scene.add(dirLight)

    // 中心参考体（产品外壳占位）
    const centerGeom = new THREE.BoxGeometry(0.6, 0.6, 0.6)
    const centerMat = new THREE.MeshStandardMaterial({ color: 0x1e293b, transparent: true, opacity: 0.25 })
    scene.add(new THREE.Mesh(centerGeom, centerMat))

    // 部件网格
    const meshes: Array<{ mesh: THREE.Mesh; basePos: THREE.Vector3; dir: THREE.Vector3; part: ExplodedPart }> = []
    for (const p of result.value.parts) {
      const size = p.geometry?.size ?? [0.5, 0.5, 0.5]
      const color = p.geometry?.color ?? '#94a3b8'
      const shape = p.geometry?.shape ?? 'box'
      let geom: THREE.BufferGeometry
      if (shape === 'cylinder') {
        geom = new THREE.CylinderGeometry(size[0], size[1], size[2], 24)
      } else if (shape === 'sphere') {
        geom = new THREE.SphereGeometry(size[0], 24, 24)
      } else {
        geom = new THREE.BoxGeometry(size[0], size[1], size[2])
      }
      const mat = new THREE.MeshStandardMaterial({
        color: new THREE.Color(color),
        metalness: 0.2,
        roughness: 0.6,
        emissive: new THREE.Color(0x000000),
        emissiveIntensity: 0,
      })
      const mesh = new THREE.Mesh(geom, mat)
      mesh.userData.bomItemId = p.bom_item_id
      const basePos = new THREE.Vector3(p.position[0], p.position[1], p.position[2])
      mesh.position.copy(basePos)
      const dir = new THREE.Vector3(p.direction[0], p.direction[1], p.direction[2]).normalize()
      scene.add(mesh)
      meshes.push({ mesh, basePos, dir, part: p })
    }

    sceneRef.value = markRaw(scene)
    rendererRef.value = markRaw(renderer)
    cameraRef.value = markRaw(camera)
    controlsRef.value = markRaw(controls)
    meshesRef.value = markRaw(meshes) as any
    raycaster = new THREE.Raycaster()
    mouse = new THREE.Vector2()

    // 鼠标交互
    const onPointer = (e: PointerEvent) => {
      if (!mouse || !raycaster || !cameraRef.value || !containerRef.value) return
      const rect = containerRef.value.getBoundingClientRect()
      mouse.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
      mouse.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
    }
    const onClick = () => {
      if (!mouse || !raycaster || !cameraRef.value) return
      raycaster.setFromCamera(mouse, cameraRef.value)
      const hits = raycaster.intersectObjects(meshesRef.value.map(m => m.mesh))
      if (hits.length) {
        const id = hits[0].object.userData.bomItemId as string
        const found = meshesRef.value.find(m => m.part.bom_item_id === id)
        if (found) {
          selectPart(id, found)
        }
      }
    }
    const onHover = () => {
      if (!mouse || !raycaster || !cameraRef.value) return
      raycaster.setFromCamera(mouse, cameraRef.value)
      const hits = raycaster.intersectObjects(meshesRef.value.map(m => m.mesh))
      if (hits.length) {
        const id = hits[0].object.userData.bomItemId as string
        const found = meshesRef.value.find(m => m.part.bom_item_id === id)
        hoverInfo.value = found ? `${found.part.item_no} · ${found.part.name}` : ''
      } else {
        hoverInfo.value = ''
      }
    }
    canvasRef.value!.addEventListener('pointermove', onPointer)
    canvasRef.value!.addEventListener('pointerdown', onPointer)
    canvasRef.value!.addEventListener('click', onClick)
    canvasRef.value!.addEventListener('pointermove', onHover)

    // 动画
    const animate = () => {
      animationId = requestAnimationFrame(animate)
      controls.update()
      // 应用 explodeFactor
      const factor = explodeFactor.value
      meshesRef.value.forEach(({ mesh, basePos, dir }) => {
        mesh.position.set(
          basePos.x + dir.x * factor * 2,
          basePos.y + dir.y * factor * 2,
          basePos.z + dir.z * factor * 2
        )
      })
      renderer.render(scene, camera)
    }
    animate()

    // resize
    const onResize = () => {
      if (!containerRef.value || !cameraRef.value || !rendererRef.value) return
      const nw = containerRef.value.clientWidth
      const nh = containerRef.value.clientHeight
      cameraRef.value.aspect = nw / nh
      cameraRef.value.updateProjectionMatrix()
      rendererRef.value.setSize(nw, nh)
    }
    window.addEventListener('resize', onResize)
    ;(scene as any).__onResize = onResize
  } catch (e: any) {
    console.warn('Three.js 初始化失败，降级到 SVG', e)
    useFallback.value = true
  }
}

function selectPart(id: string, _found: { mesh: THREE.Mesh; part: ExplodedPart }) {
  selectedId.value = id
  meshesRef.value.forEach(({ mesh }) => {
    const mat = mesh.material as THREE.MeshStandardMaterial
    mat.emissive.set(mesh.userData.bomItemId === id ? 0x4f8cff : 0x000000)
    mat.emissiveIntensity = mesh.userData.bomItemId === id ? 0.6 : 0
  })
  emit('select', id)
}

watch(() => props.bomId, load)
watch(explodeFactor, () => {
  // 动画循环会自动读取
})

onMounted(load)
onBeforeUnmount(() => {
  if (sceneRef.value && (sceneRef.value as any).__onResize) {
    window.removeEventListener('resize', (sceneRef.value as any).__onResize)
  }
  disposeScene()
})
</script>

<template>
  <div class="bom-explode-3d">
    <div v-if="!props.bomId" class="state-block">
      <NEmpty description="请先选择 BOM" />
    </div>

    <div v-else class="content">
      <div class="canvas-container" ref="containerRef">
        <canvas v-show="!useFallback" ref="canvasRef" class="three-canvas" />
        <div v-if="useFallback && result" class="fallback-svg">
          <svg viewBox="0 0 600 400" xmlns="http://www.w3.org/2000/svg">
            <g v-for="p in result.parts" :key="p.bom_item_id"
               :transform="`translate(${300 + p.position[0] * 30}, ${200 + p.position[2] * 30})`"
               @click="emit('select', p.bom_item_id)">
              <rect x="-25" y="-25" width="50" height="50" rx="6"
                    :fill="p.geometry?.color || '#94a3b8'"
                    :stroke="p.is_key ? '#ed8936' : 'transparent'"
                    stroke-width="2" />
              <text x="0" y="4" text-anchor="middle" fill="#fff" font-size="10">
                {{ p.item_no.slice(-4) }}
              </text>
            </g>
          </svg>
          <p class="fallback-hint">3D 不可用，已降级为 2D 投影</p>
        </div>
        <div v-if="loading" class="canvas-loading-overlay">
          <NSpin size="large" />
          <p style="margin-top:12px;color:#64748b;font-size:13px">正在加载 3D 拆解图…</p>
        </div>
        <div v-if="error" class="canvas-loading-overlay">
          <p style="color:#ef4444;font-size:13px;margin-bottom:12px">❌ {{ error }}</p>
          <NButton @click="load" type="primary" size="small">重试</NButton>
        </div>
        <NEmpty
          v-if="!loading && !error && (!result || !result.parts || result.parts.length === 0)"
          description="该 BOM 暂无物料数据"
          class="canvas-loading-overlay"
        />
        <div v-if="hoverInfo && !useFallback && !loading" class="hover-info">{{ hoverInfo }}</div>
      </div>

      <aside v-if="result && result.parts && result.parts.length > 0" class="control-panel">
        <h4>3D 拆解图</h4>
        <div class="meta">
          <NTag :bordered="false" type="info">BOM：{{ result.bom_no }}</NTag>
          <NTag :bordered="false" type="success">部件：{{ result.parts.length }}</NTag>
        </div>
        <div class="control-row">
          <label>拆解幅度</label>
          <NSlider v-model:value="explodeFactor" :min="0" :max="1" :step="0.01" />
          <span class="value">{{ (explodeFactor * 100).toFixed(0) }}%</span>
        </div>
        <div class="hint">
          <p>🖱️ 拖动旋转，滚轮缩放</p>
          <p>👆 点击部件查看详情</p>
        </div>
        <div class="legend">
          <NTag :color="{ color: '#5b8dff22', textColor: '#5b8dff' }">part</NTag>
          <NTag :color="{ color: '#48bb7822', textColor: '#48bb78' }">component</NTag>
          <NTag :color="{ color: '#f6ad5522', textColor: '#f6ad55' }">semi</NTag>
          <NTag :color="{ color: '#9f7aea22', textColor: '#9f7aea' }">package</NTag>
        </div>
        <div v-if="selectedId" class="selected-info">
          <h5>已选中</h5>
          <p v-for="p in result.parts.filter(x => x.bom_item_id === selectedId)" :key="p.bom_item_id">
            <strong>{{ p.item_no }}</strong> · {{ p.name }}<br />
            <small>数量: {{ p.quantity }} {{ p.unit }} · 类型: {{ p.item_type }}</small>
          </p>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.bom-explode-3d {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #f8fafc;
  color: #1f2937;
}
.state-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 16px;
  text-align: center;
  color: #64748b;
  gap: 12px;
  flex: 1;
}
.state-block.error { color: #dc2626; }
.content {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 0;
  flex: 1;
  min-height: 0;
}
@media (max-width: 1024px) {
  .content { grid-template-columns: 1fr; }
  .control-panel { max-height: 280px; }
}
.canvas-container {
  position: relative;
  background: #fff;
  overflow: hidden;
  min-height: 400px;
}
.canvas-loading-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(248, 250, 252, 0.85);
  backdrop-filter: blur(2px);
  z-index: 10;
}
.three-canvas {
  width: 100%;
  height: 100%;
  display: block;
}
.hover-info {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 6px 12px;
  background: rgba(15, 23, 42, 0.85);
  color: #fff;
  font-size: 12px;
  border-radius: 6px;
  pointer-events: none;
}
.fallback-svg {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
}
.fallback-svg svg { max-width: 600px; }
.fallback-hint { color: #64748b; font-size: 12px; margin-top: 8px; }
.control-panel {
  padding: 16px;
  background: #fff;
  border-left: 1px solid #e2e8f0;
  overflow-y: auto;
}
.control-panel h4 { margin: 0 0 12px; font-size: 14px; color: #1e293b; }
.meta { display: flex; gap: 6px; margin-bottom: 16px; flex-wrap: wrap; }
.control-row { margin-bottom: 16px; }
.control-row label { display: block; font-size: 12px; color: #64748b; margin-bottom: 6px; }
.value { display: inline-block; margin-top: 4px; font-size: 12px; color: #4f8cff; font-weight: 600; }
.hint { font-size: 12px; color: #64748b; line-height: 1.6; margin-bottom: 16px; }
.hint p { margin: 2px 0; }
.legend { display: flex; gap: 4px; flex-wrap: wrap; margin-bottom: 16px; }
.selected-info {
  padding: 12px;
  background: #f1f5f9;
  border-radius: 6px;
  font-size: 12px;
}
.selected-info h5 { margin: 0 0 8px; font-size: 13px; color: #1e293b; }
.selected-info p { margin: 0 0 4px; }
</style>

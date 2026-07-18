import { shallowRef, onBeforeUnmount } from 'vue'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { EffectComposer } from 'three/examples/jsm/postprocessing/EffectComposer.js'
import { RenderPass } from 'three/examples/jsm/postprocessing/RenderPass.js'
import { UnrealBloomPass } from 'three/examples/jsm/postprocessing/UnrealBloomPass.js'
import { ShaderPass } from 'three/examples/jsm/postprocessing/ShaderPass.js'
import { FXAAShader } from 'three/examples/jsm/shaders/FXAAShader.js'
import { OutputPass } from 'three/examples/jsm/postprocessing/OutputPass.js'

export interface UseThreeEngineOptions {
  backgroundColor?: number
  fov?: number
  near?: number
  far?: number
  enableShadows?: boolean
  enableBloom?: boolean
  cameraPosition?: THREE.Vector3
  minDistance?: number
  maxDistance?: number
  gridSize?: number
  gridDivisions?: number
}

export interface InitOptions {
  cameraPosition?: THREE.Vector3
  minDistance?: number
  maxDistance?: number
  gridSize?: number
  gridDivisions?: number
}

export function useThreeEngine(
  containerRef: { value: HTMLElement | null },
  options: UseThreeEngineOptions = {}
) {
  const {
    fov = 55,
    near = 0.1,
    far = 2000,
    enableShadows = true,
    enableBloom = true,
  } = options

  const scene = shallowRef<THREE.Scene | null>(null)
  const camera = shallowRef<THREE.PerspectiveCamera | null>(null)
  const renderer = shallowRef<THREE.WebGLRenderer | null>(null)
  const controls = shallowRef<OrbitControls | null>(null)
  const composer = shallowRef<EffectComposer | null>(null)
  const initialized = shallowRef(false)
  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()
  const renderHooks: Array<(delta?: number) => void> = []
  let disposed = false
  let rafId = 0
  let fxaaPass: ShaderPass | null = null
  let bloomPass: UnrealBloomPass | null = null
  let gridHelper: THREE.GridHelper | null = null
  let lastFrameTime = performance.now()

  const reservedObjectNames = new Set(['ambient', 'hemi', 'key', 'fill', 'rim', 'point1', 'ground', 'grid'])

  function isDarkTheme(): boolean {
    const theme = document.documentElement.getAttribute('data-theme')
    return theme !== 'light'
  }

  function getBgColor(): number {
    return isDarkTheme() ? 0x060b18 : 0xf0f4f8
  }

  function getGridColor(): number {
    return isDarkTheme() ? 0x1e293b : 0xcbd5e1
  }

  function setupLighting(scn: THREE.Scene) {
    const ambient = new THREE.AmbientLight(0xffffff, 0.5)
    ambient.name = 'ambient'
    scn.add(ambient)

    const hemi = new THREE.HemisphereLight(0x88c8ff, 0x2d3748, 0.6)
    hemi.name = 'hemi'
    hemi.position.set(0, 80, 0)
    scn.add(hemi)

    const key = new THREE.DirectionalLight(0xfff5e6, 1.5)
    key.name = 'key'
    key.position.set(50, 70, 40)
    key.castShadow = true
    key.shadow.mapSize.width = 2048
    key.shadow.mapSize.height = 2048
    key.shadow.camera.near = 0.5
    key.shadow.camera.far = 250
    key.shadow.camera.left = -80
    key.shadow.camera.right = 80
    key.shadow.camera.top = 80
    key.shadow.camera.bottom = -80
    key.shadow.bias = -0.0005
    key.shadow.normalBias = 0.02
    key.shadow.radius = 3
    scn.add(key)

    const fill = new THREE.DirectionalLight(0x88bbff, 0.5)
    fill.name = 'fill'
    fill.position.set(-40, 30, -30)
    scn.add(fill)

    const rim = new THREE.DirectionalLight(0xb46bff, 0.35)
    rim.name = 'rim'
    rim.position.set(0, 20, -60)
    scn.add(rim)

    const point1 = new THREE.PointLight(0x06d6ff, 0.4, 80)
    point1.name = 'point1'
    point1.position.set(0, 40, 0)
    scn.add(point1)
  }

  function setupEnvironment(scn: THREE.Scene, r: THREE.WebGLRenderer) {
    const pmrem = new THREE.PMREMGenerator(r)
    const envScene = new THREE.Scene()

    const envGeo = new THREE.SphereGeometry(100, 32, 32)
    const envMat = new THREE.ShaderMaterial({
      side: THREE.BackSide,
      uniforms: {
        topColor: { value: new THREE.Color(0x1a365d) },
        bottomColor: { value: new THREE.Color(0x0a0f1a) },
        offset: { value: 20 },
        exponent: { value: 0.4 },
      },
      vertexShader: `
        varying vec3 vWorldPosition;
        void main() {
          vec4 worldPosition = modelMatrix * vec4(position, 1.0);
          vWorldPosition = worldPosition.xyz;
          gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
        }
      `,
      fragmentShader: `
        uniform vec3 topColor;
        uniform vec3 bottomColor;
        uniform float offset;
        uniform float exponent;
        varying vec3 vWorldPosition;
        void main() {
          float h = normalize(vWorldPosition + offset).y;
          gl_FragColor = vec4(mix(bottomColor, topColor, max(pow(max(h, 0.0), exponent), 0.0)), 1.0);
        }
      `,
    })
    const envMesh = new THREE.Mesh(envGeo, envMat)
    envScene.add(envMesh)

    const envMap = pmrem.fromScene(envScene, 0.04).texture
    scn.environment = envMap
    pmrem.dispose()
    envGeo.dispose()
    envMat.dispose()
  }

  function setupGrid(scn: THREE.Scene, gridSize: number = 200, gridDivisions: number = 80) {
    if (gridHelper) {
      scn.remove(gridHelper)
      gridHelper.geometry.dispose()
      ;(gridHelper.material as THREE.Material).dispose()
    }
    const gridColor = getGridColor()
    const centerColor = isDarkTheme() ? 0x475569 : 0x94a3b8
    gridHelper = new THREE.GridHelper(gridSize, gridDivisions, centerColor, gridColor)
    gridHelper.position.y = -0.01
    gridHelper.material.opacity = isDarkTheme() ? 0.2 : 0.35
    gridHelper.material.transparent = true
    gridHelper.name = 'grid'
    scn.add(gridHelper)

    const groundGeo = new THREE.PlaneGeometry(gridSize * 1.5, gridSize * 1.5)
    const groundMat = new THREE.MeshStandardMaterial({
      color: isDarkTheme() ? 0x0c1222 : 0xe8eef4,
      roughness: 0.95,
      metalness: 0.0,
    })
    const ground = new THREE.Mesh(groundGeo, groundMat)
    ground.rotation.x = -Math.PI / 2
    ground.position.y = -0.02
    ground.receiveShadow = true
    ground.name = 'ground'
    scn.add(ground)
  }

  function updateGridColor() {
    const scn = scene.value
    if (!scn) return
    const ground = scn.getObjectByName('ground') as THREE.Mesh
    if (ground) {
      const mat = ground.material as THREE.MeshStandardMaterial
      mat.color.set(isDarkTheme() ? 0x0c1222 : 0xe8eef4)
      mat.needsUpdate = true
    }
    const grid = scn.getObjectByName('grid') as THREE.GridHelper
    if (grid) {
      scn.remove(grid)
      grid.geometry.dispose()
      ;(grid.material as THREE.Material).dispose()
      setupGrid(scn)
    }
  }

  function setupPostProcessing(r: THREE.WebGLRenderer, scn: THREE.Scene, cam: THREE.PerspectiveCamera, w: number, h: number) {
    const comp = new EffectComposer(r)
    const renderPass = new RenderPass(scn, cam)
    comp.addPass(renderPass)

    if (enableBloom) {
      bloomPass = new UnrealBloomPass(new THREE.Vector2(w, h), 0.3, 0.6, 0.8)
      comp.addPass(bloomPass)
    }

    fxaaPass = new ShaderPass(FXAAShader)
    fxaaPass.uniforms['resolution'].value.set(1 / w, 1 / h)
    comp.addPass(fxaaPass)

    const outputPass = new OutputPass()
    comp.addPass(outputPass)
    composer.value = comp
  }

  function init(initOpts?: InitOptions): boolean {
    if (disposed) return false
    const container = containerRef.value
    if (!container) return false

    const w = container.clientWidth
    const h = container.clientHeight
    if (w < 10 || h < 10) return false

    if (renderer.value) {
      renderer.value.dispose()
      if (composer.value) composer.value.dispose()
      const oldEl = renderer.value.domElement
      if (oldEl.parentElement) oldEl.parentElement.removeChild(oldEl)
    }

    const scn = new THREE.Scene()
    scn.background = new THREE.Color(getBgColor())
    scn.fog = new THREE.FogExp2(getBgColor(), 0.003)

    const cam = new THREE.PerspectiveCamera(fov, w / h, near, far)
    const camPos = initOpts?.cameraPosition || options.cameraPosition || new THREE.Vector3(35, 40, 45)
    cam.position.copy(camPos)

    const r = new THREE.WebGLRenderer({
      antialias: true,
      alpha: false,
      powerPreference: 'high-performance',
      stencil: false,
    })
    r.setPixelRatio(Math.min(window.devicePixelRatio, 2))
    r.setSize(w, h)
    r.shadowMap.enabled = enableShadows
    r.shadowMap.type = THREE.PCFSoftShadowMap
    r.outputColorSpace = THREE.SRGBColorSpace
    r.toneMapping = THREE.ACESFilmicToneMapping
    r.toneMappingExposure = 1.1
    container.appendChild(r.domElement)

    const minDist = initOpts?.minDistance ?? options.minDistance ?? 8
    const maxDist = initOpts?.maxDistance ?? options.maxDistance ?? 300
    const gridSz = initOpts?.gridSize ?? options.gridSize ?? 200
    const gridDiv = initOpts?.gridDivisions ?? options.gridDivisions ?? 80

    const ctrls = new OrbitControls(cam, r.domElement)
    ctrls.enableDamping = true
    ctrls.dampingFactor = 0.08
    ctrls.minDistance = minDist
    ctrls.maxDistance = maxDist
    ctrls.maxPolarAngle = Math.PI * 0.88
    ctrls.minPolarAngle = 0.05
    ctrls.enablePan = true
    ctrls.screenSpacePanning = true

    setupLighting(scn)
    setupEnvironment(scn, r)
    setupGrid(scn, gridSz, gridDiv)
    setupPostProcessing(r, scn, cam, w, h)

    const onResize = () => {
      if (disposed || !containerRef.value || !renderer.value || !camera.value) return
      const nw = containerRef.value.clientWidth
      const nh = containerRef.value.clientHeight
      if (nw < 10 || nh < 10) return
      camera.value.aspect = nw / nh
      camera.value.updateProjectionMatrix()
      renderer.value.setSize(nw, nh)
      if (composer.value) composer.value.setSize(nw, nh)
      if (fxaaPass) {
        fxaaPass.uniforms['resolution'].value.set(1 / nw, 1 / nh)
      }
    }

    const ro = new ResizeObserver(onResize)
    ro.observe(container)

    const themeObserver = new MutationObserver(() => {
      if (scene.value) {
        scene.value.background = new THREE.Color(getBgColor())
        scene.value.fog = new THREE.FogExp2(getBgColor(), 0.003)
      }
      updateGridColor()
    })
    themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })

    const animate = () => {
      if (disposed) return
      rafId = requestAnimationFrame(animate)
      const now = performance.now()
      const delta = (now - lastFrameTime) / 1000
      lastFrameTime = now
      ctrls.update()
      renderHooks.forEach(hook => hook(delta))
      if (composer.value) {
        composer.value.render()
      } else {
        r.render(scn, cam)
      }
    }
    animate()

    scene.value = scn
    camera.value = cam
    renderer.value = r
    controls.value = ctrls
    initialized.value = true

    ;(r as any).__resizeObserver = ro
    ;(r as any).__themeObserver = themeObserver

    return true
  }

  function isInit(): boolean {
    return initialized.value && !disposed && !!scene.value && !!renderer.value
  }

  function setTheme(_theme?: string) {
    if (scene.value) {
      scene.value.background = new THREE.Color(getBgColor())
      scene.value.fog = new THREE.FogExp2(getBgColor(), 0.003)
    }
    updateGridColor()
  }

  function clearSceneObjects() {
    const scn = scene.value
    if (!scn) return
    const toRemove: THREE.Object3D[] = []
    scn.traverse(obj => {
      if (!reservedObjectNames.has(obj.name) && obj !== scn) {
        toRemove.push(obj)
      }
    })
    toRemove.forEach(obj => {
      if (obj.parent) obj.parent.remove(obj)
      if ((obj as THREE.Mesh).geometry) (obj as THREE.Mesh).geometry.dispose()
      const mat = (obj as THREE.Mesh).material
      if (mat) {
        const mats = Array.isArray(mat) ? mat : [mat]
        mats.forEach(m => { if (m && 'dispose' in m) (m as THREE.Material).dispose() })
      }
    })
  }

  function screenToWorld(e: MouseEvent | PointerEvent) {
    const r = renderer.value
    const cam = camera.value
    const scn = scene.value
    if (!r || !cam || !scn) return { intersects: [] as THREE.Intersection<THREE.Object3D>[], pointer: new THREE.Vector2() }
    const dom = r.domElement
    const rect = dom.getBoundingClientRect()
    pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
    pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
    raycaster.setFromCamera(pointer, cam)
    const intersects = raycaster.intersectObjects(scn.children, true)
    return { intersects, pointer: pointer.clone() }
  }

  function zoomToFit(objects: THREE.Object3D[], opts: {
    direction?: THREE.Vector3
    padding?: number
    duration?: number
  } = {}) {
    const { direction = new THREE.Vector3(0.6, 0.7, 0.6).normalize(), padding = 1.5, duration = 600 } = opts
    const cam = camera.value
    const ctrls = controls.value
    if (!cam || !ctrls) return

    const box = new THREE.Box3()
    objects.forEach(obj => box.expandByObject(obj))
    if (box.isEmpty()) return

    const size = box.getSize(new THREE.Vector3())
    const center = box.getCenter(new THREE.Vector3())
    const maxDim = Math.max(size.x, size.y, size.z)
    const fovRad = cam.fov * Math.PI / 180
    const dist = (maxDim * padding) / (2 * Math.tan(fovRad / 2))

    const targetPos = center.clone().add(direction.clone().multiplyScalar(dist))
    ctrls.target.copy(center)

    const startPos = cam.position.clone()
    const startTarget = ctrls.target.clone()
    const startTime = performance.now()

    const animateZoom = () => {
      const elapsed = performance.now() - startTime
      const t = Math.min(1, elapsed / duration)
      const ease = 1 - Math.pow(1 - t, 3)
      cam.position.lerpVectors(startPos, targetPos, ease)
      ctrls.target.lerpVectors(startTarget, center, ease)
      ctrls.update()
      if (t < 1) requestAnimationFrame(animateZoom)
    }
    animateZoom()
  }

  function focusOnObject(obj: THREE.Object3D, distanceOrOpts?: number | { distance?: number; duration?: number }) {
    const cam = camera.value
    const ctrls = controls.value
    if (!cam || !ctrls) return

    let distance = 15
    let duration = 400
    if (typeof distanceOrOpts === 'number') {
      distance = distanceOrOpts
    } else if (distanceOrOpts) {
      distance = distanceOrOpts.distance ?? 15
      duration = distanceOrOpts.duration ?? 400
    }

    const box = new THREE.Box3().setFromObject(obj)
    const center = box.getCenter(new THREE.Vector3())
    const dir = new THREE.Vector3().subVectors(cam.position, ctrls.target).normalize()
    const targetPos = center.clone().add(dir.multiplyScalar(distance))

    const startPos = cam.position.clone()
    const startTarget = ctrls.target.clone()
    const startTime = performance.now()

    const animateFocus = () => {
      const elapsed = performance.now() - startTime
      const t = Math.min(1, elapsed / duration)
      const ease = 1 - Math.pow(1 - t, 3)
      cam.position.lerpVectors(startPos, targetPos, ease)
      ctrls.target.lerpVectors(startTarget, center, ease)
      ctrls.update()
      if (t < 1) requestAnimationFrame(animateFocus)
    }
    animateFocus()
  }

  function setGridVisible(visible: boolean) {
    if (gridHelper) gridHelper.visible = visible
    const ground = scene.value?.getObjectByName('ground')
    if (ground) ground.visible = visible
  }

  function addRenderHook(hook: (delta?: number) => void) {
    renderHooks.push(hook)
    return () => {
      const idx = renderHooks.indexOf(hook)
      if (idx >= 0) renderHooks.splice(idx, 1)
    }
  }

  function disposeObject(obj: THREE.Object3D) {
    obj.traverse(child => {
      const m = child as THREE.Mesh
      if (m.geometry) m.geometry.dispose()
      if (m.material) {
        const mats = Array.isArray(m.material) ? m.material : [m.material]
        for (const mat of mats) if (mat && 'dispose' in mat) (mat as THREE.Material).dispose()
      }
    })
    if (obj.parent) obj.parent.remove(obj)
  }

  function getDomElement(): HTMLElement | null {
    return renderer.value?.domElement ?? null
  }

  function setBloomStrength(strength: number) {
    if (bloomPass) {
      bloomPass.strength = strength
    }
  }

  function dispose() {
    disposed = true
    initialized.value = false
    cancelAnimationFrame(rafId)

    const ro = (renderer.value as any)?.__resizeObserver as ResizeObserver | undefined
    if (ro && containerRef.value) ro.unobserve(containerRef.value)
    ro?.disconnect()

    const to = (renderer.value as any)?.__themeObserver as MutationObserver | undefined
    to?.disconnect()

    renderHooks.length = 0

    if (controls.value) {
      controls.value.dispose()
    }

    if (scene.value) {
      scene.value.traverse(obj => {
        const m = obj as THREE.Mesh
        if (m.geometry) m.geometry.dispose()
        if (m.material) {
          const mats = Array.isArray(m.material) ? m.material : [m.material]
          for (const mat of mats) if (mat && 'dispose' in mat) (mat as THREE.Material).dispose()
        }
      })
    }

    if (composer.value) composer.value.dispose()
    if (renderer.value) {
      renderer.value.dispose()
      const el = renderer.value.domElement
      if (el.parentElement) el.parentElement.removeChild(el)
    }

    scene.value = null
    camera.value = null
    renderer.value = null
    controls.value = null
    composer.value = null
    fxaaPass = null
    bloomPass = null
    gridHelper = null
  }

  onBeforeUnmount(() => dispose())

  return {
    scene,
    camera,
    renderer,
    controls,
    raycaster,
    init,
    isInitialized: isInit,
    setTheme,
    clearScene: clearSceneObjects,
    screenToWorld,
    zoomToFit,
    focusOnObject,
    setGridVisible,
    addRenderHook,
    disposeObject,
    getDomElement,
    dispose,
    setBloomStrength,
  }
}

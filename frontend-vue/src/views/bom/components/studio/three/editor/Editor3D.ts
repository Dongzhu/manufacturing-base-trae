import * as THREE from 'three'
import { EventBus } from './EventBus'
import { CommandHistory, TransformCommand } from './CommandHistory'
import { SelectionManager } from './SelectionManager'
import { PerformanceMonitor } from './PerformanceMonitor'
import type {
  EditorAPI,
  EditorSettings,
  EditorSelection,
  EditorMode,
  EditorEvents,
  Command,
  CommandContext,
  EditorViewport,
} from './types'

const DEFAULT_SETTINGS: EditorSettings = {
  mode: 'object',
  transformSpace: 'world',
  snap: {
    enabled: false,
    gridSize: 1,
    vertexSnap: true,
    edgeSnap: true,
    faceSnap: true,
    angleSnap: true,
    angleSnapIncrement: 15,
  },
  showGrid: true,
  showHelpers: true,
  wireframeMode: false,
  showBoundingBoxes: false,
  showNormals: false,
}

export interface Editor3DOptions {
  createDefaultHelpers?: boolean
  reservedNames?: Set<string>
}

export class Editor3D implements EditorAPI {
  scene: THREE.Scene
  camera: THREE.PerspectiveCamera
  renderer: THREE.WebGLRenderer
  domElement: HTMLElement
  options: Required<Editor3DOptions>

  private eventBus = new EventBus<EditorEvents>()
  private _commandHistory: CommandHistory
  private selectionManager: SelectionManager
  private _performanceMonitor: PerformanceMonitor

  private _settings: EditorSettings = { ...DEFAULT_SETTINGS, snap: { ...DEFAULT_SETTINGS.snap } }
  private _viewport: EditorViewport = { width: 0, height: 0, pixelRatio: 1 }
  private commandContext: CommandContext

  private gridHelper: THREE.GridHelper | null = null
  private axesHelper: THREE.AxesHelper | null = null
  private isKeyDown = new Set<string>()

  private domListeners: Array<{ el: any; type: string; fn: any }> = []
  private disposed = false

  constructor(
    scene: THREE.Scene,
    camera: THREE.PerspectiveCamera,
    renderer: THREE.WebGLRenderer,
    domElement: HTMLElement,
    options: Editor3DOptions = {}
  ) {
    this.scene = scene
    this.camera = camera
    this.renderer = renderer
    this.domElement = domElement
    this.options = {
      createDefaultHelpers: options.createDefaultHelpers ?? false,
      reservedNames: options.reservedNames ?? new Set(['ambient', 'hemi', 'key', 'fill', 'rim', 'point1', 'ground', 'grid']),
    }

    this.commandContext = { editor: this }
    this._commandHistory = new CommandHistory(this.commandContext)
    this.selectionManager = new SelectionManager(this)
    this._performanceMonitor = new PerformanceMonitor(this)

    if (this.options.createDefaultHelpers) {
      this.createHelpers()
    }
    this.bindEvents()
    this.updateViewport()
  }

  get selection(): EditorSelection {
    return this.selectionManager.selection
  }

  get settings(): EditorSettings {
    return this._settings
  }

  get commandHistory(): CommandHistory {
    return this._commandHistory
  }

  get performanceMonitor(): PerformanceMonitor {
    return this._performanceMonitor
  }

  get viewport(): EditorViewport {
    return this._viewport
  }

  on<K extends keyof EditorEvents>(event: K, handler: (data: EditorEvents[K]) => void): () => void {
    return this.eventBus.on(event, handler)
  }

  emit<K extends keyof EditorEvents>(event: K, data: EditorEvents[K]): void {
    this.eventBus.emit(event, data)
  }

  executeCommand(command: Command): void {
    this.emit('beforeCommandExecute', command)
    this._commandHistory.execute(command)
    this.emit('commandExecuted', command)
    this.emit('sceneChanged', undefined)
  }

  undo(): void {
    const cmd = this._commandHistory.undo()
    if (cmd) {
      this.emit('commandUndone', cmd)
      this.emit('sceneChanged', undefined)
    }
  }

  redo(): void {
    const cmd = this._commandHistory.redo()
    if (cmd) {
      this.emit('commandRedone', cmd)
      this.emit('sceneChanged', undefined)
    }
  }

  select(objects: THREE.Object3D | THREE.Object3D[], clearPrevious = true): void {
    this.selectionManager.select(objects, clearPrevious)
  }

  deselect(objects?: THREE.Object3D | THREE.Object3D[]): void {
    this.selectionManager.deselect(objects)
  }

  clearSelection(): void {
    this.selectionManager.clearSelection()
  }

  setMode(mode: EditorMode): void {
    if (this._settings.mode === mode) return
    this._settings.mode = mode
    this.selectionManager.setSelectionLevel(
      mode === 'object' ? 'object' : mode === 'vertex' ? 'vertex' : mode === 'edge' ? 'edge' : 'face'
    )
    this.emit('modeChanged', mode)
    this.emit('settingsChanged', { mode })
  }

  setTransformSpace(space: 'world' | 'local'): void {
    this._settings.transformSpace = space
    this.emit('settingsChanged', { transformSpace: space })
  }

  updateSettings(patch: Partial<EditorSettings>): void {
    Object.assign(this._settings, patch)
    this.applySettings()
    this.emit('settingsChanged', patch)
  }

  raycast(
    event: MouseEvent,
    recursive = true,
    targets?: THREE.Object3D[]
  ): THREE.Intersection[] {
    return this.selectionManager.raycastFromEvent(event, this.domElement, recursive, targets)
  }

  getObjectScreenPosition(object: THREE.Object3D): THREE.Vector2 {
    const vector = new THREE.Vector3()
    object.updateWorldMatrix(true, false)
    vector.setFromMatrixPosition(object.matrixWorld)
    vector.project(this.camera)
    return new THREE.Vector2(
      (vector.x * 0.5 + 0.5) * this._viewport.width,
      (-vector.y * 0.5 + 0.5) * this._viewport.height
    )
  }

  addObject(object: THREE.Object3D): void {
    this.scene.add(object)
    this.emit('objectAdded', object)
    this.emit('sceneChanged', undefined)
  }

  removeObject(object: THREE.Object3D): void {
    this.scene.remove(object)
    if (this.selectionManager.isSelected(object)) {
      this.selectionManager.deselect(object)
    }
    this.emit('objectRemoved', object)
    this.emit('sceneChanged', undefined)
  }

  beginTransform(object: THREE.Object3D): TransformCommand {
    const cmd = new TransformCommand(object, {
      position: object.position.clone(),
      rotation: object.rotation.clone(),
      scale: object.scale.clone(),
    })
    this.emit('transformStarted', object)
    return cmd
  }

  endTransform(cmd: TransformCommand): void {
    cmd.updateNewState()
    this.executeCommand(cmd)
    this.emit('transformEnded', cmd.object)
  }

  updateTransformPreview(object: THREE.Object3D): void {
    this.emit('transformChanged', object)
    this.selectionManager.update()
  }

  worldToScreen(worldPos: THREE.Vector3): THREE.Vector2 {
    const vec = worldPos.clone().project(this.camera)
    return new THREE.Vector2(
      (vec.x * 0.5 + 0.5) * this._viewport.width,
      (-vec.y * 0.5 + 0.5) * this._viewport.height
    )
  }

  screenToWorld(screenX: number, screenY: number, z = 0): THREE.Vector3 {
    const vec = new THREE.Vector3(
      (screenX / this._viewport.width) * 2 - 1,
      -(screenY / this._viewport.height) * 2 + 1,
      z
    )
    vec.unproject(this.camera)
    return vec
  }

  update(): void {
    this.selectionManager.update()
  }

  resize(): void {
    this.updateViewport()
  }

  private updateViewport(): void {
    const width = this.domElement.clientWidth
    const height = this.domElement.clientHeight
    const pixelRatio = Math.min(window.devicePixelRatio, 2)

    this._viewport = { width, height, pixelRatio }
    this.camera.aspect = width / height
    this.camera.updateProjectionMatrix()
    this.renderer.setSize(width, height, false)
    this.renderer.setPixelRatio(pixelRatio)

    this.emit('viewportChanged', this._viewport)
    this.emit('cameraChanged', this.camera)
  }

  private createHelpers(): void {
    this.gridHelper = new THREE.GridHelper(100, 100, 0x888888, 0x444444)
    this.gridHelper.userData.isEditorHelper = true
    this.scene.add(this.gridHelper)

    this.axesHelper = new THREE.AxesHelper(5)
    this.axesHelper.userData.isEditorHelper = true
    this.scene.add(this.axesHelper)

    this.applySettings()
  }

  private applySettings(): void {
    if (this.gridHelper) this.gridHelper.visible = this._settings.showGrid
    if (this.axesHelper) this.axesHelper.visible = this._settings.showHelpers
  }

  private bindEvents(): void {
    const canvas = this.renderer.domElement

    const onMouseDown = (e: MouseEvent) => this.handleMouseDown(e)
    const onMouseMove = (e: MouseEvent) => this.handleMouseMove(e)
    const onMouseUp = (e: MouseEvent) => this.handleMouseUp(e)
    const onDblClick = (e: MouseEvent) => this.handleDoubleClick(e)
    const onKeyDown = (e: KeyboardEvent) => this.handleKeyDown(e)
    const onKeyUp = (e: KeyboardEvent) => this.handleKeyUp(e)
    const onContextMenu = (e: Event) => e.preventDefault()
    const onResize = () => this.updateViewport()

    canvas.addEventListener('mousedown', onMouseDown)
    canvas.addEventListener('mousemove', onMouseMove)
    canvas.addEventListener('mouseup', onMouseUp)
    canvas.addEventListener('dblclick', onDblClick)
    canvas.addEventListener('contextmenu', onContextMenu)
    window.addEventListener('keydown', onKeyDown)
    window.addEventListener('keyup', onKeyUp)
    window.addEventListener('resize', onResize)

    this.domListeners.push(
      { el: canvas, type: 'mousedown', fn: onMouseDown },
      { el: canvas, type: 'mousemove', fn: onMouseMove },
      { el: canvas, type: 'mouseup', fn: onMouseUp },
      { el: canvas, type: 'dblclick', fn: onDblClick },
      { el: canvas, type: 'contextmenu', fn: onContextMenu },
      { el: window, type: 'keydown', fn: onKeyDown },
      { el: window, type: 'keyup', fn: onKeyUp },
      { el: window, type: 'resize', fn: onResize }
    )
  }

  private handleMouseDown(e: MouseEvent): void {
    if (e.button !== 0) return
    if (e.shiftKey || e.ctrlKey || e.metaKey) return

    const obj = this.selectionManager.pickObject(e, this.domElement)
    if (obj) {
      this.select(obj)
    } else {
      this.clearSelection()
    }
  }

  private handleMouseMove(e: MouseEvent): void {
    const obj = this.selectionManager.pickObject(e, this.domElement)
    this.selectionManager.setHovered(obj)
  }

  private handleMouseUp(_e: MouseEvent): void {}

  private handleDoubleClick(_e: MouseEvent): void {}

  private handleKeyDown(e: KeyboardEvent): void {
    this.isKeyDown.add(e.key.toLowerCase())

    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && e.key.toLowerCase() === 'z') {
      e.preventDefault()
      this.undo()
    }
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === 'z') {
      e.preventDefault()
      this.redo()
    }
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') {
      e.preventDefault()
      this.redo()
    }
    if (e.key === 'Delete' || e.key === 'Backspace') {
      const selected = this.selectionManager.selectedObjects
      if (selected.length > 0) {
        for (const obj of [...selected]) {
          this.removeObject(obj)
        }
        this.clearSelection()
      }
    }
    if (e.key === 'Escape') {
      this.clearSelection()
    }
    if (e.key.toLowerCase() === 'w') this.setMode('object')
    if (e.key.toLowerCase() === 'g') {
      if (this._settings.snap.enabled) {
        this.updateSettings({ snap: { ...this._settings.snap, enabled: false } })
      } else {
        this.updateSettings({ snap: { ...this._settings.snap, enabled: true } })
      }
    }
  }

  private handleKeyUp(e: KeyboardEvent): void {
    this.isKeyDown.delete(e.key.toLowerCase())
  }

  isKeyPressed(key: string): boolean {
    return this.isKeyDown.has(key.toLowerCase())
  }

  getSelectionManager(): SelectionManager {
    return this.selectionManager
  }

  dispose(): void {
    if (this.disposed) return
    this.disposed = true

    for (const { el, type, fn } of this.domListeners) {
      el.removeEventListener(type, fn)
    }
    this.domListeners = []

    if (this.gridHelper) {
      this.scene.remove(this.gridHelper)
      this.gridHelper.geometry.dispose()
      ;(this.gridHelper.material as THREE.Material).dispose()
    }
    if (this.axesHelper) {
      this.scene.remove(this.axesHelper)
      this.axesHelper.geometry.dispose()
      ;(this.axesHelper.material as THREE.Material).dispose()
    }

    this._performanceMonitor.dispose()
    this.selectionManager.dispose()
    this._commandHistory.dispose()
    this.eventBus.clear()
  }
}

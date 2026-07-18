import type { ComputedRef } from 'vue'
import * as THREE from 'three'

export type EditorMode = 'object' | 'vertex' | 'edge' | 'face' | 'pan'

export type TransformMode = 'translate' | 'rotate' | 'scale'

export type TransformSpace = 'world' | 'local'

export type SelectionLevel = 'object' | 'vertex' | 'edge' | 'face' | 'element'

export interface EditorSelection {
  level: SelectionLevel
  objects: THREE.Object3D[]
  vertices?: number[]
  edges?: [number, number][]
  faces?: number[]
  activeObject?: THREE.Object3D
  activeElementIndex?: number
}

export interface EditorViewport {
  width: number
  height: number
  pixelRatio: number
}

export interface SnapSettings {
  enabled: boolean
  gridSize: number
  vertexSnap: boolean
  edgeSnap: boolean
  faceSnap: boolean
  angleSnap: boolean
  angleSnapIncrement: number
}

export interface EditorSettings {
  mode: EditorMode
  transformSpace: TransformSpace
  snap: SnapSettings
  showGrid: boolean
  showHelpers: boolean
  wireframeMode: boolean
  showBoundingBoxes: boolean
  showNormals: boolean
}

export interface CommandContext {
  editor: EditorAPI
}

export interface Command {
  id: string
  name: string
  description?: string
  execute(context: CommandContext): void
  undo(context: CommandContext): void
  redo(context: CommandContext): void
  mergeable?: boolean
}

export interface EditorEvents {
  selectionChanged: EditorSelection
  modeChanged: EditorMode
  transformStarted: THREE.Object3D
  transformChanged: THREE.Object3D
  transformEnded: THREE.Object3D
  commandExecuted: Command
  commandUndone: Command
  commandRedone: Command
  beforeCommandExecute: Command
  sceneChanged: void
  cameraChanged: THREE.PerspectiveCamera
  viewportChanged: EditorViewport
  settingsChanged: Partial<EditorSettings>
  objectAdded: THREE.Object3D
  objectRemoved: THREE.Object3D
  [key: string]: any
}

export interface EditorAPI {
  scene: THREE.Scene
  camera: THREE.PerspectiveCamera
  renderer: THREE.WebGLRenderer
  selection: EditorSelection
  settings: EditorSettings
  commandHistory: CommandHistoryAPI
  options?: {
    reservedNames?: Set<string>
  }
  executeCommand(command: Command): void
  undo(): void
  redo(): void
  select(objects: THREE.Object3D | THREE.Object3D[], clearPrevious?: boolean): void
  deselect(objects?: THREE.Object3D | THREE.Object3D[]): void
  clearSelection(): void
  setMode(mode: EditorMode): void
  raycast(
    event: MouseEvent,
    recursive?: boolean,
    targets?: THREE.Object3D[]
  ): THREE.Intersection[]
  getObjectScreenPosition(object: THREE.Object3D): THREE.Vector2
  addObject(object: THREE.Object3D): void
  removeObject(object: THREE.Object3D): void
  on<K extends keyof EditorEvents>(
    event: K,
    handler: (data: EditorEvents[K]) => void
  ): () => void
  emit<K extends keyof EditorEvents>(event: K, data: EditorEvents[K]): void
  dispose(): void
}

export interface CommandHistoryAPI {
  canUndo: ComputedRef<boolean>
  canRedo: ComputedRef<boolean>
  undoStack: ComputedRef<Command[]>
  redoStack: ComputedRef<Command[]>
  execute(command: Command): void
  undo(): Command | null
  redo(): Command | null
  clear(): void
  maxHistorySize: number
}

export interface GizmoHandle {
  object: THREE.Object3D
  type: 'x' | 'y' | 'z' | 'xy' | 'yz' | 'xz' | 'xyz' | 'screen'
  mode: 'translate' | 'rotate' | 'scale'
}

export interface SubmeshHighlight {
  vertices?: THREE.Points
  edges?: THREE.LineSegments
  faces?: THREE.Mesh
}

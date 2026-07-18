import * as THREE from 'three'
import { shallowRef, triggerRef } from 'vue'
import type { EditorSelection, SelectionLevel, EditorAPI } from './types'
import { EventBus } from './EventBus'

const HIGHLIGHT_COLOR = 0x00ffff
const SELECTED_COLOR = 0xffaa00
const ACTIVE_COLOR = 0xff6600

interface SelectionEvents {
  selectionChanged: EditorSelection
}

export class SelectionManager {
  private editor: EditorAPI
  private eventBus = new EventBus<SelectionEvents>()

  private _selection = shallowRef<EditorSelection>({
    level: 'object',
    objects: [],
  })

  private outlineScene: THREE.Scene
  private outlineMeshes = new Map<string, THREE.Object3D>()
  private originalMaterials = new Map<string, THREE.Material | THREE.Material[]>()
  private selectionBox: THREE.BoxHelper | null = null
  private hoveredObject: THREE.Object3D | null = null

  raycaster = new THREE.Raycaster()
  private mouse = new THREE.Vector2()

  constructor(editor: EditorAPI) {
    this.editor = editor
    this.outlineScene = new THREE.Scene()
    this.createSelectionBox()
  }

  get selection(): EditorSelection {
    return this._selection.value
  }

  get selectedObjects(): THREE.Object3D[] {
    return this._selection.value.objects
  }

  get activeObject(): THREE.Object3D | undefined {
    return this._selection.value.activeObject
  }

  onSelectionChange(handler: (sel: EditorSelection) => void): () => void {
    return this.eventBus.on('selectionChanged', handler)
  }

  select(objects: THREE.Object3D | THREE.Object3D[], clearPrevious = true): void {
    const objs = Array.isArray(objects) ? objects : [objects]
    const validObjects = objs.filter(
      (o) => o && !o.userData.isEditorHelper
    )

    if (clearPrevious) {
      this.clearSelectionHighlight()
      this._selection.value = {
        level: 'object',
        objects: [...validObjects],
        activeObject: validObjects[0],
      }
    } else {
      const existing = new Set(this._selection.value.objects)
      for (const obj of validObjects) {
        existing.add(obj)
      }
      this._selection.value = {
        ...this._selection.value,
        objects: Array.from(existing),
        activeObject: validObjects[0] || this._selection.value.activeObject,
      }
    }

    this.applySelectionHighlight()
    this.updateSelectionBox()
    triggerRef(this._selection)
    this.eventBus.emit('selectionChanged', this._selection.value)
    this.editor.emit('selectionChanged', this._selection.value)
  }

  deselect(objects?: THREE.Object3D | THREE.Object3D[]): void {
    if (!objects) {
      this.clearSelection()
      return
    }

    const toDeselect = Array.isArray(objects) ? objects : [objects]
    const toDeselectUuids = new Set(toDeselect.map((o) => o.uuid))

    this.restoreMaterialsFor(toDeselect)
    this._selection.value = {
      ...this._selection.value,
      objects: this._selection.value.objects.filter(
        (o) => !toDeselectUuids.has(o.uuid)
      ),
    }

    if (
      this._selection.value.activeObject &&
      toDeselectUuids.has(this._selection.value.activeObject.uuid)
    ) {
      this._selection.value.activeObject = this._selection.value.objects[0]
    }

    this.updateSelectionBox()
    triggerRef(this._selection)
    this.eventBus.emit('selectionChanged', this._selection.value)
    this.editor.emit('selectionChanged', this._selection.value)
  }

  clearSelection(): void {
    this.clearSelectionHighlight()
    this._selection.value = {
      level: 'object',
      objects: [],
    }
    this.hideSelectionBox()
    triggerRef(this._selection)
    this.eventBus.emit('selectionChanged', this._selection.value)
    this.editor.emit('selectionChanged', this._selection.value)
  }

  setSelectionLevel(level: SelectionLevel): void {
    this._selection.value = {
      ...this._selection.value,
      level,
    }
    triggerRef(this._selection)
  }

  raycastFromEvent(
    event: MouseEvent,
    domElement: HTMLElement,
    recursive = true,
    targets?: THREE.Object3D[]
  ): THREE.Intersection[] {
    const rect = domElement.getBoundingClientRect()
    this.mouse.x = ((event.clientX - rect.left) / rect.width) * 2 - 1
    this.mouse.y = -((event.clientY - rect.top) / rect.height) * 2 + 1

    this.raycaster.setFromCamera(this.mouse, this.editor.camera)
    const testTargets = targets || this.editor.scene.children
    return this.raycaster.intersectObjects(testTargets, recursive)
  }

  pickObject(
    event: MouseEvent,
    domElement: HTMLElement,
    filter?: (obj: THREE.Object3D) => boolean
  ): THREE.Object3D | null {
    const intersects = this.raycastFromEvent(event, domElement)
    const reservedNames = this.editor.options?.reservedNames ?? new Set<string>()
    for (const hit of intersects) {
      let obj: THREE.Object3D | null = hit.object
      while (obj) {
        if (obj.userData.isEditorHelper || obj.name && reservedNames.has(obj.name)) {
          obj = obj.parent
          continue
        }
        if (!filter || filter(obj)) {
          return obj
        }
        obj = obj.parent
      }
    }
    return null
  }

  setHovered(object: THREE.Object3D | null): void {
    if (this.hoveredObject === object) return

    if (this.hoveredObject && !this.isSelected(this.hoveredObject)) {
      this.restoreMaterial(this.hoveredObject)
    }

    this.hoveredObject = object

    if (object && !this.isSelected(object)) {
      this.applyHighlightMaterial(object, HIGHLIGHT_COLOR, 0.3)
    }
  }

  isSelected(object: THREE.Object3D): boolean {
    return this._selection.value.objects.some((o) => o === object || o.uuid === object.uuid)
  }

  private createSelectionBox(): void {
    this.selectionBox = new THREE.BoxHelper(undefined!, SELECTED_COLOR)
    this.selectionBox.userData.isEditorHelper = true
    this.editor.scene.add(this.selectionBox)
    this.hideSelectionBox()
  }

  private updateSelectionBox(): void {
    if (!this.selectionBox) return
    const active = this._selection.value.activeObject
    if (!active || this._selection.value.objects.length === 0) {
      this.hideSelectionBox()
      return
    }

    if (this._selection.value.objects.length === 1) {
      this.selectionBox.setFromObject(active)
      this.selectionBox.visible = true
      const mat = this.selectionBox.material as THREE.LineBasicMaterial
      mat.color.setHex(SELECTED_COLOR)
    } else {
      this.hideSelectionBox()
    }
  }

  private hideSelectionBox(): void {
    if (this.selectionBox) {
      this.selectionBox.visible = false
    }
  }

  private applySelectionHighlight(): void {
    for (const obj of this._selection.value.objects) {
      if (obj === this._selection.value.activeObject) {
        this.applyHighlightMaterial(obj, ACTIVE_COLOR, 0.5)
      } else {
        this.applyHighlightMaterial(obj, SELECTED_COLOR, 0.4)
      }
    }
  }

  private clearSelectionHighlight(): void {
    this.restoreAllMaterials()
  }

  private applyHighlightMaterial(
    object: THREE.Object3D,
    color: number,
    opacity: number
  ): void {
    object.traverse((child) => {
      const mesh = child as THREE.Mesh | THREE.Line | THREE.Points
      if (!('isMesh' in mesh || 'isLine' in mesh || 'isPoints' in mesh)) return
      if (mesh.userData.isEditorHelper) return

      if (!this.originalMaterials.has(child.uuid)) {
        this.originalMaterials.set(child.uuid, mesh.material as any)
      }

      const originalMat = this.originalMaterials.get(child.uuid)
      if (originalMat) {
        const highlightMat = new THREE.MeshBasicMaterial({
          color,
          transparent: true,
          opacity,
          depthTest: false,
          wireframe: 'isMesh' in mesh && !(mesh as any).isLine,
          side: THREE.DoubleSide,
        })
        ;(mesh as any).material = highlightMat
        mesh.renderOrder = 999
      }
    })
  }

  private restoreMaterial(object: THREE.Object3D): void {
    object.traverse((child) => {
      const original = this.originalMaterials.get(child.uuid)
      if (original && 'material' in child) {
        ;(child as any).material = original
        child.renderOrder = 0
      }
      this.originalMaterials.delete(child.uuid)
    })
  }

  private restoreMaterialsFor(objects: THREE.Object3D[]): void {
    for (const obj of objects) {
      this.restoreMaterial(obj)
    }
  }

  private restoreAllMaterials(): void {
    for (const obj of this._selection.value.objects) {
      this.restoreMaterial(obj)
    }
    this.originalMaterials.clear()
  }

  getOutlineScene(): THREE.Scene {
    return this.outlineScene
  }

  update(): void {
    if (this.selectionBox && this.selectionBox.visible && this._selection.value.activeObject) {
      this.selectionBox.setFromObject(this._selection.value.activeObject)
    }
  }

  dispose(): void {
    this.clearSelection()
    if (this.selectionBox) {
      this.editor.scene.remove(this.selectionBox)
      this.selectionBox.geometry.dispose()
      ;(this.selectionBox.material as THREE.Material).dispose()
    }
    this.outlineMeshes.clear()
    this.eventBus.clear()
  }
}

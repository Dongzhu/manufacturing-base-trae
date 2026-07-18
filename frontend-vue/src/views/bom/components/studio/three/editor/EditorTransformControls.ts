import * as THREE from 'three'
import { TransformControls } from 'three/examples/jsm/controls/TransformControls.js'
import { TransformCommand } from './CommandHistory'
import type { Editor3D } from './Editor3D'
import type { TransformMode } from './types'
import type { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

export type { TransformMode as EditorTransformMode } from './types'

export interface TransformState {
  nodeId: string
  position: [number, number, number]
  rotation: [number, number, number]
  scale: [number, number, number]
}

export class EditorTransformControls {
  private editor: Editor3D
  private orbitControls: OrbitControls | null = null
  private transformControls: TransformControls | null = null
  private currentTransformCmd: TransformCommand | null = null
  private savedStates = new Map<string, TransformState>()

  constructor(editor: Editor3D, orbitControls: OrbitControls | null = null) {
    this.editor = editor
    this.orbitControls = orbitControls
    this.createTransformControls()
  }

  private createTransformControls(): void {
    const { camera, renderer, scene } = this.editor
    const dom = renderer.domElement

    const tc = new TransformControls(camera, dom)
    tc.size = 1.0
    tc.space = this.editor.settings.transformSpace === 'local' ? 'local' : 'world'
    tc.addEventListener('dragging-changed', (event: any) => {
      const isDragging = event.value
      if (this.orbitControls) {
        this.orbitControls.enabled = !isDragging
      }
      if (isDragging) {
        const obj = tc.object
        if (obj) {
          this.currentTransformCmd = this.editor.beginTransform(obj)
        }
      } else {
        if (this.currentTransformCmd) {
          this.editor.endTransform(this.currentTransformCmd)
          this.currentTransformCmd = null
        }
      }
      this.editor.emit(
        isDragging ? 'transformStarted' : 'transformEnded',
        tc.object || new THREE.Object3D()
      )
    })
    tc.addEventListener('objectChange', () => {
      const obj = tc.object
      if (obj) {
        this.saveCurrentState(obj)
        this.editor.updateTransformPreview(obj)
      }
    })
    const helper = tc.getHelper()
    helper.userData.isEditorHelper = true
    scene.add(helper)
    this.transformControls = tc
  }

  attach(object: THREE.Object3D): void {
    if (!this.transformControls) return
    this.detach()
    this.transformControls.attach(object)
    this.transformControls.space =
      this.editor.settings.transformSpace === 'local' ? 'local' : 'world'
  }

  detach(): void {
    if (this.transformControls) {
      this.transformControls.detach()
    }
  }

  setMode(mode: TransformMode): void {
    if (this.transformControls) {
      this.transformControls.setMode(mode)
    }
  }

  setSpace(space: 'world' | 'local'): void {
    if (this.transformControls) {
      this.transformControls.setSpace(space)
    }
  }

  getMode(): TransformMode {
    return (this.transformControls?.getMode() as TransformMode) || 'translate'
  }

  selectAndAttach(object: THREE.Object3D | null): void {
    if (!object) {
      this.detach()
      return
    }
    this.editor.select(object)
    this.attach(object)
  }

  private saveCurrentState(obj: THREE.Object3D): void {
    const nodeId = obj.userData.bomItemId || obj.uuid
    this.savedStates.set(nodeId, {
      nodeId,
      position: [obj.position.x, obj.position.y, obj.position.z],
      rotation: [obj.rotation.x, obj.rotation.y, obj.rotation.z],
      scale: [obj.scale.x, obj.scale.y, obj.scale.z],
    })
  }

  applyStoredTransform(nodeId: string, object: THREE.Object3D): boolean {
    const state = this.savedStates.get(nodeId)
    if (!state) return false
    object.position.set(...state.position)
    object.rotation.set(...state.rotation)
    object.scale.set(...state.scale)
    return true
  }

  getAllTransformStates(): TransformState[] {
    return Array.from(this.savedStates.values())
  }

  restoreTransformStates(states: TransformState[]): void {
    this.savedStates.clear()
    for (const s of states) {
      this.savedStates.set(s.nodeId, s)
    }
  }

  resetTransform(nodeId?: string): void {
    if (nodeId) {
      this.savedStates.delete(nodeId)
    } else {
      this.savedStates.clear()
    }
  }

  dispose(): void {
    this.detach()
    if (this.transformControls) {
      const tc = this.transformControls
      const helper = tc.getHelper()
      try {
        tc.disconnect()
      } catch (_) {}
      if (this.editor.scene && helper) {
        this.editor.scene.remove(helper)
        helper.traverse((child) => {
          const obj = child as THREE.Mesh | THREE.Line
          if ('geometry' in obj && obj.geometry) obj.geometry.dispose()
          if ('material' in obj && obj.material) {
            const mats = Array.isArray(obj.material) ? obj.material : [obj.material]
            for (const m of mats) if (m && 'dispose' in m) m.dispose()
          }
        })
      }
      this.transformControls = null
    }
    this.currentTransformCmd = null
    this.savedStates.clear()
  }
}

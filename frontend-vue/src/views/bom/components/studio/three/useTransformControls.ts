import { shallowRef, ref, computed } from 'vue'
import * as THREE from 'three'
import { TransformControls } from 'three/examples/jsm/controls/TransformControls.js'
import type { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

export type TransformMode = 'translate' | 'rotate' | 'scale'
export type TransformSpace = 'world' | 'local'

export interface TransformState {
  nodeId: string
  position: [number, number, number]
  rotation: [number, number, number]
  scale: [number, number, number]
}

interface HistoryEntry {
  type: 'transform' | 'add' | 'delete'
  nodeId: string
  before?: TransformState
  after?: TransformState
  object?: THREE.Object3D
}

export function useTransformControls(
  cameraRef: { value: THREE.PerspectiveCamera | null },
  domElementOrGetter: HTMLElement | null | (() => HTMLElement | null),
  orbitControlsRef: { value: OrbitControls | null }
) {
  const transformControls = shallowRef<TransformControls | null>(null)
  const transformMode = ref<TransformMode>('translate')
  const transformSpace = ref<TransformSpace>('world')
  const selectedObject = shallowRef<THREE.Object3D | null>(null)
  const isTransforming = ref(false)
  const hasChanges = ref(false)
  const transformStates = new Map<string, TransformState>()
  const snapEnabled = ref(false)
  const snapTranslation = ref(0.5)
  const snapRotation = ref(Math.PI / 12)
  const snapScale = ref(0.1)

  const undoStack: HistoryEntry[] = []
  const redoStack: HistoryEntry[] = []
  const maxHistorySize = 50

  const canUndo = computed(() => undoStack.length > 0)
  const canRedo = computed(() => redoStack.length > 0)
  const historySize = computed(() => undoStack.length)

  let scene: THREE.Scene | null = null
  let transformStartState: TransformState | null = null
  let ignoreNextChange = false

  function getDomElement(): HTMLElement | null {
    if (typeof domElementOrGetter === 'function') return domElementOrGetter()
    return domElementOrGetter
  }

  function attachToScene(scn: THREE.Scene) {
    scene = scn
    const cam = cameraRef.value
    const dom = getDomElement()
    if (!cam || !dom) return

    const tc = new TransformControls(cam, dom)
    tc.size = 0.8
    tc.space = transformSpace.value
    if (snapEnabled.value) {
      tc.setTranslationSnap(snapTranslation.value)
      tc.setRotationSnap(snapRotation.value)
      tc.setScaleSnap(snapScale.value)
    }
    tc.addEventListener('dragging-changed', (event: any) => {
      isTransforming.value = event.value
      if (orbitControlsRef.value) {
        orbitControlsRef.value.enabled = !event.value
      }
      if (event.value) {
        const obj = tc.object
        if (obj) {
          const nodeId = obj.userData.bomItemId || obj.uuid
          transformStartState = {
            nodeId,
            position: [obj.position.x, obj.position.y, obj.position.z],
            rotation: [obj.rotation.x, obj.rotation.y, obj.rotation.z],
            scale: [obj.scale.x, obj.scale.y, obj.scale.z],
          }
        }
      } else {
        if (transformStartState && selectedObject.value) {
          const obj = selectedObject.value
          const nodeId = obj.userData.bomItemId || obj.uuid
          const endState: TransformState = {
            nodeId,
            position: [obj.position.x, obj.position.y, obj.position.z],
            rotation: [obj.rotation.x, obj.rotation.y, obj.rotation.z],
            scale: [obj.scale.x, obj.scale.y, obj.scale.z],
          }
          const changed =
            !arraysEqual(transformStartState.position, endState.position) ||
            !arraysEqual(transformStartState.rotation, endState.rotation) ||
            !arraysEqual(transformStartState.scale, endState.scale)
          if (changed) {
            pushHistory({
              type: 'transform',
              nodeId,
              before: { ...transformStartState },
              after: endState,
            })
          }
          transformStartState = null
        }
      }
    })
    tc.addEventListener('objectChange', () => {
      if (ignoreNextChange) {
        ignoreNextChange = false
        return
      }
      hasChanges.value = true
      saveCurrentTransform()
    })
    const helper = tc.getHelper()
    helper.userData.isEditorHelper = true
    scn.add(helper)
    transformControls.value = tc
  }

  function arraysEqual(a: number[], b: number[]): boolean {
    if (a.length !== b.length) return false
    for (let i = 0; i < a.length; i++) {
      if (Math.abs(a[i] - b[i]) > 0.0001) return false
    }
    return true
  }

  function pushHistory(entry: HistoryEntry) {
    undoStack.push(entry)
    redoStack.length = 0
    if (undoStack.length > maxHistorySize) {
      undoStack.shift()
    }
  }

  function applyStateToObject(obj: THREE.Object3D, state: TransformState) {
    ignoreNextChange = true
    obj.position.set(...state.position)
    obj.rotation.set(...state.rotation)
    obj.scale.set(...state.scale)
    transformStates.set(state.nodeId, { ...state })
  }

  function findObjectByNodeId(nodeId: string): THREE.Object3D | null {
    if (!scene) return null
    let found: THREE.Object3D | null = null
    scene.traverse((obj) => {
      if ((obj.userData.bomItemId === nodeId || obj.uuid === nodeId) && !found) {
        found = obj
      }
    })
    return found
  }

  function undo() {
    const entry = undoStack.pop()
    if (!entry) return
    redoStack.push(entry)
    if (entry.type === 'transform' && entry.before) {
      const obj = findObjectByNodeId(entry.nodeId) || selectedObject.value
      if (obj) {
        applyStateToObject(obj, entry.before)
        obj.updateMatrixWorld(true)
      }
    }
  }

  function redo() {
    const entry = redoStack.pop()
    if (!entry) return
    undoStack.push(entry)
    if (entry.type === 'transform' && entry.after) {
      const obj = findObjectByNodeId(entry.nodeId) || selectedObject.value
      if (obj) {
        applyStateToObject(obj, entry.after)
      }
    }
  }

  function clearHistory() {
    undoStack.length = 0
    redoStack.length = 0
  }

  function saveCurrentTransform() {
    const obj = selectedObject.value
    if (!obj) return
    const nodeId = obj.userData.bomItemId || obj.uuid
    transformStates.set(nodeId, {
      nodeId,
      position: [obj.position.x, obj.position.y, obj.position.z],
      rotation: [obj.rotation.x, obj.rotation.y, obj.rotation.z],
      scale: [obj.scale.x, obj.scale.y, obj.scale.z],
    })
  }

  function attach(object: THREE.Object3D) {
    const tc = transformControls.value
    if (!tc) return
    detach()
    tc.attach(object)
    selectedObject.value = object
    tc.setMode(transformMode.value)
    tc.setSpace(transformSpace.value)
  }

  function detach() {
    const tc = transformControls.value
    if (tc) tc.detach()
    selectedObject.value = null
  }

  function setMode(mode: TransformMode) {
    transformMode.value = mode
    const tc = transformControls.value
    if (tc) tc.setMode(mode)
  }

  function setSpace(space: TransformSpace) {
    transformSpace.value = space
    const tc = transformControls.value
    if (tc) tc.setSpace(space)
  }

  function toggleSpace() {
    setSpace(transformSpace.value === 'world' ? 'local' : 'world')
  }

  function setSnapEnabled(enabled: boolean) {
    snapEnabled.value = enabled
    const tc = transformControls.value
    if (tc) {
      if (enabled) {
        tc.setTranslationSnap(snapTranslation.value)
        tc.setRotationSnap(snapRotation.value)
        tc.setScaleSnap(snapScale.value)
      } else {
        tc.setTranslationSnap(null)
        tc.setRotationSnap(null)
        tc.setScaleSnap(null)
      }
    }
  }

  function toggleSnap() {
    setSnapEnabled(!snapEnabled.value)
  }

  function selectAndAttach(object: THREE.Object3D | null) {
    if (!object) {
      detach()
      return
    }
    attach(object)
  }

  function duplicateSelected(scene: THREE.Scene): THREE.Object3D | null {
    const obj = selectedObject.value
    if (!obj) return null
    const clone = obj.clone(true)
    clone.position.x += 2
    const newId = clone.uuid
    clone.userData = {
      ...obj.userData,
      bomItemId: newId,
      nodeId: newId,
      isBomNode: true,
      _duplicatedFrom: obj.userData.bomItemId || obj.userData.nodeId || obj.uuid,
      _isCustomClone: true,
    }
    clone.traverse((c) => {
      if (c !== clone) {
        c.userData = {
          ...c.userData,
          bomItemId: newId,
          nodeId: newId,
          isBomNode: true,
        }
      }
    })
    scene.add(clone)
    pushHistory({
      type: 'add',
      nodeId: newId,
      object: clone,
    })
    return clone
  }

  function deleteSelected(scene: THREE.Scene): boolean {
    const obj = selectedObject.value
    if (!obj) return false
    const nodeId = obj.userData.bomItemId || obj.uuid
    const state = transformStates.get(nodeId) || {
      nodeId,
      position: [obj.position.x, obj.position.y, obj.position.z],
      rotation: [obj.rotation.x, obj.rotation.y, obj.rotation.z],
      scale: [obj.scale.x, obj.scale.y, obj.scale.z],
    }
    pushHistory({
      type: 'delete',
      nodeId,
      before: state,
      object: obj,
    })
    detach()
    scene.remove(obj)
    obj.traverse((child) => {
      if (child instanceof THREE.Mesh) {
        child.geometry?.dispose()
        const mats = Array.isArray(child.material) ? child.material : [child.material]
        mats.forEach(m => m?.dispose())
      }
    })
    return true
  }

  function resetTransform(nodeId?: string) {
    if (nodeId) {
      transformStates.delete(nodeId)
    } else {
      transformStates.clear()
      hasChanges.value = false
    }
  }

  function applyStoredTransform(nodeId: string, object: THREE.Object3D): boolean {
    const state = transformStates.get(nodeId)
    if (!state) return false
    object.position.set(...state.position)
    object.rotation.set(...state.rotation)
    object.scale.set(...state.scale)
    return true
  }

  function getAllTransformStates(): TransformState[] {
    return Array.from(transformStates.values())
  }

  function restoreTransformStates(states: TransformState[]) {
    transformStates.clear()
    for (const s of states) {
      transformStates.set(s.nodeId, s)
    }
  }

  function dispose() {
    detach()
    clearHistory()
    if (transformControls.value) {
      const tc = transformControls.value
      const helper = tc.getHelper()
      try { tc.disconnect() } catch (_) {}
      if (scene && helper) {
        scene.remove(helper)
        helper.traverse((child) => {
          const obj = child as THREE.Mesh | THREE.Line
          if ('geometry' in obj && obj.geometry) obj.geometry.dispose()
          if ('material' in obj && obj.material) {
            const mats = Array.isArray(obj.material) ? obj.material : [obj.material]
            for (const m of mats) if (m && 'dispose' in m) m.dispose()
          }
        })
      }
      transformControls.value = null
    }
    scene = null
  }

  return {
    transformControls,
    transformMode,
    transformSpace,
    selectedObject,
    isTransforming,
    hasChanges,
    snapEnabled,
    canUndo,
    canRedo,
    historySize,
    attachToScene,
    attach,
    detach,
    setMode,
    setSpace,
    toggleSpace,
    setSnapEnabled,
    toggleSnap,
    selectAndAttach,
    saveCurrentTransform,
    resetTransform,
    applyStoredTransform,
    getAllTransformStates,
    restoreTransformStates,
    undo,
    redo,
    clearHistory,
    duplicateSelected,
    deleteSelected,
    dispose,
  }
}

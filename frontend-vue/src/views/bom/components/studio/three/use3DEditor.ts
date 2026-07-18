import { shallowRef, computed, watch, onBeforeUnmount } from 'vue'
import * as THREE from 'three'
import type { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { Editor3D } from './editor/Editor3D'
import { EditorTransformControls } from './editor/EditorTransformControls'
import type { EditorMode, TransformMode } from './editor/types'

export interface Use3DEditorOptions {
  enabled?: boolean
}

export function use3DEditor(
  sceneRef: { value: THREE.Scene | null },
  cameraRef: { value: THREE.PerspectiveCamera | null },
  rendererRef: { value: THREE.WebGLRenderer | null },
  controlsRef: { value: OrbitControls | null },
  options: Use3DEditorOptions = {}
) {
  const editor = shallowRef<Editor3D | null>(null)
  const transformControls = shallowRef<EditorTransformControls | null>(null)
  const isEditorEnabled = shallowRef(options.enabled ?? false)
  const transformMode = shallowRef<TransformMode>('translate')
  const transformSpace = shallowRef<'world' | 'local'>('world')

  let renderHookCleanup: (() => void) | null = null
  let selectionCleanup: (() => void) | null = null
  let disposed = false

  const canUndo = computed(() => {
    if (!editor.value) return false
    return (editor.value.commandHistory as any).canUndo?.value ?? false
  })

  const canRedo = computed(() => {
    if (!editor.value) return false
    return (editor.value.commandHistory as any).canRedo?.value ?? false
  })

  const currentSelection = computed(() => editor.value?.selection ?? null)
  const selectedObjects = computed(() => editor.value?.selection.objects ?? [])
  const activeObject = computed(() => editor.value?.selection.activeObject ?? null)
  const editorMode = computed<EditorMode>(() => editor.value?.settings.mode ?? 'object')

  function enableEditor() {
    if (isEditorEnabled.value || disposed) return
    const scene = sceneRef.value
    const camera = cameraRef.value
    const renderer = rendererRef.value
    const controls = controlsRef.value

    if (!scene || !camera || !renderer) {
      console.warn('[3DEditor] Cannot enable: scene/camera/renderer not ready')
      return
    }

    const dom = renderer.domElement
    const editorInstance = new Editor3D(scene, camera, renderer, dom)
    const transformInstance = new EditorTransformControls(editorInstance, controls)

    editor.value = editorInstance
    transformControls.value = transformInstance
    isEditorEnabled.value = true

    selectionCleanup = editorInstance.on('selectionChanged', (sel) => {
      if (sel.activeObject) {
        transformInstance.attach(sel.activeObject)
      } else {
        transformInstance.detach()
      }
    })

    transformInstance.setMode(transformMode.value)
    transformInstance.setSpace(transformSpace.value)
  }

  function disableEditor() {
    if (!isEditorEnabled.value) return

    if (renderHookCleanup) {
      renderHookCleanup()
      renderHookCleanup = null
    }
    if (selectionCleanup) {
      selectionCleanup()
      selectionCleanup = null
    }

    if (transformControls.value) {
      transformControls.value.dispose()
      transformControls.value = null
    }
    if (editor.value) {
      editor.value.dispose()
      editor.value = null
    }

    isEditorEnabled.value = false
  }

  function setTransformMode(mode: TransformMode) {
    transformMode.value = mode
    if (transformControls.value) {
      transformControls.value.setMode(mode)
    }
  }

  function setTransformSpace(space: 'world' | 'local') {
    transformSpace.value = space
    if (transformControls.value) {
      transformControls.value.setSpace(space)
    }
    if (editor.value) {
      editor.value.setTransformSpace(space)
    }
  }

  function setEditorMode(mode: EditorMode) {
    editor.value?.setMode(mode)
  }

  function undo() {
    editor.value?.undo()
  }

  function redo() {
    editor.value?.redo()
  }

  function selectObject(obj: THREE.Object3D | null, addToSelection = false) {
    if (!editor.value || !obj) {
      editor.value?.clearSelection()
      return
    }
    if (addToSelection) {
      editor.value.select(obj, false)
    } else {
      editor.value.select(obj)
    }
  }

  function clearSelection() {
    editor.value?.clearSelection()
  }

  function deleteSelected() {
    if (!editor.value) return
    const selected = [...editor.value.selection.objects]
    for (const obj of selected) {
      editor.value.removeObject(obj)
    }
    editor.value.clearSelection()
  }

  function focusSelected() {
    const obj = activeObject.value
    if (obj && controlsRef.value && cameraRef.value) {
      const box = new THREE.Box3().setFromObject(obj)
      const center = box.getCenter(new THREE.Vector3())
      const size = box.getSize(new THREE.Vector3())
      const maxDim = Math.max(size.x, size.y, size.z)
      const dist = maxDim * 2.5 + 5

      const dir = new THREE.Vector3(1, 0.8, 1).normalize()
      const targetPos = center.clone().add(dir.multiplyScalar(dist))

      const cam = cameraRef.value
      const ctrls = controlsRef.value
      const startPos = cam.position.clone()
      const startTarget = ctrls.target.clone()
      const startTime = performance.now()
      const duration = 400

      const animate = () => {
        const t = Math.min(1, (performance.now() - startTime) / duration)
        const ease = 1 - Math.pow(1 - t, 3)
        cam.position.lerpVectors(startPos, targetPos, ease)
        ctrls.target.lerpVectors(startTarget, center, ease)
        ctrls.update()
        if (t < 1) requestAnimationFrame(animate)
      }
      animate()
    }
  }

  function duplicateSelected() {
    if (!editor.value) return
    const selected = editor.value.selection.objects
    if (selected.length === 0) return

    const clones: THREE.Object3D[] = []
    for (const obj of selected) {
      const clone = obj.clone(true)
      clone.position.x += 2
      clone.userData.bomItemId = undefined
      clone.traverse((c) => {
        c.userData.bomItemId = undefined
      })
      editor.value.addObject(clone)
      clones.push(clone)
    }
    if (clones.length > 0) {
      editor.value.select(clones)
    }
  }

  function toggleGrid(visible?: boolean) {
    if (!editor.value) return
    const current = editor.value.settings.showGrid
    editor.value.updateSettings({ showGrid: visible ?? !current })
  }

  function toggleHelpers(visible?: boolean) {
    if (!editor.value) return
    const current = editor.value.settings.showHelpers
    editor.value.updateSettings({ showHelpers: visible ?? !current })
  }

  const readyWatcher = watch(
    () => [sceneRef.value, cameraRef.value, rendererRef.value],
    ([scn, cam, r]) => {
      if (scn && cam && r && isEditorEnabled.value && !editor.value) {
        enableEditor()
      }
    },
    { immediate: true }
  )

  onBeforeUnmount(() => {
    disposed = true
    readyWatcher()
    disableEditor()
  })

  return {
    editor,
    transformControls,
    isEditorEnabled,
    canUndo,
    canRedo,
    currentSelection,
    selectedObjects,
    activeObject,
    editorMode,
    transformMode,
    transformSpace,

    enableEditor,
    disableEditor,
    setTransformMode,
    setTransformSpace,
    setEditorMode,
    undo,
    redo,
    selectObject,
    clearSelection,
    deleteSelected,
    focusSelected,
    duplicateSelected,
    toggleGrid,
    toggleHelpers,
  }
}

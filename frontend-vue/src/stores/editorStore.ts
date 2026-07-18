import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { TransformMode, EditorSettings, EditorMode } from '@/views/bom/components/studio/three/editor/types'

export const useEditorStore = defineStore('editor', () => {
  const isEditorMode = ref(false)
  const editorMode = ref<EditorMode>('object')
  const transformMode = ref<TransformMode>('translate')
  const transformSpace = ref<'world' | 'local'>('world')
  const snapEnabled = ref(false)
  const snapGridSize = ref(1)
  const snapAngle = ref(15)
  const showGrid = ref(true)
  const showHelpers = ref(true)
  const wireframeMode = ref(false)
  const showBoundingBoxes = ref(false)
  const showNormals = ref(false)
  const selectedObjects = ref<string[]>([])
  const canUndo = ref(false)
  const canRedo = ref(false)
  const historySize = ref(0)

  const settings = computed<EditorSettings>(() => ({
    mode: editorMode.value,
    transformSpace: transformSpace.value,
    snap: {
      enabled: snapEnabled.value,
      gridSize: snapGridSize.value,
      vertexSnap: true,
      edgeSnap: true,
      faceSnap: true,
      angleSnap: true,
      angleSnapIncrement: snapAngle.value,
    },
    showGrid: showGrid.value,
    showHelpers: showHelpers.value,
    wireframeMode: wireframeMode.value,
    showBoundingBoxes: showBoundingBoxes.value,
    showNormals: showNormals.value,
  }))

  function setTransformMode(mode: TransformMode) {
    transformMode.value = mode
  }

  function setEditorMode(mode: EditorMode) {
    editorMode.value = mode
  }

  function toggleTransformSpace() {
    transformSpace.value = transformSpace.value === 'world' ? 'local' : 'world'
  }

  function setSnapEnabled(enabled: boolean) {
    snapEnabled.value = enabled
  }

  function setEditorEnabled(enabled: boolean) {
    isEditorMode.value = enabled
  }

  function setSelectedObjects(ids: string[]) {
    selectedObjects.value = ids
  }

  function setHistoryState(undo: boolean, redo: boolean, size: number) {
    canUndo.value = undo
    canRedo.value = redo
    historySize.value = size
  }

  function reset() {
    isEditorMode.value = false
    editorMode.value = 'object'
    transformMode.value = 'translate'
    transformSpace.value = 'world'
    snapEnabled.value = false
    selectedObjects.value = []
    canUndo.value = false
    canRedo.value = false
    historySize.value = 0
  }

  return {
    isEditorMode,
    editorMode,
    transformMode,
    transformSpace,
    snapEnabled,
    snapGridSize,
    snapAngle,
    showGrid,
    showHelpers,
    wireframeMode,
    showBoundingBoxes,
    showNormals,
    selectedObjects,
    canUndo,
    canRedo,
    historySize,
    settings,
    setTransformMode,
    setEditorMode,
    toggleTransformSpace,
    setSnapEnabled,
    setEditorEnabled,
    setSelectedObjects,
    setHistoryState,
    reset,
  }
})

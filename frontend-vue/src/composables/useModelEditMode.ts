import { ref, shallowRef, type Ref, type ShallowRef } from 'vue'
import * as THREE from 'three'

export type EditMode = 'object' | 'vertex' | 'face' | 'edge'

export interface UseModelEditModeOptions {
  camera: Ref<THREE.Camera | null>
  domElement: Ref<HTMLElement | null>
}

export interface UseModelEditModeReturn {
  mode: Ref<EditMode>
  selectedMesh: ShallowRef<THREE.Mesh | null>
  selectedIndices: Ref<Set<number>>
  setMode: (m: EditMode) => void
  handleClick: (event: MouseEvent) => void
  clearSelection: () => void
  applyHighlight: (mesh: THREE.Mesh | null) => void
}

export function useModelEditMode(opts: UseModelEditModeOptions): UseModelEditModeReturn {
  const mode = ref<EditMode>('object')
  const selectedMesh = shallowRef<THREE.Mesh | null>(null)
  const selectedIndices = ref<Set<number>>(new Set())
  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()

  function setMode(m: EditMode) {
    mode.value = m
    if (m === 'object') {
      clearSelection()
    }
  }

  function clearSelection() {
    selectedMesh.value = null
    selectedIndices.value = new Set()
  }

  function handleClick(event: MouseEvent) {
    const cam = opts.camera.value
    const dom = opts.domElement.value
    if (!cam || !dom) return

    const rect = dom.getBoundingClientRect()
    pointer.x = ((event.clientX - rect.left) / rect.width) * 2 - 1
    pointer.y = -((event.clientY - rect.top) / rect.height) * 2 + 1
    raycaster.setFromCamera(pointer, cam)

    const meshes: THREE.Object3D[] = []
    cam.traverse((obj) => {
      if ((obj as THREE.Mesh).isMesh) meshes.push(obj)
    })
    const intersects = raycaster.intersectObjects(meshes, false)
    if (intersects.length === 0) {
      clearSelection()
      return
    }
    const hit = intersects[0]
    const mesh = hit.object as THREE.Mesh
    selectedMesh.value = mesh
    applyHighlight(mesh)

    if (mode.value === 'face' && hit.face) {
      selectedIndices.value = new Set([hit.faceIndex ?? 0])
    } else if (mode.value === 'vertex' && mesh.geometry) {
      const pos = mesh.geometry.attributes.position
      if (pos) {
        const p = hit.point
        let minDist = Infinity
        let minIdx = 0
        const v = new THREE.Vector3()
        for (let i = 0; i < pos.count; i++) {
          v.fromBufferAttribute(pos, i)
          mesh.localToWorld(v)
          const d = v.distanceTo(p)
          if (d < minDist) {
            minDist = d
            minIdx = i
          }
        }
        selectedIndices.value = new Set([minIdx])
      }
    } else if (mode.value === 'edge' && hit.face) {
      const a = hit.face.a
      const b = hit.face.b
      const c = hit.face.c
      selectedIndices.value = new Set([a, b, c])
    } else {
      selectedIndices.value = new Set()
    }
  }

  function applyHighlight(mesh: THREE.Mesh | null) {
    if (!mesh) return
    const mats = Array.isArray(mesh.material) ? mesh.material : [mesh.material]
    mats.forEach((m) => {
      if (m && (m as any).emissive) {
        ;(m as any).emissive = new THREE.Color(0x6366f1)
      }
    })
  }

  return {
    mode,
    selectedMesh,
    selectedIndices,
    setMode,
    handleClick,
    clearSelection,
    applyHighlight,
  }
}

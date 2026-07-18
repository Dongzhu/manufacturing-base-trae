import { ref, watch } from 'vue'
import * as THREE from 'three'

export interface MaterialState {
  metalness: number
  roughness: number
  emissive: number
  opacity: number
  color: string
}

export interface UseMaterialEditorOptions {
  onChange?: (state: MaterialState) => void
}

export function useMaterialEditor(opts: UseMaterialEditorOptions = {}) {
  const state = ref<MaterialState>({
    metalness: 0.5,
    roughness: 0.5,
    emissive: 0,
    opacity: 1,
    color: '#a0a0a0',
  })
  const target = ref<THREE.MeshStandardMaterial | null>(null)

  function attach(material: THREE.MeshStandardMaterial) {
    target.value = material
    state.value = {
      metalness: material.metalness ?? 0.5,
      roughness: material.roughness ?? 0.5,
      emissive: material.emissiveIntensity ?? 0,
      opacity: material.opacity ?? 1,
      color: '#' + material.color.getHexString(),
    }
  }

  function detach() {
    target.value = null
  }

  function apply() {
    if (!target.value) return
    target.value.metalness = state.value.metalness
    target.value.roughness = state.value.roughness
    target.value.emissiveIntensity = state.value.emissive
    target.value.opacity = state.value.opacity
    target.value.transparent = state.value.opacity < 1
    target.value.color.set(state.value.color)
    target.value.needsUpdate = true
    opts.onChange?.(state.value)
  }

  watch(
    () => ({ ...state.value }),
    () => apply(),
    { deep: true }
  )

  function setColor(hex: string) {
    state.value.color = hex
  }

  return {
    state,
    target,
    attach,
    detach,
    apply,
    setColor,
  }
}

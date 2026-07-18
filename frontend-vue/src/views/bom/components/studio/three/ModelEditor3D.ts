import * as THREE from 'three'
import { loadModelAuto, disposeGroup, type LoadedModelResult } from './FormatConverters'

export interface ModelReplacementOptions {
  preserveTransform?: boolean
  onProgress?: (msg: string) => void
}

export class ModelEditor3D {
  private currentGroup: THREE.Group | null = null
  private containerObject: THREE.Object3D
  private preservedTransform: { position: THREE.Vector3; rotation: THREE.Euler; scale: THREE.Vector3 } | null = null

  constructor(_scene: THREE.Scene, container: THREE.Object3D) {
    this.containerObject = container
  }

  async replaceModel(url: string, format: string, options: ModelReplacementOptions = {}): Promise<LoadedModelResult> {
    if (options.preserveTransform && this.currentGroup) {
      this.preservedTransform = {
        position: this.currentGroup.position.clone(),
        rotation: this.currentGroup.rotation.clone(),
        scale: this.currentGroup.scale.clone(),
      }
    }
    this.disposeCurrent()
    options.onProgress?.('正在加载模型...')
    const result = await loadModelAuto(url, format)
    options.onProgress?.('模型加载完成')
    if (this.preservedTransform) {
      result.group.position.copy(this.preservedTransform.position)
      result.group.rotation.copy(this.preservedTransform.rotation)
      result.group.scale.copy(this.preservedTransform.scale)
      this.preservedTransform = null
    }
    this.currentGroup = result.group
    this.containerObject.add(result.group)
    return result
  }

  disposeCurrent() {
    if (this.currentGroup) {
      this.containerObject.remove(this.currentGroup)
      disposeGroup(this.currentGroup)
      this.currentGroup = null
    }
  }

  applyMaterial(materialConfig: {
    color?: string
    metalness?: number
    roughness?: number
    emissive?: string
    opacity?: number
  }): void {
    if (!this.currentGroup) return
    this.currentGroup.traverse((obj) => {
      const mesh = obj as THREE.Mesh
      if (mesh.isMesh && mesh.material) {
        const mat = mesh.material as THREE.MeshStandardMaterial
        if (materialConfig.color) mat.color.set(materialConfig.color)
        if (typeof materialConfig.metalness === 'number') mat.metalness = materialConfig.metalness
        if (typeof materialConfig.roughness === 'number') mat.roughness = materialConfig.roughness
        if (typeof materialConfig.opacity === 'number') {
          mat.opacity = materialConfig.opacity
          mat.transparent = materialConfig.opacity < 1
        }
        mat.needsUpdate = true
      }
    })
  }

  getCurrentGroup(): THREE.Group | null {
    return this.currentGroup
  }
}

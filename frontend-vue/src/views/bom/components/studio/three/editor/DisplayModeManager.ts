import * as THREE from 'three'
import type { EditorAPI } from './types'

export type DisplayMode = 'solid' | 'wireframe' | 'transparent' | 'xray' | 'material' | 'normal'

export interface DisplayModeState {
  mode: DisplayMode
  opacity: number
  wireframeWidth: number
}

export class DisplayModeManager {
  private editor: EditorAPI
  private originalMaterials = new Map<string, THREE.Material | THREE.Material[]>()
  private currentMode: DisplayMode = 'solid'
  private currentOpacity = 1.0
  private wireframeWidth = 1

  constructor(editor: EditorAPI) {
    this.editor = editor
  }

  /**
   * 设置显示模式
   */
  setDisplayMode(mode: DisplayMode): void {
    if (this.currentMode === mode) return

    // 恢复原始材质
    this.restoreAllMaterials()

    this.currentMode = mode

    // 应用新模式的材质
    this.applyModeMaterials()
  }

  /**
   * 获取当前显示模式
   */
  getDisplayMode(): DisplayMode {
    return this.currentMode
  }

  /**
   * 设置透明度（用于透明/X-Ray模式）
   */
  setOpacity(opacity: number): void {
    this.currentOpacity = Math.max(0, Math.min(1, opacity))
    if (this.currentMode === 'transparent' || this.currentMode === 'xray') {
      this.applyModeMaterials()
    }
  }

  /**
   * 获取当前透明度
   */
  getOpacity(): number {
    return this.currentOpacity
  }

  /**
   * 设置线框宽度
   */
  setWireframeWidth(width: number): void {
    this.wireframeWidth = Math.max(1, Math.min(10, width))
    if (this.currentMode === 'wireframe') {
      this.applyModeMaterials()
    }
  }

  /**
   * 获取线框宽度
   */
  getWireframeWidth(): number {
    return this.wireframeWidth
  }

  /**
   * 获取当前状态
   */
  getState(): DisplayModeState {
    return {
      mode: this.currentMode,
      opacity: this.currentOpacity,
      wireframeWidth: this.wireframeWidth
    }
  }

  /**
   * 恢复状态
   */
  setState(state: DisplayModeState): void {
    this.currentOpacity = state.opacity
    this.wireframeWidth = state.wireframeWidth
    this.setDisplayMode(state.mode)
  }

  /**
   * 恢复所有对象的原始材质
   */
  restoreAllMaterials(): void {
    this.editor.scene.traverse((obj) => {
      if (!(obj as THREE.Mesh).isMesh) return
      if (obj.userData.isEditorHelper) return

      const mesh = obj as THREE.Mesh
      const original = this.originalMaterials.get(mesh.uuid)
      
      if (original) {
        mesh.material = original
        this.originalMaterials.delete(mesh.uuid)
      }
    })
  }

  /**
   * 应用当前模式的材质
   */
  private applyModeMaterials(): void {
    this.editor.scene.traverse((obj) => {
      if (!(obj as THREE.Mesh).isMesh) return
      if (obj.userData.isEditorHelper) return

      const mesh = obj as THREE.Mesh
      if (!mesh.material) return

      // 保存原始材质
      if (!this.originalMaterials.has(mesh.uuid)) {
        this.originalMaterials.set(mesh.uuid, mesh.material)
      }

      // 根据模式创建新材质
      const newMaterial = this.createMaterialForMode(mesh)
      if (newMaterial) {
        mesh.material = newMaterial
      }
    })
  }

  /**
   * 根据模式创建材质
   */
  private createMaterialForMode(mesh: THREE.Mesh): THREE.Material | null {
    const original = this.originalMaterials.get(mesh.uuid)
    if (!original) return null

    switch (this.currentMode) {
      case 'solid':
        return this.createSolidMaterial(original)
      
      case 'wireframe':
        return this.createWireframeMaterial(original)
      
      case 'transparent':
        return this.createTransparentMaterial(original)
      
      case 'xray':
        return this.createXRayMaterial(original)
      
      case 'material':
        return this.createMaterialPreviewMaterial(original)
      
      case 'normal':
        return this.createNormalMaterial()
      
      default:
        return null
    }
  }

  /**
   * 实体模式材质
   */
  private createSolidMaterial(original: THREE.Material | THREE.Material[]): THREE.Material {
    if (Array.isArray(original)) {
      // 多材质情况，使用第一个
      const mat = original[0]
      return this.cloneMaterial(mat)
    }

    return this.cloneMaterial(original)
  }

  /**
   * 线框模式材质
   */
  private createWireframeMaterial(original: THREE.Material | THREE.Material[]): THREE.Material {
    const baseMat = Array.isArray(original) ? original[0] : original
    
    // 获取原始颜色
    let color = 0x888888
    if (baseMat && 'color' in baseMat) {
      color = (baseMat as THREE.MeshStandardMaterial).color.getHex()
    }

    return new THREE.LineBasicMaterial({
      color,
      linewidth: this.wireframeWidth,
      transparent: true,
      opacity: 0.8
    })
  }

  /**
   * 透明模式材质
   */
  private createTransparentMaterial(original: THREE.Material | THREE.Material[]): THREE.Material {
    const baseMat = Array.isArray(original) ? original[0] : original
    
    let color = 0x4488ff
    if (baseMat && 'color' in baseMat) {
      color = (baseMat as THREE.MeshStandardMaterial).color.getHex()
    }

    return new THREE.MeshStandardMaterial({
      color,
      transparent: true,
      opacity: this.currentOpacity,
      side: THREE.DoubleSide,
      depthWrite: false
    })
  }

  /**
   * X-Ray模式材质
   */
  private createXRayMaterial(original: THREE.Material | THREE.Material[]): THREE.Material {
    const baseMat = Array.isArray(original) ? original[0] : original
    
    let color = 0x00ffff
    if (baseMat && 'color' in baseMat) {
      color = (baseMat as THREE.MeshStandardMaterial).color.getHex()
    }

    return new THREE.MeshBasicMaterial({
      color,
      transparent: true,
      opacity: this.currentOpacity * 0.5,
      side: THREE.DoubleSide,
      depthTest: false,
      depthWrite: false
    })
  }

  /**
   * 材质预览模式
   */
  private createMaterialPreviewMaterial(original: THREE.Material | THREE.Material[]): THREE.Material {
    const baseMat = Array.isArray(original) ? original[0] : original
    
    // 尽量保留原始材质的视觉效果
    if (baseMat instanceof THREE.MeshStandardMaterial) {
      const mat = baseMat.clone()
      mat.transparent = false
      mat.opacity = 1
      return mat
    }

    if (baseMat instanceof THREE.MeshPhongMaterial) {
      const mat = baseMat.clone()
      mat.transparent = false
      mat.opacity = 1
      return mat
    }

    // 默认使用标准材质
    let color = 0x888888
    if (baseMat && 'color' in baseMat) {
      color = (baseMat as THREE.MeshStandardMaterial).color.getHex()
    }

    return new THREE.MeshStandardMaterial({
      color,
      roughness: 0.5,
      metalness: 0.5
    })
  }

  /**
   * 法线可视化材质
   */
  private createNormalMaterial(): THREE.Material {
    return new THREE.MeshNormalMaterial({
      side: THREE.DoubleSide
    })
  }

  /**
   * 克隆材质
   */
  private cloneMaterial(material: THREE.Material): THREE.Material {
    if (material instanceof THREE.MeshStandardMaterial) {
      return material.clone()
    }
    if (material instanceof THREE.MeshPhongMaterial) {
      return material.clone()
    }
    if (material instanceof THREE.MeshBasicMaterial) {
      return material.clone()
    }
    if (material instanceof THREE.LineBasicMaterial) {
      return material.clone()
    }
    
    // 默认返回标准材质
    let color = 0x888888
    if ('color' in material) {
      color = (material as any).color.getHex()
    }

    return new THREE.MeshStandardMaterial({
      color,
      roughness: 0.5,
      metalness: 0.5
    })
  }

  /**
   * 切换线框显示（不影响当前模式）
   */
  toggleWireframe(): boolean {
    const isWireframe = this.currentMode === 'wireframe'
    if (isWireframe) {
      this.setDisplayMode('solid')
    } else {
      this.setDisplayMode('wireframe')
    }
    return !isWireframe
  }

  /**
   * 切换透明显示
   */
  toggleTransparency(): boolean {
    const isTransparent = this.currentMode === 'transparent'
    if (isTransparent) {
      this.setDisplayMode('solid')
    } else {
      this.setDisplayMode('transparent')
    }
    return !isTransparent
  }

  /**
   * 循环切换显示模式
   */
  cycleDisplayMode(): DisplayMode {
    const modes: DisplayMode[] = ['solid', 'wireframe', 'transparent', 'xray', 'material', 'normal']
    const currentIndex = modes.indexOf(this.currentMode)
    const nextIndex = (currentIndex + 1) % modes.length
    const nextMode = modes[nextIndex]
    this.setDisplayMode(nextMode)
    return nextMode
  }

  /**
   * 清理资源
   */
  dispose(): void {
    this.restoreAllMaterials()
    this.originalMaterials.clear()
  }
}

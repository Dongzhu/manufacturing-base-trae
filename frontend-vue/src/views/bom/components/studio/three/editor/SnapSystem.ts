import * as THREE from 'three'
import type { EditorAPI, SnapSettings } from './types'

export interface SnapResult {
  position: THREE.Vector3
  snapped: boolean
  snapType: 'grid' | 'vertex' | 'edge' | 'face' | null
  snapTarget?: THREE.Object3D
}

export class SnapSystem {
  private editor: EditorAPI
  private gridPlane: THREE.Plane
  private tempVec = new THREE.Vector3()
  private tempVec2 = new THREE.Vector3()
  private raycaster = new THREE.Raycaster()

  constructor(editor: EditorAPI) {
    this.editor = editor
    this.gridPlane = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0)
  }

  get settings(): SnapSettings {
    return this.editor.settings.snap
  }

  /**
   * 对位置进行捕捉
   */
  snapPosition(
    position: THREE.Vector3,
    mouseEvent?: MouseEvent,
    excludeObject?: THREE.Object3D
  ): SnapResult {
    if (!this.settings.enabled) {
      return { position: position.clone(), snapped: false, snapType: null }
    }

    // 1. 尝试顶点捕捉
    if (this.settings.vertexSnap && mouseEvent) {
      const vertexSnap = this.snapToVertex(mouseEvent, excludeObject)
      if (vertexSnap) {
        return {
          position: vertexSnap,
          snapped: true,
          snapType: 'vertex',
          snapTarget: this.findClosestObject(vertexSnap, excludeObject)
        }
      }
    }

    // 2. 尝试边捕捉
    if (this.settings.edgeSnap && mouseEvent) {
      const edgeSnap = this.snapToEdge(mouseEvent, position, excludeObject)
      if (edgeSnap) {
        return {
          position: edgeSnap,
          snapped: true,
          snapType: 'edge',
          snapTarget: this.findClosestObject(edgeSnap, excludeObject)
        }
      }
    }

    // 3. 尝试面捕捉
    if (this.settings.faceSnap && mouseEvent) {
      const faceSnap = this.snapToFace(mouseEvent, excludeObject)
      if (faceSnap) {
        return {
          position: faceSnap,
          snapped: true,
          snapType: 'face',
          snapTarget: this.findClosestObject(faceSnap, excludeObject)
        }
      }
    }

    // 4. 网格捕捉
    if (this.settings.gridSize > 0) {
      const gridSnap = this.snapToGrid(position)
      return {
        position: gridSnap,
        snapped: true,
        snapType: 'grid'
      }
    }

    return { position: position.clone(), snapped: false, snapType: null }
  }

  /**
   * 对角度进行捕捉
   */
  snapAngle(angle: number): number {
    if (!this.settings.angleSnap) return angle

    const increment = this.settings.angleSnapIncrement * (Math.PI / 180)
    if (increment <= 0) return angle

    return Math.round(angle / increment) * increment
  }

  /**
   * 对数值进行捕捉
   */
  snapValue(value: number, increment?: number): number {
    const inc = increment ?? this.settings.gridSize
    if (inc <= 0) return value
    return Math.round(value / inc) * inc
  }

  /**
   * 网格捕捉
   */
  private snapToGrid(position: THREE.Vector3): THREE.Vector3 {
    const gridSize = this.settings.gridSize
    if (gridSize <= 0) return position.clone()

    const result = position.clone()
    result.x = Math.round(result.x / gridSize) * gridSize
    result.y = Math.round(result.y / gridSize) * gridSize
    result.z = Math.round(result.z / gridSize) * gridSize
    return result
  }

  /**
   * 顶点捕捉
   */
  private snapToVertex(
    mouseEvent: MouseEvent,
    excludeObject?: THREE.Object3D
  ): THREE.Vector3 | null {
    const rect = this.editor.renderer.domElement.getBoundingClientRect()
    const mouse = new THREE.Vector2(
      ((mouseEvent.clientX - rect.left) / rect.width) * 2 - 1,
      -((mouseEvent.clientY - rect.top) / rect.height) * 2 + 1
    )

    this.raycaster.setFromCamera(mouse, this.editor.camera)
    
    // 获取所有可捕捉的网格对象
    const meshes = this.getSnappableMeshes(excludeObject)
    const intersects = this.raycaster.intersectObjects(meshes, true)

    if (intersects.length === 0) return null

    // 查找最近的顶点
    let closestVertex: THREE.Vector3 | null = null
    let minDistance = Infinity
    const threshold = this.getSnapThreshold()

    for (const intersect of intersects) {
      const mesh = intersect.object as THREE.Mesh
      if (!mesh.geometry) continue

      const geometry = mesh.geometry as THREE.BufferGeometry
      const positions = geometry.getAttribute('position')
      if (!positions) continue

      // 转换世界坐标到本地坐标
      const localPoint = mesh.worldToLocal(intersect.point.clone())

      // 查找最近的顶点
      for (let i = 0; i < positions.count; i++) {
        const vx = positions.getX(i)
        const vy = positions.getY(i)
        const vz = positions.getZ(i)
        
        this.tempVec.set(vx, vy, vz)
        const distance = localPoint.distanceTo(this.tempVec)

        if (distance < threshold && distance < minDistance) {
          minDistance = distance
          closestVertex = new THREE.Vector3(vx, vy, vz)
          // 转换回世界坐标
          mesh.localToWorld(closestVertex)
        }
      }
    }

    return closestVertex
  }

  /**
   * 边捕捉
   */
  private snapToEdge(
    mouseEvent: MouseEvent,
    currentPosition: THREE.Vector3,
    excludeObject?: THREE.Object3D
  ): THREE.Vector3 | null {
    const rect = this.editor.renderer.domElement.getBoundingClientRect()
    const mouse = new THREE.Vector2(
      ((mouseEvent.clientX - rect.left) / rect.width) * 2 - 1,
      -((mouseEvent.clientY - rect.top) / rect.height) * 2 + 1
    )

    this.raycaster.setFromCamera(mouse, this.editor.camera)
    const meshes = this.getSnappableMeshes(excludeObject)
    const intersects = this.raycaster.intersectObjects(meshes, true)

    if (intersects.length === 0) return null

    let closestPoint: THREE.Vector3 | null = null
    let minDistance = Infinity
    const threshold = this.getSnapThreshold()

    for (const intersect of intersects) {
      const mesh = intersect.object as THREE.Mesh
      if (!mesh.geometry) continue

      const geometry = mesh.geometry as THREE.BufferGeometry
      const positions = geometry.getAttribute('position')
      const indices = geometry.getIndex()

      if (!positions) continue

      // 遍历所有边
      const edgeCount = indices ? indices.count / 3 : positions.count / 3
      for (let i = 0; i < edgeCount; i++) {
        let i0: number, i1: number, i2: number

        if (indices) {
          i0 = indices.getX(i * 3)
          i1 = indices.getX(i * 3 + 1)
          i2 = indices.getX(i * 3 + 2)
        } else {
          i0 = i * 3
          i1 = i * 3 + 1
          i2 = i * 3 + 2
        }

        // 检查三条边
        const edges = [
          [i0, i1],
          [i1, i2],
          [i2, i0]
        ]

        for (const [a, b] of edges) {
          this.tempVec.set(
            positions.getX(a),
            positions.getY(a),
            positions.getZ(a)
          )
          this.tempVec2.set(
            positions.getX(b),
            positions.getY(b),
            positions.getZ(b)
          )

          // 转换到世界坐标
          mesh.localToWorld(this.tempVec)
          mesh.localToWorld(this.tempVec2)

          // 计算点到线段的最近点
          const pointOnEdge = this.closestPointOnSegment(
            intersect.point,
            this.tempVec,
            this.tempVec2
          )

          const distance = intersect.point.distanceTo(pointOnEdge)
          if (distance < threshold && distance < minDistance) {
            minDistance = distance
            closestPoint = pointOnEdge.clone()
          }
        }
      }
    }

    return closestPoint
  }

  /**
   * 面捕捉
   */
  private snapToFace(
    mouseEvent: MouseEvent,
    excludeObject?: THREE.Object3D
  ): THREE.Vector3 | null {
    const rect = this.editor.renderer.domElement.getBoundingClientRect()
    const mouse = new THREE.Vector2(
      ((mouseEvent.clientX - rect.left) / rect.width) * 2 - 1,
      -((mouseEvent.clientY - rect.top) / rect.height) * 2 + 1
    )

    this.raycaster.setFromCamera(mouse, this.editor.camera)
    const meshes = this.getSnappableMeshes(excludeObject)
    const intersects = this.raycaster.intersectObjects(meshes, true)

    if (intersects.length === 0) return null

    // 返回最近的面交点
    return intersects[0].point.clone()
  }

  /**
   * 获取可捕捉的网格对象
   */
  private getSnappableMeshes(excludeObject?: THREE.Object3D): THREE.Mesh[] {
    const meshes: THREE.Mesh[] = []
    
    this.editor.scene.traverse((obj) => {
      if (obj === excludeObject) return
      if (obj.userData.isEditorHelper) return
      if ((obj as THREE.Mesh).isMesh) {
        meshes.push(obj as THREE.Mesh)
      }
    })

    return meshes
  }

  /**
   * 查找最近的对象
   */
  private findClosestObject(
    position: THREE.Vector3,
    excludeObject?: THREE.Object3D
  ): THREE.Object3D | undefined {
    let closest: THREE.Object3D | undefined
    let minDistance = Infinity

    this.editor.scene.traverse((obj) => {
      if (obj === excludeObject) return
      if (obj.userData.isEditorHelper) return
      if (!(obj as THREE.Mesh).isMesh) return

      const mesh = obj as THREE.Mesh
      if (!mesh.geometry) return

      const bbox = new THREE.Box3().setFromObject(mesh)
      const center = new THREE.Vector3()
      bbox.getCenter(center)

      const distance = position.distanceTo(center)
      if (distance < minDistance) {
        minDistance = distance
        closest = obj
      }
    })

    return closest
  }

  /**
   * 计算点到线段的最近点
   */
  private closestPointOnSegment(
    point: THREE.Vector3,
    segStart: THREE.Vector3,
    segEnd: THREE.Vector3
  ): THREE.Vector3 {
    const segVec = segEnd.clone().sub(segStart)
    const segLenSq = segVec.lengthSq()
    
    if (segLenSq === 0) return segStart.clone()

    const t = Math.max(0, Math.min(1, 
      point.clone().sub(segStart).dot(segVec) / segLenSq
    ))

    return segStart.clone().add(segVec.multiplyScalar(t))
  }

  /**
   * 获取捕捉阈值（屏幕像素转换为世界单位）
   */
  private getSnapThreshold(): number {
    // 假设10像素的捕捉范围
    const pixelThreshold = 10
    const viewport = this.editor.viewport
    
    // 使用相机投影计算世界单位
    const fov = this.editor.camera.fov * (Math.PI / 180)
    const distance = this.editor.camera.position.length()
    const worldHeight = 2 * Math.tan(fov / 2) * distance
    const pixelToWorld = worldHeight / viewport.height

    return pixelThreshold * pixelToWorld
  }

  /**
   * 创建捕捉可视化辅助对象
   */
  createSnapIndicator(): THREE.Object3D {
    const group = new THREE.Group()
    group.userData.isEditorHelper = true

    // 顶点捕捉指示器
    const vertexIndicator = new THREE.Mesh(
      new THREE.SphereGeometry(0.1, 8, 8),
      new THREE.MeshBasicMaterial({
        color: 0x00ff00,
        transparent: true,
        opacity: 0.8
      })
    )
    vertexIndicator.name = 'snap-vertex'
    vertexIndicator.visible = false
    group.add(vertexIndicator)

    // 边捕捉指示器
    const edgeIndicator = new THREE.Mesh(
      new THREE.SphereGeometry(0.08, 8, 8),
      new THREE.MeshBasicMaterial({
        color: 0x00ffff,
        transparent: true,
        opacity: 0.8
      })
    )
    edgeIndicator.name = 'snap-edge'
    edgeIndicator.visible = false
    group.add(edgeIndicator)

    // 面捕捉指示器
    const faceIndicator = new THREE.Mesh(
      new THREE.CircleGeometry(0.15, 16),
      new THREE.MeshBasicMaterial({
        color: 0xffff00,
        transparent: true,
        opacity: 0.6,
        side: THREE.DoubleSide
      })
    )
    faceIndicator.name = 'snap-face'
    faceIndicator.visible = false
    group.add(faceIndicator)

    return group
  }

  /**
   * 更新捕捉指示器
   */
  updateSnapIndicator(
    indicator: THREE.Object3D,
    snapResult: SnapResult
  ): void {
    const vertexIndicator = indicator.getObjectByName('snap-vertex')
    const edgeIndicator = indicator.getObjectByName('snap-edge')
    const faceIndicator = indicator.getObjectByName('snap-face')

    if (vertexIndicator) vertexIndicator.visible = false
    if (edgeIndicator) edgeIndicator.visible = false
    if (faceIndicator) faceIndicator.visible = false

    if (!snapResult.snapped) return

    switch (snapResult.snapType) {
      case 'vertex':
        if (vertexIndicator) {
          vertexIndicator.position.copy(snapResult.position)
          vertexIndicator.visible = true
        }
        break
      case 'edge':
        if (edgeIndicator) {
          edgeIndicator.position.copy(snapResult.position)
          edgeIndicator.visible = true
        }
        break
      case 'face':
        if (faceIndicator) {
          faceIndicator.position.copy(snapResult.position)
          faceIndicator.visible = true
        }
        break
    }
  }
}

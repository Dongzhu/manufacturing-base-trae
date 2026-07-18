import * as THREE from 'three'
import { ref, shallowRef, computed } from 'vue'
import type { EditorAPI } from './types'

export interface PerformanceStats {
  fps: number
  frameTime: number
  drawCalls: number
  triangles: number
  points: number
  lines: number
  geometries: number
  textures: number
  programs: number
  memoryUsage: number
  gpuMemoryEstimate: number
  sceneObjects: number
  totalVertices: number
  totalFaces: number
}

export interface PerformanceSample {
  timestamp: number
  fps: number
  frameTime: number
  drawCalls: number
  triangles: number
  memoryUsage: number
}

export class PerformanceMonitor {
  private editor: EditorAPI
  private frames = 0
  private lastTime = performance.now()
  private fpsHistory: PerformanceSample[] = []
  private maxHistorySize = 300
  private updateInterval = 500
  private lastUpdate = 0
  private animationFrameId: number | null = null
  private isRunning = false

  private _fps = ref(0)
  private _frameTime = ref(0)
  private _drawCalls = ref(0)
  private _triangles = ref(0)
  private _points = ref(0)
  private _lines = ref(0)
  private _geometries = ref(0)
  private _textures = ref(0)
  private _programs = ref(0)
  private _memoryUsage = ref(0)
  private _gpuMemoryEstimate = ref(0)
  private _sceneObjects = ref(0)
  private _totalVertices = ref(0)
  private _totalFaces = ref(0)

  public stats = computed<PerformanceStats>(() => ({
    fps: this._fps.value,
    frameTime: this._frameTime.value,
    drawCalls: this._drawCalls.value,
    triangles: this._triangles.value,
    points: this._points.value,
    lines: this._lines.value,
    geometries: this._geometries.value,
    textures: this._textures.value,
    programs: this._programs.value,
    memoryUsage: this._memoryUsage.value,
    gpuMemoryEstimate: this._gpuMemoryEstimate.value,
    sceneObjects: this._sceneObjects.value,
    totalVertices: this._totalVertices.value,
    totalFaces: this._totalFaces.value,
  }))

  public fpsHistoryRef = shallowRef<PerformanceSample[]>([])

  public avgFps = computed(() => {
    const history = this.fpsHistoryRef.value
    if (history.length === 0) return 0
    return history.reduce((sum, s) => sum + s.fps, 0) / history.length
  })

  public minFps = computed(() => {
    const history = this.fpsHistoryRef.value
    if (history.length === 0) return 0
    return Math.min(...history.map((s) => s.fps))
  })

  public maxFps = computed(() => {
    const history = this.fpsHistoryRef.value
    if (history.length === 0) return 0
    return Math.max(...history.map((s) => s.fps))
  })

  constructor(editor: EditorAPI) {
    this.editor = editor
  }

  start(): void {
    if (this.isRunning) return
    this.isRunning = true
    this.lastTime = performance.now()
    this.lastUpdate = this.lastTime
    this.frames = 0
    this.tick()
  }

  stop(): void {
    this.isRunning = false
    if (this.animationFrameId !== null) {
      cancelAnimationFrame(this.animationFrameId)
      this.animationFrameId = null
    }
  }

  private tick = (): void => {
    if (!this.isRunning) return

    this.frames++
    const now = performance.now()
    const elapsed = now - this.lastTime

    if (elapsed >= this.updateInterval) {
      const fps = Math.round((this.frames * 1000) / elapsed)
      const frameTime = Math.round((elapsed / this.frames) * 100) / 100

      this._fps.value = fps
      this._frameTime.value = frameTime

      this.updateRendererStats()
      this.updateSceneStats()
      this.updateMemoryStats()

      const sample: PerformanceSample = {
        timestamp: now,
        fps,
        frameTime,
        drawCalls: this._drawCalls.value,
        triangles: this._triangles.value,
        memoryUsage: this._memoryUsage.value,
      }

      this.fpsHistory.push(sample)
      if (this.fpsHistory.length > this.maxHistorySize) {
        this.fpsHistory.shift()
      }
      this.fpsHistoryRef.value = [...this.fpsHistory]

      this.frames = 0
      this.lastTime = now
      this.lastUpdate = now
    }

    this.animationFrameId = requestAnimationFrame(this.tick)
  }

  private updateRendererStats(): void {
    const info = this.editor.renderer.info

    this._drawCalls.value = info.render.calls
    this._triangles.value = info.render.triangles
    this._points.value = info.render.points
    this._lines.value = info.render.lines

    this._geometries.value = info.memory.geometries
    this._textures.value = info.memory.textures
    this._programs.value = info.programs ? info.programs.length : 0
  }

  private updateSceneStats(): void {
    let objectCount = 0
    let totalVertices = 0
    let totalFaces = 0

    this.editor.scene.traverse((obj) => {
      objectCount++

      const mesh = obj as THREE.Mesh
      if (mesh.isMesh && mesh.geometry) {
        const geometry = mesh.geometry
        if (geometry.index) {
          totalFaces += geometry.index.count / 3
        } else if (geometry.attributes.position) {
          totalFaces += geometry.attributes.position.count / 3
        }
        if (geometry.attributes.position) {
          totalVertices += geometry.attributes.position.count
        }
      }
    })

    this._sceneObjects.value = objectCount
    this._totalVertices.value = totalVertices
    this._totalFaces.value = Math.round(totalFaces)
  }

  private updateMemoryStats(): void {
    if (typeof performance !== 'undefined' && (performance as any).memory) {
      const mem = (performance as any).memory
      this._memoryUsage.value = Math.round(mem.usedJSHeapSize / 1024 / 1024)
    }

    const info = this.editor.renderer.info
    let gpuEstimate = 0

    gpuEstimate += info.memory.geometries * 0.1
    gpuEstimate += info.memory.textures * 2
    gpuEstimate += info.render.calls * 0.01

    this._gpuMemoryEstimate.value = Math.round(gpuEstimate * 100) / 100
  }

  resetHistory(): void {
    this.fpsHistory = []
    this.fpsHistoryRef.value = []
  }

  getFpsOverTime(durationMs: number): PerformanceSample[] {
    const now = performance.now()
    return this.fpsHistory.filter((s) => now - s.timestamp <= durationMs)
  }

  getAverageFpsOverTime(durationMs: number): number {
    const samples = this.getFpsOverTime(durationMs)
    if (samples.length === 0) return 0
    return samples.reduce((sum, s) => sum + s.fps, 0) / samples.length
  }

  getPerformanceReport(): {
    averageFps: number
    minFps: number
    maxFps: number
    averageFrameTime: number
    averageDrawCalls: number
    averageTriangles: number
    averageMemory: number
    sampleCount: number
    duration: number
  } {
    const history = this.fpsHistory
    if (history.length === 0) {
      return {
        averageFps: 0,
        minFps: 0,
        maxFps: 0,
        averageFrameTime: 0,
        averageDrawCalls: 0,
        averageTriangles: 0,
        averageMemory: 0,
        sampleCount: 0,
        duration: 0,
      }
    }

    const avgFps = history.reduce((s, v) => s + v.fps, 0) / history.length
    const minFps = Math.min(...history.map((v) => v.fps))
    const maxFps = Math.max(...history.map((v) => v.fps))
    const avgFrameTime = history.reduce((s, v) => s + v.frameTime, 0) / history.length
    const avgDrawCalls = history.reduce((s, v) => s + v.drawCalls, 0) / history.length
    const avgTriangles = history.reduce((s, v) => s + v.triangles, 0) / history.length
    const avgMemory = history.reduce((s, v) => s + v.memoryUsage, 0) / history.length
    const duration = history[history.length - 1].timestamp - history[0].timestamp

    return {
      averageFps: Math.round(avgFps * 100) / 100,
      minFps,
      maxFps,
      averageFrameTime: Math.round(avgFrameTime * 100) / 100,
      averageDrawCalls: Math.round(avgDrawCalls * 100) / 100,
      averageTriangles: Math.round(avgTriangles),
      averageMemory: Math.round(avgMemory * 100) / 100,
      sampleCount: history.length,
      duration: Math.round(duration),
    }
  }

  isPerformanceGood(): {
    rating: 'excellent' | 'good' | 'fair' | 'poor'
    issues: string[]
    suggestions: string[]
  } {
    const report = this.getPerformanceReport()
    const issues: string[] = []
    const suggestions: string[] = []

    if (report.averageFps >= 55) {
      return { rating: 'excellent', issues, suggestions }
    }

    if (report.averageFps >= 40) {
      if (report.averageDrawCalls > 500) {
        issues.push(`Draw calls 较高 (${report.averageDrawCalls})`)
        suggestions.push('考虑合并几何体或使用 InstancedMesh')
      }
      if (report.averageTriangles > 1000000) {
        issues.push(`三角形数量过多 (${report.averageTriangles})`)
        suggestions.push('使用 LOD 或简化模型')
      }
      return { rating: 'good', issues, suggestions }
    }

    if (report.averageFps >= 25) {
      if (report.averageDrawCalls > 300) {
        issues.push(`Draw calls 过高 (${report.averageDrawCalls})`)
        suggestions.push('批量渲染或合并几何体')
      }
      if (report.averageMemory > 500) {
        issues.push(`内存使用较高 (${report.averageMemory}MB)`)
        suggestions.push('释放未使用的纹理和几何体')
      }
      if (report.averageTriangles > 500000) {
        issues.push(`三角形数量过多 (${report.averageTriangles})`)
        suggestions.push('启用视锥剔除和遮挡剔除')
      }
      return { rating: 'fair', issues, suggestions }
    }

    issues.push(`FPS 过低 (${report.averageFps})`)
    suggestions.push('大幅简化场景或降低渲染分辨率')
    return { rating: 'poor', issues, suggestions }
  }

  dispose(): void {
    this.stop()
    this.fpsHistory = []
    this.fpsHistoryRef.value = []
  }
}

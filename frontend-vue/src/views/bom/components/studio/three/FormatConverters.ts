import * as THREE from 'three'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { DRACOLoader } from 'three/examples/jsm/loaders/DRACOLoader.js'
import { OBJLoader } from 'three/examples/jsm/loaders/OBJLoader.js'
import { FBXLoader } from 'three/examples/jsm/loaders/FBXLoader.js'
import { STLLoader } from 'three/examples/jsm/loaders/STLLoader.js'
import { PLYLoader } from 'three/examples/jsm/loaders/PLYLoader.js'
import { ThreeMFLoader } from 'three/examples/jsm/loaders/3MFLoader.js'
import { ColladaLoader } from 'three/examples/jsm/loaders/ColladaLoader.js'
import { GLTFExporter } from 'three/examples/jsm/exporters/GLTFExporter.js'
import { OBJExporter } from 'three/examples/jsm/exporters/OBJExporter.js'
import { STLExporter } from 'three/examples/jsm/exporters/STLExporter.js'
import { PLYExporter } from 'three/examples/jsm/exporters/PLYExporter.js'

const dracoLoader = new DRACOLoader()
dracoLoader.setDecoderPath('https://www.gstatic.com/draco/versioned/decoders/1.5.7/')

const gltfLoader = new GLTFLoader()
gltfLoader.setDRACOLoader(dracoLoader)

const objLoader = new OBJLoader()
const fbxLoader = new FBXLoader()
const stlLoader = new STLLoader()
const plyLoader = new PLYLoader()
const threemfLoader = new ThreeMFLoader()
const colladaLoader = new ColladaLoader()

/**
 * Blob URL 资源池 — 用于在模型加载完成后回收临时 URL
 * 避免长时间持有 blob: URL 造成内存泄漏
 */
const blobUrlPool = new Set<string>()

function revokeBlobUrl(url: string) {
  if (url.startsWith('blob:')) {
    try { URL.revokeObjectURL(url) } catch { /* ignore */ }
    blobUrlPool.delete(url)
  }
}

export function disposeAllBlobUrls() {
  for (const url of blobUrlPool) {
    try { URL.revokeObjectURL(url) } catch { /* ignore */ }
  }
  blobUrlPool.clear()
}

function getAuthHeaders(): Record<string, string> {
  const headers: Record<string, string> = {}
  if (typeof localStorage !== 'undefined') {
    const token = localStorage.getItem('access_token')
    if (token && token !== 'undefined' && token !== 'null') {
      headers.Authorization = `Bearer ${token}`
    }
  }
  return headers
}

export interface LoadedModelResult {
  group: THREE.Group
  format: string
  warnings: string[]
  blobUrl?: string
}

function normalizeGroup(group: THREE.Group, warnings: string[]): void {
  if (group.children.length === 0) return
  const box = new THREE.Box3().setFromObject(group)
  const size = new THREE.Vector3()
  const center = new THREE.Vector3()
  box.getSize(size)
  box.getCenter(center)
  group.position.sub(center)
  const maxDim = Math.max(size.x, size.y, size.z)
  if (maxDim > 100 || maxDim < 0.001) {
    const scale = maxDim > 100 ? 10 / maxDim : 1 / maxDim
    group.scale.multiplyScalar(scale)
    warnings.push(`模型尺寸 ${maxDim.toFixed(2)} 异常，已自动归一化`)
  }
  group.traverse((obj) => {
    if ((obj as THREE.Mesh).isMesh) {
      const mesh = obj as THREE.Mesh
      mesh.castShadow = true
      mesh.receiveShadow = true
      if (!mesh.material) {
        mesh.material = new THREE.MeshStandardMaterial({ color: 0xcccccc, metalness: 0.3, roughness: 0.7 })
      }
    }
  })
}

/**
 * 通过 fetch 获取带认证的模型文件，并转换为 Blob URL
 * 用于通过 Three.js loader 加载受保护的模型文件
 * - 自动注入 Bearer token
 * - 失败时返回 reject，便于上层做错误展示
 * - 注册到 blobUrlPool 以便统一回收
 */
async function fetchAsBlobUrl(url: string): Promise<string> {
  const headers = getAuthHeaders()
  const resp = await fetch(url, { headers, credentials: 'include' })
  if (!resp.ok) {
    throw new Error(`模型下载失败 HTTP ${resp.status} ${resp.statusText}`)
  }
  const blob = await resp.blob()
  const blobUrl = URL.createObjectURL(blob)
  blobUrlPool.add(blobUrl)
  return blobUrl
}

export async function loadGLB(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    gltfLoader.load(
      blobUrl,
      (gltf) => {
        normalizeGroup(gltf.scene, warnings)
        resolve({ group: gltf.scene, format: 'glb', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function loadGLTF(url: string): Promise<LoadedModelResult> {
  return loadGLB(url)
}

export async function loadOBJ(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    objLoader.load(
      blobUrl,
      (group) => {
        normalizeGroup(group, warnings)
        resolve({ group, format: 'obj', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function loadFBX(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    fbxLoader.load(
      blobUrl,
      (group) => {
        normalizeGroup(group, warnings)
        resolve({ group, format: 'fbx', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function loadSTL(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    stlLoader.load(
      blobUrl,
      (geometry) => {
        geometry.computeVertexNormals()
        const material = new THREE.MeshStandardMaterial({
          color: 0xcccccc,
          metalness: 0.3,
          roughness: 0.7,
        })
        const mesh = new THREE.Mesh(geometry, material)
        mesh.castShadow = true
        mesh.receiveShadow = true
        const group = new THREE.Group()
        group.add(mesh)
        normalizeGroup(group, warnings)
        resolve({ group, format: 'stl', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function loadPLY(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    plyLoader.load(
      blobUrl,
      (geometry) => {
        geometry.computeVertexNormals()
        const hasColors = geometry.attributes.color !== undefined
        const material = hasColors
          ? new THREE.MeshStandardMaterial({
              vertexColors: true,
              metalness: 0.3,
              roughness: 0.7,
            })
          : new THREE.MeshStandardMaterial({
              color: 0xcccccc,
              metalness: 0.3,
              roughness: 0.7,
            })
        const mesh = new THREE.Mesh(geometry, material)
        mesh.castShadow = true
        mesh.receiveShadow = true
        const group = new THREE.Group()
        group.add(mesh)
        normalizeGroup(group, warnings)
        resolve({ group, format: 'ply', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function load3MF(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    threemfLoader.load(
      blobUrl,
      (group) => {
        normalizeGroup(group, warnings)
        resolve({ group, format: '3mf', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

export async function loadCollada(url: string): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const blobUrl = await fetchAsBlobUrl(url)
  return new Promise((resolve, reject) => {
    colladaLoader.load(
      blobUrl,
      (collada) => {
        const group = new THREE.Group()
        group.add(collada.scene)
        normalizeGroup(group, warnings)
        resolve({ group, format: 'dae', warnings, blobUrl })
      },
      undefined,
      (err) => {
        revokeBlobUrl(blobUrl)
        reject(err)
      }
    )
  })
}

/**
 * U3D 格式加载器
 * 
 * U3D (Universal 3D) 是 ECMA-363 标准格式，主要用于 3D PDF 内嵌模型
 * 
 * 当前实现：通过服务端 API 将 U3D 转换为 glTF
 * 未来计划：集成 Aspose.CAD 或 Assimp.js WASM 实现客户端转换
 */
export async function loadU3D(
  url: string,
  options: U3DLoadOptions = {}
): Promise<LoadedModelResult> {
  const warnings: string[] = []
  const { scale = 1.0, axisConversion = true } = options

  try {
    // 调用服务端 API 将 U3D 转换为 glTF
    const convertedUrl = await convertU3DToGLTF(url, { scale, axisConversion })
    
    // 加载转换后的 glTF
    const result = await loadGLB(convertedUrl)
    result.format = 'u3d'
    result.warnings.push('U3D 通过服务端转换为 glTF')
    
    return result
  } catch (error) {
    const errorMessage = error instanceof Error ? error.message : String(error)
    throw new Error(`U3D 加载失败: ${errorMessage}\n\n提示: U3D 格式需要服务端转换支持，请确保后端服务已配置 Aspose.CAD 或相关转换工具。`)
  }
}

export interface U3DLoadOptions {
  scale?: number
  axisConversion?: boolean
}

/**
 * 调用服务端 API 将 U3D 转换为 glTF
 * 
 * 后端需要实现以下接口：
 * POST /api/v1/models/convert
 * Content-Type: multipart/form-data
 * 
 * 参数：
 * - file: U3D 文件
 * - targetFormat: 'gltf' | 'glb'
 * - scale: 缩放比例
 * - axisConversion: 是否进行轴向转换（U3D 使用 Y-up，glTF 使用 Y-up，通常不需要）
 * 
 * 返回：
 * - 转换后的 glTF/GLB 文件 URL
 */
async function convertU3DToGLTF(
  u3dUrl: string,
  options: { scale: number; axisConversion: boolean }
): Promise<string> {
  // 下载 U3D 文件
  const response = await fetch(u3dUrl)
  if (!response.ok) {
    throw new Error(`无法下载 U3D 文件: ${response.statusText}`)
  }
  const blob = await response.blob()

  // 构建表单数据
  const formData = new FormData()
  formData.append('file', blob, 'model.u3d')
  formData.append('targetFormat', 'glb')
  formData.append('scale', String(options.scale))
  formData.append('axisConversion', String(options.axisConversion))

  // 调用转换 API
  const convertResponse = await fetch('/api/v1/models/convert', {
    method: 'POST',
    body: formData,
  })

  if (!convertResponse.ok) {
    const errorText = await convertResponse.text()
    throw new Error(`U3D 转换失败: ${convertResponse.statusText}\n${errorText}`)
  }

  const result = await convertResponse.json()
  if (!result.url) {
    throw new Error('转换 API 返回的 URL 无效')
  }

  return result.url
}

export async function loadSTEP(_url: string): Promise<LoadedModelResult> {
  throw new Error('STEP/IGES 暂未启用，请上传 GLB/GLTF/OBJ/FBX/STL/PLY/3MF/DAE 格式')
}

export async function loadIGES(_url: string): Promise<LoadedModelResult> {
  throw new Error('STEP/IGES 暂未启用，请上传 GLB/GLTF/OBJ/FBX/STL/PLY/3MF/DAE 格式')
}

export async function loadModelAuto(url: string, format: string, options?: U3DLoadOptions): Promise<LoadedModelResult> {
  const fmt = format.toLowerCase()
  switch (fmt) {
    case 'glb':
    case 'gltf':
      return loadGLB(url)
    case 'obj':
      return loadOBJ(url)
    case 'fbx':
      return loadFBX(url)
    case 'stl':
      return loadSTL(url)
    case 'ply':
      return loadPLY(url)
    case '3mf':
      return load3MF(url)
    case 'dae':
    case 'collada':
      return loadCollada(url)
    case 'u3d':
      return loadU3D(url, options)
    case 'step':
    case 'stp':
      return loadSTEP(url)
    case 'iges':
    case 'igs':
      return loadIGES(url)
    default:
      throw new Error(`不支持的格式: ${format}`)
  }
}

export function disposeGroup(group: THREE.Group) {
  group.traverse((obj) => {
    const mesh = obj as THREE.Mesh
    if (mesh.isMesh) {
      mesh.geometry?.dispose()
      if (Array.isArray(mesh.material)) {
        mesh.material.forEach((m) => m.dispose())
      } else {
        mesh.material?.dispose()
      }
    }
  })
}

// ==================== 导出功能 ====================

export interface ExportOptions {
  binary?: boolean
  includeTextures?: boolean
  embedImages?: boolean
}

export async function exportGLB(
  object: THREE.Object3D,
  options: ExportOptions = {}
): Promise<Blob> {
  const exporter = new GLTFExporter()
  const { binary = true, includeTextures = false, embedImages = true } = options

  return new Promise((resolve, reject) => {
    exporter.parse(
      object,
      (result) => {
        if (result instanceof ArrayBuffer) {
          resolve(new Blob([result], { type: 'application/octet-stream' }))
        } else {
          const json = JSON.stringify(result, null, 2)
          resolve(new Blob([json], { type: 'application/json' }))
        }
      },
      (error) => {
        reject(new Error(`GLB 导出失败: ${error.message}`))
      },
      {
        binary,
        includeAnimations: false,
        includeCustomExtensions: false,
        embedImages,
        maxTextureSize: includeTextures ? undefined : 0,
      }
    )
  })
}

export async function exportGLTF(
  object: THREE.Object3D,
  options: ExportOptions = {}
): Promise<Blob> {
  return exportGLB(object, { ...options, binary: false })
}

export async function exportOBJ(object: THREE.Object3D): Promise<Blob> {
  const exporter = new OBJExporter()
  const result = exporter.parse(object)
  return new Blob([result], { type: 'text/plain' })
}

export async function exportSTL(
  object: THREE.Object3D,
  binary = true
): Promise<Blob> {
  const exporter = new STLExporter()
  const result = exporter.parse(object, { binary })
  if (binary) {
    return new Blob([result as ArrayBuffer], { type: 'application/octet-stream' })
  }
  return new Blob([result as string], { type: 'text/plain' })
}

export async function exportPLY(
  object: THREE.Object3D,
  binary = true
): Promise<Blob> {
  const exporter = new PLYExporter()
  return new Promise((resolve, reject) => {
    exporter.parse(
      object,
      (result) => {
        if (result instanceof ArrayBuffer) {
          resolve(new Blob([result], { type: 'application/octet-stream' }))
        } else {
          resolve(new Blob([result], { type: 'text/plain' }))
        }
      },
      (error) => {
        reject(new Error(`PLY 导出失败: ${error.message}`))
      },
      { binary }
    )
  })
}

export async function exportModelAuto(
  object: THREE.Object3D,
  format: string,
  options: ExportOptions = {}
): Promise<Blob> {
  const fmt = format.toLowerCase()
  switch (fmt) {
    case 'glb':
      return exportGLB(object, { ...options, binary: true })
    case 'gltf':
      return exportGLTF(object, options)
    case 'obj':
      return exportOBJ(object)
    case 'stl':
      return exportSTL(object, options.binary ?? true)
    case 'ply':
      return exportPLY(object, options.binary ?? true)
    case '3mf':
      throw new Error('3MF 导出暂未支持，请使用 GLB/OBJ/STL/PLY 格式')
    case 'dae':
    case 'collada':
      throw new Error('Collada 导出暂未支持，请使用 GLB/OBJ/STL/PLY 格式')
    default:
      throw new Error(`不支持的导出格式: ${format}`)
  }
}

export function downloadBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  setTimeout(() => {
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  }, 100)
}

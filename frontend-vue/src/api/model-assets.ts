import request from '@/api/request'
import type { AxiosRequestConfig } from 'axios'

function withOpPwd(operationPassword?: string): AxiosRequestConfig {
  if (!operationPassword) return {}
  return { headers: { 'X-Operation-Password': operationPassword } }
}

export interface ModelAsset {
  id: string
  asset_no: string
  name: string
  description?: string
  category: string
  industry: string
  manufacturer?: string
  model_no?: string
  spec_params?: any
  thumbnail_url?: string
  tags?: any
  source_type: string
  source_ref?: string
  current_version: number
  current_file_id?: string
  status: string
  is_public: boolean
  created_by?: string
  created_at: string
  updated_at: string
  lock_version: number
}

export interface ModelFile {
  id: string
  asset_id: string
  version: number
  format: string
  original_name: string
  storage_path: string
  file_size: number
  mime_type?: string
  checksum_sha256: string
  ref_count: number
  preview_path?: string
  uploaded_by?: string
  uploaded_at: string
  lock_version: number
}

export interface ModelVersion {
  id: string
  asset_id: string
  version: number
  file_id: string
  change_note?: string
  change_summary?: any
  created_by?: string
  created_by_name?: string
  created_at: string
  lock_version: number
}

export interface BomItemModelBinding {
  id: string
  bom_item_id: string
  model_asset_id: string
  version: number
  position?: [number, number, number]
  rotation?: [number, number, number]
  scale?: [number, number, number]
  material_overrides?: any
  color_override?: string
  is_active: boolean
  bind_note?: string
  bound_by?: string
  bound_at: string
  updated_at: string
  lock_version: number
}

export interface ModelSource {
  name: string
  display: string
}

const API_BASE = (import.meta as any).env?.VITE_API_BASE || ''

export const modelAssetsAPI = {
  list: (params?: { keyword?: string; category?: string; industry?: string; manufacturer?: string; status?: string; source_type?: string; page?: number; page_size?: number }) =>
    request.get<{ list: ModelAsset[]; total: number; page: number; page_size: number }>('/model-assets', { params }),

  get: (id: string) =>
    request.get<{ asset: ModelAsset; files: ModelFile[]; versions: ModelVersion[]; bind_count: number }>(`/model-assets/${id}`),

  create: (formData: FormData, operationPassword?: string) =>
    request.post<ModelAsset>('/model-assets', formData, {
      ...withOpPwd(operationPassword),
      headers: { 'Content-Type': 'multipart/form-data' },
    }),

  update: (id: string, body: Partial<ModelAsset>, operationPassword?: string) =>
    request.put<ModelAsset>(`/model-assets/${id}`, body, withOpPwd(operationPassword)),

  delete: (id: string, operationPassword?: string) =>
    request.delete<{ deleted: boolean }>(`/model-assets/${id}`, withOpPwd(operationPassword)),

  uploadVersion: (id: string, formData: FormData, operationPassword?: string) =>
    request.post<ModelVersion>(`/model-assets/${id}/versions`, formData, {
      ...withOpPwd(operationPassword),
      headers: { 'Content-Type': 'multipart/form-data' },
    }),

  fileUrl: (id: string, version?: number) => {
    const v = version ? `?v=${version}` : ''
    return `${API_BASE}/api/v1/model-assets/${id}/file${v}`
  },

  previewUrl: (id: string) => `${API_BASE}/api/v1/model-assets/${id}/preview`,

  listSources: () =>
    request.get<{ sources: ModelSource[] }>('/model-sources'),

  searchSources: (source: string, query: { keyword?: string; category?: string; industry?: string; manufacturer?: string; formats?: string[]; page?: number; page_size?: number }) =>
    request.post<{ list: any[]; total: number; page: number; page_size: number }>('/model-sources/search', { source, query }),

  healthSources: () =>
    request.get<{ sources: Array<{ name: string; healthy: boolean; error?: string }> }>('/model-sources/health'),
}

export const bomItemModelAPI = {
  get: (itemId: string) =>
    request.get<{ binding?: BomItemModelBinding; asset?: ModelAsset } | null>(`/bom-items/${itemId}/model`),

  bind: (itemId: string, payload: { model_asset_id: string; version?: number; position?: [number, number, number]; rotation?: [number, number, number]; scale?: [number, number, number]; material_overrides?: any; color_override?: string; bind_note?: string }, operationPassword?: string) =>
    request.put<BomItemModelBinding>(`/bom-items/${itemId}/model`, payload, withOpPwd(operationPassword)),

  /**
   * 更新当前激活绑定的变换参数（位置/旋转/缩放/颜色覆盖）
   * - 不创建新绑定记录（与 bind 不同）
   * - 需提供二次密码（受保护）
   */
  updateTransform: (itemId: string, payload: { position?: [number, number, number]; rotation?: [number, number, number]; scale?: [number, number, number]; color_override?: string }, operationPassword?: string) =>
    request.put<{ updated: boolean }>(`/bom-items/${itemId}/model/transform`, payload, withOpPwd(operationPassword)),

  unbind: (itemId: string, operationPassword?: string) =>
    request.delete<{ unbound: boolean }>(`/bom-items/${itemId}/model`, withOpPwd(operationPassword)),

  listByBOM: (bomId: string) =>
    request.get<{ list: BomItemModelBinding[]; total: number }>(`/bom-items/bom/${bomId}/models`),
}

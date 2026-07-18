import { defineStore, acceptHMRUpdate } from 'pinia'
import { bomItemModelAPI, type BomItemModelBinding, type ModelAsset } from '@/api/model-assets'

export const useBomItemModelStore = defineStore('bomItemModel', {
  state: () => ({
    bindingMap: new Map<string, BomItemModelBinding>(),
    assetMap: new Map<string, ModelAsset>(),
    loading: false,
    error: '' as string,
  }),

  getters: {
    getBinding: (state) => (itemId: string) => state.bindingMap.get(itemId),
    getAsset: (state) => (assetId: string) => state.assetMap.get(assetId),
    bindingCount: (state) => state.bindingMap.size,
  },

  actions: {
    async fetchBinding(itemId: string) {
      this.loading = true
      try {
        const res: any = await bomItemModelAPI.get(itemId)
        if (res && res.binding) {
          this.bindingMap.set(itemId, res.binding)
          if (res.asset) this.assetMap.set(res.asset.id, res.asset)
        } else {
          this.bindingMap.delete(itemId)
        }
        return res
      } catch (e: any) {
        this.error = e?.message || '加载绑定失败'
        return null
      } finally {
        this.loading = false
      }
    },

    async bind(itemId: string, payload: { model_asset_id: string; version?: number; position?: [number, number, number]; rotation?: [number, number, number]; scale?: [number, number, number]; material_overrides?: any; color_override?: string; bind_note?: string }, operationPassword?: string) {
      const binding: any = await bomItemModelAPI.bind(itemId, payload, operationPassword)
      this.bindingMap.set(itemId, binding)
      return binding
    },

    async unbind(itemId: string, operationPassword?: string) {
      await bomItemModelAPI.unbind(itemId, operationPassword)
      this.bindingMap.delete(itemId)
    },

    async fetchAllBindings(bomId: string) {
      this.loading = true
      this.error = ''
      try {
        const res: any = await bomItemModelAPI.listByBOM(bomId)
        const list: BomItemModelBinding[] = res.list || []
        this.bindingMap.clear()
        list.forEach((b) => this.bindingMap.set(b.bom_item_id, b))
        return list
      } catch (e: any) {
        this.error = e?.message || '批量加载绑定失败'
        return []
      } finally {
        this.loading = false
      }
    },

    async updateTransform(itemId: string, position: [number, number, number] | undefined, rotation: [number, number, number] | undefined, scale: [number, number, number] | undefined, operationPassword?: string) {
      // 使用专门的不创建新记录的端点（避免产生历史绑定）
      const payload: { position?: [number, number, number]; rotation?: [number, number, number]; scale?: [number, number, number] } = {}
      if (position) payload.position = position
      if (rotation) payload.rotation = rotation
      if (scale) payload.scale = scale
      await bomItemModelAPI.updateTransform(itemId, payload, operationPassword)
      // 本地缓存更新 — 保留现有 binding 记录并修改 transform 字段
      const existing = this.bindingMap.get(itemId)
      if (existing) {
        this.bindingMap.set(itemId, {
          ...existing,
          position: payload.position ?? existing.position,
          rotation: payload.rotation ?? existing.rotation,
          scale: payload.scale ?? existing.scale,
        })
      }
      return existing
    },

    async updateColorOverride(itemId: string, colorOverride: string, operationPassword?: string) {
      await bomItemModelAPI.updateTransform(itemId, { color_override: colorOverride }, operationPassword)
      const existing = this.bindingMap.get(itemId)
      if (existing) {
        this.bindingMap.set(itemId, { ...existing, color_override: colorOverride })
      }
      return existing
    },

    clearBindings() {
      this.bindingMap.clear()
    },
  },
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useBomItemModelStore, import.meta.hot))
}

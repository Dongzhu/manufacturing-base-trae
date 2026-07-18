import { defineStore, acceptHMRUpdate } from 'pinia'
import { modelAssetsAPI, type ModelAsset, type ModelFile, type ModelVersion, type ModelSource } from '@/api/model-assets'

export interface ModelFilters {
  keyword: string
  category: string
  industry: string
  manufacturer: string
  status: string
  source_type: string
}

export const useModelAssetsStore = defineStore('modelAssets', {
  state: () => ({
    list: [] as ModelAsset[],
    total: 0,
    page: 1,
    pageSize: 20,
    currentAsset: null as ModelAsset | null,
    currentFiles: [] as ModelFile[],
    currentVersions: [] as ModelVersion[],
    currentBindCount: 0,
    filters: {
      keyword: '',
      category: '',
      industry: 'power',
      manufacturer: '',
      status: '',
      source_type: '',
    } as ModelFilters,
    loading: false,
    error: '' as string,
    sources: [] as ModelSource[],
  }),

  getters: {
    hasCurrentAsset: (state) => state.currentAsset !== null,
    activeFiltersCount: (state) => {
      let n = 0
      if (state.filters.keyword) n++
      if (state.filters.category) n++
      if (state.filters.industry) n++
      if (state.filters.manufacturer) n++
      if (state.filters.status) n++
      if (state.filters.source_type) n++
      return n
    },
  },

  actions: {
    async fetchList() {
      this.loading = true
      this.error = ''
      try {
        const params: any = {
          page: this.page,
          page_size: this.pageSize,
        }
        if (this.filters.keyword) params.keyword = this.filters.keyword
        if (this.filters.category) params.category = this.filters.category
        if (this.filters.industry) params.industry = this.filters.industry
        if (this.filters.manufacturer) params.manufacturer = this.filters.manufacturer
        if (this.filters.status) params.status = this.filters.status
        if (this.filters.source_type) params.source_type = this.filters.source_type
        const res: any = await modelAssetsAPI.list(params)
        this.list = res.list || []
        this.total = res.total || 0
      } catch (e: any) {
        this.error = e?.message || '加载模型库失败'
      } finally {
        this.loading = false
      }
    },

    async fetchDetail(id: string) {
      this.loading = true
      this.error = ''
      try {
        const res: any = await modelAssetsAPI.get(id)
        this.currentAsset = res.asset
        this.currentFiles = res.files || []
        this.currentVersions = res.versions || []
        this.currentBindCount = res.bind_count || 0
      } catch (e: any) {
        this.error = e?.message || '加载资产详情失败'
        this.currentAsset = null
        this.currentFiles = []
        this.currentVersions = []
        this.currentBindCount = 0
      } finally {
        this.loading = false
      }
    },

    async createAsset(formData: FormData, operationPassword?: string) {
      const asset: any = await modelAssetsAPI.create(formData, operationPassword)
      this.list.unshift(asset)
      this.total += 1
      return asset
    },

    async updateAsset(id: string, body: Partial<ModelAsset>, operationPassword?: string) {
      const updated: any = await modelAssetsAPI.update(id, body, operationPassword)
      const idx = this.list.findIndex((a) => a.id === id)
      if (idx >= 0) this.list[idx] = updated
      if (this.currentAsset?.id === id) this.currentAsset = updated
      return updated
    },

    async deleteAsset(id: string, operationPassword?: string) {
      await modelAssetsAPI.delete(id, operationPassword)
      this.list = this.list.filter((a) => a.id !== id)
      this.total = Math.max(0, this.total - 1)
      if (this.currentAsset?.id === id) {
        this.currentAsset = null
        this.currentFiles = []
        this.currentVersions = []
        this.currentBindCount = 0
      }
    },

    async uploadVersion(id: string, formData: FormData, operationPassword?: string) {
      const version: any = await modelAssetsAPI.uploadVersion(id, formData, operationPassword)
      this.currentVersions.unshift(version)
      return version
    },

    async fetchSources() {
      try {
        const res: any = await modelAssetsAPI.listSources()
        this.sources = res.sources || []
      } catch (e) {
        this.sources = []
      }
    },

    setPage(page: number) {
      this.page = page
    },

    setPageSize(size: number) {
      this.pageSize = size
      this.page = 1
    },

    setFilter<K extends keyof ModelFilters>(key: K, value: ModelFilters[K]) {
      this.filters[key] = value
      this.page = 1
    },

    resetFilters() {
      this.filters = {
        keyword: '',
        category: '',
        industry: 'power',
        manufacturer: '',
        status: '',
        source_type: '',
      }
      this.page = 1
    },

    clearCurrent() {
      this.currentAsset = null
      this.currentFiles = []
      this.currentVersions = []
      this.currentBindCount = 0
    },
  },
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useModelAssetsStore, import.meta.hot))
}

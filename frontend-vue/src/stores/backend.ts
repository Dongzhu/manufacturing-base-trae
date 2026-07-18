import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface BackendService {
  id: string
  name: string
  language: string
  baseURL: string
  color: string
  version: string
  status: 'online' | 'offline' | 'checking'
}

const DEFAULT_BACKENDS: BackendService[] = [
  {
    id: 'go',
    name: 'Go 后端',
    language: 'Go (Gin)',
    baseURL: 'http://localhost:8080/api/v1',
    color: '#00ADD8',
    version: '0.7.2',
    status: 'checking',
  },
  {
    id: 'python',
    name: 'Python 后端',
    language: 'Python (FastAPI)',
    baseURL: 'http://localhost:8081/api/v1',
    color: '#3776AB',
    version: '0.7.2-python',
    status: 'checking',
  },
  {
    id: 'java',
    name: 'Java 后端',
    language: 'Java (Spring Boot)',
    baseURL: 'http://localhost:8082/api/v1',
    color: '#ED8B00',
    version: '0.7.2-java',
    status: 'offline',
  },
  {
    id: 'rust',
    name: 'Rust 后端',
    language: 'Rust (Actix-web)',
    baseURL: 'http://localhost:8083/api/v1',
    color: '#DEA584',
    version: '0.7.2-rust',
    status: 'offline',
  },
  {
    id: 'cpp',
    name: 'C++ 后端',
    language: 'C++ (Crow)',
    baseURL: 'http://localhost:8084/api/v1',
    color: '#00599C',
    version: '0.7.2-cpp',
    status: 'offline',
  },
  {
    id: 'c',
    name: 'C 后端',
    language: 'C (libmicrohttpd)',
    baseURL: 'http://localhost:8085/api/v1',
    color: '#A8B9CC',
    version: '0.7.2-c',
    status: 'offline',
  },
  {
    id: 'ruby',
    name: 'Ruby 后端',
    language: 'Ruby (Sinatra)',
    baseURL: 'http://localhost:8086/api/v1',
    color: '#CC342D',
    version: '0.7.2-ruby',
    status: 'offline',
  },
]

const STORAGE_KEY = 'manufacturing_backend_id'

export const useBackendStore = defineStore('backend', () => {
  const backends = ref<BackendService[]>(DEFAULT_BACKENDS.map(b => ({ ...b })))
  const currentId = ref<string>(localStorage.getItem(STORAGE_KEY) || 'go')

  const current = computed<BackendService>(() => {
    return backends.value.find(b => b.id === currentId.value) || backends.value[0]
  })

  const onlineBackends = computed(() => backends.value.filter(b => b.status === 'online'))

  function setBackend(id: string) {
    const backend = backends.value.find(b => b.id === id)
    if (!backend) return
    currentId.value = id
    localStorage.setItem(STORAGE_KEY, id)
    localStorage.removeItem('access_token')
    localStorage.removeItem('user')
  }

  function updateStatus(id: string, status: BackendService['status']) {
    const backend = backends.value.find(b => b.id === id)
    if (backend) {
      backend.status = status
    }
  }

  async function checkHealth(id: string): Promise<boolean> {
    const backend = backends.value.find(b => b.id === id)
    if (!backend) return false
    updateStatus(id, 'checking')
    try {
      const healthUrl = backend.baseURL.replace('/api/v1', '') + '/api/v1/health'
      const resp = await fetch(healthUrl, { method: 'GET', signal: AbortSignal.timeout(3000) })
      if (resp.ok) {
        const data = await resp.json()
        if (data.code === 0 && data.data?.status === 'ok') {
          updateStatus(id, 'online')
          backend.version = data.data.version || backend.version
          return true
        }
      }
      updateStatus(id, 'offline')
      return false
    } catch {
      updateStatus(id, 'offline')
      return false
    }
  }

  async function checkAllHealth() {
    await Promise.allSettled(backends.value.map(b => checkHealth(b.id)))
  }

  function getBaseURL(): string {
    return current.value.baseURL
  }

  return {
    backends,
    currentId,
    current,
    onlineBackends,
    setBackend,
    updateStatus,
    checkHealth,
    checkAllHealth,
    getBaseURL,
  }
})

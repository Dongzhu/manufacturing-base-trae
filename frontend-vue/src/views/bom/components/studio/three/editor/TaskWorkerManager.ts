import { ref, shallowRef, computed } from 'vue'

export interface WorkerTask<T = any> {
  id: string
  type: string
  data: any
  priority: number
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled'
  result?: T
  error?: Error
  progress: number
  createdAt: number
  startedAt?: number
  completedAt?: number
}

export interface WorkerMessage {
  taskId: string
  type: 'progress' | 'result' | 'error' | 'log'
  data?: any
  progress?: number
  error?: string
}

export class TaskWorkerManager {
  private workers: Map<string, Worker> = new Map()
  private tasks: Map<string, WorkerTask> = new Map()
  private taskQueue: string[] = []
  private runningTasks: Set<string> = new Set()
  private maxWorkers = 4
  private maxConcurrentTasks = 2
  
  public isSupported = ref(typeof Worker !== 'undefined')
  public activeWorkerCount = ref(0)
  public pendingTaskCount = computed(() => this.taskQueue.length)
  public runningTaskCount = computed(() => this.runningTasks.size)
  public totalTaskCount = computed(() => this.tasks.size)

  constructor(maxWorkers = 4, maxConcurrentTasks = 2) {
    this.maxWorkers = maxWorkers
    this.maxConcurrentTasks = maxConcurrentTasks
  }

  /**
   * 创建Worker实例
   */
  private createWorker(workerType: string): Worker {
    // 根据任务类型创建对应的Worker
    const workerUrl = this.getWorkerUrl(workerType)
    const worker = new Worker(workerUrl, { type: 'module' })
    
    worker.onmessage = (event) => this.handleWorkerMessage(workerType, event.data)
    worker.onerror = (error) => this.handleWorkerError(workerType, error)
    
    return worker
  }

  /**
   * 获取Worker URL
   */
  private getWorkerUrl(workerType: string): string {
    // 这里需要根据实际的Worker文件路径配置
    const workerPaths: Record<string, string> = {
      'geometry': '/workers/geometry-worker.js',
      'boolean': '/workers/boolean-worker.js',
      'mesh': '/workers/mesh-worker.js',
      'physics': '/workers/physics-worker.js',
      'animation': '/workers/animation-worker.js',
      'default': '/workers/default-worker.js'
    }
    
    return workerPaths[workerType] || workerPaths['default']
  }

  /**
   * 提交任务
   */
  async submitTask<T = any>(
    type: string,
    data: any,
    priority = 0
  ): Promise<T> {
    if (!this.isSupported.value) {
      throw new Error('Web Worker is not supported')
    }

    const taskId = this.generateTaskId()
    const task: WorkerTask<T> = {
      id: taskId,
      type,
      data,
      priority,
      status: 'pending',
      progress: 0,
      createdAt: Date.now()
    }

    this.tasks.set(taskId, task)
    
    // 按优先级插入队列
    const insertIndex = this.taskQueue.findIndex(id => {
      const t = this.tasks.get(id)
      return t && t.priority < priority
    })
    
    if (insertIndex === -1) {
      this.taskQueue.push(taskId)
    } else {
      this.taskQueue.splice(insertIndex, 0, taskId)
    }

    // 尝试执行任务
    this.processQueue()

    // 返回Promise等待任务完成
    return new Promise((resolve, reject) => {
      const checkComplete = () => {
        const currentTask = this.tasks.get(taskId)
        if (!currentTask) {
          reject(new Error('Task was removed'))
          return
        }

        if (currentTask.status === 'completed') {
          resolve(currentTask.result)
        } else if (currentTask.status === 'failed') {
          reject(currentTask.error || new Error('Task failed'))
        } else if (currentTask.status === 'cancelled') {
          reject(new Error('Task was cancelled'))
        } else {
          // 继续等待
          setTimeout(checkComplete, 50)
        }
      }
      checkComplete()
    })
  }

  /**
   * 处理任务队列
   */
  private processQueue(): void {
    // 检查是否可以启动更多任务
    while (
      this.taskQueue.length > 0 &&
      this.runningTasks.size < this.maxConcurrentTasks &&
      this.activeWorkerCount.value < this.maxWorkers
    ) {
      const taskId = this.taskQueue.shift()
      if (!taskId) break

      const task = this.tasks.get(taskId)
      if (!task || task.status !== 'pending') continue

      this.executeTask(task)
    }
  }

  /**
   * 执行任务
   */
  private executeTask(task: WorkerTask): void {
    const worker = this.createWorker(task.type)
    const workerId = `${task.type}-${Date.now()}`
    
    this.workers.set(workerId, worker)
    this.runningTasks.add(task.id)
    this.activeWorkerCount.value = this.workers.size

    task.status = 'running'
    task.startedAt = Date.now()

    // 发送任务数据到Worker
    worker.postMessage({
      taskId: task.id,
      type: task.type,
      data: task.data
    })
  }

  /**
   * 处理Worker消息
   */
  private handleWorkerMessage(workerType: string, message: WorkerMessage): void {
    const task = this.tasks.get(message.taskId)
    if (!task) return

    switch (message.type) {
      case 'progress':
        task.progress = message.progress || 0
        break
      
      case 'result':
        task.status = 'completed'
        task.result = message.data
        task.progress = 100
        task.completedAt = Date.now()
        this.cleanupTask(task.id)
        break
      
      case 'error':
        task.status = 'failed'
        task.error = new Error(message.error || 'Unknown error')
        task.completedAt = Date.now()
        this.cleanupTask(task.id)
        break
      
      case 'log':
        console.log(`[Worker ${task.id}]`, message.data)
        break
    }
  }

  /**
   * 处理Worker错误
   */
  private handleWorkerError(workerType: string, error: ErrorEvent): void {
    console.error(`Worker error (${workerType}):`, error)
    
    // 找到所有运行中的任务并标记为失败
    for (const [taskId, task] of this.tasks) {
      if (task.status === 'running' && task.type === workerType) {
        task.status = 'failed'
        task.error = new Error(error.message || 'Worker error')
        task.completedAt = Date.now()
        this.cleanupTask(taskId)
      }
    }
  }

  /**
   * 清理任务
   */
  private cleanupTask(taskId: string): void {
    const task = this.tasks.get(taskId)
    if (!task) return

    this.runningTasks.delete(taskId)
    
    // 找到并终止对应的Worker
    for (const [workerId, worker] of this.workers) {
      if (workerId.startsWith(task.type)) {
        worker.terminate()
        this.workers.delete(workerId)
        this.activeWorkerCount.value = this.workers.size
        break
      }
    }

    // 处理下一个任务
    this.processQueue()
  }

  /**
   * 取消任务
   */
  cancelTask(taskId: string): boolean {
    const task = this.tasks.get(taskId)
    if (!task) return false

    if (task.status === 'pending') {
      // 从队列中移除
      const index = this.taskQueue.indexOf(taskId)
      if (index !== -1) {
        this.taskQueue.splice(index, 1)
      }
      task.status = 'cancelled'
      return true
    }

    if (task.status === 'running') {
      // 终止Worker
      for (const [workerId, worker] of this.workers) {
        if (workerId.startsWith(task.type)) {
          worker.terminate()
          this.workers.delete(workerId)
          this.activeWorkerCount.value = this.workers.size
          break
        }
      }
      task.status = 'cancelled'
      this.runningTasks.delete(taskId)
      return true
    }

    return false
  }

  /**
   * 取消所有任务
   */
  cancelAllTasks(): void {
    // 取消队列中的任务
    for (const taskId of this.taskQueue) {
      const task = this.tasks.get(taskId)
      if (task) {
        task.status = 'cancelled'
      }
    }
    this.taskQueue = []

    // 终止所有运行中的任务
    for (const taskId of this.runningTasks) {
      const task = this.tasks.get(taskId)
      if (task) {
        task.status = 'cancelled'
      }
    }

    // 终止所有Worker
    for (const worker of this.workers.values()) {
      worker.terminate()
    }
    this.workers.clear()
    this.runningTasks.clear()
    this.activeWorkerCount.value = 0
  }

  /**
   * 获取任务状态
   */
  getTaskStatus(taskId: string): WorkerTask | undefined {
    return this.tasks.get(taskId)
  }

  /**
   * 获取所有任务
   */
  getAllTasks(): WorkerTask[] {
    return Array.from(this.tasks.values())
  }

  /**
   * 清理已完成的任务
   */
  cleanupCompletedTasks(): void {
    for (const [taskId, task] of this.tasks) {
      if (task.status === 'completed' || task.status === 'failed' || task.status === 'cancelled') {
        this.tasks.delete(taskId)
      }
    }
  }

  /**
   * 生成任务ID
   */
  private generateTaskId(): string {
    return `task-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
  }

  /**
   * 销毁管理器
   */
  dispose(): void {
    this.cancelAllTasks()
    this.tasks.clear()
  }
}

/**
 * 创建默认的Worker代码
 */
export function createDefaultWorkerCode(): string {
  return `
    self.onmessage = async function(event) {
      const { taskId, type, data } = event.data;
      
      try {
        // 发送进度
        self.postMessage({
          taskId,
          type: 'progress',
          progress: 10
        });
        
        // 根据任务类型处理
        let result;
        switch (type) {
          case 'geometry':
            result = await processGeometry(data);
            break;
          case 'boolean':
            result = await processBoolean(data);
            break;
          case 'mesh':
            result = await processMesh(data);
            break;
          default:
            result = await processDefault(data);
        }
        
        // 发送结果
        self.postMessage({
          taskId,
          type: 'result',
          data: result
        });
      } catch (error) {
        self.postMessage({
          taskId,
          type: 'error',
          error: error.message
        });
      }
    };
    
    async function processGeometry(data) {
      // 几何处理逻辑
      await sleep(100);
      return { success: true, geometry: data };
    }
    
    async function processBoolean(data) {
      // 布尔运算逻辑
      await sleep(200);
      return { success: true, result: data };
    }
    
    async function processMesh(data) {
      // 网格处理逻辑
      await sleep(150);
      return { success: true, mesh: data };
    }
    
    async function processDefault(data) {
      // 默认处理逻辑
      await sleep(100);
      return { success: true, data };
    }
    
    function sleep(ms) {
      return new Promise(resolve => setTimeout(resolve, ms));
    }
  `
}

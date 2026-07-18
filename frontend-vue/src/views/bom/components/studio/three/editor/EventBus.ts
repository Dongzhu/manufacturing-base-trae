type Handler<T = any> = (data: T) => void

interface EventMap {
  [eventName: string]: Set<Handler>
}

export class EventBus<Events extends Record<string, any> = Record<string, any>> {
  private events: EventMap = {}

  on<K extends keyof Events>(event: K, handler: Handler<Events[K]>): () => void {
    const eventName = String(event)
    if (!this.events[eventName]) {
      this.events[eventName] = new Set()
    }
    this.events[eventName].add(handler as Handler)

    return () => {
      this.off(event, handler)
    }
  }

  off<K extends keyof Events>(event: K, handler: Handler<Events[K]>): void {
    const eventName = String(event)
    const handlers = this.events[eventName]
    if (handlers) {
      handlers.delete(handler as Handler)
      if (handlers.size === 0) {
        delete this.events[eventName]
      }
    }
  }

  emit<K extends keyof Events>(event: K, data?: Events[K]): void {
    const eventName = String(event)
    const handlers = this.events[eventName]
    if (handlers) {
      for (const handler of handlers) {
        try {
          handler(data)
        } catch (e) {
          console.error(`[EventBus] Error in handler for "${eventName}":`, e)
        }
      }
    }
  }

  once<K extends keyof Events>(event: K, handler: Handler<Events[K]>): () => void {
    const wrapped: Handler = (data: any) => {
      this.off(event, wrapped as any)
      handler(data)
    }
    return this.on(event, wrapped as any)
  }

  clear(event?: keyof Events): void {
    if (event) {
      delete this.events[String(event)]
    } else {
      this.events = {}
    }
  }

  listenerCount(event: keyof Events): number {
    return this.events[String(event)]?.size ?? 0
  }
}

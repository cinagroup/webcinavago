export interface WSMessage {
  type: string
  timestamp: number
  data: any
}

export interface VMStateChange {
  vm_id: string
  name: string
  old_state: string
  new_state: string
  timestamp: number
}

type MessageHandler = (message: WSMessage) => void

class WebSocketClient {
  private ws: WebSocket | null = null
  private url: string
  private reconnectInterval: number = 3000
  private reconnectTimer: number | null = null
  private handlers: MessageHandler[] = []
  constructor(_vmId?: string) {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    this.url = `${protocol}//${window.location.host}/ws/events`
  }

  connect() {
    if (this.ws?.readyState === WebSocket.OPEN) {
      return
    }

    try {
      this.ws = new WebSocket(this.url)

      this.ws.onopen = () => {
        console.log('WebSocket 已连接')
        if (this.reconnectTimer) {
          clearTimeout(this.reconnectTimer)
          this.reconnectTimer = null
        }
      }

      this.ws.onmessage = (event) => {
        try {
          const message: WSMessage = JSON.parse(event.data)
          this.handleMessage(message)
        } catch (e) {
          console.error('解析 WebSocket 消息失败:', e)
        }
      }

      this.ws.onclose = () => {
        console.log('WebSocket 已关闭')
        this.scheduleReconnect()
      }

      this.ws.onerror = (error) => {
        console.error('WebSocket 错误:', error)
      }
    } catch (e) {
      console.error('创建 WebSocket 连接失败:', e)
      this.scheduleReconnect()
    }
  }

  private scheduleReconnect() {
    if (this.reconnectTimer) {
      return
    }

    console.log(`将在 ${this.reconnectInterval}ms 后重连...`)
    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectTimer = null
      this.connect()
    }, this.reconnectInterval)
  }

  private handleMessage(message: WSMessage) {
    // 通知所有处理器
    for (const handler of this.handlers) {
      try {
        handler(message)
      } catch (e) {
        console.error('WebSocket 消息处理器错误:', e)
      }
    }

    // 处理特定类型的消息
    switch (message.type) {
      case 'welcome':
        console.log('WebSocket 欢迎消息:', message.data)
        break

      case 'vm_state_change':
        const change = message.data as VMStateChange
        console.log(`虚拟机状态变化：${change.name} ${change.old_state} -> ${change.new_state}`)
        break
    }
  }

  onMessage(handler: MessageHandler) {
    this.handlers.push(handler)
    return () => {
      const index = this.handlers.indexOf(handler)
      if (index > -1) {
        this.handlers.splice(index, 1)
      }
    }
  }

  onVMStateChange(handler: (change: VMStateChange) => void) {
    return this.onMessage((message) => {
      if (message.type === 'vm_state_change') {
        handler(message.data as VMStateChange)
      }
    })
  }

  disconnect() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }

    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
  }

  isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN
  }
}

// 创建全局 WebSocket 实例
let globalWS: WebSocketClient | null = null

export function useWebSocket(vmId?: string) {
  if (!globalWS) {
    globalWS = new WebSocketClient(vmId)
    globalWS.connect()
  }
  return globalWS
}

export function disconnectWebSocket() {
  if (globalWS) {
    globalWS.disconnect()
    globalWS = null
  }
}

export default WebSocketClient

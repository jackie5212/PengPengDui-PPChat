/**
 * WebSocket 封装：心跳、重连、消息队列
 * 需根据实际服务端地址配置 WS_BASE
 */
const WS_BASE = '' // 如 wss://your-domain.com/ws
const HEARTBEAT_INTERVAL = 30000
const RECONNECT_DELAY = 3000
const MAX_RECONNECT = 5

let ws = null
let heartbeatTimer = null
let reconnectCount = 0
let messageHandlers = []

function clearHeartbeat() {
  if (heartbeatTimer) {
    clearTimeout(heartbeatTimer)
    heartbeatTimer = null
  }
}

function startHeartbeat() {
  clearHeartbeat()
  heartbeatTimer = setTimeout(() => {
    if (ws && ws.readyState === 1) {
      ws.send(JSON.stringify({ type: 'ping' }))
    }
    startHeartbeat()
  }, HEARTBEAT_INTERVAL)
}

function connect(token) {
  if (!WS_BASE || !token) return
  const url = `${WS_BASE}?token=${encodeURIComponent(token)}`
  ws = new WebSocket(url)

  ws.onopen = () => {
    reconnectCount = 0
    startHeartbeat()
  }

  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data)
      if (data.type === 'pong') return
      messageHandlers.forEach((fn) => fn(data))
    } catch (err) {
      messageHandlers.forEach((fn) => fn({ raw: e.data }))
    }
  }

  ws.onclose = () => {
    clearHeartbeat()
    if (reconnectCount < MAX_RECONNECT) {
      reconnectCount++
      setTimeout(() => connect(token), RECONNECT_DELAY)
    }
  }

  ws.onerror = () => {}
}

export const wsUtil = {
  connect(token) {
    if (ws) {
      ws.close()
      ws = null
    }
    connect(token)
  },

  close() {
    clearHeartbeat()
    if (ws) {
      ws.close()
      ws = null
    }
    reconnectCount = MAX_RECONNECT
  },

  send(data) {
    if (ws && ws.readyState === 1) {
      ws.send(typeof data === 'string' ? data : JSON.stringify(data))
    }
  },

  onMessage(handler) {
    if (typeof handler === 'function') {
      messageHandlers.push(handler)
    }
    return () => {
      messageHandlers = messageHandlers.filter((h) => h !== handler)
    }
  }
}

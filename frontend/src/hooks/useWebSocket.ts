import { useEffect, useRef, useState, useCallback } from 'react'
import { useAuthStore } from '../stores/authStore'

const WS_URL = import.meta.env.VITE_WS_URL || 'ws://localhost:8080'

interface WebSocketMessage {
  type: string
  payload: any
}

interface UseWebSocketReturn {
  isConnected: boolean
  sendMessage: (type: string, payload: any) => void
  onMessage: (callback: (message: WebSocketMessage) => void) => void
  connect: () => Promise<void>
  disconnect: () => void
}

export function useWebSocket(path: string): UseWebSocketReturn {
  const [isConnected, setIsConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const messageCallbackRef = useRef<((message: WebSocketMessage) => void) | null>(null)
  const reconnectTimeoutRef = useRef<number | null>(null)
  const connectionPromiseRef = useRef<{
    resolve: () => void
    reject: (error: Error) => void
  } | null>(null)
  const { token } = useAuthStore()

  const connect = useCallback(() => {
    if (!token) {
      console.error('No token available for WebSocket connection')
      return Promise.reject(new Error('No token available'))
    }

    if (wsRef.current?.readyState === WebSocket.OPEN) {
      return Promise.resolve()
    }

    // Close existing connection if any
    if (wsRef.current) {
      wsRef.current.close()
    }

    return new Promise<void>((resolve, reject) => {
      try {
        const url = `${WS_URL}${path}?token=${token}`
        const ws = new WebSocket(url)

        connectionPromiseRef.current = { resolve, reject }

        // Connection timeout (5 seconds)
        const connectionTimeout = setTimeout(() => {
          if (connectionPromiseRef.current) {
            ws.close()
            connectionPromiseRef.current.reject(new Error('WebSocket connection timeout'))
            connectionPromiseRef.current = null
          }
        }, 5000)

        ws.onopen = () => {
          clearTimeout(connectionTimeout)
          setIsConnected(true)
          console.log('WebSocket connected')
          if (connectionPromiseRef.current) {
            connectionPromiseRef.current.resolve()
            connectionPromiseRef.current = null
          }
        }

        ws.onmessage = (event) => {
          try {
            const message: WebSocketMessage = JSON.parse(event.data)
            if (messageCallbackRef.current) {
              messageCallbackRef.current(message)
            }
          } catch (error) {
            console.error('Failed to parse WebSocket message:', error)
          }
        }

        ws.onerror = (error) => {
          clearTimeout(connectionTimeout)
          console.error('WebSocket error:', error)
          if (connectionPromiseRef.current) {
            connectionPromiseRef.current.reject(new Error('WebSocket connection error'))
            connectionPromiseRef.current = null
          }
        }

        ws.onclose = (event) => {
          clearTimeout(connectionTimeout)
          setIsConnected(false)
          console.log('WebSocket disconnected', event.code, event.reason)
          
          if (connectionPromiseRef.current) {
            connectionPromiseRef.current.reject(new Error('WebSocket closed before connection'))
            connectionPromiseRef.current = null
          }
          
          // Only attempt to reconnect if it wasn't a manual disconnect
          if (event.code !== 1000 && reconnectTimeoutRef.current === null) {
            reconnectTimeoutRef.current = window.setTimeout(() => {
              reconnectTimeoutRef.current = null
              connect().catch(console.error)
            }, 3000)
          }
        }

        wsRef.current = ws
      } catch (error) {
        console.error('Failed to create WebSocket connection:', error)
        reject(error as Error)
      }
    })
  }, [path, token])

  const disconnect = useCallback(() => {
    if (reconnectTimeoutRef.current !== null) {
      clearTimeout(reconnectTimeoutRef.current)
      reconnectTimeoutRef.current = null
    }
    if (wsRef.current) {
      // Close with code 1000 (normal closure) to prevent reconnection
      wsRef.current.close(1000, 'Manual disconnect')
      wsRef.current = null
    }
    setIsConnected(false)
  }, [])

  const sendMessage = useCallback((type: string, payload: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type, payload }))
    } else {
      console.warn('WebSocket is not connected')
    }
  }, [])

  const onMessage = useCallback((callback: (message: WebSocketMessage) => void) => {
    messageCallbackRef.current = callback
  }, [])

  useEffect(() => {
    return () => {
      disconnect()
    }
  }, [disconnect])

  return {
    isConnected,
    sendMessage,
    onMessage,
    connect,
    disconnect,
  }
}


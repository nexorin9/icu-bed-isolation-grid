import { useEffect, useRef, useCallback, useState } from 'react';

// WebSocket 消息类型
export type WSMessageType =
  | 'bed_update'
  | 'patient_update'
  | 'conflict_update'
  | 'alert_update'
  | 'grid_update'
  | 'simulation_update'
  | 'heartbeat';

// WebSocket 消息结构
export interface WSMessage {
  type: WSMessageType;
  timestamp: number;
  data: unknown;
}

// WebSocket 连接状态
export type WSConnectionState = 'connecting' | 'connected' | 'disconnecting' | 'disconnected';

// WebSocket 配置
interface WSConfig {
  url: string;
  reconnectAttempts?: number;
  reconnectInterval?: number;
  heartbeatInterval?: number;
  onMessage?: (message: WSMessage) => void;
  onConnect?: () => void;
  onDisconnect?: () => void;
  onError?: (error: Event) => void;
}

// WebSocket Hook 返回值
interface UseWebSocketReturn {
  connectionState: WSConnectionState;
  isConnected: boolean;
  sendMessage: (message: unknown) => void;
  disconnect: () => void;
  reconnect: () => void;
  lastMessage: WSMessage | null;
}

/**
 * WebSocket Hook
 * 实现与后端 WebSocket 的连接、重连、消息处理
 */
export function useWebSocket(config: WSConfig): UseWebSocketReturn {
  const {
    url,
    reconnectAttempts = 5,
    reconnectInterval = 3000,
    heartbeatInterval = 30000,
    onMessage,
    onConnect,
    onDisconnect,
    onError,
  } = config;

  const [connectionState, setConnectionState] = useState<WSConnectionState>('disconnected');
  const [lastMessage, setLastMessage] = useState<WSMessage | null>(null);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectCountRef = useRef(0);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const heartbeatTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const mountedRef = useRef(true);

  // 清理心跳定时器
  const clearHeartbeat = useCallback(() => {
    if (heartbeatTimeoutRef.current) {
      clearTimeout(heartbeatTimeoutRef.current);
      heartbeatTimeoutRef.current = null;
    }
  }, []);

  // 清理重连定时器
  const clearReconnectTimeout = useCallback(() => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }
  }, []);

  // 使用 ref 存储回调函数，避免循环依赖
  const callbacksRef = useRef({
    startHeartbeat: () => {
      clearHeartbeat();
      heartbeatTimeoutRef.current = setTimeout(() => {
        if (wsRef.current?.readyState === WebSocket.OPEN) {
          wsRef.current.send(JSON.stringify({ type: 'ping' }));
          callbacksRef.current.startHeartbeat();
        }
      }, heartbeatInterval);
    },
    connect: () => {
      if (!mountedRef.current) return;
      if (wsRef.current?.readyState === WebSocket.OPEN) return;

      setConnectionState('connecting');

      try {
        const ws = new WebSocket(url);
        wsRef.current = ws;

        ws.onopen = () => {
          if (!mountedRef.current) return;
          setConnectionState('connected');
          reconnectCountRef.current = 0;
          callbacksRef.current.startHeartbeat();
          onConnect?.();
        };

        ws.onmessage = (event) => {
          if (!mountedRef.current) return;

          try {
            const message: WSMessage = JSON.parse(event.data);

            if (message.type === 'heartbeat') {
              return;
            }

            setLastMessage(message);
            onMessage?.(message);
          } catch (error) {
            console.error('Failed to parse WebSocket message:', error);
          }
        };

        ws.onclose = (event) => {
          if (!mountedRef.current) return;

          clearHeartbeat();
          setConnectionState('disconnected');
          onDisconnect?.();

          if (
            event.code !== 1000 &&
            reconnectCountRef.current < reconnectAttempts
          ) {
            reconnectCountRef.current++;
            console.log(
              `WebSocket disconnected, attempting reconnect ${reconnectCountRef.current}/${reconnectAttempts}`
            );

            clearReconnectTimeout();
            reconnectTimeoutRef.current = setTimeout(() => {
              if (mountedRef.current) {
                callbacksRef.current.connect();
              }
            }, reconnectInterval);
          }
        };

        ws.onerror = (error) => {
          if (!mountedRef.current) return;
          console.error('WebSocket error:', error);
          onError?.(error);
        };
      } catch (error) {
        console.error('Failed to create WebSocket connection:', error);
        setConnectionState('disconnected');
      }
    },
  });

  // 断开连接
  const disconnect = useCallback(() => {
    setConnectionState('disconnecting');
    clearHeartbeat();
    clearReconnectTimeout();

    if (wsRef.current) {
      wsRef.current.close(1000, 'User disconnect');
      wsRef.current = null;
    }

    setConnectionState('disconnected');
  }, [clearHeartbeat, clearReconnectTimeout]);

  // 手动重连
  const reconnect = useCallback(() => {
    disconnect();
    reconnectCountRef.current = 0;
    setTimeout(() => {
      if (mountedRef.current) {
        callbacksRef.current.connect();
      }
    }, 100);
  }, [disconnect]);

  // 发送消息
  const sendMessage = useCallback((message: unknown) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message));
    } else {
      console.warn('WebSocket is not connected, cannot send message');
    }
  }, []);

  // 组件挂载时连接
  useEffect(() => {
    mountedRef.current = true;
    // 使用 setTimeout 延迟连接，避免在 effect 中直接调用 setState
    const timer = setTimeout(() => {
      callbacksRef.current.connect();
    }, 0);

    return () => {
      mountedRef.current = false;
      clearTimeout(timer);
      clearHeartbeat();
      clearReconnectTimeout();

      if (wsRef.current) {
        wsRef.current.close(1000, 'Component unmount');
        wsRef.current = null;
      }
    };
  }, [clearHeartbeat, clearReconnectTimeout]);

  return {
    connectionState,
    isConnected: connectionState === 'connected',
    sendMessage,
    disconnect,
    reconnect,
    lastMessage,
  };
}

/**
 * 获取 WebSocket URL
 * 根据当前页面协议和主机名构建 WebSocket URL
 */
export function getWebSocketUrl(path: string = '/ws'): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const host = window.location.host;
  return `${protocol}//${host}${path}`;
}

export default useWebSocket;

import React, { createContext, useContext, useCallback, useEffect, useMemo } from 'react';
import { useWebSocket, getWebSocketUrl, type WSMessage, type WSConnectionState } from '../hooks/useWebSocket';
import { useGrid } from './GridContext';
import { usePatients } from './PatientContext';
import { useAlerts } from './AlertContext';
import type { Bed } from '../api/beds';
import type { Patient } from '../api/patients';
import type { Alert } from '../api/conflicts';

interface WebSocketContextType {
  connectionState: WSConnectionState;
  isConnected: boolean;
  lastMessage: WSMessage | null;
}

const WebSocketContext = createContext<WebSocketContextType | undefined>(undefined);

/**
 * WebSocket Provider
 * 处理 WebSocket 连接，接收消息并更新各个 Context
 */
export const WebSocketProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const gridContext = useGrid();
  const patientContext = usePatients();
  const alertContext = useAlerts();

  // 处理 WebSocket 消息
  const handleMessage = useCallback((message: WSMessage) => {
    console.log('WebSocket message received:', message.type);

    switch (message.type) {
      case 'bed_update': {
        const data = message.data as {
          bed_id: string;
          action: string;
          detail: Bed;
        };
        // 更新床位状态
        if (data.action === 'assign' || data.action === 'update') {
          gridContext.fetchBeds();
        } else if (data.action === 'remove') {
          gridContext.fetchBeds();
        }
        break;
      }

      case 'patient_update': {
        const data = message.data as {
          patient_id: string;
          action: string;
          detail: Patient;
        };
        // 更新患者状态
        if (data.action === 'create' || data.action === 'update' || data.action === 'delete') {
          patientContext.refreshPatients();
        }
        break;
      }

      case 'conflict_update': {
        // 更新冲突列表
        alertContext.refreshConflicts();
        break;
      }

      case 'alert_update': {
        const data = message.data as Alert[] | Alert;
        // 更新预警列表
        if (Array.isArray(data)) {
          alertContext.refreshAlerts();
        } else {
          alertContext.refreshAlerts();
        }
        break;
      }

      case 'grid_update': {
        const data = message.data as {
          action: string;
          detail: unknown;
        };
        // 网格更新（初始化、重置等）
        if (data.action === 'init' || data.action === 'reset') {
          gridContext.refreshGrid();
        }
        break;
      }

      case 'simulation_update': {
        // 模拟模式更新，刷新所有数据
        gridContext.refreshGrid();
        patientContext.refreshPatients();
        alertContext.refreshAlerts();
        break;
      }

      default:
        console.log('Unknown WebSocket message type:', message.type);
    }
  }, [gridContext, patientContext, alertContext]);

  // WebSocket 连接配置
  const wsConfig = useMemo(() => ({
    url: getWebSocketUrl('/ws'),
    reconnectAttempts: 10,
    reconnectInterval: 3000,
    heartbeatInterval: 30000,
    onMessage: handleMessage,
    onConnect: () => {
      console.log('WebSocket connected');
    },
    onDisconnect: () => {
      console.log('WebSocket disconnected');
    },
    onError: (error: Event) => {
      console.error('WebSocket error:', error);
    },
  }), [handleMessage]);

  const { connectionState, isConnected, lastMessage } = useWebSocket(wsConfig);

  // 当连接状态变化时，可以做一些处理
  useEffect(() => {
    if (isConnected) {
      // 连接成功后，可以请求最新数据
      gridContext.refreshGrid();
      patientContext.refreshPatients();
      alertContext.refreshAlerts();
    }
  }, [isConnected, gridContext, patientContext, alertContext]);

  return (
    <WebSocketContext.Provider
      value={{
        connectionState,
        isConnected,
        lastMessage,
      }}
    >
      {children}
    </WebSocketContext.Provider>
  );
};

/**
 * 使用 WebSocket Context
 */
export const useWebSocketContext = (): WebSocketContextType => {
  const context = useContext(WebSocketContext);
  if (!context) {
    throw new Error('useWebSocketContext must be used within a WebSocketProvider');
  }
  return context;
};

export default WebSocketContext;

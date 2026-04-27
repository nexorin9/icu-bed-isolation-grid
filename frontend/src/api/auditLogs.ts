import apiClient from './client';

// 审计日志类型定义
export interface AuditLog {
  id: string;
  action: AuditAction;
  timestamp: string;
  userId?: string;
  bedId?: string;
  patientId?: string;
  ruleId?: string;
  description: string;
  details?: string;
  ipAddress?: string;
  userAgent?: string;
}

export type AuditAction =
  | 'bed_assign'
  | 'bed_remove'
  | 'bed_status'
  | 'patient_create'
  | 'patient_update'
  | 'patient_delete'
  | 'rule_create'
  | 'rule_update'
  | 'rule_delete'
  | 'rule_toggle'
  | 'grid_init'
  | 'grid_reset'
  | 'scenario_load'
  | 'sim_start'
  | 'sim_stop';

export interface AuditLogFilter {
  action?: AuditAction;
  startTime?: string;
  endTime?: string;
  bedId?: string;
  patientId?: string;
  limit?: number;
  offset?: number;
}

export interface AuditLogStatistics {
  totalCount: number;
  actionCounts: Record<string, number>;
  todayCount: number;
  lastHourCount: number;
}

// 审计日志 API
export const auditLogsApi = {
  // 获取所有日志
  getAll: async (limit: number = 100): Promise<{ logs: AuditLog[]; count: number }> => {
    const response = await apiClient.get('/audit-logs', { params: { limit } });
    return response.data;
  },

  // 获取单个日志
  getById: async (id: string): Promise<AuditLog> => {
    const response = await apiClient.get(`/audit-logs/${id}`);
    return response.data;
  },

  // 根据筛选条件获取日志
  getByFilter: async (filter: AuditLogFilter): Promise<{ logs: AuditLog[]; count: number }> => {
    const response = await apiClient.get('/audit-logs/filter', { params: filter });
    return response.data;
  },

  // 获取床位相关日志
  getByBed: async (bedId: string, limit: number = 50): Promise<{ logs: AuditLog[]; count: number; bedId: string }> => {
    const response = await apiClient.get(`/audit-logs/bed/${bedId}`, { params: { limit } });
    return response.data;
  },

  // 获取患者相关日志
  getByPatient: async (patientId: string, limit: number = 50): Promise<{ logs: AuditLog[]; count: number; patientId: string }> => {
    const response = await apiClient.get(`/audit-logs/patient/${patientId}`, { params: { limit } });
    return response.data;
  },

  // 获取指定操作类型的日志
  getByAction: async (action: AuditAction, limit: number = 50): Promise<{ logs: AuditLog[]; count: number; action: string }> => {
    const response = await apiClient.get(`/audit-logs/action/${action}`, { params: { limit } });
    return response.data;
  },

  // 获取最近日志
  getRecent: async (count: number = 20): Promise<{ logs: AuditLog[]; count: number }> => {
    const response = await apiClient.get('/audit-logs/recent', { params: { count } });
    return response.data;
  },

  // 获取统计信息
  getStatistics: async (): Promise<AuditLogStatistics> => {
    const response = await apiClient.get('/audit-logs/statistics');
    return response.data;
  },

  // 清除所有日志
  clear: async (): Promise<{ message: string }> => {
    const response = await apiClient.delete('/audit-logs');
    return response.data;
  },
};

// 操作类型中文映射
export const actionLabels: Record<AuditAction, string> = {
  bed_assign: '床位分配',
  bed_remove: '床位移除',
  bed_status: '床位状态更新',
  patient_create: '创建患者',
  patient_update: '更新患者',
  patient_delete: '删除患者',
  rule_create: '创建规则',
  rule_update: '更新规则',
  rule_delete: '删除规则',
  rule_toggle: '切换规则状态',
  grid_init: '初始化网格',
  grid_reset: '重置网格',
  scenario_load: '加载场景',
  sim_start: '启动模拟',
  sim_stop: '停止模拟',
};

// 操作类型颜色映射
export const actionColors: Record<AuditAction, string> = {
  bed_assign: 'success',
  bed_remove: 'warning',
  bed_status: 'info',
  patient_create: 'success',
  patient_update: 'info',
  patient_delete: 'error',
  rule_create: 'success',
  rule_update: 'info',
  rule_delete: 'error',
  rule_toggle: 'warning',
  grid_init: 'primary',
  grid_reset: 'warning',
  scenario_load: 'primary',
  sim_start: 'success',
  sim_stop: 'error',
};

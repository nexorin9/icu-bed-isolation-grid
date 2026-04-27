import apiClient from './client';

// 规则类型枚举
export type RuleType = 'distance' | 'zone' | 'adjacency' | 'exclusive';

// 感染类型枚举
export type InfectionType = 'MRSA' | 'VRE' | 'CRE' | 'CDiff' | 'ESBL' | 'MDR' | 'Other' | '';

// 感染状态枚举
export type InfectionStatus = 'none' | 'suspected' | 'confirmed' | 'colonized' | 'cleared' | '';

// 免疫状态枚举
export type ImmuneStatus = 'normal' | 'suppressed' | 'compromised' | '';

// 规则条件
export interface RuleCondition {
  infectionType: InfectionType;
  immuneStatus: ImmuneStatus;
  infectionStatus: InfectionStatus;
  minDistance: number;
  excludeZone: string;
  requireZone: string;
}

// 规则目标
export interface RuleTarget {
  immuneStatus: ImmuneStatus;
  infectionStatus: InfectionStatus;
  infectionType: InfectionType;
}

// 规则模型
export interface Rule {
  id: string;
  name: string;
  description: string;
  type: RuleType;
  condition: RuleCondition;
  target: RuleTarget;
  priority: number;
  enabled: boolean;
  createdAt: string;
  updatedAt: string;
}

// 创建规则请求
export interface CreateRuleRequest {
  id: string;
  name: string;
  description: string;
  type: RuleType;
  condition: {
    infectionType: InfectionType;
    immuneStatus: ImmuneStatus;
    infectionStatus: InfectionStatus;
    minDistance: number;
    excludeZone: string;
    requireZone: string;
  };
  target: {
    immuneStatus: ImmuneStatus;
    infectionStatus: InfectionStatus;
    infectionType: InfectionType;
  };
  priority: number;
  enabled: boolean;
}

// 更新规则请求
export interface UpdateRuleRequest {
  name?: string;
  description?: string;
  type?: RuleType;
  condition?: {
    infectionType: InfectionType;
    immuneStatus: ImmuneStatus;
    infectionStatus: InfectionStatus;
    minDistance: number;
    excludeZone: string;
    requireZone: string;
  };
  target?: {
    immuneStatus: ImmuneStatus;
    infectionStatus: InfectionStatus;
    infectionType: InfectionType;
  };
  priority?: number;
  enabled?: boolean;
}

// API 响应类型
interface ApiResponse<T> {
  success: boolean;
  data: T;
  count?: number;
  message?: string;
}

// 规则统计信息
export interface RuleStatistics {
  totalCount: number;
  enabledCount: number;
  disabledCount: number;
  typeCounts: Record<string, number>;
}

export const rulesApi = {
  // 获取所有规则
  getAll: async (): Promise<Rule[]> => {
    const response = await apiClient.get<ApiResponse<Rule[]>>('/rules');
    return response.data.data;
  },

  // 获取单个规则
  getById: async (id: string): Promise<Rule> => {
    const response = await apiClient.get<ApiResponse<Rule>>(`/rules/${id}`);
    return response.data.data;
  },

  // 创建规则
  create: async (data: CreateRuleRequest): Promise<Rule> => {
    const response = await apiClient.post<ApiResponse<Rule>>('/rules', data);
    return response.data.data;
  },

  // 更新规则
  update: async (id: string, data: UpdateRuleRequest): Promise<Rule> => {
    const response = await apiClient.put<ApiResponse<Rule>>(`/rules/${id}`, data);
    return response.data.data;
  },

  // 删除规则
  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/rules/${id}`);
  },

  // 切换规则启用状态
  toggle: async (id: string): Promise<Rule> => {
    const response = await apiClient.put<ApiResponse<Rule>>(`/rules/${id}/toggle`);
    return response.data.data;
  },

  // 获取启用的规则
  getEnabled: async (): Promise<Rule[]> => {
    const response = await apiClient.get<ApiResponse<Rule[]>>('/rules/enabled');
    return response.data.data;
  },

  // 按类型获取规则
  getByType: async (type: RuleType): Promise<Rule[]> => {
    const response = await apiClient.get<ApiResponse<Rule[]>>(`/rules/type/${type}`);
    return response.data.data;
  },

  // 获取统计信息
  getStatistics: async (): Promise<RuleStatistics> => {
    const response = await apiClient.get<ApiResponse<RuleStatistics>>('/rules/statistics');
    return response.data.data;
  },

  // 保存规则到文件
  save: async (): Promise<void> => {
    await apiClient.post('/rules/save');
  },

  // 从文件加载规则
  load: async (filePath: string): Promise<Rule[]> => {
    const response = await apiClient.post<ApiResponse<Rule[]>>('/rules/load', { filePath });
    return response.data.data;
  },
};

export default rulesApi;

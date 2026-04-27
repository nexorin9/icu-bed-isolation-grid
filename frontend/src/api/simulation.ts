import { apiClient } from './client';

// 场景类型定义
export interface ScenarioObjective {
  id: string;
  description: string;
  type: string;
  target?: string;
  points: number;
  optional: boolean;
}

export interface GridConfig {
  rows: number;
  cols: number;
  zoneLabels?: string[];
}

export interface ScenarioPatient {
  id: string;
  name: string;
  gender: string;
  age: number;
  infectionStatus: string;
  infectionTypes: string[];
  immuneStatus: string;
  isolationLevel: number;
  notes?: string;
}

export interface ScenarioAssignment {
  patientId: string;
  bedId: string;
}

export interface Scenario {
  id: string;
  name: string;
  description: string;
  difficulty: string;
  gridConfig: GridConfig;
  patients: ScenarioPatient[];
  assignments: ScenarioAssignment[];
  objectives: ScenarioObjective[];
  timeLimit: number;
  metadata?: Record<string, unknown>;
}

export interface SimulationStatus {
  simulationMode: boolean;
  currentScenario: Scenario | null;
  timeUsed: number;
  operationsCount: number;
}

export interface ObjectiveStatus {
  id: string;
  description: string;
  achieved: boolean;
  points: number;
}

export interface SimulationScore {
  totalPoints: number;
  objectivePoints: number;
  operationPoints: number;
  penaltyPoints: number;
  operationsCount: number;
  conflictsResolved: number;
  conflictsCreated: number;
  timeUsed: number;
  objectives: ObjectiveStatus[];
  grade: string;
  feedback: string[];
}

export interface OperationRecord {
  id: string;
  type: string;
  timestamp: string;
  bedId?: string;
  patientId?: string;
  details: string;
  conflicts: number;
  points: number;
}

// 模拟 API
export const simulationApi = {
  // 获取模拟状态
  getStatus: async (): Promise<SimulationStatus> => {
    const response = await apiClient.get('/simulation/status');
    return response.data.data;
  },

  // 启动模拟模式
  start: async (): Promise<{ success: boolean; message: string }> => {
    const response = await apiClient.post('/simulation/start');
    return response.data;
  },

  // 停止模拟模式
  stop: async (): Promise<{ success: boolean; message: string; finalScore: SimulationScore }> => {
    const response = await apiClient.post('/simulation/stop');
    return response.data.data;
  },

  // 重置模拟
  reset: async (): Promise<{ success: boolean; message: string }> => {
    const response = await apiClient.post('/simulation/reset');
    return response.data;
  },

  // 获取所有场景
  getScenarios: async (): Promise<Scenario[]> => {
    const response = await apiClient.get('/simulation/scenarios');
    return response.data.data.scenarios;
  },

  // 获取单个场景详情
  getScenario: async (id: string): Promise<Scenario> => {
    const response = await apiClient.get(`/simulation/scenarios/${id}`);
    return response.data.data;
  },

  // 加载场景
  loadScenario: async (scenarioId: string): Promise<{
    success: boolean;
    message: string;
    scenario: Scenario;
    initialConflicts: number;
  }> => {
    const response = await apiClient.post('/simulation/load-scenario', { scenarioId });
    return response.data.data;
  },

  // 获取当前得分
  getScore: async (): Promise<{ score: SimulationScore; timeUsed: number; operations: number }> => {
    const response = await apiClient.get('/simulation/score');
    return response.data.data;
  },

  // 获取操作历史
  getOperations: async (): Promise<OperationRecord[]> => {
    const response = await apiClient.get('/simulation/operations');
    return response.data.data.operations;
  },

  // 获取模拟中的冲突
  getConflicts: async (): Promise<{ conflicts: unknown[]; count: number }> => {
    const response = await apiClient.get('/simulation/conflicts');
    return response.data.data;
  },

  // 创建场景
  createScenario: async (scenario: Partial<Scenario>): Promise<Scenario> => {
    const response = await apiClient.post('/simulation/scenarios', scenario);
    return response.data.data;
  },

  // 删除场景
  deleteScenario: async (id: string): Promise<{ success: boolean; message: string }> => {
    const response = await apiClient.delete(`/simulation/scenarios/${id}`);
    return response.data;
  },
};

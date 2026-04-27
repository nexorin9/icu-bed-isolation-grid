import apiClient from './client';

export interface Conflict {
  id: string;
  rule_id: string;
  rule_name: string;
  bed_id: string;
  bed_position: {
    row: number;
    col: number;
  };
  patient_id?: string;
  patient_name?: string;
  description: string;
  severity: 'high' | 'medium' | 'low';
  affected_beds: string[];
  created_at: string;
}

export interface Alert {
  id: string;
  type: 'conflict' | 'warning' | 'info';
  severity: 'high' | 'medium' | 'low';
  message: string;
  conflicts: Conflict[];
  created_at: string;
  acknowledged: boolean;
}

export const conflictsApi = {
  getAll: async (): Promise<Conflict[]> => {
    const response = await apiClient.get<{ data: Conflict[]; count: number }>('/conflicts');
    return response.data.data || [];
  },

  getByBedId: async (bedId: string): Promise<Conflict[]> => {
    const response = await apiClient.get<{ data: Conflict[]; count: number }>(`/conflicts/bed/${bedId}`);
    return response.data.data || [];
  },

  checkAssignment: async (patientId: string, bedId: string): Promise<{ conflicts: Conflict[]; hasConflicts: boolean }> => {
    const response = await apiClient.post<{ conflicts: Conflict[]; hasRisk: boolean; conflictCount: number }>('/conflicts/check-assignment', {
      bedId: bedId,
      patient: {
        id: patientId,
      },
    });
    return {
      conflicts: response.data.conflicts || [],
      hasConflicts: (response.data.conflictCount || 0) > 0,
    };
  },
};

export const alertsApi = {
  getAll: async (): Promise<Alert[]> => {
    const response = await apiClient.get<{ data: Alert[]; count: number }>('/alerts');
    return response.data.data || [];
  },

  acknowledge: async (alertId: string): Promise<void> => {
    await apiClient.put(`/alerts/${alertId}/acknowledge`);
  },
};
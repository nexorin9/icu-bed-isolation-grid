import apiClient from './client';

export interface Patient {
  id: string;
  name: string;
  infection_status: 'none' | 'suspected' | 'confirmed' | 'cleared' | 'colonized';
  infection_type?: string;
  infection_types?: string[];
  immune_status: 'normal' | 'suppressed' | 'compromised';
  bed_id?: string;
  created_at?: string;
  updated_at?: string;
}

export interface CreatePatientRequest {
  name: string;
  infection_status?: 'none' | 'suspected' | 'confirmed' | 'cleared' | 'colonized';
  infection_types?: string[];
  immune_status?: 'normal' | 'suppressed' | 'compromised';
}

export interface UpdatePatientRequest {
  name?: string;
  infection_status?: 'none' | 'suspected' | 'confirmed' | 'cleared' | 'colonized';
  infection_types?: string[];
  immune_status?: 'normal' | 'suppressed' | 'compromised';
}

// 生成患者 ID
const generatePatientId = (): string => {
  const timestamp = Date.now().toString(36);
  const random = Math.random().toString(36).substring(2, 6);
  return `P${timestamp}${random}`.toUpperCase();
};

export const patientsApi = {
  getAll: async (): Promise<Patient[]> => {
    const response = await apiClient.get<{ data: Patient[]; count: number }>('/patients');
    return response.data.data || [];
  },

  getById: async (id: string): Promise<Patient> => {
    const response = await apiClient.get<{ data: Patient }>(`/patients/${id}`);
    return response.data.data;
  },

  create: async (data: CreatePatientRequest): Promise<Patient> => {
    // 转换为后端期望的格式（驼峰命名）
    const payload = {
      id: generatePatientId(),
      name: data.name,
      infectionStatus: data.infection_status || 'none',
      infectionTypes: data.infection_types || [],
      immuneStatus: data.immune_status || 'normal',
    };
    const response = await apiClient.post<{ data: Patient }>('/patients', payload);
    // 转换回前端格式
    const patient = response.data.data;
    const rawPatient = patient as unknown as Record<string, unknown>;
    return {
      ...patient,
      infection_status: (rawPatient.infectionStatus as Patient['infection_status']) || patient.infection_status,
      immune_status: (rawPatient.immuneStatus as Patient['immune_status']) || patient.immune_status,
    };
  },

  update: async (id: string, data: UpdatePatientRequest): Promise<Patient> => {
    // 转换为后端期望的格式
    const payload: { name?: string; infectionStatus?: string; infectionTypes?: string[]; immuneStatus?: string } = {};
    if (data.name) payload.name = data.name;
    if (data.infection_status) payload.infectionStatus = data.infection_status;
    if (data.infection_types) payload.infectionTypes = data.infection_types;
    if (data.immune_status) payload.immuneStatus = data.immune_status;
    const response = await apiClient.put<{ data: Patient }>(`/patients/${id}`, payload);
    const patient = response.data.data;
    const rawPatient = patient as unknown as Record<string, unknown>;
    return {
      ...patient,
      infection_status: (rawPatient.infectionStatus as Patient['infection_status']) || patient.infection_status,
      immune_status: (rawPatient.immuneStatus as Patient['immune_status']) || patient.immune_status,
    };
  },

  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/patients/${id}`);
  },
};

export default patientsApi;

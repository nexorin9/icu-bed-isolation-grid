import apiClient from './client';

export interface Bed {
  id: string;
  row: number;
  col: number;
  status: 'empty' | 'occupied' | 'reserved' | 'cleaning' | 'maintenance' | 'blocked';
  patient_id?: string;
  patient?: Patient;
  zone?: string;
  notes?: string;
}

export interface Patient {
  id: string;
  name: string;
  infection_status: 'none' | 'suspected' | 'confirmed' | 'cleared' | 'colonized';
  infection_type?: string;
  infection_types?: string[];
  immune_status: 'normal' | 'suppressed' | 'compromised';
  bed_id?: string;
}

export interface AssignPatientRequest {
  patient_id: string;
}

export const bedsApi = {
  getAll: async (): Promise<Bed[]> => {
    const response = await apiClient.get<{ data: Bed[]; count: number }>('/beds');
    return response.data.data || [];
  },

  getById: async (id: string): Promise<Bed> => {
    const response = await apiClient.get<{ data: Bed }>(`/beds/${id}`);
    return response.data.data;
  },

  assignPatient: async (bedId: string, patientId: string): Promise<Bed> => {
    const response = await apiClient.post<{ data: { bed: Bed; patient: Patient } }>(`/beds/${bedId}/patient`, {
      patientId: patientId,
    });
    return response.data.data.bed;
  },

  removePatient: async (bedId: string): Promise<Bed> => {
    const response = await apiClient.delete<{ data: { bed: Bed } }>(`/beds/${bedId}/patient`);
    return response.data.data.bed;
  },
};

export default bedsApi;

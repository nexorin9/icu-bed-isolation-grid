import React, { createContext, useContext, useState, useCallback, useEffect } from 'react';
import { patientsApi } from '../api/patients';
import type { Patient, CreatePatientRequest, UpdatePatientRequest } from '../api/patients';

interface PatientStatistics {
  totalPatients: number;
  infectedPatients: number;
  immuneSuppressedPatients: number;
  unassignedPatients: number;
}

interface PatientState {
  patients: Patient[];
  statistics: PatientStatistics;
  loading: boolean;
  error: string | null;
  selectedPatientId: string | null;
}

interface PatientContextType extends PatientState {
  fetchPatients: () => Promise<void>;
  selectPatient: (patientId: string | null) => void;
  createPatient: (data: CreatePatientRequest) => Promise<Patient>;
  updatePatient: (patientId: string, data: UpdatePatientRequest) => Promise<Patient>;
  deletePatient: (patientId: string) => Promise<void>;
  getPatientById: (patientId: string) => Patient | undefined;
  getUnassignedPatients: () => Patient[];
  getInfectedPatients: () => Patient[];
  getImmuneSuppressedPatients: () => Patient[];
  searchPatients: (query: string) => Patient[];
  refreshPatients: () => Promise<void>;
}

const PatientContext = createContext<PatientContextType | undefined>(undefined);

export const PatientProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [state, setState] = useState<PatientState>({
    patients: [],
    statistics: {
      totalPatients: 0,
      infectedPatients: 0,
      immuneSuppressedPatients: 0,
      unassignedPatients: 0,
    },
    loading: false,
    error: null,
    selectedPatientId: null,
  });

  const fetchPatients = useCallback(async () => {
    setState(prev => ({ ...prev, loading: true, error: null }));
    try {
      const patients = await patientsApi.getAll();
      const infectedPatients = patients.filter(
        p => p.infection_status === 'confirmed' || p.infection_status === 'suspected'
      ).length;
      const immuneSuppressedPatients = patients.filter(
        p => p.immune_status === 'suppressed' || p.immune_status === 'compromised'
      ).length;
      const unassignedPatients = patients.filter(p => !p.bed_id).length;

      setState(prev => ({
        ...prev,
        patients,
        statistics: {
          totalPatients: patients.length,
          infectedPatients,
          immuneSuppressedPatients,
          unassignedPatients,
        },
        loading: false,
      }));
    } catch {
      setState(prev => ({
        ...prev,
        loading: false,
        error: 'Failed to fetch patients',
      }));
    }
  }, []);

  const selectPatient = useCallback((patientId: string | null) => {
    setState(prev => ({ ...prev, selectedPatientId: patientId }));
  }, []);

  const createPatient = useCallback(async (data: CreatePatientRequest): Promise<Patient> => {
    try {
      const patient = await patientsApi.create(data);
      setState(prev => ({
        ...prev,
        patients: [...prev.patients, patient],
        statistics: {
          ...prev.statistics,
          totalPatients: prev.statistics.totalPatients + 1,
          infectedPatients: patient.infection_status === 'confirmed' || patient.infection_status === 'suspected'
            ? prev.statistics.infectedPatients + 1
            : prev.statistics.infectedPatients,
          immuneSuppressedPatients: patient.immune_status === 'suppressed' || patient.immune_status === 'compromised'
            ? prev.statistics.immuneSuppressedPatients + 1
            : prev.statistics.immuneSuppressedPatients,
          unassignedPatients: prev.statistics.unassignedPatients + 1,
        },
      }));
      return patient;
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to create patient' }));
      throw error;
    }
  }, []);

  const updatePatient = useCallback(async (patientId: string, data: UpdatePatientRequest): Promise<Patient> => {
    try {
      const patient = await patientsApi.update(patientId, data);
      setState(prev => ({
        ...prev,
        patients: prev.patients.map(p => p.id === patientId ? patient : p),
      }));
      return patient;
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to update patient' }));
      throw error;
    }
  }, []);

  const deletePatient = useCallback(async (patientId: string): Promise<void> => {
    try {
      await patientsApi.delete(patientId);
      setState(prev => {
        const patient = prev.patients.find(p => p.id === patientId);
        return {
          ...prev,
          patients: prev.patients.filter(p => p.id !== patientId),
          statistics: {
            ...prev.statistics,
            totalPatients: prev.statistics.totalPatients - 1,
            infectedPatients: patient && (patient.infection_status === 'confirmed' || patient.infection_status === 'suspected')
              ? prev.statistics.infectedPatients - 1
              : prev.statistics.infectedPatients,
            immuneSuppressedPatients: patient && (patient.immune_status === 'suppressed' || patient.immune_status === 'compromised')
              ? prev.statistics.immuneSuppressedPatients - 1
              : prev.statistics.immuneSuppressedPatients,
            unassignedPatients: patient && !patient.bed_id
              ? prev.statistics.unassignedPatients - 1
              : prev.statistics.unassignedPatients,
          },
        };
      });
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to delete patient' }));
      throw error;
    }
  }, []);

  const getPatientById = useCallback((patientId: string): Patient | undefined => {
    return state.patients.find(p => p.id === patientId);
  }, [state.patients]);

  const getUnassignedPatients = useCallback((): Patient[] => {
    return state.patients.filter(p => !p.bed_id);
  }, [state.patients]);

  const getInfectedPatients = useCallback((): Patient[] => {
    return state.patients.filter(
      p => p.infection_status === 'confirmed' || p.infection_status === 'suspected'
    );
  }, [state.patients]);

  const getImmuneSuppressedPatients = useCallback((): Patient[] => {
    return state.patients.filter(
      p => p.immune_status === 'suppressed' || p.immune_status === 'compromised'
    );
  }, [state.patients]);

  const searchPatients = useCallback((query: string): Patient[] => {
    const lowerQuery = query.toLowerCase();
    return state.patients.filter(p =>
      p.id.toLowerCase().includes(lowerQuery) ||
      p.name.toLowerCase().includes(lowerQuery) ||
      p.infection_status.toLowerCase().includes(lowerQuery) ||
      p.immune_status.toLowerCase().includes(lowerQuery)
    );
  }, [state.patients]);

  const refreshPatients = useCallback(async () => {
    await fetchPatients();
  }, [fetchPatients]);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      fetchPatients();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchPatients]);

  return (
    <PatientContext.Provider
      value={{
        ...state,
        fetchPatients,
        selectPatient,
        createPatient,
        updatePatient,
        deletePatient,
        getPatientById,
        getUnassignedPatients,
        getInfectedPatients,
        getImmuneSuppressedPatients,
        searchPatients,
        refreshPatients,
      }}
    >
      {children}
    </PatientContext.Provider>
  );
};

export const usePatients = (): PatientContextType => {
  const context = useContext(PatientContext);
  if (!context) {
    throw new Error('usePatients must be used within a PatientProvider');
  }
  return context;
};

export default PatientContext;
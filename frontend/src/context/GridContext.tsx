import React, { createContext, useContext, useState, useCallback, useEffect } from 'react';
import { bedsApi } from '../api/beds';
import type { Bed } from '../api/beds';

interface GridConfig {
  rows: number;
  cols: number;
}

interface GridStatistics {
  totalBeds: number;
  occupiedBeds: number;
  emptyBeds: number;
  maintenanceBeds: number;
}

interface GridState {
  beds: Bed[];
  config: GridConfig;
  statistics: GridStatistics;
  loading: boolean;
  error: string | null;
  selectedBedId: string | null;
}

interface GridContextType extends GridState {
  fetchBeds: () => Promise<void>;
  selectBed: (bedId: string | null) => void;
  assignPatient: (bedId: string, patientId: string) => Promise<void>;
  removePatient: (bedId: string) => Promise<void>;
  getBedById: (bedId: string) => Bed | undefined;
  getBedsInRadius: (bedId: string, radius: number) => Bed[];
  refreshGrid: () => Promise<void>;
}

const GridContext = createContext<GridContextType | undefined>(undefined);

export const GridProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [state, setState] = useState<GridState>({
    beds: [],
    config: { rows: 6, cols: 8 },
    statistics: {
      totalBeds: 0,
      occupiedBeds: 0,
      emptyBeds: 0,
      maintenanceBeds: 0,
    },
    loading: false,
    error: null,
    selectedBedId: null,
  });

  const fetchBeds = useCallback(async () => {
    setState(prev => ({ ...prev, loading: true, error: null }));
    try {
      const beds = await bedsApi.getAll();
      const occupiedBeds = beds.filter(b => b.status === 'occupied').length;
      const emptyBeds = beds.filter(b => b.status === 'empty').length;
      const maintenanceBeds = beds.filter(b => b.status === 'maintenance' || b.status === 'reserved' || b.status === 'cleaning' || b.status === 'blocked').length;

      const maxRow = Math.max(...beds.map(b => b.row), 0);
      const maxCol = Math.max(...beds.map(b => b.col), 0);

      setState(prev => ({
        ...prev,
        beds,
        config: { rows: maxRow + 1, cols: maxCol + 1 },
        statistics: {
          totalBeds: beds.length,
          occupiedBeds,
          emptyBeds,
          maintenanceBeds,
        },
        loading: false,
      }));
    } catch {
      setState(prev => ({
        ...prev,
        loading: false,
        error: 'Failed to fetch beds',
      }));
    }
  }, []);

  const selectBed = useCallback((bedId: string | null) => {
    setState(prev => ({ ...prev, selectedBedId: bedId }));
  }, []);

  const assignPatient = useCallback(async (bedId: string, patientId: string) => {
    try {
      const updatedBed = await bedsApi.assignPatient(bedId, patientId);
      setState(prev => ({
        ...prev,
        beds: prev.beds.map(b => b.id === bedId ? updatedBed : b),
        statistics: {
          ...prev.statistics,
          occupiedBeds: prev.statistics.occupiedBeds + 1,
          emptyBeds: prev.statistics.emptyBeds - 1,
        },
      }));
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to assign patient' }));
      throw error;
    }
  }, []);

  const removePatient = useCallback(async (bedId: string) => {
    try {
      const updatedBed = await bedsApi.removePatient(bedId);
      setState(prev => ({
        ...prev,
        beds: prev.beds.map(b => b.id === bedId ? updatedBed : b),
        statistics: {
          ...prev.statistics,
          occupiedBeds: prev.statistics.occupiedBeds - 1,
          emptyBeds: prev.statistics.emptyBeds + 1,
        },
      }));
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to remove patient' }));
      throw error;
    }
  }, []);

  const getBedById = useCallback((bedId: string): Bed | undefined => {
    return state.beds.find(b => b.id === bedId);
  }, [state.beds]);

  const getBedsInRadius = useCallback((bedId: string, radius: number): Bed[] => {
    const bed = state.beds.find(b => b.id === bedId);
    if (!bed) return [];

    return state.beds.filter(b => {
      if (b.id === bedId) return false;
      const distance = Math.abs(b.row - bed.row) + Math.abs(b.col - bed.col);
      return distance <= radius;
    });
  }, [state.beds]);

  const refreshGrid = useCallback(async () => {
    await fetchBeds();
  }, [fetchBeds]);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      fetchBeds();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchBeds]);

  return (
    <GridContext.Provider
      value={{
        ...state,
        fetchBeds,
        selectBed,
        assignPatient,
        removePatient,
        getBedById,
        getBedsInRadius,
        refreshGrid,
      }}
    >
      {children}
    </GridContext.Provider>
  );
};

export const useGrid = (): GridContextType => {
  const context = useContext(GridContext);
  if (!context) {
    throw new Error('useGrid must be used within a GridProvider');
  }
  return context;
};

export default GridContext;

import React, { createContext, useContext, useState, useCallback, useEffect } from 'react';
import { alertsApi, conflictsApi } from '../api/conflicts';
import type { Alert, Conflict } from '../api/conflicts';

interface AlertStatistics {
  totalAlerts: number;
  highAlerts: number;
  mediumAlerts: number;
  lowAlerts: number;
  activeAlerts: number;
  acknowledgedAlerts: number;
}

interface ConflictStatistics {
  totalConflicts: number;
  highConflicts: number;
  mediumConflicts: number;
  lowConflicts: number;
}

interface AlertState {
  alerts: Alert[];
  conflicts: Conflict[];
  alertStatistics: AlertStatistics;
  conflictStatistics: ConflictStatistics;
  loading: boolean;
  error: string | null;
  hasHighRisk: boolean;
}

interface AlertContextType extends AlertState {
  fetchAlerts: () => Promise<void>;
  fetchConflicts: () => Promise<void>;
  acknowledgeAlert: (alertId: string) => Promise<void>;
  ignoreAlert: (alertId: string) => Promise<void>;
  resolveAlert: (alertId: string) => Promise<void>;
  getConflictsByBed: (bedId: string) => Conflict[];
  getAlertsByLevel: (level: 'high' | 'medium' | 'low') => Alert[];
  getHighRiskAlerts: () => Alert[];
  refreshAlerts: () => Promise<void>;
  refreshConflicts: () => Promise<void>;
  checkAndAlert: () => Promise<{ alerts: Alert[]; hasHighRisk: boolean }>;
}

const AlertContext = createContext<AlertContextType | undefined>(undefined);

export const AlertProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [state, setState] = useState<AlertState>({
    alerts: [],
    conflicts: [],
    alertStatistics: {
      totalAlerts: 0,
      highAlerts: 0,
      mediumAlerts: 0,
      lowAlerts: 0,
      activeAlerts: 0,
      acknowledgedAlerts: 0,
    },
    conflictStatistics: {
      totalConflicts: 0,
      highConflicts: 0,
      mediumConflicts: 0,
      lowConflicts: 0,
    },
    loading: false,
    error: null,
    hasHighRisk: false,
  });

  const fetchConflicts = useCallback(async () => {
    try {
      const conflicts = await conflictsApi.getAll();
      const highConflicts = conflicts.filter(c => c.severity === 'high').length;
      const mediumConflicts = conflicts.filter(c => c.severity === 'medium').length;
      const lowConflicts = conflicts.filter(c => c.severity === 'low').length;

      setState(prev => ({
        ...prev,
        conflicts,
        conflictStatistics: {
          totalConflicts: conflicts.length,
          highConflicts,
          mediumConflicts,
          lowConflicts,
        },
        hasHighRisk: highConflicts > 0,
      }));
    } catch {
      setState(prev => ({ ...prev, error: 'Failed to fetch conflicts' }));
    }
  }, []);

  const fetchAlerts = useCallback(async () => {
    setState(prev => ({ ...prev, loading: true, error: null }));
    try {
      const alerts = await alertsApi.getAll();
      const highAlerts = alerts.filter(a => a.severity === 'high').length;
      const mediumAlerts = alerts.filter(a => a.severity === 'medium').length;
      const lowAlerts = alerts.filter(a => a.severity === 'low').length;
      const activeAlerts = alerts.filter(a => !a.acknowledged).length;
      const acknowledgedAlerts = alerts.filter(a => a.acknowledged).length;

      setState(prev => ({
        ...prev,
        alerts,
        alertStatistics: {
          totalAlerts: alerts.length,
          highAlerts,
          mediumAlerts,
          lowAlerts,
          activeAlerts,
          acknowledgedAlerts,
        },
        loading: false,
        hasHighRisk: highAlerts > 0,
      }));
    } catch {
      setState(prev => ({
        ...prev,
        loading: false,
        error: 'Failed to fetch alerts',
      }));
    }
  }, []);

  const acknowledgeAlert = useCallback(async (alertId: string): Promise<void> => {
    try {
      await alertsApi.acknowledge(alertId);
      setState(prev => ({
        ...prev,
        alerts: prev.alerts.map(a =>
          a.id === alertId ? { ...a, acknowledged: true } : a
        ),
        alertStatistics: {
          ...prev.alertStatistics,
          activeAlerts: prev.alertStatistics.activeAlerts - 1,
          acknowledgedAlerts: prev.alertStatistics.acknowledgedAlerts + 1,
        },
      }));
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to acknowledge alert' }));
      throw error;
    }
  }, []);

  const ignoreAlert = useCallback(async (alertId: string): Promise<void> => {
    try {
      await alertsApi.acknowledge(alertId);
      setState(prev => ({
        ...prev,
        alerts: prev.alerts.filter(a => a.id !== alertId),
        alertStatistics: {
          ...prev.alertStatistics,
          totalAlerts: prev.alertStatistics.totalAlerts - 1,
          activeAlerts: prev.alertStatistics.activeAlerts - 1,
        },
      }));
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to ignore alert' }));
      throw error;
    }
  }, []);

  const resolveAlert = useCallback(async (alertId: string): Promise<void> => {
    try {
      await alertsApi.acknowledge(alertId);
      setState(prev => ({
        ...prev,
        alerts: prev.alerts.filter(a => a.id !== alertId),
        alertStatistics: {
          ...prev.alertStatistics,
          totalAlerts: prev.alertStatistics.totalAlerts - 1,
        },
      }));
      await fetchConflicts();
    } catch (error) {
      setState(prev => ({ ...prev, error: 'Failed to resolve alert' }));
      throw error;
    }
  }, [fetchConflicts]);

  const getConflictsByBed = useCallback((bedId: string): Conflict[] => {
    return state.conflicts.filter(c =>
      c.bed_id === bedId || c.affected_beds.includes(bedId)
    );
  }, [state.conflicts]);

  const getAlertsByLevel = useCallback((level: 'high' | 'medium' | 'low'): Alert[] => {
    return state.alerts.filter(a => a.severity === level);
  }, [state.alerts]);

  const getHighRiskAlerts = useCallback((): Alert[] => {
    return state.alerts.filter(a => a.severity === 'high' && !a.acknowledged);
  }, [state.alerts]);

  const refreshAlerts = useCallback(async () => {
    await fetchConflicts();
    await fetchAlerts();
  }, [fetchConflicts, fetchAlerts]);

  const refreshConflicts = useCallback(async () => {
    await fetchConflicts();
  }, [fetchConflicts]);

  const checkAndAlert = useCallback(async (): Promise<{ alerts: Alert[]; hasHighRisk: boolean }> => {
    try {
      const response = await fetch('http://localhost:8080/api/alerts/check');
      const data = await response.json();
      setState(prev => ({
        ...prev,
        hasHighRisk: data.hasHighRisk || false,
        alerts: data.alerts || prev.alerts,
      }));
      return { alerts: data.alerts || [], hasHighRisk: data.hasHighRisk || false };
    } catch {
      return { alerts: state.alerts, hasHighRisk: state.hasHighRisk };
    }
  }, [state.alerts, state.hasHighRisk]);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      fetchConflicts();
      fetchAlerts();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchConflicts, fetchAlerts]);

  return (
    <AlertContext.Provider
      value={{
        ...state,
        fetchAlerts,
        fetchConflicts,
        acknowledgeAlert,
        ignoreAlert,
        resolveAlert,
        getConflictsByBed,
        getAlertsByLevel,
        getHighRiskAlerts,
        refreshAlerts,
        refreshConflicts,
        checkAndAlert,
      }}
    >
      {children}
    </AlertContext.Provider>
  );
};

export const useAlerts = (): AlertContextType => {
  const context = useContext(AlertContext);
  if (!context) {
    throw new Error('useAlerts must be used within an AlertProvider');
  }
  return context;
};

export default AlertContext;
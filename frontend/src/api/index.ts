export { apiClient } from './client';
export { bedsApi } from './beds';
export type { Bed, Patient as BedPatient, AssignPatientRequest } from './beds';
export { patientsApi } from './patients';
export type {
  Patient,
  CreatePatientRequest,
  UpdatePatientRequest,
} from './patients';
export { rulesApi } from './rules';
export type {
  Rule,
  CreateRuleRequest,
  UpdateRuleRequest,
} from './rules';
export { conflictsApi, alertsApi } from './conflicts';
export type { Conflict, Alert } from './conflicts';
export { simulationApi } from './simulation';
export type {
  Scenario,
  ScenarioObjective,
  GridConfig,
  ScenarioPatient,
  ScenarioAssignment,
  SimulationStatus,
  SimulationScore,
  ObjectiveStatus,
  OperationRecord,
} from './simulation';
export { auditLogsApi, actionLabels, actionColors } from './auditLogs';
export type {
  AuditLog,
  AuditAction,
  AuditLogFilter,
  AuditLogStatistics,
} from './auditLogs';

package models

import "time"

// AuditAction 审计操作类型
type AuditAction string

const (
	AuditActionBedAssign      AuditAction = "bed_assign"       // 床位分配
	AuditActionBedRemove      AuditAction = "bed_remove"       // 床位移除
	AuditActionBedStatus      AuditAction = "bed_status"       // 床位状态更新
	AuditActionPatientCreate  AuditAction = "patient_create"   // 创建患者
	AuditActionPatientUpdate  AuditAction = "patient_update"   // 更新患者
	AuditActionPatientDelete  AuditAction = "patient_delete"   // 删除患者
	AuditActionRuleCreate     AuditAction = "rule_create"      // 创建规则
	AuditActionRuleUpdate     AuditAction = "rule_update"      // 更新规则
	AuditActionRuleDelete     AuditAction = "rule_delete"      // 删除规则
	AuditActionRuleToggle     AuditAction = "rule_toggle"      // 切换规则状态
	AuditActionGridInit       AuditAction = "grid_init"        // 初始化网格
	AuditActionGridReset      AuditAction = "grid_reset"       // 重置网格
	AuditActionScenarioLoad   AuditAction = "scenario_load"    // 加载场景
	AuditActionSimulationStart AuditAction = "sim_start"       // 启动模拟
	AuditActionSimulationStop  AuditAction = "sim_stop"        // 停止模拟
)

// AuditLog 审计日志
type AuditLog struct {
	ID          string      `json:"id"`
	Action      AuditAction `json:"action"`
	Timestamp   time.Time   `json:"timestamp"`
	UserID      string      `json:"userId,omitempty"`
	BedID       string      `json:"bedId,omitempty"`
	PatientID   string      `json:"patientId,omitempty"`
	RuleID      string      `json:"ruleId,omitempty"`
	Description string      `json:"description"`
	Details     string      `json:"details,omitempty"` // JSON 格式的详细信息
	IPAddress   string      `json:"ipAddress,omitempty"`
	UserAgent   string      `json:"userAgent,omitempty"`
}

// AuditLogFilter 审计日志筛选条件
type AuditLogFilter struct {
	Action    AuditAction `json:"action,omitempty"`
	StartTime *time.Time  `json:"startTime,omitempty"`
	EndTime   *time.Time  `json:"endTime,omitempty"`
	BedID     string      `json:"bedId,omitempty"`
	PatientID string      `json:"patientId,omitempty"`
	Limit     int         `json:"limit,omitempty"`
	Offset    int         `json:"offset,omitempty"`
}

// AuditLogStatistics 审计日志统计
type AuditLogStatistics struct {
	TotalCount    int            `json:"totalCount"`
	ActionCounts  map[string]int `json:"actionCounts"`
	TodayCount    int            `json:"todayCount"`
	LastHourCount int            `json:"lastHourCount"`
}

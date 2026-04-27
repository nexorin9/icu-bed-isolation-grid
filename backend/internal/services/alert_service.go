package services

import (
	"fmt"
	"sync"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// AlertLevel 预警级别
type AlertLevel string

const (
	AlertLevelHigh   AlertLevel = "high"   // 高风险预警
	AlertLevelMedium AlertLevel = "medium" // 中风险预警
	AlertLevelLow    AlertLevel = "low"    // 低风险预警
)

// AlertStatus 预警状态
type AlertStatus string

const (
	AlertStatusActive   AlertStatus = "active"   // 活跃预警
	AlertStatusAcknowledged AlertStatus = "acknowledged" // 已确认
	AlertStatusResolved AlertStatus = "resolved" // 已解决
	AlertStatusIgnored  AlertStatus = "ignored"  // 已忽略
)

// Alert 预警消息
type Alert struct {
	ID          string       `json:"id"`          // 预警唯一标识
	Level       AlertLevel   `json:"level"`       // 预警级别
	Title       string       `json:"title"`       // 预警标题
	Message     string       `json:"message"`     // 预警消息
	Conflicts   []models.Conflict `json:"conflicts"` // 关联的冲突列表
	SourceBedIDs []string    `json:"sourceBedIds"` // 涉及的源床位
	TargetBedIDs []string    `json:"targetBedIds"` // 涉及的目标床位
	Status      AlertStatus  `json:"status"`      // 预警状态
	CreatedAt   string       `json:"createdAt"`   // 创建时间
	UpdatedAt   string       `json:"updatedAt"`   // 更新时间
	AcknowledgedAt string    `json:"acknowledgedAt,omitempty"` // 确认时间
	AcknowledgedBy string    `json:"acknowledgedBy,omitempty"` // 确认人
}

// AlertSummary 预警摘要
type AlertSummary struct {
	TotalAlerts   int `json:"totalAlerts"`   // 总预警数
	HighAlerts    int `json:"highAlerts"`    // 高风险预警数
	MediumAlerts  int `json:"mediumAlerts"`  // 中风险预警数
	LowAlerts     int `json:"lowAlerts"`     // 低风险预警数
	ActiveAlerts  int `json:"activeAlerts"`  // 活跃预警数
	AcknowledgedAlerts int `json:"acknowledgedAlerts"` // 已确认预警数
}

// AlertService 预警服务
type AlertService struct {
	constraintService *ConstraintService
	alerts           map[string]*Alert // alertID -> Alert
	mu               sync.RWMutex
}

// NewAlertService 创建预警服务
func NewAlertService(constraintService *ConstraintService) *AlertService {
	return &AlertService{
		constraintService: constraintService,
		alerts:           make(map[string]*Alert),
	}
}

// GenerateAlerts 从冲突生成预警
func (s *AlertService) GenerateAlerts() []Alert {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 获取所有冲突
	conflicts := s.constraintService.CheckAllRules()

	// 按严重程度分组
	highConflicts := s.filterConflictsBySeverity(conflicts, models.ConflictSeverityHigh)
	mediumConflicts := s.filterConflictsBySeverity(conflicts, models.ConflictSeverityMedium)
	lowConflicts := s.filterConflictsBySeverity(conflicts, models.ConflictSeverityLow)

	// 清空旧预警
	s.alerts = make(map[string]*Alert)

	var allAlerts []Alert

	// 生成高风险预警
	if len(highConflicts) > 0 {
		alert := s.createAlert(AlertLevelHigh, highConflicts)
		s.alerts[alert.ID] = &alert
		allAlerts = append(allAlerts, alert)
	}

	// 生成中风险预警
	if len(mediumConflicts) > 0 {
		alert := s.createAlert(AlertLevelMedium, mediumConflicts)
		s.alerts[alert.ID] = &alert
		allAlerts = append(allAlerts, alert)
	}

	// 生成低风险预警
	if len(lowConflicts) > 0 {
		alert := s.createAlert(AlertLevelLow, lowConflicts)
		s.alerts[alert.ID] = &alert
		allAlerts = append(allAlerts, alert)
	}

	return allAlerts
}

// filterConflictsBySeverity 按严重程度过滤冲突
func (s *AlertService) filterConflictsBySeverity(conflicts []models.Conflict, severity models.ConflictSeverity) []models.Conflict {
	var filtered []models.Conflict
	for _, c := range conflicts {
		if c.Severity == severity {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

// createAlert 创建预警
func (s *AlertService) createAlert(level AlertLevel, conflicts []models.Conflict) Alert {
	now := time.Now().Format(time.RFC3339)

	title := s.formatAlertTitle(level, len(conflicts))
	message := s.formatAlertMessage(level, conflicts)

	// 收集涉及的床位
	sourceBedIDs := make(map[string]bool)
	targetBedIDs := make(map[string]bool)
	for _, c := range conflicts {
		if c.SourceBedID != "" {
			sourceBedIDs[c.SourceBedID] = true
		}
		if c.TargetBedID != "" {
			targetBedIDs[c.TargetBedID] = true
		}
	}

	alertID := fmt.Sprintf("alert-%s-%d", level, time.Now().UnixNano())
	alert := Alert{
		ID:           alertID,
		Level:        level,
		Title:        title,
		Message:      message,
		Conflicts:    conflicts,
		SourceBedIDs: mapKeysToSlice(sourceBedIDs),
		TargetBedIDs: mapKeysToSlice(targetBedIDs),
		Status:       AlertStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return alert
}

// formatAlertTitle 格式化预警标题
func (s *AlertService) formatAlertTitle(level AlertLevel, count int) string {
	switch level {
	case AlertLevelHigh:
		return fmt.Sprintf("⚠️ 高风险预警：%d 个严重隔离冲突", count)
	case AlertLevelMedium:
		return fmt.Sprintf("⚡ 中风险预警：%d 个隔离冲突需关注", count)
	case AlertLevelLow:
		return fmt.Sprintf("📋 低风险提示：%d 个潜在隔离问题", count)
	default:
		return fmt.Sprintf("预警：%d 个冲突", count)
	}
}

// formatAlertMessage 格式化预警消息
func (s *AlertService) formatAlertMessage(level AlertLevel, conflicts []models.Conflict) string {
	var message string

	switch level {
	case AlertLevelHigh:
		message = "检测到高风险隔离约束冲突，请立即处理：\n\n"
	case AlertLevelMedium:
		message = "检测到中风险隔离约束冲突，建议尽快处理：\n\n"
	case AlertLevelLow:
		message = "检测到低风险隔离约束冲突，可稍后处理：\n\n"
	}

	// 最多显示前5个冲突的详细信息
	maxDisplay := 5
	if len(conflicts) < maxDisplay {
		maxDisplay = len(conflicts)
	}

	for i := 0; i < maxDisplay; i++ {
		c := conflicts[i]
		message += fmt.Sprintf("%d. %s\n", i+1, c.Description)
		if c.Suggestion != "" {
			message += fmt.Sprintf("   → %s\n", c.Suggestion)
		}
	}

	if len(conflicts) > maxDisplay {
		message += fmt.Sprintf("\n... 还有 %d 个冲突未显示\n", len(conflicts)-maxDisplay)
	}

	return message
}

// GetAllAlerts 获取所有预警
func (s *AlertService) GetAllAlerts() []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()

	alerts := make([]Alert, 0, len(s.alerts))
	for _, alert := range s.alerts {
		alerts = append(alerts, *alert)
	}

	return alerts
}

// GetActiveAlerts 获取活跃预警
func (s *AlertService) GetActiveAlerts() []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var alerts []Alert
	for _, alert := range s.alerts {
		if alert.Status == AlertStatusActive {
			alerts = append(alerts, *alert)
		}
	}

	return alerts
}

// GetAlertsByLevel 按级别获取预警
func (s *AlertService) GetAlertsByLevel(level AlertLevel) []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var alerts []Alert
	for _, alert := range s.alerts {
		if alert.Level == level {
			alerts = append(alerts, *alert)
		}
	}

	return alerts
}

// GetHighAlerts 获取高风险预警
func (s *AlertService) GetHighAlerts() []Alert {
	return s.GetAlertsByLevel(AlertLevelHigh)
}

// GetAlertByID 根据ID获取预警
func (s *AlertService) GetAlertByID(id string) *Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if alert, exists := s.alerts[id]; exists {
		return alert
	}
	return nil
}

// AcknowledgeAlert 确认预警
func (s *AlertService) AcknowledgeAlert(id string, acknowledgedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	alert, exists := s.alerts[id]
	if !exists {
		return fmt.Errorf("预警不存在: %s", id)
	}

	alert.Status = AlertStatusAcknowledged
	alert.UpdatedAt = time.Now().Format(time.RFC3339)
	alert.AcknowledgedAt = alert.UpdatedAt
	alert.AcknowledgedBy = acknowledgedBy

	return nil
}

// IgnoreAlert 忽略预警
func (s *AlertService) IgnoreAlert(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	alert, exists := s.alerts[id]
	if !exists {
		return fmt.Errorf("预警不存在: %s", id)
	}

	alert.Status = AlertStatusIgnored
	alert.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// ResolveAlert 解决预警
func (s *AlertService) ResolveAlert(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	alert, exists := s.alerts[id]
	if !exists {
		return fmt.Errorf("预警不存在: %s", id)
	}

	alert.Status = AlertStatusResolved
	alert.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// GetAlertSummary 获取预警摘要
func (s *AlertService) GetAlertSummary() AlertSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := AlertSummary{}

	for _, alert := range s.alerts {
		summary.TotalAlerts++

		switch alert.Level {
		case AlertLevelHigh:
			summary.HighAlerts++
		case AlertLevelMedium:
			summary.MediumAlerts++
		case AlertLevelLow:
			summary.LowAlerts++
		}

		switch alert.Status {
		case AlertStatusActive:
			summary.ActiveAlerts++
		case AlertStatusAcknowledged:
			summary.AcknowledgedAlerts++
		}
	}

	return summary
}

// GetAlertCount 获取预警数量
func (s *AlertService) GetAlertCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.alerts)
}

// ClearAlerts 清除所有预警
func (s *AlertService) ClearAlerts() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts = make(map[string]*Alert)
}

// RefreshAlerts 刷新预警（重新检测冲突并生成预警）
func (s *AlertService) RefreshAlerts() []Alert {
	return s.GenerateAlerts()
}

// CheckAndAlert 检测冲突并返回预警（用于实时监控）
func (s *AlertService) CheckAndAlert() ([]Alert, bool) {
	alerts := s.GenerateAlerts()
	hasHighAlert := len(s.GetHighAlerts()) > 0
	return alerts, hasHighAlert
}

// mapKeysToSlice 将 map keys 转换为 slice
func mapKeysToSlice(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

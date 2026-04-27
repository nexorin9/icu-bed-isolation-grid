package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"icu-bed-isolation-grid/internal/database"
	"icu-bed-isolation-grid/internal/models"
	"sync"
	"time"
)

// AuditService 审计日志服务
type AuditService struct {
	logs     []models.AuditLog
	logIndex map[string]int // ID -> index
	mu       sync.RWMutex
}

// NewAuditService 创建审计日志服务
func NewAuditService() *AuditService {
	return &AuditService{
		logs:     make([]models.AuditLog, 0),
		logIndex: make(map[string]int),
	}
}

// generateLogID 生成日志 ID
func generateLogID(timestamp time.Time) string {
	return fmt.Sprintf("LOG-%s", timestamp.Format("20060102-150405-000"))
}

// Log 记录审计日志
func (s *AuditService) Log(action models.AuditAction, description string, options ...LogOption) models.AuditLog {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	log := models.AuditLog{
		ID:          generateLogID(now),
		Action:      action,
		Timestamp:   now,
		Description: description,
	}

	// 应用选项
	for _, opt := range options {
		opt(&log)
	}

	// 添加到内存列表
	s.logs = append(s.logs, log)
	s.logIndex[log.ID] = len(s.logs) - 1

	// 持久化到数据库
	if database.GetDB() != nil {
		s.saveToDatabase(log)
	}

	return log
}

// LogOption 日志选项函数
type LogOption func(*models.AuditLog)

// WithBedID 设置床位 ID
func WithBedID(bedID string) LogOption {
	return func(log *models.AuditLog) {
		log.BedID = bedID
	}
}

// WithPatientID 设置患者 ID
func WithPatientID(patientID string) LogOption {
	return func(log *models.AuditLog) {
		log.PatientID = patientID
	}
}

// WithRuleID 设置规则 ID
func WithRuleID(ruleID string) LogOption {
	return func(log *models.AuditLog) {
		log.RuleID = ruleID
	}
}

// WithUserID 设置用户 ID
func WithUserID(userID string) LogOption {
	return func(log *models.AuditLog) {
		log.UserID = userID
	}
}

// WithDetails 设置详细信息
func WithDetails(details interface{}) LogOption {
	return func(log *models.AuditLog) {
		if details != nil {
			jsonBytes, err := json.Marshal(details)
			if err == nil {
				log.Details = string(jsonBytes)
			}
		}
	}
}

// WithIPAddress 设置 IP 地址
func WithIPAddress(ip string) LogOption {
	return func(log *models.AuditLog) {
		log.IPAddress = ip
	}
}

// WithUserAgent 设置 User Agent
func WithUserAgent(ua string) LogOption {
	return func(log *models.AuditLog) {
		log.UserAgent = ua
	}
}

// saveToDatabase 保存日志到数据库
func (s *AuditService) saveToDatabase(log models.AuditLog) {
	db := database.GetDB()
	if db == nil {
		return
	}

	_, err := db.Exec(`
		INSERT INTO audit_logs (id, action, timestamp, user_id, bed_id, patient_id, rule_id, description, details, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.Action, log.Timestamp, log.UserID, log.BedID, log.PatientID, log.RuleID, log.Description, log.Details, log.IPAddress, log.UserAgent)
	if err != nil {
		// 数据库保存失败，但内存中已保存，不影响主流程
		fmt.Printf("Warning: failed to save audit log to database: %v\n", err)
	}
}

// GetLog 获取单个日志
func (s *AuditService) GetLog(id string) *models.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if idx, ok := s.logIndex[id]; ok && idx < len(s.logs) {
		return &s.logs[idx]
	}

	// 从数据库查找
	if database.GetDB() != nil {
		return s.getLogFromDatabase(id)
	}

	return nil
}

// getLogFromDatabase 从数据库获取单条日志
func (s *AuditService) getLogFromDatabase(id string) *models.AuditLog {
	db := database.GetDB()
	if db == nil {
		return nil
	}

	var log models.AuditLog
	err := db.QueryRow(`
		SELECT id, action, timestamp, user_id, bed_id, patient_id, rule_id, description, details, ip_address, user_agent
		FROM audit_logs WHERE id = ?
	`, id).Scan(&log.ID, &log.Action, &log.Timestamp, &log.UserID, &log.BedID, &log.PatientID, &log.RuleID, &log.Description, &log.Details, &log.IPAddress, &log.UserAgent)
	if err != nil {
		return nil
	}

	return &log
}

// GetAllLogs 获取所有日志
func (s *AuditService) GetAllLogs(limit int) []models.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}

	// 从内存获取最近的日志
	if len(s.logs) > 0 {
		start := len(s.logs) - limit
		if start < 0 {
			start = 0
		}
		return s.logs[start:]
	}

	// 从数据库获取
	if database.GetDB() != nil {
		return s.getLogsFromDatabase("", limit, 0)
	}

	return []models.AuditLog{}
}

// GetLogsByFilter 根据筛选条件获取日志
func (s *AuditService) GetLogsByFilter(filter models.AuditLogFilter) []models.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if database.GetDB() != nil {
		return s.getLogsFromDatabaseWithFilter(filter)
	}

	// 内存筛选
	result := make([]models.AuditLog, 0)
	for _, log := range s.logs {
		if filter.Action != "" && log.Action != filter.Action {
			continue
		}
		if filter.StartTime != nil && log.Timestamp.Before(*filter.StartTime) {
			continue
		}
		if filter.EndTime != nil && log.Timestamp.After(*filter.EndTime) {
			continue
		}
		if filter.BedID != "" && log.BedID != filter.BedID {
			continue
		}
		if filter.PatientID != "" && log.PatientID != filter.PatientID {
			continue
		}
		result = append(result, log)
	}

	// 应用 limit 和 offset
	if filter.Offset > 0 && filter.Offset < len(result) {
		result = result[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}

	return result
}

// getLogsFromDatabase 从数据库获取日志列表
func (s *AuditService) getLogsFromDatabase(action models.AuditAction, limit, offset int) []models.AuditLog {
	db := database.GetDB()
	if db == nil {
		return []models.AuditLog{}
	}

	query := `
		SELECT id, action, timestamp, user_id, bed_id, patient_id, rule_id, description, details, ip_address, user_agent
		FROM audit_logs
	`
	if action != "" {
		query += " WHERE action = ?"
	}
	query += " ORDER BY timestamp DESC LIMIT ? OFFSET ?"

	var rows *sql.Rows
	var err error
	if action != "" {
		rows, err = db.Query(query, action, limit, offset)
	} else {
		rows, err = db.Query(query, limit, offset)
	}
	if err != nil {
		return []models.AuditLog{}
	}
	defer rows.Close()

	logs := make([]models.AuditLog, 0)
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(&log.ID, &log.Action, &log.Timestamp, &log.UserID, &log.BedID, &log.PatientID, &log.RuleID, &log.Description, &log.Details, &log.IPAddress, &log.UserAgent)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	return logs
}

// getLogsFromDatabaseWithFilter 从数据库获取日志（带筛选条件）
func (s *AuditService) getLogsFromDatabaseWithFilter(filter models.AuditLogFilter) []models.AuditLog {
	db := database.GetDB()
	if db == nil {
		return []models.AuditLog{}
	}

	query := `
		SELECT id, action, timestamp, user_id, bed_id, patient_id, rule_id, description, details, ip_address, user_agent
		FROM audit_logs WHERE 1=1
	`
	args := make([]interface{}, 0)

	if filter.Action != "" {
		query += " AND action = ?"
		args = append(args, filter.Action)
	}
	if filter.StartTime != nil {
		query += " AND timestamp >= ?"
		args = append(args, *filter.StartTime)
	}
	if filter.EndTime != nil {
		query += " AND timestamp <= ?"
		args = append(args, *filter.EndTime)
	}
	if filter.BedID != "" {
		query += " AND bed_id = ?"
		args = append(args, filter.BedID)
	}
	if filter.PatientID != "" {
		query += " AND patient_id = ?"
		args = append(args, filter.PatientID)
	}

	query += " ORDER BY timestamp DESC"

	if filter.Limit <= 0 {
		filter.Limit = 100
	}
	query += " LIMIT ? OFFSET ?"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return []models.AuditLog{}
	}
	defer rows.Close()

	logs := make([]models.AuditLog, 0)
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(&log.ID, &log.Action, &log.Timestamp, &log.UserID, &log.BedID, &log.PatientID, &log.RuleID, &log.Description, &log.Details, &log.IPAddress, &log.UserAgent)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	return logs
}

// GetStatistics 获取统计信息
func (s *AuditService) GetStatistics() models.AuditLogStatistics {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := models.AuditLogStatistics{
		ActionCounts: make(map[string]int),
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	lastHourStart := now.Add(-1 * time.Hour)

	// 从数据库获取统计
	if database.GetDB() != nil {
		return s.getStatisticsFromDatabase()
	}

	// 内存统计
	for _, log := range s.logs {
		stats.TotalCount++
		stats.ActionCounts[string(log.Action)]++
		if log.Timestamp.After(todayStart) {
			stats.TodayCount++
		}
		if log.Timestamp.After(lastHourStart) {
			stats.LastHourCount++
		}
	}

	return stats
}

// getStatisticsFromDatabase 从数据库获取统计信息
func (s *AuditService) getStatisticsFromDatabase() models.AuditLogStatistics {
	db := database.GetDB()
	if db == nil {
		return models.AuditLogStatistics{ActionCounts: make(map[string]int)}
	}

	stats := models.AuditLogStatistics{ActionCounts: make(map[string]int)}

	// 总数
	err := db.QueryRow("SELECT COUNT(*) FROM audit_logs").Scan(&stats.TotalCount)
	if err != nil {
		stats.TotalCount = 0
	}

	// 今日数量
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	err = db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE timestamp >= ?", todayStart).Scan(&stats.TodayCount)
	if err != nil {
		stats.TodayCount = 0
	}

	// 最近一小时数量
	lastHourStart := now.Add(-1 * time.Hour)
	err = db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE timestamp >= ?", lastHourStart).Scan(&stats.LastHourCount)
	if err != nil {
		stats.LastHourCount = 0
	}

	// 按操作类型统计
	rows, err := db.Query("SELECT action, COUNT(*) FROM audit_logs GROUP BY action")
	if err != nil {
		return stats
	}
	defer rows.Close()

	for rows.Next() {
		var action string
		var count int
		if err := rows.Scan(&action, &count); err == nil {
			stats.ActionCounts[action] = count
		}
	}

	return stats
}

// ClearLogs 清除所有日志
func (s *AuditService) ClearLogs() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.logs = make([]models.AuditLog, 0)
	s.logIndex = make(map[string]int)

	// 清除数据库
	if database.GetDB() != nil {
		_, err := database.GetDB().Exec("DELETE FROM audit_logs")
		return err
	}

	return nil
}

// GetLogsByBed 获取床位相关日志
func (s *AuditService) GetLogsByBed(bedID string, limit int) []models.AuditLog {
	return s.GetLogsByFilter(models.AuditLogFilter{
		BedID: bedID,
		Limit: limit,
	})
}

// GetLogsByPatient 获取患者相关日志
func (s *AuditService) GetLogsByPatient(patientID string, limit int) []models.AuditLog {
	return s.GetLogsByFilter(models.AuditLogFilter{
		PatientID: patientID,
		Limit: limit,
	})
}

// GetLogsByAction 获取指定操作类型的日志
func (s *AuditService) GetLogsByAction(action models.AuditAction, limit int) []models.AuditLog {
	return s.GetLogsByFilter(models.AuditLogFilter{
		Action: action,
		Limit: limit,
	})
}

// GetRecentLogs 获取最近日志
func (s *AuditService) GetRecentLogs(count int) []models.AuditLog {
	return s.GetAllLogs(count)
}

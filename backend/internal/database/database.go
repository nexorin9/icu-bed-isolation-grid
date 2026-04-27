package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"icu-bed-isolation-grid/internal/models"
)

// Database 数据库管理结构
type Database struct {
	db   *sql.DB
	path string
	mu   sync.RWMutex
}

var (
	instance *Database
	once     sync.Once
)

// InitDatabase 初始化数据库（单例模式）
func InitDatabase(dbPath string) (*Database, error) {
	var initErr error
	once.Do(func() {
		// 确保数据目录存在
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			initErr = fmt.Errorf("创建数据目录失败: %w", err)
			return
		}

		// 打开数据库连接
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			initErr = fmt.Errorf("打开数据库失败: %w", err)
			return
		}

		// 设置连接池参数
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(time.Hour)

		instance = &Database{
			db:   db,
			path: dbPath,
		}

		// 执行迁移
		if err := instance.migrate(); err != nil {
			initErr = fmt.Errorf("数据库迁移失败: %w", err)
			return
		}
	})

	return instance, initErr
}

// GetDatabase 获取数据库实例
func GetDatabase() *Database {
	return instance
}

// GetDB 获取底层数据库连接
func GetDB() *sql.DB {
	if instance == nil {
		return nil
	}
	return instance.db
}

// Close 关闭数据库连接
func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// migrate 执行数据库迁移
func (d *Database) migrate() error {
	// 创建床位表
	_, err := d.db.Exec(`
		CREATE TABLE IF NOT EXISTS beds (
			id TEXT PRIMARY KEY,
			row INTEGER NOT NULL,
			col INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'empty',
			patient_id TEXT DEFAULT '',
			zone TEXT DEFAULT '',
			notes TEXT DEFAULT ''
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 beds 表失败: %w", err)
	}

	// 创建患者表
	_, err = d.db.Exec(`
		CREATE TABLE IF NOT EXISTS patients (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			gender TEXT DEFAULT 'M',
			age INTEGER DEFAULT 0,
			infection_status TEXT NOT NULL DEFAULT 'none',
			infection_types TEXT DEFAULT '[]',
			immune_status TEXT NOT NULL DEFAULT 'normal',
			current_bed_id TEXT DEFAULT '',
			admission_time TEXT DEFAULT '',
			isolation_level INTEGER DEFAULT 1,
			notes TEXT DEFAULT ''
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 patients 表失败: %w", err)
	}

	// 创建规则表
	_, err = d.db.Exec(`
		CREATE TABLE IF NOT EXISTS rules (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			type TEXT NOT NULL,
			condition TEXT NOT NULL,
			target TEXT NOT NULL,
			priority INTEGER DEFAULT 5,
			enabled INTEGER DEFAULT 1,
			created_at TEXT DEFAULT '',
			updated_at TEXT DEFAULT ''
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 rules 表失败: %w", err)
	}

	// 创建冲突记录表
	_, err = d.db.Exec(`
		CREATE TABLE IF NOT EXISTS conflicts (
			id TEXT PRIMARY KEY,
			rule_id TEXT NOT NULL,
			rule_name TEXT NOT NULL,
			type TEXT NOT NULL,
			severity TEXT NOT NULL,
			source_bed_id TEXT NOT NULL,
			target_bed_id TEXT DEFAULT '',
			source_patient_id TEXT DEFAULT '',
			target_patient_id TEXT DEFAULT '',
			description TEXT NOT NULL,
			suggestion TEXT DEFAULT '',
			distance INTEGER DEFAULT 0,
			detected_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 conflicts 表失败: %w", err)
	}

	// 创建审计日志表
	_, err = d.db.Exec(`
		CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			action TEXT NOT NULL,
			timestamp TEXT NOT NULL,
			user_id TEXT DEFAULT '',
			bed_id TEXT DEFAULT '',
			patient_id TEXT DEFAULT '',
			rule_id TEXT DEFAULT '',
			description TEXT NOT NULL,
			details TEXT DEFAULT '',
			ip_address TEXT DEFAULT '',
			user_agent TEXT DEFAULT ''
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 audit_logs 表失败: %w", err)
	}

	// 创建索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_beds_status ON beds(status)",
		"CREATE INDEX IF NOT EXISTS idx_beds_patient_id ON beds(patient_id)",
		"CREATE INDEX IF NOT EXISTS idx_patients_infection_status ON patients(infection_status)",
		"CREATE INDEX IF NOT EXISTS idx_patients_immune_status ON patients(immune_status)",
		"CREATE INDEX IF NOT EXISTS idx_patients_current_bed_id ON patients(current_bed_id)",
		"CREATE INDEX IF NOT EXISTS idx_rules_enabled ON rules(enabled)",
		"CREATE INDEX IF NOT EXISTS idx_rules_type ON rules(type)",
		"CREATE INDEX IF NOT EXISTS idx_conflicts_severity ON conflicts(severity)",
		"CREATE INDEX IF NOT EXISTS idx_conflicts_source_bed ON conflicts(source_bed_id)",
		"CREATE INDEX IF NOT EXISTS idx_conflicts_target_bed ON conflicts(target_bed_id)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_bed_id ON audit_logs(bed_id)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_patient_id ON audit_logs(patient_id)",
	}

	for _, idx := range indexes {
		if _, err := d.db.Exec(idx); err != nil {
			return fmt.Errorf("创建索引失败: %w", err)
		}
	}

	return nil
}

// ========== 床位 CRUD ==========

// SaveBed 保存床位
func (d *Database) SaveBed(bed *models.Bed) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`
		INSERT OR REPLACE INTO beds (id, row, col, status, patient_id, zone, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, bed.ID, bed.Row, bed.Col, bed.Status, bed.PatientID, bed.Zone, bed.Notes)

	return err
}

// GetBed 获取床位
func (d *Database) GetBed(id string) (*models.Bed, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	bed := &models.Bed{}
	err := d.db.QueryRow(`
		SELECT id, row, col, status, patient_id, zone, notes
		FROM beds WHERE id = ?
	`, id).Scan(&bed.ID, &bed.Row, &bed.Col, &bed.Status, &bed.PatientID, &bed.Zone, &bed.Notes)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return bed, nil
}

// GetAllBeds 获取所有床位
func (d *Database) GetAllBeds() ([]*models.Bed, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`SELECT id, row, col, status, patient_id, zone, notes FROM beds`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var beds []*models.Bed
	for rows.Next() {
		bed := &models.Bed{}
		if err := rows.Scan(&bed.ID, &bed.Row, &bed.Col, &bed.Status, &bed.PatientID, &bed.Zone, &bed.Notes); err != nil {
			return nil, err
		}
		beds = append(beds, bed)
	}

	return beds, nil
}

// DeleteBed 删除床位
func (d *Database) DeleteBed(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM beds WHERE id = ?`, id)
	return err
}

// ClearBeds 清空所有床位
func (d *Database) ClearBeds() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM beds`)
	return err
}

// SaveBedsBatch 批量保存床位
func (d *Database) SaveBedsBatch(beds []*models.Bed) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO beds (id, row, col, status, patient_id, zone, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, bed := range beds {
		_, err := stmt.Exec(bed.ID, bed.Row, bed.Col, bed.Status, bed.PatientID, bed.Zone, bed.Notes)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ========== 患者 CRUD ==========

// SavePatient 保存患者
func (d *Database) SavePatient(patient *models.Patient) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 将感染类型数组转换为 JSON 字符串
	infectionTypesJSON := "["
	for i, t := range patient.InfectionTypes {
		if i > 0 {
			infectionTypesJSON += ","
		}
		infectionTypesJSON += `"` + string(t) + `"`
	}
	infectionTypesJSON += "]"

	_, err := d.db.Exec(`
		INSERT OR REPLACE INTO patients (id, name, gender, age, infection_status, infection_types, immune_status, current_bed_id, admission_time, isolation_level, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, patient.ID, patient.Name, patient.Gender, patient.Age, patient.InfectionStatus, infectionTypesJSON, patient.ImmuneStatus, patient.CurrentBedID, patient.AdmissionTime, patient.IsolationLevel, patient.Notes)

	return err
}

// GetPatient 获取患者
func (d *Database) GetPatient(id string) (*models.Patient, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var infectionTypesJSON string
	patient := &models.Patient{}
	err := d.db.QueryRow(`
		SELECT id, name, gender, age, infection_status, infection_types, immune_status, current_bed_id, admission_time, isolation_level, notes
		FROM patients WHERE id = ?
	`, id).Scan(&patient.ID, &patient.Name, &patient.Gender, &patient.Age, &patient.InfectionStatus, &infectionTypesJSON, &patient.ImmuneStatus, &patient.CurrentBedID, &patient.AdmissionTime, &patient.IsolationLevel, &patient.Notes)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 解析感染类型 JSON
	patient.InfectionTypes = parseInfectionTypesJSON(infectionTypesJSON)

	return patient, nil
}

// GetAllPatients 获取所有患者
func (d *Database) GetAllPatients() ([]*models.Patient, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, name, gender, age, infection_status, infection_types, immune_status, current_bed_id, admission_time, isolation_level, notes
		FROM patients
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []*models.Patient
	for rows.Next() {
		var infectionTypesJSON string
		patient := &models.Patient{}
		if err := rows.Scan(&patient.ID, &patient.Name, &patient.Gender, &patient.Age, &patient.InfectionStatus, &infectionTypesJSON, &patient.ImmuneStatus, &patient.CurrentBedID, &patient.AdmissionTime, &patient.IsolationLevel, &patient.Notes); err != nil {
			return nil, err
		}
		patient.InfectionTypes = parseInfectionTypesJSON(infectionTypesJSON)
		patients = append(patients, patient)
	}

	return patients, nil
}

// DeletePatient 删除患者
func (d *Database) DeletePatient(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM patients WHERE id = ?`, id)
	return err
}

// ========== 规则 CRUD ==========

// SaveRule 保存规则
func (d *Database) SaveRule(rule *models.Rule) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	conditionJSON := ruleConditionToJSON(rule.Condition)
	targetJSON := ruleTargetToJSON(rule.Target)

	_, err := d.db.Exec(`
		INSERT OR REPLACE INTO rules (id, name, description, type, condition, target, priority, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, rule.ID, rule.Name, rule.Description, rule.Type, conditionJSON, targetJSON, rule.Priority, rule.Enabled, rule.CreatedAt, rule.UpdatedAt)

	return err
}

// GetRule 获取规则
func (d *Database) GetRule(id string) (*models.Rule, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var conditionJSON, targetJSON string
	var enabled int
	rule := &models.Rule{}
	err := d.db.QueryRow(`
		SELECT id, name, description, type, condition, target, priority, enabled, created_at, updated_at
		FROM rules WHERE id = ?
	`, id).Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Type, &conditionJSON, &targetJSON, &rule.Priority, &enabled, &rule.CreatedAt, &rule.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rule.Enabled = enabled == 1
	rule.Condition = parseRuleConditionJSON(conditionJSON)
	rule.Target = parseRuleTargetJSON(targetJSON)

	return rule, nil
}

// GetAllRules 获取所有规则
func (d *Database) GetAllRules() ([]*models.Rule, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, name, description, type, condition, target, priority, enabled, created_at, updated_at
		FROM rules ORDER BY priority DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []*models.Rule
	for rows.Next() {
		var conditionJSON, targetJSON string
		var enabled int
		rule := &models.Rule{}
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Type, &conditionJSON, &targetJSON, &rule.Priority, &enabled, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
			return nil, err
		}
		rule.Enabled = enabled == 1
		rule.Condition = parseRuleConditionJSON(conditionJSON)
		rule.Target = parseRuleTargetJSON(targetJSON)
		rules = append(rules, rule)
	}

	return rules, nil
}

// DeleteRule 删除规则
func (d *Database) DeleteRule(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM rules WHERE id = ?`, id)
	return err
}

// ========== 冲突 CRUD ==========

// SaveConflict 保存冲突
func (d *Database) SaveConflict(conflict *models.Conflict) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`
		INSERT OR REPLACE INTO conflicts (id, rule_id, rule_name, type, severity, source_bed_id, target_bed_id, source_patient_id, target_patient_id, description, suggestion, distance, detected_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, conflict.ID, conflict.RuleID, conflict.RuleName, conflict.Type, conflict.Severity, conflict.SourceBedID, conflict.TargetBedID, conflict.SourcePatientID, conflict.TargetPatientID, conflict.Description, conflict.Suggestion, conflict.Distance, conflict.DetectedAt)

	return err
}

// GetAllConflicts 获取所有冲突
func (d *Database) GetAllConflicts() ([]*models.Conflict, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, rule_id, rule_name, type, severity, source_bed_id, target_bed_id, source_patient_id, target_patient_id, description, suggestion, distance, detected_at
		FROM conflicts ORDER BY detected_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conflicts []*models.Conflict
	for rows.Next() {
		conflict := &models.Conflict{}
		if err := rows.Scan(&conflict.ID, &conflict.RuleID, &conflict.RuleName, &conflict.Type, &conflict.Severity, &conflict.SourceBedID, &conflict.TargetBedID, &conflict.SourcePatientID, &conflict.TargetPatientID, &conflict.Description, &conflict.Suggestion, &conflict.Distance, &conflict.DetectedAt); err != nil {
			return nil, err
		}
		conflicts = append(conflicts, conflict)
	}

	return conflicts, nil
}

// GetConflictsByBed 获取指定床位的冲突
func (d *Database) GetConflictsByBed(bedID string) ([]*models.Conflict, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, rule_id, rule_name, type, severity, source_bed_id, target_bed_id, source_patient_id, target_patient_id, description, suggestion, distance, detected_at
		FROM conflicts WHERE source_bed_id = ? OR target_bed_id = ?
		ORDER BY detected_at DESC
	`, bedID, bedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conflicts []*models.Conflict
	for rows.Next() {
		conflict := &models.Conflict{}
		if err := rows.Scan(&conflict.ID, &conflict.RuleID, &conflict.RuleName, &conflict.Type, &conflict.Severity, &conflict.SourceBedID, &conflict.TargetBedID, &conflict.SourcePatientID, &conflict.TargetPatientID, &conflict.Description, &conflict.Suggestion, &conflict.Distance, &conflict.DetectedAt); err != nil {
			return nil, err
		}
		conflicts = append(conflicts, conflict)
	}

	return conflicts, nil
}

// ClearConflicts 清空所有冲突
func (d *Database) ClearConflicts() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM conflicts`)
	return err
}

// DeleteConflictsByBed 删除指定床位的冲突
func (d *Database) DeleteConflictsByBed(bedID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM conflicts WHERE source_bed_id = ? OR target_bed_id = ?`, bedID, bedID)
	return err
}

// ========== 辅助函数 ==========

// parseInfectionTypesJSON 解析感染类型 JSON
func parseInfectionTypesJSON(json string) []models.InfectionType {
	// 简单解析，格式为 ["MRSA","VRE"]
	var types []models.InfectionType
	if json == "" || json == "[]" {
		return types
	}

	// 移除方括号和引号
	json = trimChars(json, "[]\"")

	for _, s := range splitByComma(json) {
		s = trimChars(s, " \"")
		if s != "" {
			types = append(types, models.InfectionType(s))
		}
	}

	return types
}

// parseRuleConditionJSON 解析规则条件 JSON
func parseRuleConditionJSON(json string) models.RuleCondition {
	cond := models.RuleCondition{}
	if json == "" || json == "{}" {
		return cond
	}

	// 简单解析
	cond.InfectionType = models.InfectionType(extractStringValue(json, "infectionType"))
	cond.ImmuneStatus = models.ImmuneStatus(extractStringValue(json, "immuneStatus"))
	cond.InfectionStatus = models.InfectionStatus(extractStringValue(json, "infectionStatus"))
	cond.MinDistance = extractIntValue(json, "minDistance")
	cond.ExcludeZone = extractStringValue(json, "excludeZone")
	cond.RequireZone = extractStringValue(json, "requireZone")

	return cond
}

// parseRuleTargetJSON 解析规则目标 JSON
func parseRuleTargetJSON(json string) models.RuleTarget {
	target := models.RuleTarget{}
	if json == "" || json == "{}" {
		return target
	}

	target.ImmuneStatus = models.ImmuneStatus(extractStringValue(json, "immuneStatus"))
	target.InfectionStatus = models.InfectionStatus(extractStringValue(json, "infectionStatus"))
	target.InfectionType = models.InfectionType(extractStringValue(json, "infectionType"))

	return target
}

// ruleConditionToJSON 规则条件转 JSON
func ruleConditionToJSON(cond models.RuleCondition) string {
	return fmt.Sprintf(`{"infectionType":"%s","immuneStatus":"%s","infectionStatus":"%s","minDistance":%d,"excludeZone":"%s","requireZone":"%s"}`,
		cond.InfectionType, cond.ImmuneStatus, cond.InfectionStatus, cond.MinDistance, cond.ExcludeZone, cond.RequireZone)
}

// ruleTargetToJSON 规则目标转 JSON
func ruleTargetToJSON(target models.RuleTarget) string {
	return fmt.Sprintf(`{"immuneStatus":"%s","infectionStatus":"%s","infectionType":"%s"}`,
		target.ImmuneStatus, target.InfectionStatus, target.InfectionType)
}

// 辅助函数
func trimChars(s, chars string) string {
	for len(s) > 0 && containsChar(chars, s[0]) {
		s = s[1:]
	}
	for len(s) > 0 && containsChar(chars, s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return s
}

func containsChar(chars string, c byte) bool {
	for i := 0; i < len(chars); i++ {
		if chars[i] == c {
			return true
		}
	}
	return false
}

func splitByComma(s string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}

func extractStringValue(json, key string) string {
	search := `"` + key + `":"`
	start := indexOf(json, search)
	if start == -1 {
		return ""
	}
	start += len(search)
	end := indexOf(json[start:], `"`)
	if end == -1 {
		return ""
	}
	return json[start : start+end]
}

func extractIntValue(json, key string) int {
	search := `"` + key + `":`
	start := indexOf(json, search)
	if start == -1 {
		return 0
	}
	start += len(search)
	end := start
	for end < len(json) && json[end] >= '0' && json[end] <= '9' {
		end++
	}
	if end == start {
		return 0
	}
	var result int
	for i := start; i < end; i++ {
		result = result*10 + int(json[i]-'0')
	}
	return result
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

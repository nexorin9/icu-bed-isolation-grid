package services

import (
	"fmt"
	"sync"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// PatientService 患者服务
type PatientService struct {
	patients map[string]*models.Patient
	mu       sync.RWMutex
}

// NewPatientService 创建患者服务
func NewPatientService() *PatientService {
	return &PatientService{
		patients: make(map[string]*models.Patient),
	}
}

// CreatePatient 创建患者
func (s *PatientService) CreatePatient(patient *models.Patient) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 验证患者信息
	if err := s.validatePatient(patient); err != nil {
		return err
	}

	// 检查 ID 是否已存在
	if _, exists := s.patients[patient.ID]; exists {
		return fmt.Errorf("患者 ID 已存在: %s", patient.ID)
	}

	// 设置默认值
	if patient.InfectionStatus == "" {
		patient.InfectionStatus = models.InfectionNone
	}
	if patient.ImmuneStatus == "" {
		patient.ImmuneStatus = models.ImmuneNormal
	}
	if patient.InfectionTypes == nil {
		patient.InfectionTypes = make([]models.InfectionType, 0)
	}
	if patient.AdmissionTime == "" {
		patient.AdmissionTime = time.Now().Format(time.RFC3339)
	}

	// 保存患者
	s.patients[patient.ID] = patient

	return nil
}

// GetPatient 获取单个患者
func (s *PatientService) GetPatient(id string) (*models.Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patient, exists := s.patients[id]
	if !exists {
		return nil, fmt.Errorf("患者不存在: %s", id)
	}

	// 返回指针
	return patient, nil
}

// GetAllPatients 获取所有患者
func (s *PatientService) GetAllPatients() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0, len(s.patients))
	for _, patient := range s.patients {
		patientCopy := *patient
		patients = append(patients, &patientCopy)
	}

	return patients
}

// GetPatientSummaries 获取所有患者摘要
func (s *PatientService) GetPatientSummaries() []models.PatientSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summaries := make([]models.PatientSummary, 0, len(s.patients))
	for _, patient := range s.patients {
		summaries = append(summaries, patient.GetSummary())
	}

	return summaries
}

// UpdatePatient 更新患者信息
func (s *PatientService) UpdatePatient(id string, updates map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[id]
	if !exists {
		return fmt.Errorf("患者不存在: %s", id)
	}

	// 应用更新
	for key, value := range updates {
		switch key {
		case "name":
			if v, ok := value.(string); ok {
				patient.Name = v
			}
		case "gender":
			if v, ok := value.(string); ok {
				patient.Gender = v
			}
		case "age":
			switch v := value.(type) {
			case int:
				patient.Age = v
			case float64:
				patient.Age = int(v)
			}
		case "infectionStatus":
			switch v := value.(type) {
			case models.InfectionStatus:
				patient.InfectionStatus = v
			case string:
				patient.InfectionStatus = models.InfectionStatus(v)
			}
		case "immuneStatus":
			switch v := value.(type) {
			case models.ImmuneStatus:
				patient.ImmuneStatus = v
			case string:
				patient.ImmuneStatus = models.ImmuneStatus(v)
			}
		case "isolationLevel":
			switch v := value.(type) {
			case int:
				patient.IsolationLevel = v
			case float64:
				patient.IsolationLevel = int(v)
			}
		case "notes":
			if v, ok := value.(string); ok {
				patient.Notes = v
			}
		case "currentBedId":
			if v, ok := value.(string); ok {
				patient.CurrentBedID = v
			}
		case "infectionTypes":
			switch v := value.(type) {
			case []models.InfectionType:
				patient.InfectionTypes = v
			case []interface{}:
				types := make([]models.InfectionType, 0, len(v))
				for _, item := range v {
					if str, ok := item.(string); ok {
						types = append(types, models.InfectionType(str))
					}
				}
				patient.InfectionTypes = types
			}
		}
	}

	return nil
}

// UpdateInfectionStatus 更新患者感染状态
func (s *PatientService) UpdateInfectionStatus(patientID string, status models.InfectionStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 验证感染状态
	validStatuses := map[models.InfectionStatus]bool{
		models.InfectionNone:      true,
		models.InfectionSuspected: true,
		models.InfectionConfirmed: true,
		models.InfectionColonized: true,
		models.InfectionCleared:   true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("无效的感染状态: %s", status)
	}

	patient.InfectionStatus = status

	return nil
}

// UpdateImmuneStatus 更新患者免疫状态
func (s *PatientService) UpdateImmuneStatus(patientID string, status models.ImmuneStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 验证免疫状态
	validStatuses := map[models.ImmuneStatus]bool{
		models.ImmuneNormal:      true,
		models.ImmuneSuppressed:  true,
		models.ImmuneCompromised: true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("无效的免疫状态: %s", status)
	}

	patient.ImmuneStatus = status

	return nil
}

// AddInfectionType 添加感染类型
func (s *PatientService) AddInfectionType(patientID string, infectionType models.InfectionType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 检查是否已存在该感染类型
	for _, t := range patient.InfectionTypes {
		if t == infectionType {
			return nil // 已存在，无需重复添加
		}
	}

	patient.InfectionTypes = append(patient.InfectionTypes, infectionType)

	return nil
}

// RemoveInfectionType 移除感染类型
func (s *PatientService) RemoveInfectionType(patientID string, infectionType models.InfectionType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 查找并移除感染类型
	for i, t := range patient.InfectionTypes {
		if t == infectionType {
			patient.InfectionTypes = append(patient.InfectionTypes[:i], patient.InfectionTypes[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("患者没有该感染类型: %s", infectionType)
}

// SetIsolationLevel 设置隔离级别
func (s *PatientService) SetIsolationLevel(patientID string, level int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 验证隔离级别（1-3）
	if level < 1 || level > 3 {
		return fmt.Errorf("隔离级别必须在 1-3 之间，当前: %d", level)
	}

	patient.IsolationLevel = level

	return nil
}

// DeletePatient 删除患者
func (s *PatientService) DeletePatient(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.patients[id]; !exists {
		return fmt.Errorf("患者不存在: %s", id)
	}

	delete(s.patients, id)

	return nil
}

// GetPatientsByInfectionStatus 按感染状态获取患者
func (s *PatientService) GetPatientsByInfectionStatus(status models.InfectionStatus) []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		if patient.InfectionStatus == status {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// GetPatientsByImmuneStatus 按免疫状态获取患者
func (s *PatientService) GetPatientsByImmuneStatus(status models.ImmuneStatus) []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		if patient.ImmuneStatus == status {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// GetInfectedPatients 获取所有感染患者
func (s *PatientService) GetInfectedPatients() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		if patient.HasInfection() {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// GetImmuneSuppressedPatients 获取所有免疫抑制患者
func (s *PatientService) GetImmuneSuppressedPatients() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		if patient.IsImmuneSuppressed() {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// GetPatientsByInfectionType 按感染类型获取患者
func (s *PatientService) GetPatientsByInfectionType(infectionType models.InfectionType) []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		if patient.HasInfectionType(infectionType) {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// GetPatientCount 获取患者总数
func (s *PatientService) GetPatientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.patients)
}

// GetStatistics 获取患者统计信息
func (s *PatientService) GetStatistics() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]interface{}{
		"total": len(s.patients),
	}

	// 按感染状态统计
	infectionStats := make(map[models.InfectionStatus]int)
	for _, patient := range s.patients {
		infectionStats[patient.InfectionStatus]++
	}
	stats["infectionStatus"] = infectionStats

	// 按免疫状态统计
	immuneStats := make(map[models.ImmuneStatus]int)
	for _, patient := range s.patients {
		immuneStats[patient.ImmuneStatus]++
	}
	stats["immuneStatus"] = immuneStats

	// 按隔离级别统计
	isolationStats := make(map[int]int)
	for _, patient := range s.patients {
		isolationStats[patient.IsolationLevel]++
	}
	stats["isolationLevel"] = isolationStats

	// 感染患者数
	infectedCount := 0
	for _, patient := range s.patients {
		if patient.HasInfection() {
			infectedCount++
		}
	}
	stats["infectedCount"] = infectedCount

	// 免疫抑制患者数
	immuneSuppressedCount := 0
	for _, patient := range s.patients {
		if patient.IsImmuneSuppressed() {
			immuneSuppressedCount++
		}
	}
	stats["immuneSuppressedCount"] = immuneSuppressedCount

	return stats
}

// SearchPatients 搜索患者
func (s *PatientService) SearchPatients(query string) []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if query == "" {
		return s.GetAllPatients()
	}

	patients := make([]*models.Patient, 0)
	for _, patient := range s.patients {
		// 简单的字符串匹配（可扩展为更复杂的搜索）
		if containsIgnoreCase(patient.ID, query) ||
			containsIgnoreCase(patient.Name, query) ||
			containsIgnoreCase(string(patient.InfectionStatus), query) ||
			containsIgnoreCase(string(patient.ImmuneStatus), query) {
			patientCopy := *patient
			patients = append(patients, &patientCopy)
		}
	}

	return patients
}

// validatePatient 验证患者信息
func (s *PatientService) validatePatient(patient *models.Patient) error {
	if patient == nil {
		return fmt.Errorf("患者不能为空")
	}

	if patient.ID == "" {
		return fmt.Errorf("患者 ID 不能为空")
	}

	if patient.Name == "" {
		return fmt.Errorf("患者姓名不能为空")
	}

	// 验证性别
	if patient.Gender != "" && patient.Gender != "M" && patient.Gender != "F" {
		return fmt.Errorf("无效的性别: %s", patient.Gender)
	}

	// 验证年龄
	if patient.Age < 0 || patient.Age > 150 {
		return fmt.Errorf("无效的年龄: %d", patient.Age)
	}

	// 验证隔离级别
	if patient.IsolationLevel < 0 || patient.IsolationLevel > 3 {
		return fmt.Errorf("隔离级别必须在 0-3 之间，当前: %d", patient.IsolationLevel)
	}

	return nil
}

// containsIgnoreCase 忽略大小写的字符串包含检查
func containsIgnoreCase(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(s) < len(substr) {
		return false
	}

	// 简单实现（实际项目中可使用 strings.Contains 和 strings.ToLower）
	sLower := toLower(s)
	substrLower := toLower(substr)

	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		if sLower[i:i+len(substrLower)] == substrLower {
			return true
		}
	}
	return false
}

// toLower 简单的小写转换
func toLower(s string) string {
	result := make([]byte, len(s))
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			result[i] = byte(c + 32)
		} else {
			result[i] = byte(c)
		}
	}
	return string(result)
}

// ========== NoLock 方法（供备份服务使用） ==========

// GetAllPatientsNoLock 获取所有患者（不加锁版本）
func (s *PatientService) GetAllPatientsNoLock() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0, len(s.patients))
	for _, patient := range s.patients {
		patientCopy := *patient
		patients = append(patients, &patientCopy)
	}

	return patients
}

// AddPatientNoLock 添加患者（不加锁版本）
func (s *PatientService) AddPatientNoLock(patient *models.Patient) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.patients[patient.ID] = patient
}

// ClearAllPatientsNoLock 清空所有患者（不加锁版本）
func (s *PatientService) ClearAllPatientsNoLock() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.patients = make(map[string]*models.Patient)
}

package services

import (
	"fmt"
	"sync"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// BedService 床位服务
type BedService struct {
	grid           *models.Grid
	patients       map[string]*models.Patient // patientID -> Patient (本地缓存)
	patientService *PatientService            // 患者服务引用
	mu             sync.RWMutex
}

// NewBedService 创建床位服务
func NewBedService() *BedService {
	return &BedService{
		patients: make(map[string]*models.Patient),
	}
}

// SetPatientService 设置患者服务引用
func (s *BedService) SetPatientService(ps *PatientService) {
	s.patientService = ps
}

// getPatient 从患者服务或本地缓存获取患者
func (s *BedService) getPatient(patientID string) (*models.Patient, bool) {
	// 首先尝试从患者服务获取
	if s.patientService != nil {
		patient, err := s.patientService.GetPatient(patientID)
		if err == nil && patient != nil {
			return patient, true
		}
	}
	// 从本地缓存获取
	patient, exists := s.patients[patientID]
	return patient, exists
}

// getPatientNoLock 从患者服务或本地缓存获取患者（不加锁版本）
func (s *BedService) getPatientNoLock(patientID string) (*models.Patient, bool) {
	// 首先尝试从患者服务获取
	if s.patientService != nil {
		patient, err := s.patientService.GetPatient(patientID)
		if err == nil && patient != nil {
			return patient, true
		}
	}
	// 从本地缓存获取
	patient, exists := s.patients[patientID]
	return patient, exists
}

// InitGrid 初始化床位网格
func (s *BedService) InitGrid(rows, cols int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if rows <= 0 || cols <= 0 {
		return fmt.Errorf("网格行列数必须大于 0，当前: rows=%d, cols=%d", rows, cols)
	}

	if rows > 26 {
		return fmt.Errorf("网格行数不能超过 26（A-Z 区），当前: %d", rows)
	}

	if cols > 99 {
		return fmt.Errorf("网格列数不能超过 99，当前: %d", cols)
	}

	// 创建新网格
	s.grid = models.NewGrid(rows, cols)
	s.grid.CreatedAt = time.Now().Format(time.RFC3339)
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	// 清空患者映射
	s.patients = make(map[string]*models.Patient)

	return nil
}

// InitGridWithConfig 使用配置初始化网格
func (s *BedService) InitGridWithConfig(rows, cols int, zoneLabels []string) error {
	if err := s.InitGrid(rows, cols); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 设置区域标签
	if len(zoneLabels) > 0 {
		s.grid.ZoneLabels = zoneLabels
		// 更新床位的区域标签
		for i := 0; i < rows && i < len(zoneLabels); i++ {
			for j := 0; j < cols; j++ {
				s.grid.Beds[i][j].Zone = zoneLabels[i]
			}
		}
	}

	return nil
}

// GetGrid 获取当前网格
func (s *BedService) GetGrid() *models.Grid {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil
	}

	// 返回网格副本
	gridCopy := *s.grid
	return &gridCopy
}

// GetGridState 获取网格状态（用于 API 响应）
func (s *BedService) GetGridState() *models.GridState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil
	}

	return &models.GridState{
		Rows:      s.grid.Rows,
		Cols:      s.grid.Cols,
		Beds:      s.grid.GetAllBeds(),
		UpdatedAt: s.grid.UpdatedAt,
	}
}

// GetBed 获取单个床位
func (s *BedService) GetBed(id string) (*models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(id)
	if bed == nil {
		return nil, fmt.Errorf("床位不存在: %s", id)
	}

	// 返回床位副本
	bedCopy := *bed
	return &bedCopy, nil
}

// GetBedByPosition 根据位置获取床位
func (s *BedService) GetBedByPosition(row, col int) (*models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBed(row, col)
	if bed == nil {
		return nil, fmt.Errorf("床位位置无效: row=%d, col=%d", row, col)
	}

	bedCopy := *bed
	return &bedCopy, nil
}

// GetAllBeds 获取所有床位
func (s *BedService) GetAllBeds() ([]models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	return s.grid.GetAllBeds(), nil
}

// GetOccupiedBeds 获取所有已占用床位
func (s *BedService) GetOccupiedBeds() ([]models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	return s.grid.GetOccupiedBeds(), nil
}

// GetEmptyBeds 获取所有空床位
func (s *BedService) GetEmptyBeds() ([]models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	beds := make([]models.Bed, 0)
	for _, bed := range s.grid.GetAllBeds() {
		if bed.Status == models.BedStatusEmpty {
			beds = append(beds, bed)
		}
	}

	return beds, nil
}

// GetBedsByStatus 按状态获取床位
func (s *BedService) GetBedsByStatus(status models.BedStatus) ([]models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	beds := make([]models.Bed, 0)
	for _, bed := range s.grid.GetAllBeds() {
		if bed.Status == status {
			beds = append(beds, bed)
		}
	}

	return beds, nil
}

// GetBedsInRadius 获取指定床位周围一定半径内的所有床位
func (s *BedService) GetBedsInRadius(bedID string, radius int) ([]models.Bed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return nil, fmt.Errorf("床位不存在: %s", bedID)
	}

	return s.grid.GetBedsInRadius(bed.Row, bed.Col, radius), nil
}

// AssignPatient 分配患者到床位
func (s *BedService) AssignPatient(bedID string, patient *models.Patient) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return fmt.Errorf("床位不存在: %s", bedID)
	}

	// 检查床位是否可以分配
	if !bed.CanAssign() {
		return fmt.Errorf("床位 %s 当前状态为 %s，无法分配患者", bedID, bed.Status)
	}

	// 检查患者是否已分配到其他床位
	if patient.CurrentBedID != "" && patient.CurrentBedID != bedID {
		oldBed := s.grid.GetBedByID(patient.CurrentBedID)
		if oldBed != nil && oldBed.PatientID == patient.ID {
			return fmt.Errorf("患者 %s 已分配到床位 %s，请先移除", patient.ID, patient.CurrentBedID)
		}
	}

	// 更新床位状态
	bed.Status = models.BedStatusOccupied
	bed.PatientID = patient.ID

	// 更新患者信息
	patient.CurrentBedID = bedID
	if patient.AdmissionTime == "" {
		patient.AdmissionTime = time.Now().Format(time.RFC3339)
	}

	// 保存患者信息
	s.patients[patient.ID] = patient

	// 更新网格时间
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// AssignPatientByID 根据患者 ID 分配到床位（患者需已存在）
func (s *BedService) AssignPatientByID(bedID, patientID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return fmt.Errorf("网格未初始化")
	}

	patient, exists := s.getPatientNoLock(patientID)
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return fmt.Errorf("床位不存在: %s", bedID)
	}

	if !bed.CanAssign() {
		return fmt.Errorf("床位 %s 当前状态为 %s，无法分配患者", bedID, bed.Status)
	}

	// 如果患者已在其他床位，先移除
	if patient.CurrentBedID != "" && patient.CurrentBedID != bedID {
		oldBed := s.grid.GetBedByID(patient.CurrentBedID)
		if oldBed != nil && oldBed.PatientID == patientID {
			oldBed.Status = models.BedStatusEmpty
			oldBed.PatientID = ""
		}
	}

	// 更新床位状态
	bed.Status = models.BedStatusOccupied
	bed.PatientID = patientID

	// 更新患者信息
	patient.CurrentBedID = bedID
	if patient.AdmissionTime == "" {
		patient.AdmissionTime = time.Now().Format(time.RFC3339)
	}

	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// RemovePatient 移除床位上的患者
func (s *BedService) RemovePatient(bedID string) (*models.Patient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return nil, fmt.Errorf("床位不存在: %s", bedID)
	}

	if bed.Status != models.BedStatusOccupied || bed.PatientID == "" {
		return nil, fmt.Errorf("床位 %s 当前没有患者", bedID)
	}

	// 获取患者信息
	patient, exists := s.patients[bed.PatientID]
	if !exists {
		// 患者信息不存在，仅清除床位
		bed.Status = models.BedStatusEmpty
		bed.PatientID = ""
		s.grid.UpdatedAt = time.Now().Format(time.RFC3339)
		return nil, fmt.Errorf("床位 %s 的患者信息不存在", bedID)
	}

	// 保存患者副本用于返回
	patientCopy := *patient

	// 更新床位状态
	bed.Status = models.BedStatusEmpty
	bed.PatientID = ""

	// 更新患者信息
	patient.CurrentBedID = ""

	// 更新网格时间
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return &patientCopy, nil
}

// UpdateBedStatus 更新床位状态
func (s *BedService) UpdateBedStatus(bedID string, status models.BedStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return fmt.Errorf("床位不存在: %s", bedID)
	}

	// 如果床位有患者，不允许改为空床或预留状态
	if bed.Status == models.BedStatusOccupied && bed.PatientID != "" {
		if status == models.BedStatusEmpty || status == models.BedStatusReserved {
			return fmt.Errorf("床位 %s 有患者，请先移除患者再更改状态", bedID)
		}
	}

	bed.Status = status
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// UpdateBedNotes 更新床位备注
func (s *BedService) UpdateBedNotes(bedID, notes string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return fmt.Errorf("床位不存在: %s", bedID)
	}

	bed.Notes = notes
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// GetPatient 获取患者信息
func (s *BedService) GetPatient(patientID string) (*models.Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return nil, fmt.Errorf("患者不存在: %s", patientID)
	}

	patientCopy := *patient
	return &patientCopy, nil
}

// GetPatientByBed 根据床位获取患者
func (s *BedService) GetPatientByBed(bedID string) (*models.Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil, fmt.Errorf("网格未初始化")
	}

	bed := s.grid.GetBedByID(bedID)
	if bed == nil {
		return nil, fmt.Errorf("床位不存在: %s", bedID)
	}

	if bed.PatientID == "" {
		return nil, nil // 床位无患者
	}

	patient, exists := s.patients[bed.PatientID]
	if !exists {
		return nil, nil
	}

	patientCopy := *patient
	return &patientCopy, nil
}

// GetAllPatients 获取所有患者
func (s *BedService) GetAllPatients() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	patients := make([]*models.Patient, 0, len(s.patients))
	for _, patient := range s.patients {
		patientCopy := *patient
		patients = append(patients, &patientCopy)
	}

	return patients
}

// AddPatient 添加患者（不分配床位）
func (s *BedService) AddPatient(patient *models.Patient) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if patient.ID == "" {
		return fmt.Errorf("患者 ID 不能为空")
	}

	if _, exists := s.patients[patient.ID]; exists {
		return fmt.Errorf("患者 ID 已存在: %s", patient.ID)
	}

	s.patients[patient.ID] = patient
	return nil
}

// UpdatePatient 更新患者信息
func (s *BedService) UpdatePatient(patientID string, updates map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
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
			if v, ok := value.(int); ok {
				patient.Age = v
			}
		case "infectionStatus":
			if v, ok := value.(models.InfectionStatus); ok {
				patient.InfectionStatus = v
			}
		case "immuneStatus":
			if v, ok := value.(models.ImmuneStatus); ok {
				patient.ImmuneStatus = v
			}
		case "isolationLevel":
			if v, ok := value.(int); ok {
				patient.IsolationLevel = v
			}
		case "notes":
			if v, ok := value.(string); ok {
				patient.Notes = v
			}
		}
	}

	return nil
}

// RemovePatientFromSystem 从系统中移除患者
func (s *BedService) RemovePatientFromSystem(patientID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	patient, exists := s.patients[patientID]
	if !exists {
		return fmt.Errorf("患者不存在: %s", patientID)
	}

	// 如果患者有床位，先清除床位
	if patient.CurrentBedID != "" && s.grid != nil {
		bed := s.grid.GetBedByID(patient.CurrentBedID)
		if bed != nil && bed.PatientID == patientID {
			bed.Status = models.BedStatusEmpty
			bed.PatientID = ""
			s.grid.UpdatedAt = time.Now().Format(time.RFC3339)
		}
	}

	delete(s.patients, patientID)
	return nil
}

// ResetGrid 重置网格（保留结构，清除所有患者）
func (s *BedService) ResetGrid() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.grid == nil {
		return fmt.Errorf("网格未初始化")
	}

	// 重置所有床位状态
	for i := 0; i < s.grid.Rows; i++ {
		for j := 0; j < s.grid.Cols; j++ {
			s.grid.Beds[i][j].Status = models.BedStatusEmpty
			s.grid.Beds[i][j].PatientID = ""
			s.grid.Beds[i][j].Notes = ""
		}
	}

	// 清空患者
	s.patients = make(map[string]*models.Patient)

	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	return nil
}

// GetBedCount 获取床位总数
func (s *BedService) GetBedCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return 0
	}

	return s.grid.Rows * s.grid.Cols
}

// GetOccupiedCount 获取已占用床位数
func (s *BedService) GetOccupiedCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return 0
	}

	count := 0
	for i := 0; i < s.grid.Rows; i++ {
		for j := 0; j < s.grid.Cols; j++ {
			if s.grid.Beds[i][j].Status == models.BedStatusOccupied {
				count++
			}
		}
	}

	return count
}

// GetStatistics 获取床位统计信息
func (s *BedService) GetStatistics() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return map[string]interface{}{
			"initialized": false,
		}
	}

	stats := map[string]interface{}{
		"initialized": true,
		"totalBeds":   s.grid.Rows * s.grid.Cols,
		"rows":        s.grid.Rows,
		"cols":        s.grid.Cols,
		"updatedAt":   s.grid.UpdatedAt,
	}

	// 按状态统计
	statusCount := make(map[models.BedStatus]int)
	for i := 0; i < s.grid.Rows; i++ {
		for j := 0; j < s.grid.Cols; j++ {
			statusCount[s.grid.Beds[i][j].Status]++
		}
	}

	stats["statusCount"] = statusCount
	stats["patientCount"] = len(s.patients)

	return stats
}

// ========== NoLock 方法（供备份服务使用） ==========

// GetAllBedsNoLock 获取所有床位（不加锁版本）
func (s *BedService) GetAllBedsNoLock() []*models.Bed {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return nil
	}

	beds := s.grid.GetAllBeds()
	result := make([]*models.Bed, len(beds))
	for i := range beds {
		bedCopy := beds[i]
		result[i] = &bedCopy
	}
	return result
}

// GetGridSize 获取网格大小
func (s *BedService) GetGridSize() (int, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.grid == nil {
		return 0, 0
	}
	return s.grid.Rows, s.grid.Cols
}

// InitGridNoLock 初始化网格（不加锁版本，调用方已持有锁）
func (s *BedService) InitGridNoLock(rows, cols int) error {
	if rows <= 0 || cols <= 0 {
		return fmt.Errorf("网格行列数必须大于 0，当前: rows=%d, cols=%d", rows, cols)
	}

	if rows > 26 {
		return fmt.Errorf("网格行数不能超过 26（A-Z 区），当前: %d", rows)
	}

	if cols > 99 {
		return fmt.Errorf("网格列数不能超过 99，当前: %d", cols)
	}

	// 创建新网格
	s.grid = models.NewGrid(rows, cols)
	s.grid.CreatedAt = time.Now().Format(time.RFC3339)
	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)

	// 清空患者映射
	s.patients = make(map[string]*models.Patient)

	return nil
}

// ResetGridNoLock 重置网格（不加锁版本）
func (s *BedService) ResetGridNoLock() {
	if s.grid == nil {
		return
	}

	// 重置所有床位状态
	for i := 0; i < s.grid.Rows; i++ {
		for j := 0; j < s.grid.Cols; j++ {
			s.grid.Beds[i][j].Status = models.BedStatusEmpty
			s.grid.Beds[i][j].PatientID = ""
			s.grid.Beds[i][j].Notes = ""
		}
	}

	// 清空患者
	s.patients = make(map[string]*models.Patient)

	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)
}

// UpdateBedNoLock 更新床位（不加锁版本）
func (s *BedService) UpdateBedNoLock(bed *models.Bed) {
	if s.grid == nil {
		return
	}

	existingBed := s.grid.GetBedByID(bed.ID)
	if existingBed == nil {
		return
	}

	// 更新床位属性
	existingBed.Status = bed.Status
	existingBed.PatientID = bed.PatientID
	existingBed.Zone = bed.Zone
	existingBed.Notes = bed.Notes

	s.grid.UpdatedAt = time.Now().Format(time.RFC3339)
}

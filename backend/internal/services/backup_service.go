package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// BackupData 备份数据结构
type BackupData struct {
	Version     string          `json:"version"`
	CreatedAt   string          `json:"created_at"`
	Description string          `json:"description"`
	GridConfig  GridConfig      `json:"grid_config"`
	Beds        []*models.Bed   `json:"beds"`
	Patients    []*models.Patient `json:"patients"`
	Rules       []*models.Rule  `json:"rules"`
}

// GridConfig 网格配置
type GridConfig struct {
	Rows int `json:"rows"`
	Cols int `json:"cols"`
}

// BackupInfo 备份信息
type BackupInfo struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	CreatedAt   string `json:"created_at"`
	Size        int64  `json:"size"`
	Description string `json:"description"`
}

// BackupService 备份服务
type BackupService struct {
	bedService     *BedService
	patientService *PatientService
	ruleService    *RuleService
	backupDir      string
	mu             sync.RWMutex
}

// NewBackupService 创建备份服务
func NewBackupService(bedService *BedService, patientService *PatientService, ruleService *RuleService) *BackupService {
	return &BackupService{
		bedService:     bedService,
		patientService: patientService,
		ruleService:    ruleService,
		backupDir:      "data/backups",
	}
}

// SetBackupDir 设置备份目录
func (s *BackupService) SetBackupDir(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backupDir = dir
}

// CreateBackup 创建备份
func (s *BackupService) CreateBackup(description string) (*BackupInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 确保备份目录存在
	if err := os.MkdirAll(s.backupDir, 0755); err != nil {
		return nil, fmt.Errorf("创建备份目录失败: %w", err)
	}

	// 获取当前数据
	beds := s.bedService.GetAllBedsNoLock()
	patients := s.patientService.GetAllPatientsNoLock()
	rules := s.ruleService.GetAllRulesNoLock()

	// 获取网格配置
	rows, cols := s.bedService.GetGridSize()

	// 创建备份数据
	backup := BackupData{
		Version:     "1.0.0",
		CreatedAt:   time.Now().Format(time.RFC3339),
		Description: description,
		GridConfig: GridConfig{
			Rows: rows,
			Cols: cols,
		},
		Beds:     beds,
		Patients: patients,
		Rules:    rules,
	}

	// 生成备份文件名
	timestamp := time.Now().Format("20060102_150405")
	backupID := fmt.Sprintf("backup_%s", timestamp)
	filename := fmt.Sprintf("%s.json", backupID)
	filepath := filepath.Join(s.backupDir, filename)

	// 序列化为 JSON
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化备份数据失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return nil, fmt.Errorf("写入备份文件失败: %w", err)
	}

	// 获取文件大小
	var fileSize int64
	if info, err := os.Stat(filepath); err == nil {
		fileSize = info.Size()
	}

	return &BackupInfo{
		ID:          backupID,
		Filename:    filename,
		CreatedAt:   backup.CreatedAt,
		Size:        fileSize,
		Description: description,
	}, nil
}

// GetBackup 获取备份信息
func (s *BackupService) GetBackup(backupID string) (*BackupInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := fmt.Sprintf("%s.json", backupID)
	filepath := filepath.Join(s.backupDir, filename)

	info, err := os.Stat(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("获取备份信息失败: %w", err)
	}

	// 读取备份文件获取描述
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("读取备份文件失败: %w", err)
	}

	var backup BackupData
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, fmt.Errorf("解析备份文件失败: %w", err)
	}

	return &BackupInfo{
		ID:          backupID,
		Filename:    filename,
		CreatedAt:   backup.CreatedAt,
		Size:        info.Size(),
		Description: backup.Description,
	}, nil
}

// GetAllBackups 获取所有备份列表
func (s *BackupService) GetAllBackups() ([]*BackupInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 确保备份目录存在
	if _, err := os.Stat(s.backupDir); os.IsNotExist(err) {
		return []*BackupInfo{}, nil
	}

	entries, err := os.ReadDir(s.backupDir)
	if err != nil {
		return nil, fmt.Errorf("读取备份目录失败: %w", err)
	}

	var backups []*BackupInfo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		// 提取备份 ID
		backupID := strings.TrimSuffix(entry.Name(), ".json")

		filepath := filepath.Join(s.backupDir, entry.Name())
		info, err := os.Stat(filepath)
		if err != nil {
			continue
		}

		// 读取备份文件获取创建时间和描述
		data, err := os.ReadFile(filepath)
		if err != nil {
			continue
		}

		var backup BackupData
		if err := json.Unmarshal(data, &backup); err != nil {
			continue
		}

		backups = append(backups, &BackupInfo{
			ID:          backupID,
			Filename:    entry.Name(),
			CreatedAt:   backup.CreatedAt,
			Size:        info.Size(),
			Description: backup.Description,
		})
	}

	// 按创建时间降序排序
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt > backups[j].CreatedAt
	})

	return backups, nil
}

// RestoreBackup 从备份恢复
func (s *BackupService) RestoreBackup(backupID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := fmt.Sprintf("%s.json", backupID)
	filepath := filepath.Join(s.backupDir, filename)

	// 读取备份文件
	data, err := os.ReadFile(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("备份文件不存在: %s", backupID)
		}
		return fmt.Errorf("读取备份文件失败: %w", err)
	}

	// 解析备份数据
	var backup BackupData
	if err := json.Unmarshal(data, &backup); err != nil {
		return fmt.Errorf("解析备份文件失败: %w", err)
	}

	// 恢复网格配置
	if backup.GridConfig.Rows > 0 && backup.GridConfig.Cols > 0 {
		if err := s.bedService.InitGridNoLock(backup.GridConfig.Rows, backup.GridConfig.Cols); err != nil {
			return fmt.Errorf("恢复网格配置失败: %w", err)
		}
	}

	// 清空现有数据
	s.bedService.ResetGridNoLock()
	s.patientService.ClearAllPatientsNoLock()

	// 恢复患者数据
	for _, patient := range backup.Patients {
		s.patientService.AddPatientNoLock(patient)
	}

	// 恢复床位数据
	for _, bed := range backup.Beds {
		s.bedService.UpdateBedNoLock(bed)
	}

	// 恢复规则数据
	s.ruleService.ClearAllRulesNoLock()
	for _, rule := range backup.Rules {
		s.ruleService.AddRuleNoLock(rule)
	}

	return nil
}

// DeleteBackup 删除备份
func (s *BackupService) DeleteBackup(backupID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := fmt.Sprintf("%s.json", backupID)
	filepath := filepath.Join(s.backupDir, filename)

	if err := os.Remove(filepath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("删除备份文件失败: %w", err)
	}

	return nil
}

// DownloadBackup 获取备份数据用于下载
func (s *BackupService) DownloadBackup(backupID string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := fmt.Sprintf("%s.json", backupID)
	filepath := filepath.Join(s.backupDir, filename)

	data, err := os.ReadFile(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("备份文件不存在: %s", backupID)
		}
		return nil, fmt.Errorf("读取备份文件失败: %w", err)
	}

	return data, nil
}

// GetBackupStatistics 获取备份统计信息
func (s *BackupService) GetBackupStatistics() (map[string]interface{}, error) {
	backups, err := s.GetAllBackups()
	if err != nil {
		return nil, err
	}

	var totalSize int64
	for _, b := range backups {
		totalSize += b.Size
	}

	return map[string]interface{}{
		"total_backups": len(backups),
		"total_size":    totalSize,
		"backup_dir":    s.backupDir,
	}, nil
}

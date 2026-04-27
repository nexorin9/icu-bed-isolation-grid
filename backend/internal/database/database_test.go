package database

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"icu-bed-isolation-grid/internal/models"
)

// resetSingleton 重置单例（仅用于测试）
func resetSingleton() {
	instance = nil
	once = sync.Once{}
}

func TestInitDatabase(t *testing.T) {
	// 创建临时测试数据库
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_icu.db")
	defer os.Remove(dbPath)

	// 重置单例
	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	if db == nil {
		t.Fatal("数据库实例不应为 nil")
	}
}

func TestBedCRUD(t *testing.T) {
	// 创建临时测试数据库
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_bed.db")
	defer os.Remove(dbPath)

	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	// 测试保存床位
	bed := &models.Bed{
		ID:       "A01",
		Row:      0,
		Col:      0,
		Status:   models.BedStatusEmpty,
		PatientID: "",
		Zone:     "A",
		Notes:    "测试床位",
	}

	err = db.SaveBed(bed)
	if err != nil {
		t.Fatalf("保存床位失败: %v", err)
	}

	// 测试获取床位
	got, err := db.GetBed("A01")
	if err != nil {
		t.Fatalf("获取床位失败: %v", err)
	}
	if got == nil {
		t.Fatal("床位不应为 nil")
	}
	if got.ID != bed.ID {
		t.Errorf("床位 ID 不匹配: got %s, want %s", got.ID, bed.ID)
	}

	// 测试更新床位
	bed.Status = models.BedStatusOccupied
	bed.PatientID = "P001"
	err = db.SaveBed(bed)
	if err != nil {
		t.Fatalf("更新床位失败: %v", err)
	}

	got, _ = db.GetBed("A01")
	if got.Status != models.BedStatusOccupied {
		t.Errorf("床位状态应为 occupied，got %s", got.Status)
	}

	// 测试获取所有床位
	beds, err := db.GetAllBeds()
	if err != nil {
		t.Fatalf("获取所有床位失败: %v", err)
	}
	if len(beds) != 1 {
		t.Errorf("床位数量应为 1，got %d", len(beds))
	}

	// 测试删除床位
	err = db.DeleteBed("A01")
	if err != nil {
		t.Fatalf("删除床位失败: %v", err)
	}

	got, _ = db.GetBed("A01")
	if got != nil {
		t.Error("删除后床位应为 nil")
	}
}

func TestPatientCRUD(t *testing.T) {
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_patient.db")
	defer os.Remove(dbPath)

	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	// 测试保存患者
	patient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		Gender:         "M",
		Age:            45,
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneSuppressed,
		CurrentBedID:   "A01",
		AdmissionTime:  "2024-01-01T10:00:00Z",
		IsolationLevel: 2,
		Notes:          "测试患者",
	}

	err = db.SavePatient(patient)
	if err != nil {
		t.Fatalf("保存患者失败: %v", err)
	}

	// 测试获取患者
	got, err := db.GetPatient("P001")
	if err != nil {
		t.Fatalf("获取患者失败: %v", err)
	}
	if got == nil {
		t.Fatal("患者不应为 nil")
	}
	if got.Name != patient.Name {
		t.Errorf("患者姓名不匹配: got %s, want %s", got.Name, patient.Name)
	}
	if len(got.InfectionTypes) != 1 || got.InfectionTypes[0] != models.InfectionTypeMRSA {
		t.Errorf("感染类型不匹配: got %v", got.InfectionTypes)
	}

	// 测试获取所有患者
	patients, err := db.GetAllPatients()
	if err != nil {
		t.Fatalf("获取所有患者失败: %v", err)
	}
	if len(patients) != 1 {
		t.Errorf("患者数量应为 1，got %d", len(patients))
	}

	// 测试删除患者
	err = db.DeletePatient("P001")
	if err != nil {
		t.Fatalf("删除患者失败: %v", err)
	}

	got, _ = db.GetPatient("P001")
	if got != nil {
		t.Error("删除后患者应为 nil")
	}
}

func TestRuleCRUD(t *testing.T) {
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_rule.db")
	defer os.Remove(dbPath)

	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	// 测试保存规则
	rule := &models.Rule{
		ID:          "RULE001",
		Name:        "MRSA距离约束",
		Description: "MRSA患者周围2格不能有免疫抑制患者",
		Type:        models.RuleTypeDistance,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeMRSA,
			MinDistance:   2,
		},
		Target: models.RuleTarget{
			ImmuneStatus: models.ImmuneSuppressed,
		},
		Priority: 8,
		Enabled:  true,
	}

	err = db.SaveRule(rule)
	if err != nil {
		t.Fatalf("保存规则失败: %v", err)
	}

	// 测试获取规则
	got, err := db.GetRule("RULE001")
	if err != nil {
		t.Fatalf("获取规则失败: %v", err)
	}
	if got == nil {
		t.Fatal("规则不应为 nil")
	}
	if got.Name != rule.Name {
		t.Errorf("规则名称不匹配: got %s, want %s", got.Name, rule.Name)
	}
	if !got.Enabled {
		t.Error("规则应启用")
	}
	if got.Condition.MinDistance != 2 {
		t.Errorf("最小距离应为 2，got %d", got.Condition.MinDistance)
	}

	// 测试获取所有规则
	rules, err := db.GetAllRules()
	if err != nil {
		t.Fatalf("获取所有规则失败: %v", err)
	}
	if len(rules) != 1 {
		t.Errorf("规则数量应为 1，got %d", len(rules))
	}

	// 测试删除规则
	err = db.DeleteRule("RULE001")
	if err != nil {
		t.Fatalf("删除规则失败: %v", err)
	}

	got, _ = db.GetRule("RULE001")
	if got != nil {
		t.Error("删除后规则应为 nil")
	}
}

func TestConflictCRUD(t *testing.T) {
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_conflict.db")
	defer os.Remove(dbPath)

	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	// 测试保存冲突
	conflict := &models.Conflict{
		ID:           "C001",
		RuleID:       "RULE001",
		RuleName:     "MRSA距离约束",
		Type:         models.ConflictTypeDistanceViolation,
		Severity:     models.ConflictSeverityHigh,
		SourceBedID:  "A01",
		TargetBedID:  "A02",
		SourcePatientID: "P001",
		TargetPatientID: "P002",
		Description:  "MRSA患者A01与免疫抑制患者A02距离过近",
		Suggestion:   "建议将A02患者移至其他床位",
		Distance:     1,
		DetectedAt:   "2024-01-01T12:00:00Z",
	}

	err = db.SaveConflict(conflict)
	if err != nil {
		t.Fatalf("保存冲突失败: %v", err)
	}

	// 测试获取所有冲突
	conflicts, err := db.GetAllConflicts()
	if err != nil {
		t.Fatalf("获取所有冲突失败: %v", err)
	}
	if len(conflicts) != 1 {
		t.Errorf("冲突数量应为 1，got %d", len(conflicts))
	}

	// 测试按床位获取冲突
	bedConflicts, err := db.GetConflictsByBed("A01")
	if err != nil {
		t.Fatalf("按床位获取冲突失败: %v", err)
	}
	if len(bedConflicts) != 1 {
		t.Errorf("床位A01冲突数量应为 1，got %d", len(bedConflicts))
	}

	// 测试清空冲突
	err = db.ClearConflicts()
	if err != nil {
		t.Fatalf("清空冲突失败: %v", err)
	}

	conflicts, _ = db.GetAllConflicts()
	if len(conflicts) != 0 {
		t.Errorf("清空后冲突数量应为 0，got %d", len(conflicts))
	}
}

func TestBatchBeds(t *testing.T) {
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_batch.db")
	defer os.Remove(dbPath)

	resetSingleton()

	db, err := InitDatabase(dbPath)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	// 创建多个床位
	beds := []*models.Bed{
		{ID: "A01", Row: 0, Col: 0, Status: models.BedStatusEmpty, Zone: "A"},
		{ID: "A02", Row: 0, Col: 1, Status: models.BedStatusEmpty, Zone: "A"},
		{ID: "B01", Row: 1, Col: 0, Status: models.BedStatusEmpty, Zone: "B"},
	}

	err = db.SaveBedsBatch(beds)
	if err != nil {
		t.Fatalf("批量保存床位失败: %v", err)
	}

	got, err := db.GetAllBeds()
	if err != nil {
		t.Fatalf("获取所有床位失败: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("床位数量应为 3，got %d", len(got))
	}
}

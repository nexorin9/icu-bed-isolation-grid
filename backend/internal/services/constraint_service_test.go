package services

import (
	"testing"

	"icu-bed-isolation-grid/internal/models"
)

// TestCalculateDistance 测试距离计算
func TestCalculateDistance(t *testing.T) {
	tests := []struct {
		name     string
		bed1     *models.Bed
		bed2     *models.Bed
		expected int
	}{
		{
			name:     "相同床位",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 0, Col: 0},
			expected: 0,
		},
		{
			name:     "相邻床位（水平）",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 0, Col: 1},
			expected: 1,
		},
		{
			name:     "相邻床位（垂直）",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 1, Col: 0},
			expected: 1,
		},
		{
			name:     "对角床位",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 1, Col: 1},
			expected: 2,
		},
		{
			name:     "距离为3",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 2, Col: 1},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateDistance(tt.bed1, tt.bed2)
			if result != tt.expected {
				t.Errorf("CalculateDistance() = %d, want %d", result, tt.expected)
			}
		})
	}
}

// TestCalculateEuclideanDistance 测试欧几里得距离计算
func TestCalculateEuclideanDistance(t *testing.T) {
	tests := []struct {
		name     string
		bed1     *models.Bed
		bed2     *models.Bed
		expected float64
	}{
		{
			name:     "相同床位",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 0, Col: 0},
			expected: 0,
		},
		{
			name:     "相邻床位（水平）",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 0, Col: 1},
			expected: 1, // 1^2 = 1
		},
		{
			name:     "对角床位",
			bed1:     &models.Bed{Row: 0, Col: 0},
			bed2:     &models.Bed{Row: 1, Col: 1},
			expected: 2, // 1^2 + 1^2 = 2
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateEuclideanDistance(tt.bed1, tt.bed2)
			if result != tt.expected {
				t.Errorf("CalculateEuclideanDistance() = %f, want %f", result, tt.expected)
			}
		})
	}
}

// TestConstraintServiceCheckAllRules 测试规则检测
func TestConstraintServiceCheckAllRules(t *testing.T) {
	// 创建服务
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	// 初始化网格
	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	// 添加测试规则
	rule := &models.Rule{
		ID:          "TEST001",
		Name:        "测试距离规则",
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

	err = ruleService.AddRule(rule)
	if err != nil {
		t.Fatalf("添加规则失败: %v", err)
	}

	// 添加患者
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}

	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		ImmuneStatus: models.ImmuneSuppressed,
	}

	// 分配患者到床位
	err = bedService.AssignPatient("A01", mrsaPatient)
	if err != nil {
		t.Fatalf("分配MRSA患者失败: %v", err)
	}

	err = bedService.AssignPatient("A02", immunePatient)
	if err != nil {
		t.Fatalf("分配免疫抑制患者失败: %v", err)
	}

	// 检测冲突
	conflicts := constraintService.CheckAllRules()

	// 应该检测到冲突（MRSA患者A01与免疫抑制患者A02距离为1）
	if len(conflicts) == 0 {
		t.Error("应该检测到距离约束冲突，但没有")
	}

	// 验证冲突属性
	found := false
	for _, c := range conflicts {
		if c.RuleID == "TEST001" && c.SourceBedID == "A01" && c.TargetBedID == "A02" {
			found = true
			if c.Severity != models.ConflictSeverityHigh {
				t.Errorf("冲突严重程度应为 high，实际为 %s", c.Severity)
			}
			if c.Distance != 1 {
				t.Errorf("冲突距离应为 1，实际为 %d", c.Distance)
			}
			break
		}
	}

	if !found {
		t.Error("未找到预期的冲突记录")
	}
}

// TestConstraintServiceAdjacencyRule 测试相邻约束规则
func TestConstraintServiceAdjacencyRule(t *testing.T) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	// 添加相邻约束规则
	rule := &models.Rule{
		ID:          "TEST002",
		Name:        "测试相邻规则",
		Description: "CRE患者不能与感染患者相邻",
		Type:        models.RuleTypeAdjacency,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeCRE,
		},
		Target: models.RuleTarget{
			InfectionStatus: models.InfectionConfirmed,
		},
		Priority: 9,
		Enabled:  true,
	}

	err = ruleService.AddRule(rule)
	if err != nil {
		t.Fatalf("添加规则失败: %v", err)
	}

	// 添加患者
	crePatient := &models.Patient{
		ID:             "P001",
		Name:           "王五",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeCRE},
		ImmuneStatus:   models.ImmuneNormal,
	}

	infectedPatient := &models.Patient{
		ID:             "P002",
		Name:           "赵六",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeVRE},
		ImmuneStatus:   models.ImmuneNormal,
	}

	err = bedService.AssignPatient("B01", crePatient)
	if err != nil {
		t.Fatalf("分配CRE患者失败: %v", err)
	}

	err = bedService.AssignPatient("B02", infectedPatient)
	if err != nil {
		t.Fatalf("分配感染患者失败: %v", err)
	}

	conflicts := constraintService.CheckAllRules()

	if len(conflicts) == 0 {
		t.Error("应该检测到相邻约束冲突，但没有")
	}
}

// TestConstraintServiceExclusiveRule 测试排他约束规则
func TestConstraintServiceExclusiveRule(t *testing.T) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	// 添加排他约束规则
	rule := &models.Rule{
		ID:          "TEST003",
		Name:        "测试排他规则",
		Description: "艰难梭菌患者周围1格不能有任何患者",
		Type:        models.RuleTypeExclusive,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeCDiff,
			MinDistance:   1,
		},
		Target: models.RuleTarget{}, // 空目标表示任何患者
		Priority: 10,
		Enabled:  true,
	}

	err = ruleService.AddRule(rule)
	if err != nil {
		t.Fatalf("添加规则失败: %v", err)
	}

	// 添加患者
	cdiffPatient := &models.Patient{
		ID:             "P001",
		Name:           "孙七",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeCDiff},
		ImmuneStatus:   models.ImmuneNormal,
	}

	otherPatient := &models.Patient{
		ID:           "P002",
		Name:         "周八",
		ImmuneStatus: models.ImmuneNormal,
	}

	err = bedService.AssignPatient("A02", cdiffPatient)
	if err != nil {
		t.Fatalf("分配艰难梭菌患者失败: %v", err)
	}

	err = bedService.AssignPatient("A01", otherPatient)
	if err != nil {
		t.Fatalf("分配其他患者失败: %v", err)
	}

	conflicts := constraintService.CheckAllRules()

	if len(conflicts) == 0 {
		t.Error("应该检测到排他约束冲突，但没有")
	}
}

// TestConstraintServiceGetConflictsByBed 测试按床位获取冲突
func TestConstraintServiceGetConflictsByBed(t *testing.T) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	rule := &models.Rule{
		ID:          "TEST004",
		Name:        "测试规则",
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

	ruleService.AddRule(rule)

	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}

	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	constraintService.CheckAllRules()

	// 获取床位A01的冲突
	conflicts := constraintService.GetConflictsByBed("A01")

	if len(conflicts) == 0 {
		t.Error("床位A01应该有冲突")
	}

	// 获取床位A02的冲突
	conflicts = constraintService.GetConflictsByBed("A02")

	if len(conflicts) == 0 {
		t.Error("床位A02应该有冲突")
	}
}

// TestConstraintServiceStatistics 测试冲突统计
func TestConstraintServiceStatistics(t *testing.T) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	rule := &models.Rule{
		ID:          "TEST005",
		Name:        "测试规则",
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

	ruleService.AddRule(rule)

	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}

	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	constraintService.CheckAllRules()

	stats := constraintService.GetConflictStatistics()

	total, ok := stats["total"].(int)
	if !ok || total != 1 {
		t.Errorf("冲突总数应为 1，实际为 %v", stats["total"])
	}
}

// TestConstraintServicePotentialAssignment 测试潜在分配检测
func TestConstraintServicePotentialAssignment(t *testing.T) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)

	err := bedService.InitGrid(3, 3)
	if err != nil {
		t.Fatalf("初始化网格失败: %v", err)
	}

	rule := &models.Rule{
		ID:          "TEST006",
		Name:        "测试规则",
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

	ruleService.AddRule(rule)

	// 先放置一个免疫抑制患者
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AssignPatient("A02", immunePatient)

	// 检查将MRSA患者分配到A01是否会产生冲突
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}

	conflicts := constraintService.CheckPotentialAssignment("A01", mrsaPatient)

	// 应该检测到潜在冲突
	if len(conflicts) == 0 {
		t.Error("应该检测到潜在分配冲突，但没有")
	}
}

// TestDetermineSeverity 测试严重程度判定
func TestDetermineSeverity(t *testing.T) {
	tests := []struct {
		priority  int
		expected  models.ConflictSeverity
	}{
		{10, models.ConflictSeverityHigh},
		{8, models.ConflictSeverityHigh},
		{7, models.ConflictSeverityMedium},
		{5, models.ConflictSeverityMedium},
		{4, models.ConflictSeverityLow},
		{1, models.ConflictSeverityLow},
	}

	for _, tt := range tests {
		result := determineSeverity(tt.priority)
		if result != tt.expected {
			t.Errorf("determineSeverity(%d) = %s, want %s", tt.priority, result, tt.expected)
		}
	}
}

package services

import (
	"testing"

	"icu-bed-isolation-grid/internal/models"
)

// TestNewRuleService 测试创建规则服务
func TestNewRuleService(t *testing.T) {
	service := NewRuleService()
	if service == nil {
		t.Fatal("NewRuleService() returned nil")
	}

	if service.GetRuleCount() != 0 {
		t.Errorf("New service should have 0 rules, got %d", service.GetRuleCount())
	}
}

// TestAddRule 测试添加规则
func TestAddRule(t *testing.T) {
	service := NewRuleService()

	rule := &models.Rule{
		ID:          "TEST001",
		Name:        "测试规则",
		Description: "这是一个测试规则",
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

	err := service.AddRule(rule)
	if err != nil {
		t.Fatalf("AddRule() failed: %v", err)
	}

	if service.GetRuleCount() != 1 {
		t.Errorf("Rule count should be 1, got %d", service.GetRuleCount())
	}

	// 验证规则已存储
	stored, err := service.GetRule("TEST001")
	if err != nil {
		t.Fatalf("GetRule() failed: %v", err)
	}

	if stored.Name != "测试规则" {
		t.Errorf("Rule name mismatch: got %s, want 测试规则", stored.Name)
	}
}

// TestAddDuplicateRule 测试添加重复规则
func TestAddDuplicateRule(t *testing.T) {
	service := NewRuleService()

	rule := &models.Rule{
		ID:          "TEST001",
		Name:        "测试规则",
		Type:        models.RuleTypeDistance,
		Condition:   models.RuleCondition{MinDistance: 2},
		Priority:    8,
		Enabled:     true,
	}

	service.AddRule(rule)

	// 尝试添加相同 ID 的规则
	duplicate := &models.Rule{
		ID:          "TEST001",
		Name:        "重复规则",
		Type:        models.RuleTypeDistance,
		Condition:   models.RuleCondition{MinDistance: 1},
		Priority:    5,
		Enabled:     true,
	}

	err := service.AddRule(duplicate)
	if err == nil {
		t.Error("AddRule() should fail for duplicate ID")
	}
}

// TestValidateRule 测试规则验证
func TestValidateRule(t *testing.T) {
	service := NewRuleService()

	tests := []struct {
		name    string
		rule    *models.Rule
		wantErr bool
	}{
		{
			name: "有效规则",
			rule: &models.Rule{
				ID:        "TEST001",
				Name:      "测试规则",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  8,
				Enabled:   true,
			},
			wantErr: false,
		},
		{
			name: "空ID",
			rule: &models.Rule{
				Name:      "测试规则",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  8,
			},
			wantErr: true,
		},
		{
			name: "空名称",
			rule: &models.Rule{
				ID:        "TEST002",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  8,
			},
			wantErr: true,
		},
		{
			name: "无效类型",
			rule: &models.Rule{
				ID:        "TEST003",
				Name:      "测试规则",
				Type:      models.RuleType("invalid"),
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  8,
			},
			wantErr: true,
		},
		{
			name: "优先级过低",
			rule: &models.Rule{
				ID:        "TEST004",
				Name:      "测试规则",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  0,
			},
			wantErr: true,
		},
		{
			name: "优先级过高",
			rule: &models.Rule{
				ID:        "TEST005",
				Name:      "测试规则",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 2},
				Priority:  11,
			},
			wantErr: true,
		},
		{
			name: "距离规则无最小距离",
			rule: &models.Rule{
				ID:        "TEST006",
				Name:      "测试规则",
				Type:      models.RuleTypeDistance,
				Condition: models.RuleCondition{MinDistance: 0},
				Priority:  8,
			},
			wantErr: true,
		},
		{
			name: "区域规则无区域",
			rule: &models.Rule{
				ID:        "TEST007",
				Name:      "测试规则",
				Type:      models.RuleTypeZone,
				Condition: models.RuleCondition{},
				Priority:  8,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateRule(tt.rule)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRule() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestGetAllRules 测试获取所有规则
func TestGetAllRules(t *testing.T) {
	service := NewRuleService()

	// 添加多个规则
	rules := []*models.Rule{
		{ID: "RULE001", Name: "规则1", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 2}, Priority: 5, Enabled: true},
		{ID: "RULE002", Name: "规则2", Type: models.RuleTypeAdjacency, Condition: models.RuleCondition{}, Priority: 8, Enabled: true},
		{ID: "RULE003", Name: "规则3", Type: models.RuleTypeExclusive, Condition: models.RuleCondition{MinDistance: 1}, Priority: 10, Enabled: true},
	}

	for _, r := range rules {
		service.AddRule(r)
	}

	all := service.GetAllRules()
	if len(all) != 3 {
		t.Errorf("GetAllRules() returned %d rules, want 3", len(all))
	}

	// 验证按优先级排序
	if all[0].Priority < all[1].Priority {
		t.Error("Rules should be sorted by priority (descending)")
	}
}

// TestGetEnabledRules 测试获取启用的规则
func TestGetEnabledRules(t *testing.T) {
	service := NewRuleService()

	// 添加规则
	rules := []*models.Rule{
		{ID: "RULE001", Name: "规则1", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 2}, Priority: 5, Enabled: true},
		{ID: "RULE002", Name: "规则2", Type: models.RuleTypeAdjacency, Condition: models.RuleCondition{}, Priority: 8, Enabled: false},
		{ID: "RULE003", Name: "规则3", Type: models.RuleTypeExclusive, Condition: models.RuleCondition{MinDistance: 1}, Priority: 10, Enabled: true},
	}

	for _, r := range rules {
		service.AddRule(r)
	}

	enabled := service.GetEnabledRules()
	if len(enabled) != 2 {
		t.Errorf("GetEnabledRules() returned %d rules, want 2", len(enabled))
	}

	// 验证只返回启用的规则
	for _, r := range enabled {
		if !r.Enabled {
			t.Errorf("GetEnabledRules() returned disabled rule: %s", r.ID)
		}
	}
}

// TestUpdateRule 测试更新规则
func TestUpdateRule(t *testing.T) {
	service := NewRuleService()

	// 添加规则
	rule := &models.Rule{
		ID:        "TEST001",
		Name:      "原始名称",
		Type:      models.RuleTypeDistance,
		Condition: models.RuleCondition{MinDistance: 2},
		Priority:  5,
		Enabled:   true,
	}
	service.AddRule(rule)

	// 更新规则
	updated := &models.Rule{
		ID:        "TEST001",
		Name:      "更新名称",
		Type:      models.RuleTypeDistance,
		Condition: models.RuleCondition{MinDistance: 3},
		Priority:  8,
		Enabled:   true,
	}

	err := service.UpdateRule(updated)
	if err != nil {
		t.Fatalf("UpdateRule() failed: %v", err)
	}

	// 验证更新
	stored, _ := service.GetRule("TEST001")
	if stored.Name != "更新名称" {
		t.Errorf("Rule name not updated: got %s, want 更新名称", stored.Name)
	}
	if stored.Priority != 8 {
		t.Errorf("Rule priority not updated: got %d, want 8", stored.Priority)
	}
}

// TestUpdateNonExistentRule 测试更新不存在的规则
func TestUpdateNonExistentRule(t *testing.T) {
	service := NewRuleService()

	rule := &models.Rule{
		ID:        "NONEXISTENT",
		Name:      "测试规则",
		Type:      models.RuleTypeDistance,
		Condition: models.RuleCondition{MinDistance: 2},
		Priority:  8,
		Enabled:   true,
	}

	err := service.UpdateRule(rule)
	if err == nil {
		t.Error("UpdateRule() should fail for non-existent rule")
	}
}

// TestDeleteRule 测试删除规则
func TestDeleteRule(t *testing.T) {
	service := NewRuleService()

	rule := &models.Rule{
		ID:        "TEST001",
		Name:      "测试规则",
		Type:      models.RuleTypeDistance,
		Condition: models.RuleCondition{MinDistance: 2},
		Priority:  8,
		Enabled:   true,
	}
	service.AddRule(rule)

	err := service.DeleteRule("TEST001")
	if err != nil {
		t.Fatalf("DeleteRule() failed: %v", err)
	}

	if service.GetRuleCount() != 0 {
		t.Errorf("Rule count should be 0 after deletion, got %d", service.GetRuleCount())
	}
}

// TestDeleteNonExistentRule 测试删除不存在的规则
func TestDeleteNonExistentRule(t *testing.T) {
	service := NewRuleService()

	err := service.DeleteRule("NONEXISTENT")
	if err == nil {
		t.Error("DeleteRule() should fail for non-existent rule")
	}
}

// TestToggleRule 测试切换规则状态
func TestToggleRule(t *testing.T) {
	service := NewRuleService()

	rule := &models.Rule{
		ID:        "TEST001",
		Name:      "测试规则",
		Type:      models.RuleTypeDistance,
		Condition: models.RuleCondition{MinDistance: 2},
		Priority:  8,
		Enabled:   true,
	}
	service.AddRule(rule)

	// 切换为禁用
	err := service.ToggleRule("TEST001")
	if err != nil {
		t.Fatalf("ToggleRule() failed: %v", err)
	}

	stored, _ := service.GetRule("TEST001")
	if stored.Enabled {
		t.Error("Rule should be disabled after toggle")
	}

	// 再次切换为启用
	service.ToggleRule("TEST001")
	stored, _ = service.GetRule("TEST001")
	if !stored.Enabled {
		t.Error("Rule should be enabled after second toggle")
	}
}

// TestGetRulesByType 测试按类型获取规则
func TestGetRulesByType(t *testing.T) {
	service := NewRuleService()

	// 添加不同类型的规则
	rules := []*models.Rule{
		{ID: "RULE001", Name: "距离规则1", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 2}, Priority: 5, Enabled: true},
		{ID: "RULE002", Name: "相邻规则1", Type: models.RuleTypeAdjacency, Condition: models.RuleCondition{}, Priority: 8, Enabled: true},
		{ID: "RULE003", Name: "距离规则2", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 1}, Priority: 10, Enabled: true},
		{ID: "RULE004", Name: "距离规则3", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 3}, Priority: 6, Enabled: false},
	}

	for _, r := range rules {
		service.AddRule(r)
	}

	distanceRules := service.GetRulesByType(models.RuleTypeDistance)
	// 只返回启用且类型匹配的规则：RULE001, RULE003（RULE004 是 disabled）
	if len(distanceRules) != 2 {
		t.Errorf("GetRulesByType(distance) returned %d rules, want 2", len(distanceRules))
	}

	// 验证只返回启用的规则
	for _, r := range distanceRules {
		if r.Type != models.RuleTypeDistance {
			t.Errorf("GetRulesByType() returned wrong type: %s", r.Type)
		}
		if !r.Enabled {
			t.Errorf("GetRulesByType() returned disabled rule: %s", r.ID)
		}
	}
}

// TestGetEnabledRuleCount 测试获取启用规则数量
func TestGetEnabledRuleCount(t *testing.T) {
	service := NewRuleService()

	rules := []*models.Rule{
		{ID: "RULE001", Name: "规则1", Type: models.RuleTypeDistance, Condition: models.RuleCondition{MinDistance: 2}, Priority: 5, Enabled: true},
		{ID: "RULE002", Name: "规则2", Type: models.RuleTypeAdjacency, Condition: models.RuleCondition{}, Priority: 8, Enabled: false},
		{ID: "RULE003", Name: "规则3", Type: models.RuleTypeExclusive, Condition: models.RuleCondition{MinDistance: 1}, Priority: 10, Enabled: true},
	}

	for _, r := range rules {
		service.AddRule(r)
	}

	count := service.GetEnabledRuleCount()
	if count != 2 {
		t.Errorf("GetEnabledRuleCount() = %d, want 2", count)
	}
}

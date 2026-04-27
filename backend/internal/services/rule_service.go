package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// RuleService 规则服务
type RuleService struct {
	rules    map[string]*models.Rule
	filePath string
}

// NewRuleService 创建规则服务
func NewRuleService() *RuleService {
	return &RuleService{
		rules: make(map[string]*models.Rule),
	}
}

// LoadRules 从文件加载规则
func (s *RuleService) LoadRules(filePath string) error {
	s.filePath = filePath

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("规则文件不存在: %s", filePath)
	}

	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取规则文件失败: %w", err)
	}

	// 解析 YAML 格式的规则
	var rulesData struct {
		Rules []RuleDefinition `yaml:"rules" json:"rules"`
	}

	// 尝试 JSON 解析（如果文件是 .json）
	if filepath.Ext(filePath) == ".json" {
		if err := json.Unmarshal(data, &rulesData); err != nil {
			return fmt.Errorf("解析规则 JSON 失败: %w", err)
		}
	} else {
		// 简单解析 YAML（避免引入外部依赖）
		if err := parseSimpleYAML(data, &rulesData); err != nil {
			return fmt.Errorf("解析规则 YAML 失败: %w", err)
		}
	}

	// 转换并验证规则
	now := time.Now().Format(time.RFC3339)
	for _, def := range rulesData.Rules {
		rule := &models.Rule{
			ID:          def.ID,
			Name:        def.Name,
			Description: def.Description,
			Type:        models.RuleType(def.Type),
			Condition: models.RuleCondition{
				InfectionType:   models.InfectionType(def.Condition.InfectionType),
				ImmuneStatus:    models.ImmuneStatus(def.Condition.ImmuneStatus),
				InfectionStatus: models.InfectionStatus(def.Condition.InfectionStatus),
				MinDistance:     def.Condition.MinDistance,
				ExcludeZone:     def.Condition.ExcludeZone,
				RequireZone:     def.Condition.RequireZone,
			},
			Target: models.RuleTarget{
				ImmuneStatus:    models.ImmuneStatus(def.Target.ImmuneStatus),
				InfectionStatus: models.InfectionStatus(def.Target.InfectionStatus),
				InfectionType:   models.InfectionType(def.Target.InfectionType),
			},
			Priority:  def.Priority,
			Enabled:   def.Enabled,
			CreatedAt: now,
			UpdatedAt: now,
		}

		// 验证规则
		if err := s.ValidateRule(rule); err != nil {
			return fmt.Errorf("规则 %s 验证失败: %w", def.ID, err)
		}

		s.rules[rule.ID] = rule
	}

	return nil
}

// RuleDefinition 规则定义（用于 YAML/JSON 解析）
type RuleDefinition struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Type        string `yaml:"type" json:"type"`
	Condition   struct {
		InfectionType   string `yaml:"infectionType" json:"infectionType"`
		ImmuneStatus    string `yaml:"immuneStatus" json:"immuneStatus"`
		InfectionStatus string `yaml:"infectionStatus" json:"infectionStatus"`
		MinDistance     int    `yaml:"minDistance" json:"minDistance"`
		ExcludeZone     string `yaml:"excludeZone" json:"excludeZone"`
		RequireZone     string `yaml:"requireZone" json:"requireZone"`
	} `yaml:"condition" json:"condition"`
	Target struct {
		ImmuneStatus    string `yaml:"immuneStatus" json:"immuneStatus"`
		InfectionStatus string `yaml:"infectionStatus" json:"infectionStatus"`
		InfectionType   string `yaml:"infectionType" json:"infectionType"`
	} `yaml:"target" json:"target"`
	Priority int  `yaml:"priority" json:"priority"`
	Enabled  bool `yaml:"enabled" json:"enabled"`
}

// ValidateRule 验证规则有效性
func (s *RuleService) ValidateRule(rule *models.Rule) error {
	if rule.ID == "" {
		return fmt.Errorf("规则 ID 不能为空")
	}

	if rule.Name == "" {
		return fmt.Errorf("规则名称不能为空")
	}

	// 验证规则类型
	validTypes := map[models.RuleType]bool{
		models.RuleTypeDistance:  true,
		models.RuleTypeZone:      true,
		models.RuleTypeAdjacency: true,
		models.RuleTypeExclusive: true,
	}
	if !validTypes[rule.Type] {
		return fmt.Errorf("无效的规则类型: %s", rule.Type)
	}

	// 验证优先级范围
	if rule.Priority < 1 || rule.Priority > 10 {
		return fmt.Errorf("优先级必须在 1-10 之间，当前: %d", rule.Priority)
	}

	// 根据规则类型验证条件
	switch rule.Type {
	case models.RuleTypeDistance:
		if rule.Condition.MinDistance <= 0 {
			return fmt.Errorf("距离约束规则必须指定有效的最小距离")
		}
	case models.RuleTypeZone:
		if rule.Condition.ExcludeZone == "" && rule.Condition.RequireZone == "" {
			return fmt.Errorf("区域约束规则必须指定排除区域或要求区域")
		}
	}

	return nil
}

// GetRule 获取单个规则
func (s *RuleService) GetRule(id string) (*models.Rule, error) {
	rule, exists := s.rules[id]
	if !exists {
		return nil, fmt.Errorf("规则不存在: %s", id)
	}
	return rule, nil
}

// GetAllRules 获取所有规则
func (s *RuleService) GetAllRules() []*models.Rule {
	rules := make([]*models.Rule, 0, len(s.rules))
	for _, rule := range s.rules {
		rules = append(rules, rule)
	}

	// 按优先级排序（高优先级在前）
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})

	return rules
}

// GetEnabledRules 获取所有启用的规则
func (s *RuleService) GetEnabledRules() []*models.Rule {
	rules := make([]*models.Rule, 0)
	for _, rule := range s.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}

	// 按优先级排序
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})

	return rules
}

// AddRule 添加新规则
func (s *RuleService) AddRule(rule *models.Rule) error {
	// 验证规则
	if err := s.ValidateRule(rule); err != nil {
		return err
	}

	// 检查 ID 是否已存在
	if _, exists := s.rules[rule.ID]; exists {
		return fmt.Errorf("规则 ID 已存在: %s", rule.ID)
	}

	// 设置时间戳
	now := time.Now().Format(time.RFC3339)
	rule.CreatedAt = now
	rule.UpdatedAt = now

	s.rules[rule.ID] = rule
	return nil
}

// UpdateRule 更新规则
func (s *RuleService) UpdateRule(rule *models.Rule) error {
	// 验证规则
	if err := s.ValidateRule(rule); err != nil {
		return err
	}

	// 检查规则是否存在
	if _, exists := s.rules[rule.ID]; !exists {
		return fmt.Errorf("规则不存在: %s", rule.ID)
	}

	// 保留创建时间，更新修改时间
	original := s.rules[rule.ID]
	rule.CreatedAt = original.CreatedAt
	rule.UpdatedAt = time.Now().Format(time.RFC3339)

	s.rules[rule.ID] = rule
	return nil
}

// DeleteRule 删除规则
func (s *RuleService) DeleteRule(id string) error {
	if _, exists := s.rules[id]; !exists {
		return fmt.Errorf("规则不存在: %s", id)
	}

	delete(s.rules, id)
	return nil
}

// ToggleRule 切换规则启用状态
func (s *RuleService) ToggleRule(id string) error {
	rule, exists := s.rules[id]
	if !exists {
		return fmt.Errorf("规则不存在: %s", id)
	}

	rule.Enabled = !rule.Enabled
	rule.UpdatedAt = time.Now().Format(time.RFC3339)
	return nil
}

// SaveRules 保存规则到文件
func (s *RuleService) SaveRules() error {
	if s.filePath == "" {
		return fmt.Errorf("未设置规则文件路径")
	}

	// 构建保存数据
	rulesData := struct {
		Rules []RuleDefinition `yaml:"rules" json:"rules"`
	}{
		Rules: make([]RuleDefinition, 0, len(s.rules)),
	}

	for _, rule := range s.rules {
		def := RuleDefinition{
			ID:          rule.ID,
			Name:        rule.Name,
			Description: rule.Description,
			Type:        string(rule.Type),
			Priority:    rule.Priority,
			Enabled:     rule.Enabled,
		}
		def.Condition.InfectionType = string(rule.Condition.InfectionType)
		def.Condition.ImmuneStatus = string(rule.Condition.ImmuneStatus)
		def.Condition.InfectionStatus = string(rule.Condition.InfectionStatus)
		def.Condition.MinDistance = rule.Condition.MinDistance
		def.Condition.ExcludeZone = rule.Condition.ExcludeZone
		def.Condition.RequireZone = rule.Condition.RequireZone
		def.Target.ImmuneStatus = string(rule.Target.ImmuneStatus)
		def.Target.InfectionStatus = string(rule.Target.InfectionStatus)
		def.Target.InfectionType = string(rule.Target.InfectionType)

		rulesData.Rules = append(rulesData.Rules, def)
	}

	// 根据文件扩展名选择格式
	var data []byte
	var err error
	if filepath.Ext(s.filePath) == ".json" {
		data, err = json.MarshalIndent(rulesData, "", "  ")
	} else {
		// 保存为 YAML 格式
		data, err = s.marshalYAML(rulesData)
	}

	if err != nil {
		return fmt.Errorf("序列化规则失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("写入规则文件失败: %w", err)
	}

	return nil
}

// parseSimpleYAML 简单的 YAML 解析器（避免外部依赖）
func parseSimpleYAML(data []byte, result *struct {
	Rules []RuleDefinition `yaml:"rules" json:"rules"`
}) error {
	// 简化处理：尝试作为 JSON 解析
	// 实际项目中应使用 gopkg.in/yaml.v3
	return json.Unmarshal(data, result)
}

// marshalYAML 将数据序列化为 YAML 格式
func (s *RuleService) marshalYAML(data interface{}) ([]byte, error) {
	// 简化处理：使用 JSON 格式（YAML 是 JSON 的超集）
	// 实际项目中应使用 gopkg.in/yaml.v3
	return json.MarshalIndent(data, "", "  ")
}

// GetRulesByType 按类型获取规则
func (s *RuleService) GetRulesByType(ruleType models.RuleType) []*models.Rule {
	rules := make([]*models.Rule, 0)
	for _, rule := range s.rules {
		if rule.Type == ruleType && rule.Enabled {
			rules = append(rules, rule)
		}
	}

	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})

	return rules
}

// GetRuleCount 获取规则数量
func (s *RuleService) GetRuleCount() int {
	return len(s.rules)
}

// GetEnabledRuleCount 获取启用规则数量
func (s *RuleService) GetEnabledRuleCount() int {
	count := 0
	for _, rule := range s.rules {
		if rule.Enabled {
			count++
		}
	}
	return count
}

// ========== NoLock 方法（供备份服务使用） ==========

// GetAllRulesNoLock 获取所有规则（不加锁版本）
func (s *RuleService) GetAllRulesNoLock() []*models.Rule {
	rules := make([]*models.Rule, 0, len(s.rules))
	for _, rule := range s.rules {
		ruleCopy := *rule
		rules = append(rules, &ruleCopy)
	}

	// 按优先级排序（高优先级在前）
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})

	return rules
}

// AddRuleNoLock 添加规则（不加锁版本）
func (s *RuleService) AddRuleNoLock(rule *models.Rule) {
	s.rules[rule.ID] = rule
}

// ClearAllRulesNoLock 清空所有规则（不加锁版本）
func (s *RuleService) ClearAllRulesNoLock() {
	s.rules = make(map[string]*models.Rule)
}

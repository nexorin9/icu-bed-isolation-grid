package models

// RuleType 规则类型枚举
type RuleType string

const (
	RuleTypeDistance    RuleType = "distance"    // 距离约束
	RuleTypeZone        RuleType = "zone"        // 区域约束
	RuleTypeAdjacency   RuleType = "adjacency"   // 相邻约束
	RuleTypeExclusive   RuleType = "exclusive"   // 排他约束
)

// RuleCondition 规则条件
type RuleCondition struct {
	// 患者属性条件
	InfectionType  InfectionType `json:"infectionType"`  // 感染类型（如 MRSA）
	ImmuneStatus   ImmuneStatus  `json:"immuneStatus"`   // 免疫状态
	InfectionStatus InfectionStatus `json:"infectionStatus"` // 感染状态

	// 约束参数
	MinDistance    int    `json:"minDistance"`    // 最小距离（格数）
	ExcludeZone    string `json:"excludeZone"`    // 排除区域
	RequireZone    string `json:"requireZone"`    // 要求区域
}

// RuleTarget 规则目标（约束对象）
type RuleTarget struct {
	ImmuneStatus   ImmuneStatus  `json:"immuneStatus"`   // 目标免疫状态
	InfectionStatus InfectionStatus `json:"infectionStatus"` // 目标感染状态
	InfectionType  InfectionType `json:"infectionType"`  // 目标感染类型
}

// Rule 隔离规则模型
type Rule struct {
	ID          string        `json:"id"`          // 规则唯一标识
	Name        string        `json:"name"`        // 规则名称
	Description string        `json:"description"` // 规则描述
	Type        RuleType      `json:"type"`        // 规则类型
	Condition   RuleCondition `json:"condition"`   // 规则条件
	Target      RuleTarget    `json:"target"`      // 约束目标
	Priority    int           `json:"priority"`    // 优先级（1-10，10 最高）
	Enabled     bool          `json:"enabled"`     // 是否启用
	CreatedAt   string        `json:"createdAt"`   // 创建时间
	UpdatedAt   string        `json:"updatedAt"`   // 更新时间
}

// RuleEvaluationResult 规则评估结果
type RuleEvaluationResult struct {
	RuleID    string   `json:"ruleId"`
	RuleName  string   `json:"ruleName"`
	Triggered bool     `json:"triggered"` // 是否触发
	AffectedBeds []string `json:"affectedBeds"` // 受影响的床位 ID
	Message   string   `json:"message"`   // 描述信息
}

// MatchesPatient 判断规则条件是否匹配患者
func (r *Rule) MatchesPatient(p *Patient) bool {
	// 检查感染类型
	if r.Condition.InfectionType != "" && !p.HasInfectionType(r.Condition.InfectionType) {
		return false
	}

	// 检查感染状态
	if r.Condition.InfectionStatus != "" && p.InfectionStatus != r.Condition.InfectionStatus {
		return false
	}

	// 检查免疫状态
	if r.Condition.ImmuneStatus != "" && p.ImmuneStatus != r.Condition.ImmuneStatus {
		return false
	}

	return true
}

// MatchesTarget 判断患者是否为规则约束目标
func (r *Rule) MatchesTarget(p *Patient) bool {
	// 检查目标免疫状态
	if r.Target.ImmuneStatus != "" && p.ImmuneStatus != r.Target.ImmuneStatus {
		return false
	}

	// 检查目标感染状态
	if r.Target.InfectionStatus != "" && p.InfectionStatus != r.Target.InfectionStatus {
		return false
	}

	// 检查目标感染类型
	if r.Target.InfectionType != "" && !p.HasInfectionType(r.Target.InfectionType) {
		return false
	}

	return true
}

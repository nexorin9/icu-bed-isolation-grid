package models

// ConflictSeverity 冲突严重程度枚举
type ConflictSeverity string

const (
	ConflictSeverityHigh   ConflictSeverity = "high"   // 高风险
	ConflictSeverityMedium ConflictSeverity = "medium" // 中风险
	ConflictSeverityLow    ConflictSeverity = "low"    // 低风险
)

// ConflictType 冲突类型枚举
type ConflictType string

const (
	ConflictTypeDistanceViolation ConflictType = "distance_violation" // 距离违规
	ConflictTypeZoneViolation     ConflictType = "zone_violation"     // 区域违规
	ConflictTypeAdjacencyRisk     ConflictType = "adjacency_risk"     // 相邻风险
	ConflictTypeExclusiveViolation ConflictType = "exclusive_violation" // 排他违规
)

// Conflict 约束冲突模型
type Conflict struct {
	ID           string          `json:"id"`           // 冲突唯一标识
	RuleID       string          `json:"ruleId"`       // 触发规则 ID
	RuleName     string          `json:"ruleName"`     // 规则名称
	Type         ConflictType    `json:"type"`         // 冲突类型
	Severity     ConflictSeverity `json:"severity"`    // 严重程度
	SourceBedID  string          `json:"sourceBedId"`  // 源床位 ID（触发规则的床位）
	TargetBedID  string          `json:"targetBedId"`  // 目标床位 ID（受影响的床位）
	SourcePatientID string       `json:"sourcePatientId"` // 源患者 ID
	TargetPatientID string       `json:"targetPatientId"` // 目标患者 ID
	Description  string          `json:"description"`  // 冲突描述
	Suggestion   string          `json:"suggestion"`   // 建议措施
	Distance     int             `json:"distance"`     // 涉及距离（如适用）
	DetectedAt   string          `json:"detectedAt"`   // 检测时间
}

// ConflictSummary 冲突摘要（用于列表显示）
type ConflictSummary struct {
	ID           string          `json:"id"`
	RuleName     string          `json:"ruleName"`
	Severity     ConflictSeverity `json:"severity"`
	SourceBedID  string          `json:"sourceBedId"`
	TargetBedID  string          `json:"targetBedId"`
	Description  string          `json:"description"`
}

// GetSummary 获取冲突摘要
func (c *Conflict) GetSummary() ConflictSummary {
	return ConflictSummary{
		ID:          c.ID,
		RuleName:    c.RuleName,
		Severity:    c.Severity,
		SourceBedID: c.SourceBedID,
		TargetBedID: c.TargetBedID,
		Description: c.Description,
	}
}

// IsHighSeverity 判断是否高风险
func (c *Conflict) IsHighSeverity() bool {
	return c.Severity == ConflictSeverityHigh
}

// InvolvesBed 判断冲突是否涉及指定床位
func (c *Conflict) InvolvesBed(bedID string) bool {
	return c.SourceBedID == bedID || c.TargetBedID == bedID
}

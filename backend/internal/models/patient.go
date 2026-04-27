package models

// InfectionStatus 感染状态枚举
type InfectionStatus string

const (
	InfectionNone       InfectionStatus = "none"       // 无感染
	InfectionSuspected  InfectionStatus = "suspected"  // 疑似感染
	InfectionConfirmed  InfectionStatus = "confirmed"  // 确诊感染
	InfectionColonized  InfectionStatus = "colonized"  // 定植状态
	InfectionCleared    InfectionStatus = "cleared"    // 已清除
)

// ImmuneStatus 免疫状态枚举
type ImmuneStatus string

const (
	ImmuneNormal      ImmuneStatus = "normal"      // 正常
	ImmuneSuppressed  ImmuneStatus = "suppressed" // 免疫抑制
	ImmuneCompromised ImmuneStatus = "compromised" // 免疫缺陷
)

// InfectionType 感染类型
type InfectionType string

const (
	InfectionTypeMRSA   InfectionType = "MRSA"   // 耐甲氧西林金黄色葡萄球菌
	InfectionTypeVRE    InfectionType = "VRE"    // 耐万古霉素肠球菌
	InfectionTypeCRE    InfectionType = "CRE"    // 耐碳青霉烯肠杆菌
	InfectionTypeCDiff  InfectionType = "CDiff"  // 艰难梭菌
	InfectionTypeESBL   InfectionType = "ESBL"   // 超广谱β-内酰胺酶
	InfectionTypeMDR    InfectionType = "MDR"    // 多重耐药
	InfectionTypeOther  InfectionType = "Other"  // 其他
)

// Patient 患者模型
type Patient struct {
	ID             string          `json:"id"`             // 患者唯一标识
	Name           string          `json:"name"`           // 患者姓名
	Gender         string          `json:"gender"`         // 性别（M/F）
	Age            int             `json:"age"`            // 年龄
	InfectionStatus InfectionStatus `json:"infectionStatus"` // 感染状态
	InfectionTypes []InfectionType `json:"infectionTypes"`  // 感染类型列表
	ImmuneStatus   ImmuneStatus    `json:"immuneStatus"`   // 免疫状态
	CurrentBedID   string          `json:"currentBedId"`   // 当前床位 ID
	AdmissionTime  string          `json:"admissionTime"`  // 入住时间（ISO 8601）
	IsolationLevel int             `json:"isolationLevel"` // 隔离级别（1-3，3 最高）
	Notes          string          `json:"notes"`          // 备注
}

// PatientSummary 患者摘要（用于列表显示）
type PatientSummary struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	InfectionStatus InfectionStatus `json:"infectionStatus"`
	ImmuneStatus   ImmuneStatus    `json:"immuneStatus"`
	CurrentBedID   string          `json:"currentBedId"`
}

// HasInfection 判断患者是否有感染
func (p *Patient) HasInfection() bool {
	return p.InfectionStatus == InfectionConfirmed || p.InfectionStatus == InfectionColonized
}

// IsImmuneSuppressed 判断患者是否免疫抑制
func (p *Patient) IsImmuneSuppressed() bool {
	return p.ImmuneStatus == ImmuneSuppressed || p.ImmuneStatus == ImmuneCompromised
}

// HasInfectionType 判断患者是否有特定感染类型
func (p *Patient) HasInfectionType(t InfectionType) bool {
	for _, it := range p.InfectionTypes {
		if it == t {
			return true
		}
	}
	return false
}

// GetSummary 获取患者摘要
func (p *Patient) GetSummary() PatientSummary {
	return PatientSummary{
		ID:             p.ID,
		Name:           p.Name,
		InfectionStatus: p.InfectionStatus,
		ImmuneStatus:   p.ImmuneStatus,
		CurrentBedID:   p.CurrentBedID,
	}
}

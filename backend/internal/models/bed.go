package models

// BedStatus 床位状态枚举
type BedStatus string

const (
	BedStatusEmpty    BedStatus = "empty"    // 空床
	BedStatusOccupied BedStatus = "occupied" // 已占用
	BedStatusReserved BedStatus = "reserved" // 预留
	BedStatusCleaning BedStatus = "cleaning" // 清洁中
	BedStatusBlocked  BedStatus = "blocked"  // 封锁（设备故障等）
)

// Bed 床位模型
type Bed struct {
	ID       string    `json:"id"`        // 床位唯一标识（如 "A01", "B12"）
	Row      int       `json:"row"`       // 行号（从 0 开始）
	Col      int       `json:"col"`       // 列号（从 0 开始）
	Status   BedStatus `json:"status"`    // 床位状态
	PatientID string   `json:"patientId"` // 当前患者 ID（空床时为空字符串）
	Zone     string    `json:"zone"`      // 区域标识（如 "A区", "B区"）
	Notes    string    `json:"notes"`     // 备注
}

// BedPosition 床位位置（用于距离计算）
type BedPosition struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// GetPosition 获取床位位置
func (b *Bed) GetPosition() BedPosition {
	return BedPosition{Row: b.Row, Col: b.Col}
}

// IsEmpty 判断床位是否为空
func (b *Bed) IsEmpty() bool {
	return b.Status == BedStatusEmpty
}

// CanAssign 判断床位是否可以分配患者
func (b *Bed) CanAssign() bool {
	return b.Status == BedStatusEmpty || b.Status == BedStatusReserved
}

package models

import (
	"fmt"
)

// Grid 床位网格模型
type Grid struct {
	Rows       int             `json:"rows"`       // 行数
	Cols       int             `json:"cols"`       // 列数
	Beds       [][]Bed         `json:"beds"`       // 床位二维数组
	ZoneLabels []string        `json:"zoneLabels"` // 区域标签（每行对应区域）
	CreatedAt  string          `json:"createdAt"`  // 创建时间
	UpdatedAt  string          `json:"updatedAt"`  // 更新时间
}

// GridConfig 网格配置
type GridConfig struct {
	Rows       int      `json:"rows"`       // 行数
	Cols       int      `json:"cols"`       // 列数
	ZoneLabels []string `json:"zoneLabels"` // 区域标签
}

// GridState 网格状态（用于 API 响应）
type GridState struct {
	Rows        int               `json:"rows"`
	Cols        int               `json:"cols"`
	Beds        []Bed             `json:"beds"`        // 扁平化的床位列表
	Conflicts   []ConflictSummary `json:"conflicts"`   // 当前冲突列表
	AlertCount  int               `json:"alertCount"`  // 预警数量
	UpdatedAt   string            `json:"updatedAt"`
}

// NewGrid 创建新网格
func NewGrid(rows, cols int) *Grid {
	beds := make([][]Bed, rows)
	for i := 0; i < rows; i++ {
		beds[i] = make([]Bed, cols)
		for j := 0; j < cols; j++ {
			// 生成床位 ID（如 A01, A02, B01...）
			zone := string(rune('A' + i))
			beds[i][j] = Bed{
				ID:       zone + padNumber(j+1, 2),
				Row:      i,
				Col:      j,
				Status:   BedStatusEmpty,
				PatientID: "",
				Zone:     zone + "区",
				Notes:    "",
			}
		}
	}

	return &Grid{
		Rows:       rows,
		Cols:       cols,
		Beds:       beds,
		ZoneLabels: generateZoneLabels(rows),
		CreatedAt:  "",
		UpdatedAt:  "",
	}
}

// GetBed 获取指定位置的床位
func (g *Grid) GetBed(row, col int) *Bed {
	if row < 0 || row >= g.Rows || col < 0 || col >= g.Cols {
		return nil
	}
	return &g.Beds[row][col]
}

// GetBedByID 根据 ID 获取床位
func (g *Grid) GetBedByID(id string) *Bed {
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			if g.Beds[i][j].ID == id {
				return &g.Beds[i][j]
			}
		}
	}
	return nil
}

// GetAllBeds 获取所有床位（扁平化）
func (g *Grid) GetAllBeds() []Bed {
	beds := make([]Bed, 0, g.Rows*g.Cols)
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			beds = append(beds, g.Beds[i][j])
		}
	}
	return beds
}

// GetOccupiedBeds 获取所有已占用床位
func (g *Grid) GetOccupiedBeds() []Bed {
	beds := make([]Bed, 0)
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			if g.Beds[i][j].Status == BedStatusOccupied {
				beds = append(beds, g.Beds[i][j])
			}
		}
	}
	return beds
}

// GetBedsInRadius 获取指定床位周围一定半径内的所有床位
func (g *Grid) GetBedsInRadius(centerRow, centerCol, radius int) []Bed {
	beds := make([]Bed, 0)
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			dist := calculateManhattanDistance(centerRow, centerCol, i, j)
			if dist > 0 && dist <= radius { // 排除自身
				beds = append(beds, g.Beds[i][j])
			}
		}
	}
	return beds
}

// padNumber 数字补零
func padNumber(n, width int) string {
	s := fmt.Sprintf("%d", n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// generateZoneLabels 生成区域标签
func generateZoneLabels(rows int) []string {
	labels := make([]string, rows)
	for i := 0; i < rows; i++ {
		labels[i] = string(rune('A' + i)) + "区"
	}
	return labels
}

// calculateManhattanDistance 计算曼哈顿距离
func calculateManhattanDistance(r1, c1, r2, c2 int) int {
	dr := r1 - r2
	if dr < 0 {
		dr = -dr
	}
	dc := c1 - c2
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}

// CalculateEuclideanDistance 计算欧几里得距离（用于更精确的距离计算）
func CalculateEuclideanDistance(r1, c1, r2, c2 int) float64 {
	dr := float64(r1 - r2)
	dc := float64(c1 - c2)
	// 简化版：不使用 math.Sqrt 避免导入 math 包
	return dr*dr + dc*dc // 返回距离平方，比较时用平方即可
}

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/services"
)

// GridHandler 网格处理器
type GridHandler struct {
	bedService      *services.BedService
	constraintService *services.ConstraintService
}

// NewGridHandler 创建网格处理器
func NewGridHandler(bedService *services.BedService, constraintService *services.ConstraintService) *GridHandler {
	return &GridHandler{
		bedService:      bedService,
		constraintService: constraintService,
	}
}

// GetGrid 获取网格配置和状态
// GET /api/grid
func (h *GridHandler) GetGrid(c *gin.Context) {
	grid := h.bedService.GetGrid()
	if grid == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"initialized": false,
				"message":     "网格未初始化",
			},
		})
		return
	}

	// 获取床位列表
	beds, _ := h.bedService.GetAllBeds()

	// 获取冲突信息
	conflicts := h.constraintService.CollectConflicts()

	// 获取统计信息
	stats := h.bedService.GetStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"initialized": true,
			"rows":        grid.Rows,
			"cols":        grid.Cols,
			"zoneLabels":  grid.ZoneLabels,
			"beds":        beds,
			"bedCount":    len(beds),
			"conflicts":   conflicts,
			"conflictCount": len(conflicts),
			"statistics":  stats,
			"createdAt":   grid.CreatedAt,
			"updatedAt":   grid.UpdatedAt,
		},
	})
}

// InitGridRequest 初始化网格请求
type InitGridRequest struct {
	Rows       int      `json:"rows" binding:"required,min=1,max=26"`
	Cols       int      `json:"cols" binding:"required,min=1,max=99"`
	ZoneLabels []string `json:"zoneLabels"`
}

// InitGrid 初始化网格
// POST /api/grid/init
func (h *GridHandler) InitGrid(c *gin.Context) {
	var req InitGridRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 验证行列数
	if req.Rows <= 0 || req.Rows > 26 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "行数必须在 1-26 之间",
		})
		return
	}
	if req.Cols <= 0 || req.Cols > 99 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "列数必须在 1-99 之间",
		})
		return
	}

	// 初始化网格
	var err error
	if len(req.ZoneLabels) > 0 {
		err = h.bedService.InitGridWithConfig(req.Rows, req.Cols, req.ZoneLabels)
	} else {
		err = h.bedService.InitGrid(req.Rows, req.Cols)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "初始化网格失败: " + err.Error(),
		})
		return
	}

	// 获取新网格信息
	grid := h.bedService.GetGrid()
	beds, _ := h.bedService.GetAllBeds()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "网格初始化成功",
		"data": gin.H{
			"rows":       grid.Rows,
			"cols":       grid.Cols,
			"zoneLabels": grid.ZoneLabels,
			"bedCount":   len(beds),
			"createdAt":  grid.CreatedAt,
		},
	})
}

// ResetGrid 重置网格状态
// POST /api/grid/reset
func (h *GridHandler) ResetGrid(c *gin.Context) {
	err := h.bedService.ResetGrid()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 获取重置后的网格信息
	grid := h.bedService.GetGrid()
	stats := h.bedService.GetStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "网格已重置",
		"data": gin.H{
			"rows":       grid.Rows,
			"cols":       grid.Cols,
			"zoneLabels": grid.ZoneLabels,
			"statistics": stats,
			"updatedAt":  grid.UpdatedAt,
		},
	})
}

// GetGridStatistics 获取网格统计信息
// GET /api/grid/statistics
func (h *GridHandler) GetGridStatistics(c *gin.Context) {
	stats := h.bedService.GetStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetGridConfig 获取网格配置（不含床位详情）
// GET /api/grid/config
func (h *GridHandler) GetGridConfig(c *gin.Context) {
	grid := h.bedService.GetGrid()
	if grid == nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"initialized": false,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"initialized": true,
			"rows":        grid.Rows,
			"cols":        grid.Cols,
			"zoneLabels":  grid.ZoneLabels,
			"createdAt":   grid.CreatedAt,
			"updatedAt":   grid.UpdatedAt,
		},
	})
}

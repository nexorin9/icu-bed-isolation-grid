package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// ConflictHandler 冲突处理器
type ConflictHandler struct {
	constraintService *services.ConstraintService
	alertService      *services.AlertService
}

// NewConflictHandler 创建冲突处理器
func NewConflictHandler(constraintService *services.ConstraintService, alertService *services.AlertService) *ConflictHandler {
	return &ConflictHandler{
		constraintService: constraintService,
		alertService:      alertService,
	}
}

// GetAllConflicts 获取当前所有冲突
// GET /api/conflicts
func (h *ConflictHandler) GetAllConflicts(c *gin.Context) {
	// 先检测冲突
	conflicts := h.constraintService.CheckAllRules()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    conflicts,
		"count":   len(conflicts),
	})
}

// GetConflictsByBed 获取指定床位的冲突
// GET /api/conflicts/bed/:id
func (h *ConflictHandler) GetConflictsByBed(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	// 先检测所有冲突
	h.constraintService.CheckAllRules()

	// 获取指定床位的冲突
	conflicts := h.constraintService.GetConflictsByBed(bedID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    conflicts,
		"count":   len(conflicts),
		"bedId":   bedID,
	})
}

// GetConflictStatistics 获取冲突统计信息
// GET /api/conflicts/statistics
func (h *ConflictHandler) GetConflictStatistics(c *gin.Context) {
	// 先检测冲突
	h.constraintService.CheckAllRules()

	stats := h.constraintService.GetConflictStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetConflictsBySeverity 按严重程度获取冲突
// GET /api/conflicts/severity/:severity
func (h *ConflictHandler) GetConflictsBySeverity(c *gin.Context) {
	severityStr := c.Param("severity")
	if severityStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "严重程度不能为空",
		})
		return
	}

	// 转换严重程度
	var severity models.ConflictSeverity
	switch severityStr {
	case "high":
		severity = models.ConflictSeverityHigh
	case "medium":
		severity = models.ConflictSeverityMedium
	case "low":
		severity = models.ConflictSeverityLow
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的严重程度，可选值: high, medium, low",
		})
		return
	}

	// 先检测所有冲突
	h.constraintService.CheckAllRules()

	// 获取指定严重程度的冲突
	conflicts := h.constraintService.GetConflictsBySeverity(severity)

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"data":     conflicts,
		"count":    len(conflicts),
		"severity": severityStr,
	})
}

// GetHighSeverityConflicts 获取高风险冲突
// GET /api/conflicts/high
func (h *ConflictHandler) GetHighSeverityConflicts(c *gin.Context) {
	// 先检测所有冲突
	h.constraintService.CheckAllRules()

	conflicts := h.constraintService.GetHighSeverityConflicts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    conflicts,
		"count":   len(conflicts),
	})
}

// ClearConflicts 清除所有冲突
// DELETE /api/conflicts
func (h *ConflictHandler) ClearConflicts(c *gin.Context) {
	h.constraintService.ClearConflicts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "所有冲突已清除",
	})
}

// CheckPotentialAssignmentRequest 检查潜在分配请求
type CheckPotentialAssignmentRequest struct {
	BedID   string          `json:"bedId" binding:"required"`
	Patient models.Patient  `json:"patient" binding:"required"`
}

// CheckPotentialAssignment 检查潜在的患者分配是否会产生冲突
// POST /api/conflicts/check-assignment
func (h *ConflictHandler) CheckPotentialAssignment(c *gin.Context) {
	var req CheckPotentialAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 检查潜在冲突
	conflicts := h.constraintService.CheckPotentialAssignment(req.BedID, &req.Patient)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"bedId":     req.BedID,
			"patientId": req.Patient.ID,
			"conflicts": conflicts,
			"hasRisk":   len(conflicts) > 0,
		},
		"conflictCount": len(conflicts),
	})
}

// GetAllAlerts 获取当前预警列表
// GET /api/alerts
func (h *ConflictHandler) GetAllAlerts(c *gin.Context) {
	// 生成预警
	alerts := h.alertService.GenerateAlerts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    alerts,
		"count":   len(alerts),
	})
}

// GetActiveAlerts 获取活跃预警
// GET /api/alerts/active
func (h *ConflictHandler) GetActiveAlerts(c *gin.Context) {
	alerts := h.alertService.GetActiveAlerts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    alerts,
		"count":   len(alerts),
	})
}

// GetHighAlerts 获取高风险预警
// GET /api/alerts/high
func (h *ConflictHandler) GetHighAlerts(c *gin.Context) {
	alerts := h.alertService.GetHighAlerts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    alerts,
		"count":   len(alerts),
	})
}

// GetAlertsByLevel 按级别获取预警
// GET /api/alerts/level/:level
func (h *ConflictHandler) GetAlertsByLevel(c *gin.Context) {
	levelStr := c.Param("level")
	if levelStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "预警级别不能为空",
		})
		return
	}

	// 转换预警级别
	var level services.AlertLevel
	switch levelStr {
	case "high":
		level = services.AlertLevelHigh
	case "medium":
		level = services.AlertLevelMedium
	case "low":
		level = services.AlertLevelLow
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的预警级别，可选值: high, medium, low",
		})
		return
	}

	alerts := h.alertService.GetAlertsByLevel(level)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    alerts,
		"count":   len(alerts),
		"level":   levelStr,
	})
}

// GetAlertByID 根据ID获取预警
// GET /api/alerts/:id
func (h *ConflictHandler) GetAlertByID(c *gin.Context) {
	alertID := c.Param("id")
	if alertID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "预警 ID 不能为空",
		})
		return
	}

	alert := h.alertService.GetAlertByID(alertID)
	if alert == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "预警不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    alert,
	})
}

// GetAlertSummary 获取预警摘要
// GET /api/alerts/summary
func (h *ConflictHandler) GetAlertSummary(c *gin.Context) {
	summary := h.alertService.GetAlertSummary()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}

// AcknowledgeAlertRequest 确认预警请求
type AcknowledgeAlertRequest struct {
	AcknowledgedBy string `json:"acknowledgedBy"`
}

// AcknowledgeAlert 确认预警
// PUT /api/alerts/:id/acknowledge
func (h *ConflictHandler) AcknowledgeAlert(c *gin.Context) {
	alertID := c.Param("id")
	if alertID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "预警 ID 不能为空",
		})
		return
	}

	var req AcknowledgeAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有提供确认人，使用默认值
		req.AcknowledgedBy = "system"
	}

	err := h.alertService.AcknowledgeAlert(alertID, req.AcknowledgedBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	alert := h.alertService.GetAlertByID(alertID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "预警已确认",
		"data":    alert,
	})
}

// IgnoreAlert 忽略预警
// PUT /api/alerts/:id/ignore
func (h *ConflictHandler) IgnoreAlert(c *gin.Context) {
	alertID := c.Param("id")
	if alertID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "预警 ID 不能为空",
		})
		return
	}

	err := h.alertService.IgnoreAlert(alertID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	alert := h.alertService.GetAlertByID(alertID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "预警已忽略",
		"data":    alert,
	})
}

// ResolveAlert 解决预警
// PUT /api/alerts/:id/resolve
func (h *ConflictHandler) ResolveAlert(c *gin.Context) {
	alertID := c.Param("id")
	if alertID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "预警 ID 不能为空",
		})
		return
	}

	err := h.alertService.ResolveAlert(alertID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	alert := h.alertService.GetAlertByID(alertID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "预警已解决",
		"data":    alert,
	})
}

// RefreshAlerts 刷新预警
// POST /api/alerts/refresh
func (h *ConflictHandler) RefreshAlerts(c *gin.Context) {
	alerts := h.alertService.RefreshAlerts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "预警已刷新",
		"data":    alerts,
		"count":   len(alerts),
	})
}

// ClearAlerts 清除所有预警
// DELETE /api/alerts
func (h *ConflictHandler) ClearAlerts(c *gin.Context) {
	h.alertService.ClearAlerts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "所有预警已清除",
	})
}

// CheckAndAlert 检测冲突并返回预警（用于实时监控）
// GET /api/alerts/check
func (h *ConflictHandler) CheckAndAlert(c *gin.Context) {
	alerts, hasHighAlert := h.alertService.CheckAndAlert()

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"data":        alerts,
		"count":       len(alerts),
		"hasHighRisk": hasHighAlert,
	})
}

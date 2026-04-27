package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// AuditHandler 审计日志处理器
type AuditHandler struct {
	auditService *services.AuditService
}

// NewAuditHandler 创建审计日志处理器
func NewAuditHandler(auditService *services.AuditService) *AuditHandler {
	return &AuditHandler{
		auditService: auditService,
	}
}

// GetAllLogs 获取所有日志
// GET /api/audit-logs
func (h *AuditHandler) GetAllLogs(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 100
	}

	logs := h.auditService.GetAllLogs(limit)

	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"count": len(logs),
	})
}

// GetLogByID 获取单个日志
// GET /api/audit-logs/:id
func (h *AuditHandler) GetLogByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "日志 ID 不能为空"})
		return
	}

	log := h.auditService.GetLog(id)
	if log == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "日志不存在"})
		return
	}

	c.JSON(http.StatusOK, log)
}

// GetLogsByFilter 根据筛选条件获取日志
// GET /api/audit-logs/filter
func (h *AuditHandler) GetLogsByFilter(c *gin.Context) {
	filter := models.AuditLogFilter{}

	// 解析操作类型
	if action := c.Query("action"); action != "" {
		filter.Action = models.AuditAction(action)
	}

	// 解析时间范围
	if startTimeStr := c.Query("startTime"); startTimeStr != "" {
		startTime, err := time.Parse(time.RFC3339, startTimeStr)
		if err == nil {
			filter.StartTime = &startTime
		}
	}
	if endTimeStr := c.Query("endTime"); endTimeStr != "" {
		endTime, err := time.Parse(time.RFC3339, endTimeStr)
		if err == nil {
			filter.EndTime = &endTime
		}
	}

	// 解析床位 ID
	if bedID := c.Query("bedId"); bedID != "" {
		filter.BedID = bedID
	}

	// 解析患者 ID
	if patientID := c.Query("patientId"); patientID != "" {
		filter.PatientID = patientID
	}

	// 解析分页参数
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil && limit > 0 {
			filter.Limit = limit
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	logs := h.auditService.GetLogsByFilter(filter)

	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"count": len(logs),
	})
}

// GetLogsByBed 获取床位相关日志
// GET /api/audit-logs/bed/:id
func (h *AuditHandler) GetLogsByBed(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "床位 ID 不能为空"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	logs := h.auditService.GetLogsByBed(bedID, limit)

	c.JSON(http.StatusOK, gin.H{
		"logs":   logs,
		"count":  len(logs),
		"bedId":  bedID,
	})
}

// GetLogsByPatient 获取患者相关日志
// GET /api/audit-logs/patient/:id
func (h *AuditHandler) GetLogsByPatient(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "患者 ID 不能为空"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	logs := h.auditService.GetLogsByPatient(patientID, limit)

	c.JSON(http.StatusOK, gin.H{
		"logs":      logs,
		"count":     len(logs),
		"patientId": patientID,
	})
}

// GetLogsByAction 获取指定操作类型的日志
// GET /api/audit-logs/action/:action
func (h *AuditHandler) GetLogsByAction(c *gin.Context) {
	action := c.Param("action")
	if action == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "操作类型不能为空"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	logs := h.auditService.GetLogsByAction(models.AuditAction(action), limit)

	c.JSON(http.StatusOK, gin.H{
		"logs":   logs,
		"count":  len(logs),
		"action": action,
	})
}

// GetRecentLogs 获取最近日志
// GET /api/audit-logs/recent
func (h *AuditHandler) GetRecentLogs(c *gin.Context) {
	countStr := c.DefaultQuery("count", "20")
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 {
		count = 20
	}

	logs := h.auditService.GetRecentLogs(count)

	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"count": len(logs),
	})
}

// GetStatistics 获取统计信息
// GET /api/audit-logs/statistics
func (h *AuditHandler) GetStatistics(c *gin.Context) {
	stats := h.auditService.GetStatistics()

	c.JSON(http.StatusOK, stats)
}

// ClearLogs 清除所有日志
// DELETE /api/audit-logs
func (h *AuditHandler) ClearLogs(c *gin.Context) {
	err := h.auditService.ClearLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "日志已清除",
	})
}

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"icu-bed-isolation-grid/internal/services"
)

// BackupHandler 备份处理器
type BackupHandler struct {
	backupService *services.BackupService
}

// NewBackupHandler 创建备份处理器
func NewBackupHandler(backupService *services.BackupService) *BackupHandler {
	return &BackupHandler{
		backupService: backupService,
	}
}

// CreateBackup 创建备份
// POST /api/backup
func (h *BackupHandler) CreateBackup(c *gin.Context) {
	var req struct {
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有提供 JSON body，使用默认描述
		req.Description = "手动备份"
	}

	info, err := h.backupService.CreateBackup(req.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    info,
	})
}

// GetAllBackups 获取所有备份列表
// GET /api/backup
func (h *BackupHandler) GetAllBackups(c *gin.Context) {
	backups, err := h.backupService.GetAllBackups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    backups,
		"count":   len(backups),
	})
}

// GetBackupByID 获取单个备份信息
// GET /api/backup/:id
func (h *BackupHandler) GetBackupByID(c *gin.Context) {
	backupID := c.Param("id")

	info, err := h.backupService.GetBackup(backupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	if info == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "备份不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    info,
	})
}

// DownloadBackup 下载备份文件
// GET /api/backup/:id/download
func (h *BackupHandler) DownloadBackup(c *gin.Context) {
	backupID := c.Param("id")

	data, err := h.backupService.DownloadBackup(backupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 设置下载头
	filename := backupID + ".json"
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/json")
	c.Data(http.StatusOK, "application/json", data)
}

// RestoreBackup 从备份恢复
// POST /api/restore
func (h *BackupHandler) RestoreBackup(c *gin.Context) {
	var req struct {
		BackupID string `json:"backupId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "请提供备份 ID",
		})
		return
	}

	err := h.backupService.RestoreBackup(req.BackupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "恢复成功",
	})
}

// DeleteBackup 删除备份
// DELETE /api/backup/:id
func (h *BackupHandler) DeleteBackup(c *gin.Context) {
	backupID := c.Param("id")

	err := h.backupService.DeleteBackup(backupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "删除成功",
	})
}

// GetBackupStatistics 获取备份统计信息
// GET /api/backup/statistics
func (h *BackupHandler) GetBackupStatistics(c *gin.Context) {
	stats, err := h.backupService.GetBackupStatistics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

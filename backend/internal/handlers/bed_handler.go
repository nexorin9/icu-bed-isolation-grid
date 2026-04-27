package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// BedHandler 床位处理器
type BedHandler struct {
	bedService       *services.BedService
	websocketHandler *WebSocketHandler
	cache            *services.Cache
}

// NewBedHandler 创建床位处理器
func NewBedHandler(bedService *services.BedService, wsHandler *WebSocketHandler, cache *services.Cache) *BedHandler {
	return &BedHandler{
		bedService:       bedService,
		websocketHandler: wsHandler,
		cache:            cache,
	}
}

// GetAllBeds 获取所有床位
// GET /api/beds
func (h *BedHandler) GetAllBeds(c *gin.Context) {
	// 尝试从缓存获取
	if h.cache != nil {
		if data, ok := h.cache.Get(services.CacheKeyBeds); ok {
			beds := data.([]models.Bed)
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    beds,
				"count":   len(beds),
				"cached":  true,
			})
			return
		}
	}

	beds, err := h.bedService.GetAllBeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 缓存结果
	if h.cache != nil {
		h.cache.Set(services.CacheKeyBeds, beds)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    beds,
		"count":   len(beds),
	})
}

// GetBedByID 获取单个床位
// GET /api/beds/:id
func (h *BedHandler) GetBedByID(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	bed, err := h.bedService.GetBed(bedID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 获取床位上的患者信息
	patient, _ := h.bedService.GetPatientByBed(bedID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"bed":     bed,
			"patient": patient,
		},
	})
}

// AssignPatientRequest 分配患者请求
type AssignPatientRequest struct {
	PatientID string `json:"patientId" binding:"required"`
}

// AssignPatient 分配患者到床位
// POST /api/beds/:id/patient
func (h *BedHandler) AssignPatient(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	var req AssignPatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 根据患者 ID 分配到床位
	err := h.bedService.AssignPatientByID(bedID, req.PatientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 获取更新后的床位信息
	bed, _ := h.bedService.GetBed(bedID)
	patient, _ := h.bedService.GetPatientByBed(bedID)

	// 清除相关缓存
	if h.cache != nil {
		h.cache.Delete(services.CacheKeyBeds)
		h.cache.Delete(services.CacheKeyStatistics)
		h.cache.ClearByPrefix(services.CacheKeyBedPrefix)
	}

	// 广播 WebSocket 更新
	if h.websocketHandler != nil {
		h.websocketHandler.BroadcastBedUpdate(bedID, "assign", gin.H{
			"bed":     bed,
			"patient": patient,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "患者已成功分配到床位",
		"data": gin.H{
			"bed":     bed,
			"patient": patient,
		},
	})
}

// AssignPatientWithInfoRequest 带患者信息的分配请求
type AssignPatientWithInfoRequest struct {
	ID              string                 `json:"id" binding:"required"`
	Name            string                 `json:"name"`
	Gender          string                 `json:"gender"`
	Age             int                    `json:"age"`
	InfectionStatus models.InfectionStatus `json:"infectionStatus"`
	InfectionTypes  []models.InfectionType `json:"infectionTypes"`
	ImmuneStatus    models.ImmuneStatus    `json:"immuneStatus"`
	IsolationLevel  int                    `json:"isolationLevel"`
	Notes           string                 `json:"notes"`
}

// AssignPatientWithInfo 分配新患者到床位（同时创建患者）
// POST /api/beds/:id/patient/new
func (h *BedHandler) AssignPatientWithInfo(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	var req AssignPatientWithInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 创建患者对象
	patient := &models.Patient{
		ID:              req.ID,
		Name:            req.Name,
		Gender:          req.Gender,
		Age:             req.Age,
		InfectionStatus: req.InfectionStatus,
		InfectionTypes:  req.InfectionTypes,
		ImmuneStatus:    req.ImmuneStatus,
		IsolationLevel:  req.IsolationLevel,
		Notes:           req.Notes,
	}

	// 设置默认值
	if patient.InfectionStatus == "" {
		patient.InfectionStatus = models.InfectionNone
	}
	if patient.ImmuneStatus == "" {
		patient.ImmuneStatus = models.ImmuneNormal
	}

	// 分配患者到床位
	err := h.bedService.AssignPatient(bedID, patient)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 获取更新后的床位信息
	bed, _ := h.bedService.GetBed(bedID)

	// 清除相关缓存
	if h.cache != nil {
		h.cache.Delete(services.CacheKeyBeds)
		h.cache.Delete(services.CacheKeyStatistics)
		h.cache.ClearByPrefix(services.CacheKeyBedPrefix)
	}

	// 广播 WebSocket 更新
	if h.websocketHandler != nil {
		h.websocketHandler.BroadcastBedUpdate(bedID, "assign_new", gin.H{
			"bed":     bed,
			"patient": patient,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "患者已成功创建并分配到床位",
		"data": gin.H{
			"bed":     bed,
			"patient": patient,
		},
	})
}

// RemovePatient 移除床位上的患者
// DELETE /api/beds/:id/patient
func (h *BedHandler) RemovePatient(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	patient, err := h.bedService.RemovePatient(bedID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 获取更新后的床位信息
	bed, _ := h.bedService.GetBed(bedID)

	// 清除相关缓存
	if h.cache != nil {
		h.cache.Delete(services.CacheKeyBeds)
		h.cache.Delete(services.CacheKeyStatistics)
		h.cache.ClearByPrefix(services.CacheKeyBedPrefix)
	}

	// 广播 WebSocket 更新
	if h.websocketHandler != nil {
		h.websocketHandler.BroadcastBedUpdate(bedID, "remove", gin.H{
			"bed":     bed,
			"patient": patient,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "患者已从床位移除",
		"data": gin.H{
			"bed":     bed,
			"patient": patient,
		},
	})
}

// UpdateBedStatusRequest 更新床位状态请求
type UpdateBedStatusRequest struct {
	Status models.BedStatus `json:"status" binding:"required"`
}

// UpdateBedStatus 更新床位状态
// PUT /api/beds/:id/status
func (h *BedHandler) UpdateBedStatus(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	var req UpdateBedStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	err := h.bedService.UpdateBedStatus(bedID, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	bed, _ := h.bedService.GetBed(bedID)

	// 清除相关缓存
	if h.cache != nil {
		h.cache.Delete(services.CacheKeyBeds)
		h.cache.Delete(services.CacheKeyStatistics)
		h.cache.ClearByPrefix(services.CacheKeyBedPrefix)
	}

	// 广播 WebSocket 更新
	if h.websocketHandler != nil {
		h.websocketHandler.BroadcastBedUpdate(bedID, "status_update", bed)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "床位状态已更新",
		"data":    bed,
	})
}

// UpdateBedNotesRequest 更新床位备注请求
type UpdateBedNotesRequest struct {
	Notes string `json:"notes"`
}

// UpdateBedNotes 更新床位备注
// PUT /api/beds/:id/notes
func (h *BedHandler) UpdateBedNotes(c *gin.Context) {
	bedID := c.Param("id")
	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	var req UpdateBedNotesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	err := h.bedService.UpdateBedNotes(bedID, req.Notes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	bed, _ := h.bedService.GetBed(bedID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "床位备注已更新",
		"data":    bed,
	})
}

// GetBedsInRadius 获取指定床位周围半径内的床位
// GET /api/beds/:id/radius/:radius
func (h *BedHandler) GetBedsInRadius(c *gin.Context) {
	bedID := c.Param("id")
	radiusStr := c.Param("radius")

	if bedID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "床位 ID 不能为空",
		})
		return
	}

	// 解析半径参数，默认为 1
	radius := 1
	if radiusStr != "" {
		if r, err := strconv.Atoi(radiusStr); err == nil && r > 0 {
			radius = r
		}
	}

	beds, err := h.bedService.GetBedsInRadius(bedID, radius)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    beds,
		"count":   len(beds),
	})
}

// GetBedStatistics 获取床位统计信息
// GET /api/beds/statistics
func (h *BedHandler) GetBedStatistics(c *gin.Context) {
	stats := h.bedService.GetStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetEmptyBeds 获取所有空床位
// GET /api/beds/empty
func (h *BedHandler) GetEmptyBeds(c *gin.Context) {
	beds, err := h.bedService.GetEmptyBeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    beds,
		"count":   len(beds),
	})
}

// GetOccupiedBeds 获取所有已占用床位
// GET /api/beds/occupied
func (h *BedHandler) GetOccupiedBeds(c *gin.Context) {
	beds, err := h.bedService.GetOccupiedBeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    beds,
		"count":   len(beds),
	})
}

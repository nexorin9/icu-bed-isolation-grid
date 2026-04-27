package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// PatientHandler 患者处理器
type PatientHandler struct {
	patientService *services.PatientService
}

// NewPatientHandler 创建患者处理器
func NewPatientHandler(patientService *services.PatientService) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
	}
}

// GetAllPatients 获取所有患者
// GET /api/patients
func (h *PatientHandler) GetAllPatients(c *gin.Context) {
	patients := h.patientService.GetAllPatients()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
	})
}

// GetPatientByID 获取单个患者
// GET /api/patients/:id
func (h *PatientHandler) GetPatientByID(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	patient, err := h.patientService.GetPatient(patientID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patient,
	})
}

// CreatePatientRequest 创建患者请求
type CreatePatientRequest struct {
	ID              string                 `json:"id" binding:"required"`
	Name            string                 `json:"name" binding:"required"`
	Gender          string                 `json:"gender"`
	Age             int                    `json:"age"`
	InfectionStatus models.InfectionStatus `json:"infectionStatus"`
	InfectionTypes  []models.InfectionType `json:"infectionTypes"`
	ImmuneStatus    models.ImmuneStatus    `json:"immuneStatus"`
	IsolationLevel  int                    `json:"isolationLevel"`
	Notes           string                 `json:"notes"`
	CurrentBedID    string                 `json:"currentBedId"`
}

// CreatePatient 创建患者
// POST /api/patients
func (h *PatientHandler) CreatePatient(c *gin.Context) {
	var req CreatePatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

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
		CurrentBedID:    req.CurrentBedID,
	}

	if err := h.patientService.CreatePatient(patient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "患者创建成功",
		"data":    patient,
	})
}

// UpdatePatientRequest 更新患者请求
type UpdatePatientRequest struct {
	Name            string                 `json:"name"`
	Gender          string                 `json:"gender"`
	Age             int                    `json:"age"`
	InfectionStatus models.InfectionStatus `json:"infectionStatus"`
	InfectionTypes  []models.InfectionType `json:"infectionTypes"`
	ImmuneStatus    models.ImmuneStatus    `json:"immuneStatus"`
	IsolationLevel  int                    `json:"isolationLevel"`
	Notes           string                 `json:"notes"`
	CurrentBedID    string                 `json:"currentBedId"`
}

// UpdatePatient 更新患者信息
// PUT /api/patients/:id
func (h *PatientHandler) UpdatePatient(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	var req UpdatePatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	updates := make(map[string]interface{})

	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Gender != "" {
		updates["gender"] = req.Gender
	}
	if req.Age > 0 {
		updates["age"] = req.Age
	}
	if req.InfectionStatus != "" {
		updates["infectionStatus"] = req.InfectionStatus
	}
	if req.InfectionTypes != nil {
		updates["infectionTypes"] = req.InfectionTypes
	}
	if req.ImmuneStatus != "" {
		updates["immuneStatus"] = req.ImmuneStatus
	}
	if req.IsolationLevel > 0 {
		updates["isolationLevel"] = req.IsolationLevel
	}
	if req.Notes != "" {
		updates["notes"] = req.Notes
	}
	if req.CurrentBedID != "" {
		updates["currentBedId"] = req.CurrentBedID
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "没有提供要更新的字段",
		})
		return
	}

	if err := h.patientService.UpdatePatient(patientID, updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	patient, _ := h.patientService.GetPatient(patientID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "患者信息已更新",
		"data":    patient,
	})
}

// DeletePatient 删除患者
// DELETE /api/patients/:id
func (h *PatientHandler) DeletePatient(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	if err := h.patientService.DeletePatient(patientID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "患者已删除",
	})
}

// UpdateInfectionStatusRequest 更新感染状态请求
type UpdateInfectionStatusRequest struct {
	Status models.InfectionStatus `json:"status" binding:"required"`
}

// UpdateInfectionStatus 更新患者感染状态
// PUT /api/patients/:id/infection-status
func (h *PatientHandler) UpdateInfectionStatus(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	var req UpdateInfectionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	if err := h.patientService.UpdateInfectionStatus(patientID, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	patient, _ := h.patientService.GetPatient(patientID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "感染状态已更新",
		"data":    patient,
	})
}

// UpdateImmuneStatusRequest 更新免疫状态请求
type UpdateImmuneStatusRequest struct {
	Status models.ImmuneStatus `json:"status" binding:"required"`
}

// UpdateImmuneStatus 更新患者免疫状态
// PUT /api/patients/:id/immune-status
func (h *PatientHandler) UpdateImmuneStatus(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	var req UpdateImmuneStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	if err := h.patientService.UpdateImmuneStatus(patientID, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	patient, _ := h.patientService.GetPatient(patientID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "免疫状态已更新",
		"data":    patient,
	})
}

// AddInfectionTypeRequest 添加感染类型请求
type AddInfectionTypeRequest struct {
	Type models.InfectionType `json:"type" binding:"required"`
}

// AddInfectionType 添加感染类型
// POST /api/patients/:id/infection-types
func (h *PatientHandler) AddInfectionType(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	var req AddInfectionTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	if err := h.patientService.AddInfectionType(patientID, req.Type); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	patient, _ := h.patientService.GetPatient(patientID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "感染类型已添加",
		"data":    patient,
	})
}

// RemoveInfectionTypeRequest 移除感染类型请求
type RemoveInfectionTypeRequest struct {
	Type models.InfectionType `json:"type" binding:"required"`
}

// RemoveInfectionType 移除感染类型
// DELETE /api/patients/:id/infection-types
func (h *PatientHandler) RemoveInfectionType(c *gin.Context) {
	patientID := c.Param("id")
	if patientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "患者 ID 不能为空",
		})
		return
	}

	var req RemoveInfectionTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	if err := h.patientService.RemoveInfectionType(patientID, req.Type); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	patient, _ := h.patientService.GetPatient(patientID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "感染类型已移除",
		"data":    patient,
	})
}

// GetPatientStatistics 获取患者统计信息
// GET /api/patients/statistics
func (h *PatientHandler) GetPatientStatistics(c *gin.Context) {
	stats := h.patientService.GetStatistics()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// SearchPatientsRequest 搜索患者请求
type SearchPatientsRequest struct {
	Query string `form:"q"`
}

// SearchPatients 搜索患者
// GET /api/patients/search
func (h *PatientHandler) SearchPatients(c *gin.Context) {
	query := c.Query("q")

	patients := h.patientService.SearchPatients(query)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
		"query":   query,
	})
}

// GetPatientsByInfectionStatus 按感染状态获取患者
// GET /api/patients/infection/:status
func (h *PatientHandler) GetPatientsByInfectionStatus(c *gin.Context) {
	status := models.InfectionStatus(c.Param("status"))
	if status == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "感染状态不能为空",
		})
		return
	}

	patients := h.patientService.GetPatientsByInfectionStatus(status)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
	})
}

// GetPatientsByImmuneStatus 按免疫状态获取患者
// GET /api/patients/immune/:status
func (h *PatientHandler) GetPatientsByImmuneStatus(c *gin.Context) {
	status := models.ImmuneStatus(c.Param("status"))
	if status == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "免疫状态不能为空",
		})
		return
	}

	patients := h.patientService.GetPatientsByImmuneStatus(status)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
	})
}

// GetInfectedPatients 获取所有感染患者
// GET /api/patients/infected
func (h *PatientHandler) GetInfectedPatients(c *gin.Context) {
	patients := h.patientService.GetInfectedPatients()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
	})
}

// GetImmuneSuppressedPatients 获取所有免疫抑制患者
// GET /api/patients/immune-suppressed
func (h *PatientHandler) GetImmuneSuppressedPatients(c *gin.Context) {
	patients := h.patientService.GetImmuneSuppressedPatients()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    patients,
		"count":   len(patients),
	})
}

// GetPatientSummaries 获取所有患者摘要
// GET /api/patients/summaries
func (h *PatientHandler) GetPatientSummaries(c *gin.Context) {
	summaries := h.patientService.GetPatientSummaries()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summaries,
		"count":   len(summaries),
	})
}

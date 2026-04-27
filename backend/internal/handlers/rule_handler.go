package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// RuleHandler 规则处理器
type RuleHandler struct {
	ruleService *services.RuleService
}

// NewRuleHandler 创建规则处理器
func NewRuleHandler(ruleService *services.RuleService) *RuleHandler {
	return &RuleHandler{
		ruleService: ruleService,
	}
}

// GetAllRules 获取所有规则
// GET /api/rules
func (h *RuleHandler) GetAllRules(c *gin.Context) {
	rules := h.ruleService.GetAllRules()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rules,
		"count":   len(rules),
	})
}

// GetRuleByID 获取单个规则
// GET /api/rules/:id
func (h *RuleHandler) GetRuleByID(c *gin.Context) {
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "规则 ID 不能为空",
		})
		return
	}

	rule, err := h.ruleService.GetRule(ruleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rule,
	})
}

// CreateRuleRequest 创建规则请求
type CreateRuleRequest struct {
	ID          string `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Type        string `json:"type" binding:"required"`
	Condition   struct {
		InfectionType   string `json:"infectionType"`
		ImmuneStatus    string `json:"immuneStatus"`
		InfectionStatus string `json:"infectionStatus"`
		MinDistance     int    `json:"minDistance"`
		ExcludeZone     string `json:"excludeZone"`
		RequireZone     string `json:"requireZone"`
	} `json:"condition"`
	Target struct {
		ImmuneStatus    string `json:"immuneStatus"`
		InfectionStatus string `json:"infectionStatus"`
		InfectionType   string `json:"infectionType"`
	} `json:"target"`
	Priority int `json:"priority"`
	Enabled  bool `json:"enabled"`
}

// CreateRule 创建规则
// POST /api/rules
func (h *RuleHandler) CreateRule(c *gin.Context) {
	var req CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 构建规则对象
	rule := &models.Rule{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Type:        models.RuleType(req.Type),
		Condition: models.RuleCondition{
			InfectionType:   models.InfectionType(req.Condition.InfectionType),
			ImmuneStatus:    models.ImmuneStatus(req.Condition.ImmuneStatus),
			InfectionStatus: models.InfectionStatus(req.Condition.InfectionStatus),
			MinDistance:     req.Condition.MinDistance,
			ExcludeZone:     req.Condition.ExcludeZone,
			RequireZone:     req.Condition.RequireZone,
		},
		Target: models.RuleTarget{
			ImmuneStatus:    models.ImmuneStatus(req.Target.ImmuneStatus),
			InfectionStatus: models.InfectionStatus(req.Target.InfectionStatus),
			InfectionType:   models.InfectionType(req.Target.InfectionType),
		},
		Priority: req.Priority,
		Enabled:  req.Enabled,
	}

	// 设置默认值
	if rule.Priority == 0 {
		rule.Priority = 5
	}
	// 新创建的规则默认启用
	if !rule.Enabled && rule.Enabled != false {
		rule.Enabled = true
	}

	// 添加规则
	if err := h.ruleService.AddRule(rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "规则创建成功",
		"data":    rule,
	})
}

// UpdateRuleRequest 更新规则请求
type UpdateRuleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Condition   struct {
		InfectionType   string `json:"infectionType"`
		ImmuneStatus    string `json:"immuneStatus"`
		InfectionStatus string `json:"infectionStatus"`
		MinDistance     int    `json:"minDistance"`
		ExcludeZone     string `json:"excludeZone"`
		RequireZone     string `json:"requireZone"`
	} `json:"condition"`
	Target struct {
		ImmuneStatus    string `json:"immuneStatus"`
		InfectionStatus string `json:"infectionStatus"`
		InfectionType   string `json:"infectionType"`
	} `json:"target"`
	Priority int `json:"priority"`
	Enabled  bool `json:"enabled"`
}

// UpdateRule 更新规则
// PUT /api/rules/:id
func (h *RuleHandler) UpdateRule(c *gin.Context) {
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "规则 ID 不能为空",
		})
		return
	}

	// 获取现有规则
	existingRule, err := h.ruleService.GetRule(ruleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	var req UpdateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 更新规则字段（仅更新提供的字段）
	if req.Name != "" {
		existingRule.Name = req.Name
	}
	if req.Description != "" {
		existingRule.Description = req.Description
	}
	if req.Type != "" {
		existingRule.Type = models.RuleType(req.Type)
	}
	if req.Condition.InfectionType != "" {
		existingRule.Condition.InfectionType = models.InfectionType(req.Condition.InfectionType)
	}
	if req.Condition.ImmuneStatus != "" {
		existingRule.Condition.ImmuneStatus = models.ImmuneStatus(req.Condition.ImmuneStatus)
	}
	if req.Condition.InfectionStatus != "" {
		existingRule.Condition.InfectionStatus = models.InfectionStatus(req.Condition.InfectionStatus)
	}
	if req.Condition.MinDistance != 0 {
		existingRule.Condition.MinDistance = req.Condition.MinDistance
	}
	if req.Condition.ExcludeZone != "" {
		existingRule.Condition.ExcludeZone = req.Condition.ExcludeZone
	}
	if req.Condition.RequireZone != "" {
		existingRule.Condition.RequireZone = req.Condition.RequireZone
	}
	if req.Target.ImmuneStatus != "" {
		existingRule.Target.ImmuneStatus = models.ImmuneStatus(req.Target.ImmuneStatus)
	}
	if req.Target.InfectionStatus != "" {
		existingRule.Target.InfectionStatus = models.InfectionStatus(req.Target.InfectionStatus)
	}
	if req.Target.InfectionType != "" {
		existingRule.Target.InfectionType = models.InfectionType(req.Target.InfectionType)
	}
	if req.Priority != 0 {
		existingRule.Priority = req.Priority
	}
	// Enabled 字段需要特殊处理，因为 false 是有效值
	existingRule.Enabled = req.Enabled

	// 更新规则
	if err := h.ruleService.UpdateRule(existingRule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "规则更新成功",
		"data":    existingRule,
	})
}

// DeleteRule 删除规则
// DELETE /api/rules/:id
func (h *RuleHandler) DeleteRule(c *gin.Context) {
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "规则 ID 不能为空",
		})
		return
	}

	if err := h.ruleService.DeleteRule(ruleID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "规则已删除",
	})
}

// ToggleRule 切换规则启用状态
// PUT /api/rules/:id/toggle
func (h *RuleHandler) ToggleRule(c *gin.Context) {
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "规则 ID 不能为空",
		})
		return
	}

	if err := h.ruleService.ToggleRule(ruleID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	rule, _ := h.ruleService.GetRule(ruleID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "规则状态已切换",
		"data":    rule,
	})
}

// GetEnabledRules 获取所有启用的规则
// GET /api/rules/enabled
func (h *RuleHandler) GetEnabledRules(c *gin.Context) {
	rules := h.ruleService.GetEnabledRules()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rules,
		"count":   len(rules),
	})
}

// GetRulesByType 按类型获取规则
// GET /api/rules/type/:type
func (h *RuleHandler) GetRulesByType(c *gin.Context) {
	ruleType := c.Param("type")
	if ruleType == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "规则类型不能为空",
		})
		return
	}

	rules := h.ruleService.GetRulesByType(models.RuleType(ruleType))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rules,
		"count":   len(rules),
	})
}

// GetRuleStatistics 获取规则统计信息
// GET /api/rules/statistics
func (h *RuleHandler) GetRuleStatistics(c *gin.Context) {
	totalCount := h.ruleService.GetRuleCount()
	enabledCount := h.ruleService.GetEnabledRuleCount()
	disabledCount := totalCount - enabledCount

	// 按类型统计
	typeCounts := make(map[string]int)
	for _, rule := range h.ruleService.GetAllRules() {
		typeCounts[string(rule.Type)]++
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"totalCount":    totalCount,
			"enabledCount":  enabledCount,
			"disabledCount": disabledCount,
			"typeCounts":    typeCounts,
		},
	})
}

// SaveRulesRequest 保存规则请求
type SaveRulesRequest struct {
	FilePath string `json:"filePath"`
}

// SaveRules 保存规则到文件
// POST /api/rules/save
func (h *RuleHandler) SaveRules(c *gin.Context) {
	var req SaveRulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有提供文件路径，使用默认路径
		req.FilePath = ""
	}

	if req.FilePath != "" {
		// 更新文件路径（需要扩展 RuleService 支持）
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "自定义文件路径暂不支持，请使用默认路径",
		})
		return
	}

	if err := h.ruleService.SaveRules(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "规则已保存",
	})
}

// LoadRulesRequest 加载规则请求
type LoadRulesRequest struct {
	FilePath string `json:"filePath" binding:"required"`
}

// LoadRules 从文件加载规则
// POST /api/rules/load
func (h *RuleHandler) LoadRules(c *gin.Context) {
	var req LoadRulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	if err := h.ruleService.LoadRules(req.FilePath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	rules := h.ruleService.GetAllRules()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "规则加载成功",
		"data":    rules,
		"count":   len(rules),
	})
}

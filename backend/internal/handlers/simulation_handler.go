package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// SimulationHandler 模拟处理器
type SimulationHandler struct {
	bedService        *services.BedService
	patientService    *services.PatientService
	ruleService       *services.RuleService
	constraintService *services.ConstraintService
	alertService      *services.AlertService
	scenariosDir      string
	isSimulationMode  bool
	currentScenario   *Scenario
	scenarioStartTime time.Time
	operations        []OperationRecord
}

// Scenario 场景定义
type Scenario struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Difficulty  string                 `json:"difficulty"` // easy, medium, hard
	GridConfig  GridConfig             `json:"gridConfig"`
	Patients    []ScenarioPatient      `json:"patients"`
	Assignments []ScenarioAssignment   `json:"assignments"`
	Objectives  []ScenarioObjective    `json:"objectives"`
	TimeLimit   int                    `json:"timeLimit"` // 秒，0 表示无限制
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// GridConfig 网格配置
type GridConfig struct {
	Rows       int      `json:"rows"`
	Cols       int      `json:"cols"`
	ZoneLabels []string `json:"zoneLabels,omitempty"`
}

// ScenarioPatient 场景患者
type ScenarioPatient struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Gender         string   `json:"gender"`
	Age            int      `json:"age"`
	InfectionStatus string  `json:"infectionStatus"`
	InfectionTypes []string `json:"infectionTypes"`
	ImmuneStatus   string   `json:"immuneStatus"`
	IsolationLevel int      `json:"isolationLevel"`
	Notes          string   `json:"notes,omitempty"`
}

// ScenarioAssignment 场景初始分配
type ScenarioAssignment struct {
	PatientID string `json:"patientId"`
	BedID     string `json:"bedId"`
}

// ScenarioObjective 场景目标
type ScenarioObjective struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"` // no_conflicts, specific_assignment, time_limit, score_target
	Target      string `json:"target,omitempty"`
	Points      int    `json:"points"`
	Optional    bool   `json:"optional"`
}

// OperationRecord 操作记录
type OperationRecord struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // assign, remove, update_status, update_patient
	Timestamp   time.Time `json:"timestamp"`
	BedID       string    `json:"bedId,omitempty"`
	PatientID   string    `json:"patientId,omitempty"`
	Details     string    `json:"details"`
	Conflicts   int       `json:"conflicts"` // 操作后的冲突数
	Points      int       `json:"points"`    // 本次操作得分
}

// SimulationScore 模拟评分
type SimulationScore struct {
	TotalPoints       int      `json:"totalPoints"`
	ObjectivePoints   int      `json:"objectivePoints"`
	OperationPoints   int      `json:"operationPoints"`
	PenaltyPoints     int      `json:"penaltyPoints"`
	OperationsCount   int      `json:"operationsCount"`
	ConflictsResolved int      `json:"conflictsResolved"`
	ConflictsCreated  int      `json:"conflictsCreated"`
	TimeUsed          int      `json:"timeUsed"` // 秒
	Objectives        []ObjectiveStatus `json:"objectives"`
	Grade             string   `json:"grade"` // A, B, C, D, F
	Feedback          []string `json:"feedback"`
}

// ObjectiveStatus 目标状态
type ObjectiveStatus struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Achieved    bool   `json:"achieved"`
	Points      int    `json:"points"`
}

// NewSimulationHandler 创建模拟处理器
func NewSimulationHandler(
	bedService *services.BedService,
	patientService *services.PatientService,
	ruleService *services.RuleService,
	constraintService *services.ConstraintService,
	alertService *services.AlertService,
) *SimulationHandler {
	return &SimulationHandler{
		bedService:        bedService,
		patientService:    patientService,
		ruleService:       ruleService,
		constraintService: constraintService,
		alertService:      alertService,
		scenariosDir:      "data/scenarios",
		isSimulationMode:  false,
		operations:        make([]OperationRecord, 0),
	}
}

// StartSimulation 启动模拟模式
// POST /api/simulation/start
func (h *SimulationHandler) StartSimulation(c *gin.Context) {
	if h.isSimulationMode {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "模拟模式已启动，请先停止当前模拟",
		})
		return
	}

	// 重置网格
	err := h.bedService.ResetGrid()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "重置网格失败: " + err.Error(),
		})
		return
	}

	// 清除所有患者
	for _, p := range h.patientService.GetAllPatients() {
		h.patientService.DeletePatient(p.ID)
	}

	// 清除预警
	h.alertService.ClearAlerts()

	h.isSimulationMode = true
	h.currentScenario = nil
	h.operations = make([]OperationRecord, 0)
	h.scenarioStartTime = time.Now()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "模拟模式已启动",
		"data": gin.H{
			"simulationMode": true,
			"startTime":      h.scenarioStartTime,
			"gridReset":      true,
		},
	})
}

// StopSimulation 停止模拟模式
// POST /api/simulation/stop
func (h *SimulationHandler) StopSimulation(c *gin.Context) {
	if !h.isSimulationMode {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "当前未处于模拟模式",
		})
		return
	}

	// 计算最终得分
	score := h.calculateScore()

	h.isSimulationMode = false
	h.currentScenario = nil
	h.operations = make([]OperationRecord, 0)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "模拟模式已停止",
		"data": gin.H{
			"simulationMode": false,
			"finalScore":     score,
		},
	})
}

// GetSimulationStatus 获取模拟状态
// GET /api/simulation/status
func (h *SimulationHandler) GetSimulationStatus(c *gin.Context) {
	timeUsed := 0
	if h.isSimulationMode && !h.scenarioStartTime.IsZero() {
		timeUsed = int(time.Since(h.scenarioStartTime).Seconds())
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"simulationMode":  h.isSimulationMode,
			"currentScenario": h.currentScenario,
			"timeUsed":        timeUsed,
			"operationsCount": len(h.operations),
			"operations":      h.operations,
		},
	})
}

// LoadScenarioRequest 加载场景请求
type LoadScenarioRequest struct {
	ScenarioID string `json:"scenarioId" binding:"required"`
}

// LoadScenario 加载预设场景
// POST /api/simulation/load-scenario
func (h *SimulationHandler) LoadScenario(c *gin.Context) {
	var req LoadScenarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 读取场景文件
	scenario, err := h.loadScenarioFile(req.ScenarioID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "加载场景失败: " + err.Error(),
		})
		return
	}

	// 如果未启动模拟模式，先启动
	if !h.isSimulationMode {
		h.isSimulationMode = true
		h.operations = make([]OperationRecord, 0)
	}

	// 重置网格
	h.bedService.ResetGrid()

	// 清除所有患者
	for _, p := range h.patientService.GetAllPatients() {
		h.patientService.DeletePatient(p.ID)
	}

	// 初始化网格（使用场景配置）
	if scenario.GridConfig.Rows > 0 && scenario.GridConfig.Cols > 0 {
		if len(scenario.GridConfig.ZoneLabels) > 0 {
			h.bedService.InitGridWithConfig(scenario.GridConfig.Rows, scenario.GridConfig.Cols, scenario.GridConfig.ZoneLabels)
		} else {
			h.bedService.InitGrid(scenario.GridConfig.Rows, scenario.GridConfig.Cols)
		}
	}

	// 创建场景中的患者
	patientMap := make(map[string]string) // scenario patient ID -> actual patient ID
	for _, sp := range scenario.Patients {
		patient := &models.Patient{
			ID:             sp.ID,
			Name:           sp.Name,
			Gender:         sp.Gender,
			Age:            sp.Age,
			InfectionStatus: models.InfectionStatus(sp.InfectionStatus),
			InfectionTypes: make([]models.InfectionType, 0),
			ImmuneStatus:   models.ImmuneStatus(sp.ImmuneStatus),
			IsolationLevel: sp.IsolationLevel,
			Notes:          sp.Notes,
			AdmissionTime:  time.Now().Format(time.RFC3339),
		}

		// 转换感染类型
		for _, it := range sp.InfectionTypes {
			patient.InfectionTypes = append(patient.InfectionTypes, models.InfectionType(it))
		}

		// 创建患者
		err := h.patientService.CreatePatient(patient)
		if err != nil {
			log.Printf("Warning: Failed to create patient %s: %v", sp.ID, err)
			continue
		}
		patientMap[sp.ID] = patient.ID
	}

	// 执行初始分配
	for _, assignment := range scenario.Assignments {
		actualPatientID := patientMap[assignment.PatientID]
		if actualPatientID == "" {
			actualPatientID = assignment.PatientID
		}

		patient, _ := h.patientService.GetPatient(actualPatientID)
		if patient != nil {
			h.bedService.AssignPatient(assignment.BedID, patient)
		}
	}

	h.currentScenario = scenario
	h.scenarioStartTime = time.Now()

	// 记录操作
	h.operations = make([]OperationRecord, 0)
	h.operations = append(h.operations, OperationRecord{
		ID:        fmt.Sprintf("OP-%03d", 1),
		Type:      "load_scenario",
		Timestamp: time.Now(),
		Details:   fmt.Sprintf("加载场景: %s (%s)", scenario.Name, scenario.ID),
		Conflicts: len(h.constraintService.CollectConflicts()),
		Points:    0,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("场景 '%s' 已加载", scenario.Name),
		"data": gin.H{
			"scenario":       scenario,
			"simulationMode": h.isSimulationMode,
			"startTime":      h.scenarioStartTime,
			"initialConflicts": len(h.constraintService.CollectConflicts()),
		},
	})
}

// GetScenarios 获取所有可用场景
// GET /api/simulation/scenarios
func (h *SimulationHandler) GetScenarios(c *gin.Context) {
	scenarios, err := h.listScenarios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取场景列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"scenarios":   scenarios,
			"count":       len(scenarios),
			"scenariosDir": h.scenariosDir,
		},
	})
}

// GetScenarioByID 获取单个场景详情
// GET /api/simulation/scenarios/:id
func (h *SimulationHandler) GetScenarioByID(c *gin.Context) {
	scenarioID := c.Param("id")

	scenario, err := h.loadScenarioFile(scenarioID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "场景不存在: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    scenario,
	})
}

// ResetSimulation 重置模拟
// POST /api/simulation/reset
func (h *SimulationHandler) ResetSimulation(c *gin.Context) {
	if !h.isSimulationMode {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "当前未处于模拟模式",
		})
		return
	}

	// 如果有当前场景，重新加载
	if h.currentScenario != nil {
		scenarioID := h.currentScenario.ID
		h.currentScenario = nil

		// 重新加载场景
		c.Request.Method = "POST"
		body := fmt.Sprintf(`{"scenarioId":"%s"}`, scenarioID)
		c.Request.Body = ioutil.NopCloser(bytes.NewReader([]byte(body)))
		h.LoadScenario(c)
		return
	}

	// 否则只重置网格
	h.bedService.ResetGrid()

	// 清除所有患者
	for _, p := range h.patientService.GetAllPatients() {
		h.patientService.DeletePatient(p.ID)
	}

	h.operations = make([]OperationRecord, 0)
	h.scenarioStartTime = time.Now()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "模拟已重置",
		"data": gin.H{
			"simulationMode": h.isSimulationMode,
			"startTime":      h.scenarioStartTime,
			"operationsCount": 0,
		},
	})
}

// GetScore 获取当前得分
// GET /api/simulation/score
func (h *SimulationHandler) GetScore(c *gin.Context) {
	score := h.calculateScore()

	timeUsed := 0
	if !h.scenarioStartTime.IsZero() {
		timeUsed = int(time.Since(h.scenarioStartTime).Seconds())
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"score":     score,
			"timeUsed":  timeUsed,
			"operations": len(h.operations),
		},
	})
}

// RecordOperation 记录操作（内部方法）
func (h *SimulationHandler) RecordOperation(opType, bedID, patientID, details string) {
	if !h.isSimulationMode {
		return
	}

	conflicts := len(h.constraintService.CollectConflicts())
	points := h.calculateOperationPoints(opType, conflicts)

	op := OperationRecord{
		ID:        fmt.Sprintf("OP-%03d", len(h.operations)+1),
		Type:      opType,
		Timestamp: time.Now(),
		BedID:     bedID,
		PatientID: patientID,
		Details:   details,
		Conflicts: conflicts,
		Points:    points,
	}

	h.operations = append(h.operations, op)
}

// calculateScore 计算得分
func (h *SimulationHandler) calculateScore() SimulationScore {
	score := SimulationScore{
		Objectives: make([]ObjectiveStatus, 0),
		Feedback:   make([]string, 0),
	}

	// 计算操作得分
	for _, op := range h.operations {
		score.OperationPoints += op.Points
		if op.Points < 0 {
			score.PenaltyPoints += -op.Points
		}
	}

	// 检查目标完成情况
	if h.currentScenario != nil {
		for _, obj := range h.currentScenario.Objectives {
			status := ObjectiveStatus{
				ID:          obj.ID,
				Description: obj.Description,
				Achieved:    false,
				Points:      0,
			}

			achieved := h.checkObjective(obj)
			if achieved {
				status.Achieved = true
				status.Points = obj.Points
				score.ObjectivePoints += obj.Points
			} else if !obj.Optional {
				score.Feedback = append(score.Feedback, fmt.Sprintf("未完成目标: %s", obj.Description))
			}

			score.Objectives = append(score.Objectives, status)
		}
	}

	// 计算冲突统计
	conflicts := h.constraintService.CollectConflicts()
	score.ConflictsResolved = 0
	score.ConflictsCreated = len(conflicts)

	// 计算时间
	if !h.scenarioStartTime.IsZero() {
		score.TimeUsed = int(time.Since(h.scenarioStartTime).Seconds())
	}

	// 计算总分
	score.TotalPoints = score.ObjectivePoints + score.OperationPoints - score.PenaltyPoints
	score.OperationsCount = len(h.operations)

	// 计算等级
	if score.TotalPoints >= 90 {
		score.Grade = "A"
		score.Feedback = append(score.Feedback, "优秀！完美掌握了隔离规则。")
	} else if score.TotalPoints >= 70 {
		score.Grade = "B"
		score.Feedback = append(score.Feedback, "良好！基本掌握了隔离规则。")
	} else if score.TotalPoints >= 50 {
		score.Grade = "C"
		score.Feedback = append(score.Feedback, "中等！需要加强对隔离规则的理解。")
	} else if score.TotalPoints >= 30 {
		score.Grade = "D"
		score.Feedback = append(score.Feedback, "及格！建议重新学习隔离规则。")
	} else {
		score.Grade = "F"
		score.Feedback = append(score.Feedback, "不及格！请重新学习隔离规则后再尝试。")
	}

	return score
}

// calculateOperationPoints 计算操作得分
func (h *SimulationHandler) calculateOperationPoints(opType string, conflicts int) int {
	switch opType {
	case "assign":
		// 分配操作：无冲突 +5，有冲突 -10
		if conflicts == 0 {
			return 5
		}
		return -10 * conflicts
	case "remove":
		// 移除操作：减少冲突 +3
		return 3
	case "update_status":
		// 状态更新：+1
		return 1
	case "update_patient":
		// 患者信息更新：+1
		return 1
	case "load_scenario":
		// 加载场景：不计分
		return 0
	default:
		return 0
	}
}

// checkObjective 检查目标是否完成
func (h *SimulationHandler) checkObjective(obj ScenarioObjective) bool {
	switch obj.Type {
	case "no_conflicts":
		// 无冲突目标
		conflicts := h.constraintService.CollectConflicts()
		return len(conflicts) == 0
	case "specific_assignment":
		// 特定分配目标
		// 检查是否有指定床位被分配
		bed, _ := h.bedService.GetBed(obj.Target)
		if bed != nil && bed.Status == models.BedStatusOccupied {
			return true
		}
		return false
	case "time_limit":
		// 时间限制目标
		if !h.scenarioStartTime.IsZero() {
			timeUsed := int(time.Since(h.scenarioStartTime).Seconds())
			targetTime := 0
			if obj.Target != "" {
				fmt.Sscanf(obj.Target, "%d", &targetTime)
			}
			return timeUsed <= targetTime
		}
		return false
	case "score_target":
		// 分数目标
		targetScore := 0
		if obj.Target != "" {
			fmt.Sscanf(obj.Target, "%d", &targetScore)
		}
		currentScore := h.calculateScore()
		return currentScore.TotalPoints >= targetScore
	default:
		return false
	}
}

// loadScenarioFile 加载场景文件
func (h *SimulationHandler) loadScenarioFile(scenarioID string) (*Scenario, error) {
	filePath := filepath.Join(h.scenariosDir, scenarioID+".json")

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("场景文件不存在: %s", filePath)
	}

	// 读取文件
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取场景文件失败: %v", err)
	}

	// 解析 JSON
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return nil, fmt.Errorf("解析场景文件失败: %v", err)
	}

	return &scenario, nil
}

// listScenarios 列出所有场景
func (h *SimulationHandler) listScenarios() ([]Scenario, error) {
	scenarios := make([]Scenario, 0)

	// 检查目录是否存在
	if _, err := os.Stat(h.scenariosDir); os.IsNotExist(err) {
		// 创建目录
		os.MkdirAll(h.scenariosDir, 0755)
		return scenarios, nil
	}

	// 遍历目录
	files, err := ioutil.ReadDir(h.scenariosDir)
	if err != nil {
		return scenarios, err
	}

	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			scenarioID := file.Name()[:len(file.Name())-5] // 移除 .json

			// 加载场景基本信息
			scenario, err := h.loadScenarioFile(scenarioID)
			if err != nil {
				continue
			}

			// 只返回基本信息（不包含详细配置）
			scenarios = append(scenarios, Scenario{
				ID:          scenario.ID,
				Name:        scenario.Name,
				Description: scenario.Description,
				Difficulty:  scenario.Difficulty,
				TimeLimit:   scenario.TimeLimit,
				Metadata: gin.H{
					"patientCount": len(scenario.Patients),
					"objectiveCount": len(scenario.Objectives),
				},
			})
		}
	}

	return scenarios, nil
}

// CreateScenarioRequest 创建场景请求
type CreateScenarioRequest struct {
	ID          string               `json:"id" binding:"required"`
	Name        string               `json:"name" binding:"required"`
	Description string               `json:"description"`
	Difficulty  string               `json:"difficulty"`
	GridConfig  GridConfig           `json:"gridConfig"`
	Patients    []ScenarioPatient    `json:"patients"`
	Assignments []ScenarioAssignment `json:"assignments"`
	Objectives  []ScenarioObjective  `json:"objectives"`
	TimeLimit   int                  `json:"timeLimit"`
}

// CreateScenario 创建新场景
// POST /api/simulation/scenarios
func (h *SimulationHandler) CreateScenario(c *gin.Context) {
	var req CreateScenarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 验证难度
	if req.Difficulty == "" {
		req.Difficulty = "medium"
	}
	if req.Difficulty != "easy" && req.Difficulty != "medium" && req.Difficulty != "hard" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "难度必须是 easy、medium 或 hard",
		})
		return
	}

	// 创建场景对象
	scenario := Scenario{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Difficulty:  req.Difficulty,
		GridConfig:  req.GridConfig,
		Patients:    req.Patients,
		Assignments: req.Assignments,
		Objectives:  req.Objectives,
		TimeLimit:   req.TimeLimit,
	}

	// 确保目录存在
	os.MkdirAll(h.scenariosDir, 0755)

	// 保存场景文件
	filePath := filepath.Join(h.scenariosDir, req.ID+".json")
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "序列化场景失败: " + err.Error(),
		})
		return
	}

	if err := ioutil.WriteFile(filePath, data, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "保存场景文件失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("场景 '%s' 已创建", req.Name),
		"data":    scenario,
	})
}

// DeleteScenario 删除场景
// DELETE /api/simulation/scenarios/:id
func (h *SimulationHandler) DeleteScenario(c *gin.Context) {
	scenarioID := c.Param("id")

	filePath := filepath.Join(h.scenariosDir, scenarioID+".json")

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "场景不存在",
		})
		return
	}

	// 删除文件
	if err := os.Remove(filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "删除场景失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("场景 '%s' 已删除", scenarioID),
	})
}

// GetOperations 获取操作历史
// GET /api/simulation/operations
func (h *SimulationHandler) GetOperations(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"operations": h.operations,
			"count":      len(h.operations),
		},
	})
}

// GetSimulationConflicts 获取模拟中的冲突
// GET /api/simulation/conflicts
func (h *SimulationHandler) GetSimulationConflicts(c *gin.Context) {
	conflicts := h.constraintService.CollectConflicts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"conflicts":     conflicts,
			"count":         len(conflicts),
			"simulationMode": h.isSimulationMode,
		},
	})
}
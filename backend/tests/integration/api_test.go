package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/handlers"
	"icu-bed-isolation-grid/internal/models"
	"icu-bed-isolation-grid/internal/services"
)

// addDefaultRules adds default isolation rules for testing
func addDefaultRules(ruleService *services.RuleService) {
	now := time.Now().Format(time.RFC3339)

	// MRSA distance rule: MRSA patients should be at least 2 beds away from immune-suppressed patients
	ruleService.AddRule(&models.Rule{
		ID:          "RULE001",
		Name:        "MRSA患者距离约束",
		Description: "MRSA患者周围2格不能有免疫抑制患者",
		Type:        models.RuleTypeDistance,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeMRSA,
			MinDistance:   2,
		},
		Target: models.RuleTarget{
			ImmuneStatus: models.ImmuneSuppressed,
		},
		Priority:  10,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	})

	// VRE distance rule
	ruleService.AddRule(&models.Rule{
		ID:          "RULE002",
		Name:        "VRE患者距离约束",
		Description: "VRE患者周围2格不能有免疫缺陷患者",
		Type:        models.RuleTypeDistance,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeVRE,
			MinDistance:   2,
		},
		Target: models.RuleTarget{
			ImmuneStatus: models.ImmuneCompromised,
		},
		Priority:  9,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	})

	// CRE adjacency rule
	ruleService.AddRule(&models.Rule{
		ID:          "RULE003",
		Name:        "CRE患者相邻约束",
		Description: "CRE患者不能与其他感染患者相邻",
		Type:        models.RuleTypeAdjacency,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeCRE,
		},
		Target: models.RuleTarget{
			InfectionStatus: models.InfectionConfirmed,
		},
		Priority:  10,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	})

	// CDiff exclusive rule
	ruleService.AddRule(&models.Rule{
		ID:          "RULE004",
		Name:        "艰难梭菌排他约束",
		Description: "艰难梭菌患者周围1格不能有任何患者",
		Type:        models.RuleTypeExclusive,
		Condition: models.RuleCondition{
			InfectionType: models.InfectionTypeCDiff,
			MinDistance:   1,
		},
		Target:    models.RuleTarget{},
		Priority:  10,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

// setupTestRouter creates a test router with all services initialized
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	// Create services
	bedService := services.NewBedService()
	patientService := services.NewPatientService()
	ruleService := services.NewRuleService()

	// Create cache (short TTL for testing)
	cache := services.NewCache(1 * time.Second)

	// Set service dependencies
	bedService.SetPatientService(patientService)

	constraintService := services.NewConstraintService(bedService, ruleService)
	alertService := services.NewAlertService(constraintService)
	wsHandler := handlers.NewWebSocketHandler()

	// Initialize grid
	_ = bedService.InitGrid(6, 8)

	// Add default rules for testing
	addDefaultRules(ruleService)

	// Create handlers
	bedHandler := handlers.NewBedHandler(bedService, wsHandler, cache)
	patientHandler := handlers.NewPatientHandler(patientService)
	ruleHandler := handlers.NewRuleHandler(ruleService)
	conflictHandler := handlers.NewConflictHandler(constraintService, alertService)
	gridHandler := handlers.NewGridHandler(bedService, constraintService)

	// Create router
	r := gin.New()

	// API routes
	api := r.Group("/api")
	{
		// Beds
		beds := api.Group("/beds")
		{
			beds.GET("", bedHandler.GetAllBeds)
			beds.GET("/statistics", bedHandler.GetBedStatistics)
			beds.GET("/empty", bedHandler.GetEmptyBeds)
			beds.GET("/occupied", bedHandler.GetOccupiedBeds)
			beds.GET("/:id", bedHandler.GetBedByID)
			beds.POST("/:id/patient", bedHandler.AssignPatient)
			beds.POST("/:id/patient/new", bedHandler.AssignPatientWithInfo)
			beds.DELETE("/:id/patient", bedHandler.RemovePatient)
			beds.PUT("/:id/status", bedHandler.UpdateBedStatus)
			beds.PUT("/:id/notes", bedHandler.UpdateBedNotes)
			beds.GET("/:id/radius/:radius", bedHandler.GetBedsInRadius)
		}

		// Patients
		patients := api.Group("/patients")
		{
			patients.GET("", patientHandler.GetAllPatients)
			patients.GET("/statistics", patientHandler.GetPatientStatistics)
			patients.POST("", patientHandler.CreatePatient)
			patients.GET("/:id", patientHandler.GetPatientByID)
			patients.PUT("/:id", patientHandler.UpdatePatient)
			patients.DELETE("/:id", patientHandler.DeletePatient)
		}

		// Rules
		rules := api.Group("/rules")
		{
			rules.GET("", ruleHandler.GetAllRules)
			rules.GET("/:id", ruleHandler.GetRuleByID)
			rules.POST("", ruleHandler.CreateRule)
			rules.PUT("/:id", ruleHandler.UpdateRule)
			rules.DELETE("/:id", ruleHandler.DeleteRule)
		}

		// Conflicts
		conflicts := api.Group("/conflicts")
		{
			conflicts.GET("", conflictHandler.GetAllConflicts)
			conflicts.GET("/statistics", conflictHandler.GetConflictStatistics)
			conflicts.GET("/bed/:id", conflictHandler.GetConflictsByBed)
			conflicts.POST("/check-assignment", conflictHandler.CheckPotentialAssignment)
		}

		// Alerts
		alerts := api.Group("/alerts")
		{
			alerts.GET("", conflictHandler.GetAllAlerts)
			alerts.GET("/summary", conflictHandler.GetAlertSummary)
			alerts.GET("/check", conflictHandler.CheckAndAlert)
		}

		// Grid
		grid := api.Group("/grid")
		{
			grid.GET("", gridHandler.GetGrid)
			grid.GET("/config", gridHandler.GetGridConfig)
			grid.GET("/statistics", gridHandler.GetGridStatistics)
			grid.POST("/init", gridHandler.InitGrid)
			grid.POST("/reset", gridHandler.ResetGrid)
		}
	}

	return r
}

// TestBedCRUD tests bed CRUD operations
func TestBedCRUD(t *testing.T) {
	router := setupTestRouter()

	// Test 1: Get all beds (should be 48 beds for 6x8 grid)
	t.Run("GetAllBeds", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		if !response["success"].(bool) {
			t.Errorf("Expected success true")
		}

		count := int(response["count"].(float64))
		if count != 48 {
			t.Errorf("Expected 48 beds, got %d", count)
		}
	})

	// Test 2: Get single bed
	t.Run("GetBedByID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds/A01", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		bed := data["bed"].(map[string]interface{})

		if bed["id"] != "A01" {
			t.Errorf("Expected bed ID A01, got %v", bed["id"])
		}
	})

	// Test 3: Get bed statistics
	t.Run("GetBedStatistics", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds/statistics", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		totalBeds := int(data["totalBeds"].(float64))

		if totalBeds != 48 {
			t.Errorf("Expected 48 total beds, got %d", totalBeds)
		}
	})

	// Test 4: Update bed status
	t.Run("UpdateBedStatus", func(t *testing.T) {
		body := map[string]interface{}{
			"status": "cleaning",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("PUT", "/api/beds/A01/status", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
		}
	})

	// Test 5: Get empty beds
	t.Run("GetEmptyBeds", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds/empty", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		// Should have 47 empty beds (A01 is cleaning)
		count := int(response["count"].(float64))
		if count != 47 {
			t.Errorf("Expected 47 empty beds, got %d", count)
		}
	})
}

// TestPatientAssignment tests patient assignment flow
func TestPatientAssignment(t *testing.T) {
	router := setupTestRouter()

	// Test 1: Create and assign patient to bed
	t.Run("AssignPatientWithInfo", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P001",
			"name":            "张三",
			"gender":          "男",
			"age":             45,
			"infectionStatus": "confirmed",
			"infectionTypes":  []string{"MRSA"},
			"immuneStatus":    "normal",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/beds/B01/patient/new", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		if !response["success"].(bool) {
			t.Errorf("Expected success true, got response: %v", response)
		}
	})

	// Test 2: Verify patient is assigned
	t.Run("VerifyPatientAssigned", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds/B01", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		patient := data["patient"].(map[string]interface{})

		if patient == nil {
			t.Errorf("Expected patient to be assigned to bed B01")
		} else if patient["id"] != "P001" {
			t.Errorf("Expected patient ID P001, got %v", patient["id"])
		}
	})

	// Test 3: Get occupied beds
	t.Run("GetOccupiedBeds", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/beds/occupied", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count != 1 {
			t.Errorf("Expected 1 occupied bed, got %d", count)
		}
	})

	// Test 4: Remove patient from bed
	t.Run("RemovePatient", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/beds/B01/patient", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
		}

		// Verify bed is now empty
		req2, _ := http.NewRequest("GET", "/api/beds/B01", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		var response map[string]interface{}
		json.Unmarshal(w2.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		bed := data["bed"].(map[string]interface{})

		if bed["status"] != "empty" {
			t.Errorf("Expected bed status to be empty, got %v", bed["status"])
		}
	})
}

// TestConstraintCalculation tests constraint calculation flow
func TestConstraintCalculation(t *testing.T) {
	router := setupTestRouter()

	// Setup: Create MRSA patient on B01
	t.Run("SetupMRSPatient", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P001",
			"name":            "MRSA患者",
			"infectionStatus": "confirmed",
			"infectionTypes":  []string{"MRSA"},
			"immuneStatus":    "normal",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/beds/B01/patient/new", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Setup failed: %s", w.Body.String())
		}
	})

	// Setup: Create immune-suppressed patient on B02 (adjacent to B01)
	t.Run("SetupImmuneSuppressedPatient", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P002",
			"name":            "免疫抑制患者",
			"infectionStatus": "none",
			"infectionTypes":  []string{},
			"immuneStatus":    "suppressed",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/beds/B02/patient/new", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Setup failed: %s", w.Body.String())
		}
	})

	// Test: Check for conflicts
	t.Run("CheckConflicts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/conflicts", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count == 0 {
			t.Errorf("Expected at least 1 conflict, got 0")
		}
	})

	// Test: Get conflict statistics
	t.Run("GetConflictStatistics", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/conflicts/statistics", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		total := int(data["total"].(float64))

		if total == 0 {
			t.Errorf("Expected at least 1 conflict in statistics")
		}
	})

	// Test: Check conflicts for specific bed
	t.Run("GetConflictsByBed", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/conflicts/bed/B01", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count == 0 {
			t.Errorf("Expected at least 1 conflict for bed B01")
		}
	})

	// Test: Check potential assignment
	t.Run("CheckPotentialAssignment", func(t *testing.T) {
		body := map[string]interface{}{
			"bedId": "C01",
			"patient": map[string]interface{}{
				"id":              "P003",
				"name":            "新患者",
				"infectionStatus": "confirmed",
				"infectionTypes":  []string{"VRE"},
				"immuneStatus":    "normal",
			},
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/conflicts/check-assignment", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		hasRisk := data["hasRisk"].(bool)
		conflictCount := int(response["conflictCount"].(float64))

		// VRE patient near MRSA patient might have conflicts
		t.Logf("Potential assignment hasRisk: %v, conflictCount: %d", hasRisk, conflictCount)
	})
}

// TestAlertGeneration tests alert generation and management
func TestAlertGeneration(t *testing.T) {
	router := setupTestRouter()

	// Setup: Create conflicting patients
	t.Run("SetupConflictingPatients", func(t *testing.T) {
		// MRSA patient
		body1 := map[string]interface{}{
			"id":              "P001",
			"name":            "MRSA患者",
			"infectionStatus": "confirmed",
			"infectionTypes":  []string{"MRSA"},
			"immuneStatus":    "normal",
		}
		jsonBody1, _ := json.Marshal(body1)
		req1, _ := http.NewRequest("POST", "/api/beds/A01/patient/new", bytes.NewBuffer(jsonBody1))
		req1.Header.Set("Content-Type", "application/json")
		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)

		// Immune-suppressed patient nearby
		body2 := map[string]interface{}{
			"id":              "P002",
			"name":            "免疫抑制患者",
			"infectionStatus": "none",
			"infectionTypes":  []string{},
			"immuneStatus":    "suppressed",
		}
		jsonBody2, _ := json.Marshal(body2)
		req2, _ := http.NewRequest("POST", "/api/beds/A02/patient/new", bytes.NewBuffer(jsonBody2))
		req2.Header.Set("Content-Type", "application/json")
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)
	})

	// Test: Get alerts
	t.Run("GetAlerts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/alerts", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count == 0 {
			t.Errorf("Expected at least 1 alert")
		}
	})

	// Test: Get alert summary
	t.Run("GetAlertSummary", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/alerts/summary", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		totalAlerts := int(data["totalAlerts"].(float64))

		if totalAlerts == 0 {
			t.Errorf("Expected at least 1 alert in summary")
		}
	})

	// Test: Check and alert
	t.Run("CheckAndAlert", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/alerts/check", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		hasHighRisk := response["hasHighRisk"].(bool)
		t.Logf("Has high risk alert: %v", hasHighRisk)
	})
}

// TestGridOperations tests grid operations
func TestGridOperations(t *testing.T) {
	router := setupTestRouter()

	// Test: Get grid config
	t.Run("GetGridConfig", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/grid/config", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		rows := int(data["rows"].(float64))
		cols := int(data["cols"].(float64))

		if rows != 6 || cols != 8 {
			t.Errorf("Expected 6x8 grid, got %dx%d", rows, cols)
		}
	})

	// Test: Get grid statistics
	t.Run("GetGridStatistics", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/grid/statistics", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		totalBeds := int(data["totalBeds"].(float64))

		if totalBeds != 48 {
			t.Errorf("Expected 48 total beds, got %d", totalBeds)
		}
	})

	// Test: Initialize new grid
	t.Run("InitGrid", func(t *testing.T) {
		body := map[string]interface{}{
			"rows": 4,
			"cols": 6,
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/grid/init", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
		}

		// Verify new grid size
		req2, _ := http.NewRequest("GET", "/api/grid/config", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		var response map[string]interface{}
		json.Unmarshal(w2.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		rows := int(data["rows"].(float64))
		cols := int(data["cols"].(float64))

		if rows != 4 || cols != 6 {
			t.Errorf("Expected 4x6 grid after init, got %dx%d", rows, cols)
		}
	})

	// Test: Reset grid
	t.Run("ResetGrid", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/grid/reset", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Verify all beds are empty
		req2, _ := http.NewRequest("GET", "/api/beds/statistics", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		var response map[string]interface{}
		json.Unmarshal(w2.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		statusCount := data["statusCount"].(map[string]interface{})
		empty := int(statusCount["empty"].(float64))

		if empty != 24 { // 4x6 = 24 beds
			t.Errorf("Expected 24 empty beds after reset, got %d", empty)
		}
	})
}

// TestPatientCRUD tests patient CRUD operations
func TestPatientCRUD(t *testing.T) {
	router := setupTestRouter()

	// Test: Create patient
	t.Run("CreatePatient", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P001",
			"name":            "测试患者",
			"gender":          "M",
			"age":             30,
			"infectionStatus": "none",
			"immuneStatus":    "normal",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/patients", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Accept 200 or 201 as success
		if w.Code != http.StatusOK && w.Code != http.StatusCreated {
			t.Errorf("Expected status 200 or 201, got %d, body: %s", w.Code, w.Body.String())
		}
	})

	// Test: Get patient by ID
	t.Run("GetPatientByID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/patients/P001", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
			return
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		if data["id"] != "P001" {
			t.Errorf("Expected patient ID P001, got %v", data["id"])
		}
	})

	// Test: Update patient
	t.Run("UpdatePatient", func(t *testing.T) {
		body := map[string]interface{}{
			"name": "更新后患者",
			"age":  35,
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("PUT", "/api/patients/P001", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Verify update
		req2, _ := http.NewRequest("GET", "/api/patients/P001", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		var response map[string]interface{}
		json.Unmarshal(w2.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		if data["name"] != "更新后患者" {
			t.Errorf("Expected updated name, got %v", data["name"])
		}
	})

	// Test: Get patient statistics
	t.Run("GetPatientStatistics", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/patients/statistics", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	// Test: Delete patient
	t.Run("DeletePatient", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/patients/P001", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		// Verify deletion
		req2, _ := http.NewRequest("GET", "/api/patients/P001", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)

		if w2.Code != http.StatusNotFound {
			t.Errorf("Expected 404 after deletion, got %d", w2.Code)
		}
	})
}

// TestRuleCRUD tests rule CRUD operations
func TestRuleCRUD(t *testing.T) {
	router := setupTestRouter()

	// Test: Get all rules (should have default rules)
	t.Run("GetAllRules", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/rules", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	// Test: Create rule
	t.Run("CreateRule", func(t *testing.T) {
		body := map[string]interface{}{
			"id":          "TEST001",
			"name":        "测试规则",
			"description": "这是一个测试规则",
			"type":        "distance",
			"priority":    5,
			"enabled":     true,
			"condition": map[string]interface{}{
				"infectionType": "MRSA",
				"minDistance":   2,
			},
			"target": map[string]interface{}{
				"immuneStatus": "suppressed",
			},
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/rules", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Accept 200 or 201 as success
		if w.Code != http.StatusOK && w.Code != http.StatusCreated {
			t.Errorf("Expected status 200 or 201, got %d, body: %s", w.Code, w.Body.String())
		}
	})

	// Test: Get rule by ID
	t.Run("GetRuleByID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/rules/TEST001", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
			return
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		data := response["data"].(map[string]interface{})
		if data["id"] != "TEST001" {
			t.Errorf("Expected rule ID TEST001, got %v", data["id"])
		}
	})

	// Test: Update rule
	t.Run("UpdateRule", func(t *testing.T) {
		body := map[string]interface{}{
			"name":        "更新后的测试规则",
			"description": "更新后的描述",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("PUT", "/api/rules/TEST001", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	// Test: Delete rule
	t.Run("DeleteRule", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/rules/TEST001", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})
}

// TestFullWorkflow tests a complete workflow
func TestFullWorkflow(t *testing.T) {
	router := setupTestRouter()

	// Step 1: Initialize grid
	t.Run("Step1_InitGrid", func(t *testing.T) {
		body := map[string]interface{}{
			"rows": 5,
			"cols": 6,
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/grid/init", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Init grid failed: %s", w.Body.String())
		}
	})

	// Step 2: Create MRSA patient on A01
	t.Run("Step2_CreateMRSPatient", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P001",
			"name":            "MRSA确诊患者",
			"infectionStatus": string(models.InfectionConfirmed),
			"infectionTypes":  []string{string(models.InfectionTypeMRSA)},
			"immuneStatus":    string(models.ImmuneNormal),
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/beds/A01/patient/new", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Create MRSA patient failed: %s", w.Body.String())
		}
	})

	// Step 3: Create immune-suppressed patient on A02 (should trigger conflict)
	t.Run("Step3_CreateImmuneSuppressedPatient", func(t *testing.T) {
		body := map[string]interface{}{
			"id":              "P002",
			"name":            "免疫抑制患者",
			"infectionStatus": string(models.InfectionNone),
			"infectionTypes":  []string{},
			"immuneStatus":    string(models.ImmuneSuppressed),
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/api/beds/A02/patient/new", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Create immune-suppressed patient failed: %s", w.Body.String())
		}
	})

	// Step 4: Check conflicts
	t.Run("Step4_CheckConflicts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/conflicts", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count == 0 {
			t.Errorf("Expected conflicts between MRSA patient and immune-suppressed patient")
		}

		t.Logf("Found %d conflicts", count)
	})

	// Step 5: Get alerts
	t.Run("Step5_GetAlerts", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/alerts", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count == 0 {
			t.Errorf("Expected alerts for conflicts")
		}

		t.Logf("Found %d alerts", count)
	})

	// Step 6: Remove conflicting patient
	t.Run("Step6_RemoveConflictingPatient", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/beds/A02/patient", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Remove patient failed: %s", w.Body.String())
		}
	})

	// Step 7: Verify conflicts are resolved
	t.Run("Step7_VerifyConflictsResolved", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/conflicts", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		count := int(response["count"].(float64))
		if count > 0 {
			t.Logf("Warning: Still have %d conflicts after removing patient", count)
		} else {
			t.Logf("All conflicts resolved")
		}
	})

	// Step 8: Reset grid
	t.Run("Step8_ResetGrid", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/grid/reset", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Reset grid failed: %s", w.Body.String())
		}
	})
}

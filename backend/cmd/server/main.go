package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"icu-bed-isolation-grid/internal/config"
	"icu-bed-isolation-grid/internal/handlers"
	"icu-bed-isolation-grid/internal/services"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Printf("Warning: Failed to load config file, using defaults: %v", err)
		cfg = config.DefaultConfig()
	}

	// 设置运行模式
	gin.SetMode(gin.DebugMode)

	// 创建服务实例
	bedService := services.NewBedService()
	patientService := services.NewPatientService()
	ruleService := services.NewRuleService()
	auditService := services.NewAuditService()
	backupService := services.NewBackupService(bedService, patientService, ruleService)

	// 创建缓存服务（5分钟 TTL）
	cache := services.NewCache(5 * time.Minute)

	// 设置服务依赖
	bedService.SetPatientService(patientService)

	constraintService := services.NewConstraintService(bedService, ruleService)
	alertService := services.NewAlertService(constraintService)

	// 创建 WebSocket 处理器
	wsHandler := handlers.NewWebSocketHandler()

	// 初始化网格（使用配置中的默认行列数）
	if err := bedService.InitGrid(cfg.Grid.DefaultRows, cfg.Grid.DefaultCols); err != nil {
		log.Printf("Warning: Failed to initialize grid: %v", err)
	}

	// 加载默认规则
	rulesFilePath := "data/rules.json"
	if err := ruleService.LoadRules(rulesFilePath); err != nil {
		log.Printf("Warning: Failed to load rules from %s: %v", rulesFilePath, err)
	}

	// 创建处理器
	bedHandler := handlers.NewBedHandler(bedService, wsHandler, cache)
	patientHandler := handlers.NewPatientHandler(patientService)
	ruleHandler := handlers.NewRuleHandler(ruleService)
	conflictHandler := handlers.NewConflictHandler(constraintService, alertService)
	gridHandler := handlers.NewGridHandler(bedService, constraintService)
	simulationHandler := handlers.NewSimulationHandler(bedService, patientService, ruleService, constraintService, alertService)
	auditHandler := handlers.NewAuditHandler(auditService)
	backupHandler := handlers.NewBackupHandler(backupService)

	// 创建路由引擎
	r := gin.Default()

	// 全局中间件
	r.Use(handlers.RecoveryMiddleware())
	r.Use(handlers.RequestIDMiddleware())
	r.Use(handlers.ErrorHandler())

	// CORS 中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 基础健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "ICU Bed Isolation Grid API is running",
			"config": gin.H{
				"grid_rows": cfg.Grid.DefaultRows,
				"grid_cols": cfg.Grid.DefaultCols,
			},
		})
	})

	// API 路由组
	api := r.Group("/api")
	{
		// API 信息
		api.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"version": "1.0.0",
				"endpoints": []string{
					"/api/beds",
					"/api/patients",
					"/api/rules",
					"/api/conflicts",
					"/api/alerts",
					"/api/grid",
					"/api/simulation",
					"/api/audit-logs",
				},
			})
		})

		// 床位相关接口
		beds := api.Group("/beds")
		{
			// 获取所有床位
			beds.GET("", bedHandler.GetAllBeds)

			// 获取床位统计信息
			beds.GET("/statistics", bedHandler.GetBedStatistics)

			// 获取空床位
			beds.GET("/empty", bedHandler.GetEmptyBeds)

			// 获取已占用床位
			beds.GET("/occupied", bedHandler.GetOccupiedBeds)

			// 获取单个床位
			beds.GET("/:id", bedHandler.GetBedByID)

			// 分配患者到床位（患者已存在）
			beds.POST("/:id/patient", bedHandler.AssignPatient)

			// 分配新患者到床位（同时创建患者）
			beds.POST("/:id/patient/new", bedHandler.AssignPatientWithInfo)

			// 移除床位上的患者
			beds.DELETE("/:id/patient", bedHandler.RemovePatient)

			// 更新床位状态
			beds.PUT("/:id/status", bedHandler.UpdateBedStatus)

			// 更新床位备注
			beds.PUT("/:id/notes", bedHandler.UpdateBedNotes)

			// 获取指定床位周围半径内的床位
			beds.GET("/:id/radius/:radius", bedHandler.GetBedsInRadius)
		}

		// 患者相关接口
		patients := api.Group("/patients")
		{
			// 获取所有患者
			patients.GET("", patientHandler.GetAllPatients)

			// 获取患者统计信息
			patients.GET("/statistics", patientHandler.GetPatientStatistics)

			// 获取患者摘要列表
			patients.GET("/summaries", patientHandler.GetPatientSummaries)

			// 搜索患者
			patients.GET("/search", patientHandler.SearchPatients)

			// 获取感染患者
			patients.GET("/infected", patientHandler.GetInfectedPatients)

			// 获取免疫抑制患者
			patients.GET("/immune-suppressed", patientHandler.GetImmuneSuppressedPatients)

			// 按感染状态获取患者
			patients.GET("/infection/:status", patientHandler.GetPatientsByInfectionStatus)

			// 按免疫状态获取患者
			patients.GET("/immune/:status", patientHandler.GetPatientsByImmuneStatus)

			// 获取单个患者
			patients.GET("/:id", patientHandler.GetPatientByID)

			// 创建患者
			patients.POST("", patientHandler.CreatePatient)

			// 更新患者信息
			patients.PUT("/:id", patientHandler.UpdatePatient)

			// 删除患者
			patients.DELETE("/:id", patientHandler.DeletePatient)

			// 更新感染状态
			patients.PUT("/:id/infection-status", patientHandler.UpdateInfectionStatus)

			// 更新免疫状态
			patients.PUT("/:id/immune-status", patientHandler.UpdateImmuneStatus)

			// 添加感染类型
			patients.POST("/:id/infection-types", patientHandler.AddInfectionType)

			// 移除感染类型
			patients.DELETE("/:id/infection-types", patientHandler.RemoveInfectionType)
		}

		// 规则相关接口
		rules := api.Group("/rules")
		{
			// 获取所有规则
			rules.GET("", ruleHandler.GetAllRules)

			// 获取规则统计信息
			rules.GET("/statistics", ruleHandler.GetRuleStatistics)

			// 获取启用的规则
			rules.GET("/enabled", ruleHandler.GetEnabledRules)

			// 按类型获取规则
			rules.GET("/type/:type", ruleHandler.GetRulesByType)

			// 获取单个规则
			rules.GET("/:id", ruleHandler.GetRuleByID)

			// 创建规则
			rules.POST("", ruleHandler.CreateRule)

			// 更新规则
			rules.PUT("/:id", ruleHandler.UpdateRule)

			// 删除规则
			rules.DELETE("/:id", ruleHandler.DeleteRule)

			// 切换规则启用状态
			rules.PUT("/:id/toggle", ruleHandler.ToggleRule)

			// 保存规则到文件
			rules.POST("/save", ruleHandler.SaveRules)

			// 从文件加载规则
			rules.POST("/load", ruleHandler.LoadRules)
		}

		// 冲突相关接口
		conflicts := api.Group("/conflicts")
		{
			// 获取所有冲突
			conflicts.GET("", conflictHandler.GetAllConflicts)

			// 获取冲突统计信息
			conflicts.GET("/statistics", conflictHandler.GetConflictStatistics)

			// 获取高风险冲突
			conflicts.GET("/high", conflictHandler.GetHighSeverityConflicts)

			// 按严重程度获取冲突
			conflicts.GET("/severity/:severity", conflictHandler.GetConflictsBySeverity)

			// 获取指定床位的冲突
			conflicts.GET("/bed/:id", conflictHandler.GetConflictsByBed)

			// 检查潜在分配冲突
			conflicts.POST("/check-assignment", conflictHandler.CheckPotentialAssignment)

			// 清除所有冲突
			conflicts.DELETE("", conflictHandler.ClearConflicts)
		}

		// 预警相关接口
		alerts := api.Group("/alerts")
		{
			// 获取所有预警
			alerts.GET("", conflictHandler.GetAllAlerts)

			// 获取预警摘要
			alerts.GET("/summary", conflictHandler.GetAlertSummary)

			// 获取活跃预警
			alerts.GET("/active", conflictHandler.GetActiveAlerts)

			// 获取高风险预警
			alerts.GET("/high", conflictHandler.GetHighAlerts)

			// 按级别获取预警
			alerts.GET("/level/:level", conflictHandler.GetAlertsByLevel)

			// 检测并返回预警
			alerts.GET("/check", conflictHandler.CheckAndAlert)

			// 获取单个预警
			alerts.GET("/:id", conflictHandler.GetAlertByID)

			// 确认预警
			alerts.PUT("/:id/acknowledge", conflictHandler.AcknowledgeAlert)

			// 忽略预警
			alerts.PUT("/:id/ignore", conflictHandler.IgnoreAlert)

			// 解决预警
			alerts.PUT("/:id/resolve", conflictHandler.ResolveAlert)

			// 刷新预警
			alerts.POST("/refresh", conflictHandler.RefreshAlerts)

			// 清除所有预警
			alerts.DELETE("", conflictHandler.ClearAlerts)
		}

		// 网格相关接口
		grid := api.Group("/grid")
		{
			// 获取网格配置和状态
			grid.GET("", gridHandler.GetGrid)

			// 获取网格配置（不含床位详情）
			grid.GET("/config", gridHandler.GetGridConfig)

			// 获取网格统计信息
			grid.GET("/statistics", gridHandler.GetGridStatistics)

			// 初始化网格
			grid.POST("/init", gridHandler.InitGrid)

			// 重置网格状态
			grid.POST("/reset", gridHandler.ResetGrid)
		}

		// 模拟/培训模式相关接口
		simulation := api.Group("/simulation")
		{
			// 获取模拟状态
			simulation.GET("/status", simulationHandler.GetSimulationStatus)

			// 启动模拟模式
			simulation.POST("/start", simulationHandler.StartSimulation)

			// 停止模拟模式
			simulation.POST("/stop", simulationHandler.StopSimulation)

			// 重置模拟
			simulation.POST("/reset", simulationHandler.ResetSimulation)

			// 加载预设场景
			simulation.POST("/load-scenario", simulationHandler.LoadScenario)

			// 获取当前得分
			simulation.GET("/score", simulationHandler.GetScore)

			// 获取操作历史
			simulation.GET("/operations", simulationHandler.GetOperations)

			// 获取模拟中的冲突
			simulation.GET("/conflicts", simulationHandler.GetSimulationConflicts)

			// 获取所有可用场景
			simulation.GET("/scenarios", simulationHandler.GetScenarios)

			// 获取单个场景详情
			simulation.GET("/scenarios/:id", simulationHandler.GetScenarioByID)

			// 创建新场景
			simulation.POST("/scenarios", simulationHandler.CreateScenario)

			// 删除场景
			simulation.DELETE("/scenarios/:id", simulationHandler.DeleteScenario)
		}

		// 审计日志相关接口
		auditLogs := api.Group("/audit-logs")
		{
			// 获取所有日志
			auditLogs.GET("", auditHandler.GetAllLogs)

			// 获取日志统计信息
			auditLogs.GET("/statistics", auditHandler.GetStatistics)

			// 获取最近日志
			auditLogs.GET("/recent", auditHandler.GetRecentLogs)

			// 根据筛选条件获取日志
			auditLogs.GET("/filter", auditHandler.GetLogsByFilter)

			// 获取床位相关日志
			auditLogs.GET("/bed/:id", auditHandler.GetLogsByBed)

			// 获取患者相关日志
			auditLogs.GET("/patient/:id", auditHandler.GetLogsByPatient)

			// 获取指定操作类型的日志
			auditLogs.GET("/action/:action", auditHandler.GetLogsByAction)

			// 获取单个日志
			auditLogs.GET("/:id", auditHandler.GetLogByID)

			// 清除所有日志
			auditLogs.DELETE("", auditHandler.ClearLogs)
		}

		// 备份相关接口
		backup := api.Group("/backup")
		{
			// 获取所有备份列表
			backup.GET("", backupHandler.GetAllBackups)

			// 获取备份统计信息
			backup.GET("/statistics", backupHandler.GetBackupStatistics)

			// 创建备份
			backup.POST("", backupHandler.CreateBackup)

			// 获取单个备份信息
			backup.GET("/:id", backupHandler.GetBackupByID)

			// 下载备份文件
			backup.GET("/:id/download", backupHandler.DownloadBackup)

			// 删除备份
			backup.DELETE("/:id", backupHandler.DeleteBackup)
		}

		// 恢复接口
		api.POST("/restore", backupHandler.RestoreBackup)
	}

	// WebSocket 接口
	r.GET("/ws", wsHandler.HandleWebSocket)

	// WebSocket 状态接口
	r.GET("/ws/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success":      true,
			"client_count": wsHandler.GetClientCount(),
		})
	})

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s (Grid: %dx%d)...", addr, cfg.Grid.DefaultRows, cfg.Grid.DefaultCols)
	log.Printf("WebSocket endpoint: ws://%s/ws", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

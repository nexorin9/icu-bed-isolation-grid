package services

import (
	"fmt"
	"sync"
	"time"

	"icu-bed-isolation-grid/internal/models"
)

// ConstraintService 约束计算服务
type ConstraintService struct {
	bedService  *BedService
	ruleService *RuleService
	conflicts   map[string]*models.Conflict // conflictID -> Conflict
	mu          sync.RWMutex

	// 性能优化：缓存
	occupiedBedsCache []*models.Bed
	cacheTime         time.Time
	cacheTTL          time.Duration
}

// NewConstraintService 创建约束计算服务
func NewConstraintService(bedService *BedService, ruleService *RuleService) *ConstraintService {
	return &ConstraintService{
		bedService:  bedService,
		ruleService: ruleService,
		conflicts:   make(map[string]*models.Conflict),
		cacheTTL:    5 * time.Second, // 缓存 5 秒
	}
}

// getOccupiedBedsOptimized 获取已占用床位（带缓存）
func (s *ConstraintService) getOccupiedBedsOptimized(grid *models.Grid) []*models.Bed {
	// 检查缓存是否有效
	if s.occupiedBedsCache != nil && time.Since(s.cacheTime) < s.cacheTTL {
		return s.occupiedBedsCache
	}

	// 重新计算
	var occupied []*models.Bed
	for i := 0; i < grid.Rows; i++ {
		for j := 0; j < grid.Cols; j++ {
			bed := &grid.Beds[i][j]
			if bed.Status == models.BedStatusOccupied && bed.PatientID != "" {
				occupied = append(occupied, bed)
			}
		}
	}

	s.occupiedBedsCache = occupied
	s.cacheTime = time.Now()
	return occupied
}

// invalidateCache 使缓存失效
func (s *ConstraintService) invalidateCache() {
	s.occupiedBedsCache = nil
}

// CalculateDistance 计算两个床位之间的曼哈顿距离
func CalculateDistance(bed1, bed2 *models.Bed) int {
	dr := bed1.Row - bed2.Row
	if dr < 0 {
		dr = -dr
	}
	dc := bed1.Col - bed2.Col
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}

// CalculateEuclideanDistance 计算两个床位之间的欧几里得距离（平方）
func CalculateEuclideanDistance(bed1, bed2 *models.Bed) float64 {
	dr := float64(bed1.Row - bed2.Row)
	dc := float64(bed1.Col - bed2.Col)
	return dr*dr + dc*dc
}

// CheckRule 检测单条规则是否产生冲突
func (s *ConstraintService) CheckRule(rule *models.Rule, grid *models.Grid, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	if !rule.Enabled {
		return conflicts
	}

	// 使用优化的已占用床位列表
	occupiedBeds := s.getOccupiedBedsOptimized(grid)

	// 遍历所有已占用床位
	for _, bed := range occupiedBeds {
		if bed.PatientID == "" {
			continue
		}

		// 获取源患者
		sourcePatient, exists := patients[bed.PatientID]
		if !exists {
			continue
		}

		// 检查患者是否匹配规则条件
		if !rule.MatchesPatient(sourcePatient) {
			continue
		}

		// 根据规则类型检测冲突
		switch rule.Type {
		case models.RuleTypeDistance:
			conflicts = append(conflicts, s.checkDistanceRule(rule, grid, bed, sourcePatient, patients)...)
		case models.RuleTypeAdjacency:
			conflicts = append(conflicts, s.checkAdjacencyRule(rule, grid, bed, sourcePatient, patients)...)
		case models.RuleTypeExclusive:
			conflicts = append(conflicts, s.checkExclusiveRule(rule, grid, bed, sourcePatient, patients)...)
		case models.RuleTypeZone:
			conflicts = append(conflicts, s.checkZoneRule(rule, grid, bed, sourcePatient, patients)...)
		}
	}

	return conflicts
}

// checkDistanceRule 检查距离约束规则
func (s *ConstraintService) checkDistanceRule(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict
	minDistance := rule.Condition.MinDistance

	// 获取范围内的所有床位
	nearbyBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, minDistance)

	for _, nearbyBed := range nearbyBeds {
		if nearbyBed.Status != models.BedStatusOccupied || nearbyBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[nearbyBed.PatientID]
		if !exists {
			continue
		}

		// 检查目标患者是否匹配规则的约束目标
		if rule.MatchesTarget(targetPatient) {
			distance := CalculateDistance(sourceBed, &nearbyBed)
			conflict := s.createConflict(rule, models.ConflictTypeDistanceViolation, sourceBed, &nearbyBed, sourcePatient, targetPatient, distance)
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts
}

// checkAdjacencyRule 检查相邻约束规则
func (s *ConstraintService) checkAdjacencyRule(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	// 获取相邻床位（距离为1）
	adjacentBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, 1)

	for _, adjBed := range adjacentBeds {
		if adjBed.Status != models.BedStatusOccupied || adjBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[adjBed.PatientID]
		if !exists {
			continue
		}

		// 检查目标患者是否匹配规则的约束目标
		if rule.MatchesTarget(targetPatient) {
			conflict := s.createConflict(rule, models.ConflictTypeAdjacencyRisk, sourceBed, &adjBed, sourcePatient, targetPatient, 1)
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts
}

// checkExclusiveRule 检查排他约束规则
func (s *ConstraintService) checkExclusiveRule(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	// 排他规则：周围一定范围内不能有任何患者
	exclusiveRadius := rule.Condition.MinDistance
	if exclusiveRadius <= 0 {
		exclusiveRadius = 1 // 默认周围1格
	}

	nearbyBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, exclusiveRadius)

	for _, nearbyBed := range nearbyBeds {
		if nearbyBed.Status != models.BedStatusOccupied || nearbyBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[nearbyBed.PatientID]
		if !exists {
			continue
		}

		// 排他规则：任何患者都在约束范围内
		distance := CalculateDistance(sourceBed, &nearbyBed)
		conflict := s.createConflict(rule, models.ConflictTypeExclusiveViolation, sourceBed, &nearbyBed, sourcePatient, targetPatient, distance)
		conflicts = append(conflicts, conflict)
	}

	return conflicts
}

// checkZoneRule 检查区域约束规则
func (s *ConstraintService) checkZoneRule(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	// 区域规则：检查源床位是否在排除区域内
	if rule.Condition.ExcludeZone != "" && sourceBed.Zone == rule.Condition.ExcludeZone {
		conflict := models.Conflict{
			ID:              generateConflictID(rule.ID, sourceBed.ID, ""),
			RuleID:          rule.ID,
			RuleName:        rule.Name,
			Type:            models.ConflictTypeZoneViolation,
			Severity:        determineSeverity(rule.Priority),
			SourceBedID:     sourceBed.ID,
			TargetBedID:     "",
			SourcePatientID: sourcePatient.ID,
			TargetPatientID: "",
			Description:     fmt.Sprintf("患者 %s（%s）位于排除区域 %s", sourcePatient.Name, sourceBed.ID, sourceBed.Zone),
			Suggestion:      fmt.Sprintf("建议将患者移出 %s 区域", sourceBed.Zone),
			DetectedAt:      time.Now().Format(time.RFC3339),
		}
		conflicts = append(conflicts, conflict)
	}

	// 检查是否缺少要求区域
	if rule.Condition.RequireZone != "" && sourceBed.Zone != rule.Condition.RequireZone {
		conflict := models.Conflict{
			ID:              generateConflictID(rule.ID, sourceBed.ID, ""),
			RuleID:          rule.ID,
			RuleName:        rule.Name,
			Type:            models.ConflictTypeZoneViolation,
			Severity:        determineSeverity(rule.Priority),
			SourceBedID:     sourceBed.ID,
			TargetBedID:     "",
			SourcePatientID: sourcePatient.ID,
			TargetPatientID: "",
			Description:     fmt.Sprintf("患者 %s（%s）应位于 %s 区域，当前在 %s", sourcePatient.Name, sourceBed.ID, rule.Condition.RequireZone, sourceBed.Zone),
			Suggestion:      fmt.Sprintf("建议将患者移至 %s 区域", rule.Condition.RequireZone),
			DetectedAt:      time.Now().Format(time.RFC3339),
		}
		conflicts = append(conflicts, conflict)
	}

	return conflicts
}

// createConflict 创建冲突对象
func (s *ConstraintService) createConflict(rule *models.Rule, conflictType models.ConflictType, sourceBed, targetBed *models.Bed, sourcePatient, targetPatient *models.Patient, distance int) models.Conflict {
	severity := determineSeverity(rule.Priority)

	description := formatConflictDescription(rule, sourceBed, targetBed, sourcePatient, targetPatient, distance)
	suggestion := formatConflictSuggestion(rule, sourceBed, targetBed, sourcePatient, targetPatient)

	return models.Conflict{
		ID:              generateConflictID(rule.ID, sourceBed.ID, targetBed.ID),
		RuleID:          rule.ID,
		RuleName:        rule.Name,
		Type:            conflictType,
		Severity:        severity,
		SourceBedID:     sourceBed.ID,
		TargetBedID:     targetBed.ID,
		SourcePatientID: sourcePatient.ID,
		TargetPatientID: targetPatient.ID,
		Description:     description,
		Suggestion:      suggestion,
		Distance:        distance,
		DetectedAt:      time.Now().Format(time.RFC3339),
	}
}

// CheckAllRules 检测所有规则
func (s *ConstraintService) CheckAllRules() []models.Conflict {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 使缓存失效
	s.invalidateCache()

	// 获取网格和患者数据
	grid := s.bedService.GetGrid()
	if grid == nil {
		return nil
	}

	// 获取患者映射（需要从 BedService 获取）
	patients := make(map[string]*models.Patient)
	for _, patient := range s.bedService.GetAllPatients() {
		patients[patient.ID] = patient
	}

	// 获取所有启用的规则
	rules := s.ruleService.GetEnabledRules()

	// 清空旧冲突
	s.conflicts = make(map[string]*models.Conflict)

	var allConflicts []models.Conflict

	// 检测每条规则
	for _, rule := range rules {
		conflicts := s.CheckRule(rule, grid, patients)
		allConflicts = append(allConflicts, conflicts...)
	}

	// 存储冲突
	for i := range allConflicts {
		s.conflicts[allConflicts[i].ID] = &allConflicts[i]
	}

	return allConflicts
}

// CollectConflicts 收集所有冲突
func (s *ConstraintService) CollectConflicts() []models.Conflict {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conflicts := make([]models.Conflict, 0, len(s.conflicts))
	for _, conflict := range s.conflicts {
		conflicts = append(conflicts, *conflict)
	}

	return conflicts
}

// GetConflictsByBed 获取指定床位的冲突
func (s *ConstraintService) GetConflictsByBed(bedID string) []models.Conflict {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var conflicts []models.Conflict
	for _, conflict := range s.conflicts {
		if conflict.InvolvesBed(bedID) {
			conflicts = append(conflicts, *conflict)
		}
	}

	return conflicts
}

// GetConflictsBySeverity 按严重程度获取冲突
func (s *ConstraintService) GetConflictsBySeverity(severity models.ConflictSeverity) []models.Conflict {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var conflicts []models.Conflict
	for _, conflict := range s.conflicts {
		if conflict.Severity == severity {
			conflicts = append(conflicts, *conflict)
		}
	}

	return conflicts
}

// GetHighSeverityConflicts 获取高风险冲突
func (s *ConstraintService) GetHighSeverityConflicts() []models.Conflict {
	return s.GetConflictsBySeverity(models.ConflictSeverityHigh)
}

// GetConflictCount 获取冲突数量
func (s *ConstraintService) GetConflictCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.conflicts)
}

// GetConflictStatistics 获取冲突统计
func (s *ConstraintService) GetConflictStatistics() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]interface{}{
		"total":     len(s.conflicts),
		"byType":    make(map[models.ConflictType]int),
		"bySeverity": make(map[models.ConflictSeverity]int),
	}

	byType := stats["byType"].(map[models.ConflictType]int)
	bySeverity := stats["bySeverity"].(map[models.ConflictSeverity]int)

	for _, conflict := range s.conflicts {
		byType[conflict.Type]++
		bySeverity[conflict.Severity]++
	}

	return stats
}

// ClearConflicts 清除所有冲突
func (s *ConstraintService) ClearConflicts() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conflicts = make(map[string]*models.Conflict)
}

// CheckPotentialAssignment 检查潜在的患者分配是否会产生冲突
func (s *ConstraintService) CheckPotentialAssignment(bedID string, patient *models.Patient) []models.Conflict {
	s.mu.RLock()
	defer s.mu.RUnlock()

	grid := s.bedService.GetGrid()
	if grid == nil {
		return nil
	}

	bed := grid.GetBedByID(bedID)
	if bed == nil {
		return nil
	}

	// 获取患者映射
	patients := make(map[string]*models.Patient)
	for _, p := range s.bedService.GetAllPatients() {
		patients[p.ID] = p
	}
	// 添加待分配患者
	patients[patient.ID] = patient

	rules := s.ruleService.GetEnabledRules()

	var potentialConflicts []models.Conflict

	// 临时创建床位状态
	tempBed := *bed
	tempBed.Status = models.BedStatusOccupied
	tempBed.PatientID = patient.ID

	// 检查每条规则
	for _, rule := range rules {
		if !rule.MatchesPatient(patient) {
			continue
		}

		// 根据规则类型检测潜在冲突
		switch rule.Type {
		case models.RuleTypeDistance:
			potentialConflicts = append(potentialConflicts, s.checkDistanceRuleForBed(rule, grid, &tempBed, patient, patients)...)
		case models.RuleTypeAdjacency:
			potentialConflicts = append(potentialConflicts, s.checkAdjacencyRuleForBed(rule, grid, &tempBed, patient, patients)...)
		case models.RuleTypeExclusive:
			potentialConflicts = append(potentialConflicts, s.checkExclusiveRuleForBed(rule, grid, &tempBed, patient, patients)...)
		case models.RuleTypeZone:
			potentialConflicts = append(potentialConflicts, s.checkZoneRule(rule, grid, &tempBed, patient, patients)...)
		}
	}

	return potentialConflicts
}

// checkDistanceRuleForBed 为指定床位检查距离规则
func (s *ConstraintService) checkDistanceRuleForBed(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict
	minDistance := rule.Condition.MinDistance

	nearbyBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, minDistance)

	for _, nearbyBed := range nearbyBeds {
		if nearbyBed.ID == sourceBed.ID {
			continue
		}
		if nearbyBed.Status != models.BedStatusOccupied || nearbyBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[nearbyBed.PatientID]
		if !exists {
			continue
		}

		if rule.MatchesTarget(targetPatient) {
			distance := CalculateDistance(sourceBed, &nearbyBed)
			conflict := s.createConflict(rule, models.ConflictTypeDistanceViolation, sourceBed, &nearbyBed, sourcePatient, targetPatient, distance)
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts
}

// checkAdjacencyRuleForBed 为指定床位检查相邻规则
func (s *ConstraintService) checkAdjacencyRuleForBed(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	adjacentBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, 1)

	for _, adjBed := range adjacentBeds {
		if adjBed.ID == sourceBed.ID {
			continue
		}
		if adjBed.Status != models.BedStatusOccupied || adjBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[adjBed.PatientID]
		if !exists {
			continue
		}

		if rule.MatchesTarget(targetPatient) {
			conflict := s.createConflict(rule, models.ConflictTypeAdjacencyRisk, sourceBed, &adjBed, sourcePatient, targetPatient, 1)
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts
}

// checkExclusiveRuleForBed 为指定床位检查排他规则
func (s *ConstraintService) checkExclusiveRuleForBed(rule *models.Rule, grid *models.Grid, sourceBed *models.Bed, sourcePatient *models.Patient, patients map[string]*models.Patient) []models.Conflict {
	var conflicts []models.Conflict

	exclusiveRadius := rule.Condition.MinDistance
	if exclusiveRadius <= 0 {
		exclusiveRadius = 1
	}

	nearbyBeds := grid.GetBedsInRadius(sourceBed.Row, sourceBed.Col, exclusiveRadius)

	for _, nearbyBed := range nearbyBeds {
		if nearbyBed.ID == sourceBed.ID {
			continue
		}
		if nearbyBed.Status != models.BedStatusOccupied || nearbyBed.PatientID == "" {
			continue
		}

		targetPatient, exists := patients[nearbyBed.PatientID]
		if !exists {
			continue
		}

		distance := CalculateDistance(sourceBed, &nearbyBed)
		conflict := s.createConflict(rule, models.ConflictTypeExclusiveViolation, sourceBed, &nearbyBed, sourcePatient, targetPatient, distance)
		conflicts = append(conflicts, conflict)
	}

	return conflicts
}

// generateConflictID 生成冲突唯一标识
func generateConflictID(ruleID, sourceBedID, targetBedID string) string {
	if targetBedID == "" {
		return fmt.Sprintf("%s-%s-%d", ruleID, sourceBedID, time.Now().UnixNano())
	}
	return fmt.Sprintf("%s-%s-%s-%d", ruleID, sourceBedID, targetBedID, time.Now().UnixNano())
}

// determineSeverity 根据规则优先级确定冲突严重程度
func determineSeverity(priority int) models.ConflictSeverity {
	if priority >= 8 {
		return models.ConflictSeverityHigh
	} else if priority >= 5 {
		return models.ConflictSeverityMedium
	}
	return models.ConflictSeverityLow
}

// formatConflictDescription 格式化冲突描述
func formatConflictDescription(rule *models.Rule, sourceBed, targetBed *models.Bed, sourcePatient, targetPatient *models.Patient, distance int) string {
	switch rule.Type {
	case models.RuleTypeDistance:
		return fmt.Sprintf("床位 %s 患者 %s（%s感染）与床位 %s 患者 %s（免疫%s）距离仅 %d 格，违反规则「%s」",
			sourceBed.ID, sourcePatient.Name, formatInfectionStatus(sourcePatient.InfectionStatus),
			targetBed.ID, targetPatient.Name, formatImmuneStatus(targetPatient.ImmuneStatus),
			distance, rule.Name)
	case models.RuleTypeAdjacency:
		return fmt.Sprintf("床位 %s 患者 %s 与床位 %s 患者 %s 相邻，违反规则「%s」",
			sourceBed.ID, sourcePatient.Name, targetBed.ID, targetPatient.Name, rule.Name)
	case models.RuleTypeExclusive:
		return fmt.Sprintf("床位 %s 患者 %s 周围 %d 格内有患者 %s（床位 %s），违反排他规则「%s」",
			sourceBed.ID, sourcePatient.Name, distance, targetPatient.Name, targetBed.ID, rule.Name)
	default:
		return fmt.Sprintf("床位 %s 违反规则「%s」", sourceBed.ID, rule.Name)
	}
}

// formatConflictSuggestion 格式化冲突建议
func formatConflictSuggestion(rule *models.Rule, sourceBed, targetBed *models.Bed, sourcePatient, targetPatient *models.Patient) string {
	switch rule.Type {
	case models.RuleTypeDistance:
		return fmt.Sprintf("建议将患者 %s 移至距床位 %s 至少 %d 格以外的床位", targetPatient.Name, sourceBed.ID, rule.Condition.MinDistance)
	case models.RuleTypeAdjacency:
		return fmt.Sprintf("建议将患者 %s 移至不与床位 %s 相邻的床位", targetPatient.Name, sourceBed.ID)
	case models.RuleTypeExclusive:
		return fmt.Sprintf("建议清空床位 %s 周围 %d 格内的所有患者", sourceBed.ID, rule.Condition.MinDistance)
	default:
		return "建议调整床位分配"
	}
}

// formatInfectionStatus 格式化感染状态
func formatInfectionStatus(status models.InfectionStatus) string {
	switch status {
	case models.InfectionConfirmed:
		return "确诊"
	case models.InfectionSuspected:
		return "疑似"
	case models.InfectionColonized:
		return "定植"
	case models.InfectionCleared:
		return "已清除"
	default:
		return "无"
	}
}

// formatImmuneStatus 格式化免疫状态
func formatImmuneStatus(status models.ImmuneStatus) string {
	switch status {
	case models.ImmuneSuppressed:
		return "抑制"
	case models.ImmuneCompromised:
		return "缺陷"
	default:
		return "正常"
	}
}

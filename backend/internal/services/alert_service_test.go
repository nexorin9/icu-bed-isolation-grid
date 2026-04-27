package services

import (
	"testing"

	"icu-bed-isolation-grid/internal/models"
)

// setupAlertTest 创建测试环境
func setupAlertTest() (*BedService, *RuleService, *ConstraintService, *AlertService) {
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)
	alertService := NewAlertService(constraintService)

	// 初始化网格
	bedService.InitGrid(6, 8)

	// 手动添加测试规则（MRSA距离约束）
	rule := &models.Rule{
		ID:          "RULE001",
		Name:        "MRSA患者距离约束",
		Description: "MRSA确诊患者周围2格内不能有免疫抑制患者",
		Type:        models.RuleTypeDistance,
		Condition: models.RuleCondition{
			InfectionType:   models.InfectionTypeMRSA,
			InfectionStatus: models.InfectionConfirmed,
			MinDistance:     2,
		},
		Target: models.RuleTarget{
			ImmuneStatus: models.ImmuneSuppressed,
		},
		Priority: 10,
		Enabled:  true,
	}
	ruleService.AddRule(rule)

	return bedService, ruleService, constraintService, alertService
}

func TestAlertService_GenerateAlerts(t *testing.T) {
	// 创建依赖服务
	bedService := NewBedService()
	ruleService := NewRuleService()
	constraintService := NewConstraintService(bedService, ruleService)
	alertService := NewAlertService(constraintService)

	// 初始化网格
	bedService.InitGrid(6, 8)

	// 无冲突时生成预警
	alerts := alertService.GenerateAlerts()
	if len(alerts) != 0 {
		t.Errorf("无冲突时应无预警，但得到 %d 个预警", len(alerts))
	}
}

func TestAlertService_GenerateAlertsWithConflicts(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建两个患者：MRSA感染患者和免疫抑制患者
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	// 添加患者
	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)

	// 分配到相邻床位
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	// 生成预警
	alerts := alertService.GenerateAlerts()

	// 应该有预警产生
	if len(alerts) == 0 {
		t.Error("有冲突时应产生预警")
	}

	// 检查预警内容
	for _, alert := range alerts {
		if alert.Title == "" {
			t.Error("预警标题不应为空")
		}
		if alert.Message == "" {
			t.Error("预警消息不应为空")
		}
		if len(alert.Conflicts) == 0 {
			t.Error("预警应包含关联冲突")
		}
		if alert.Status != AlertStatusActive {
			t.Errorf("新预警状态应为 active，实际为 %s", alert.Status)
		}
	}
}

func TestAlertService_AlertLevels(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alertService.GenerateAlerts()

	// 测试按级别获取预警
	highAlerts := alertService.GetHighAlerts()
	// 根据规则优先级，可能有高风险预警
	t.Logf("高风险预警数: %d", len(highAlerts))

	// 测试获取活跃预警
	activeAlerts := alertService.GetActiveAlerts()
	if len(activeAlerts) == 0 {
		t.Error("应有活跃预警")
	}
}

func TestAlertService_AcknowledgeAlert(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alerts := alertService.GenerateAlerts()

	if len(alerts) > 0 {
		alertID := alerts[0].ID

		// 确认预警
		err := alertService.AcknowledgeAlert(alertID, "护士张三")
		if err != nil {
			t.Errorf("确认预警失败: %v", err)
		}

		// 验证状态更新
		alert := alertService.GetAlertByID(alertID)
		if alert.Status != AlertStatusAcknowledged {
			t.Errorf("预警状态应为 acknowledged，实际为 %s", alert.Status)
		}
		if alert.AcknowledgedBy != "护士张三" {
			t.Errorf("确认人应为 '护士张三'，实际为 '%s'", alert.AcknowledgedBy)
		}
	}
}

func TestAlertService_IgnoreAlert(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alerts := alertService.GenerateAlerts()

	if len(alerts) > 0 {
		alertID := alerts[0].ID

		// 忽略预警
		err := alertService.IgnoreAlert(alertID)
		if err != nil {
			t.Errorf("忽略预警失败: %v", err)
		}

		// 验证状态更新
		alert := alertService.GetAlertByID(alertID)
		if alert.Status != AlertStatusIgnored {
			t.Errorf("预警状态应为 ignored，实际为 %s", alert.Status)
		}
	}
}

func TestAlertService_ResolveAlert(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alerts := alertService.GenerateAlerts()

	if len(alerts) > 0 {
		alertID := alerts[0].ID

		// 解决预警
		err := alertService.ResolveAlert(alertID)
		if err != nil {
			t.Errorf("解决预警失败: %v", err)
		}

		// 验证状态更新
		alert := alertService.GetAlertByID(alertID)
		if alert.Status != AlertStatusResolved {
			t.Errorf("预警状态应为 resolved，实际为 %s", alert.Status)
		}
	}
}

func TestAlertService_GetAlertSummary(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alertService.GenerateAlerts()

	// 获取摘要
	summary := alertService.GetAlertSummary()

	t.Logf("预警摘要: 总数=%d, 高风险=%d, 中风险=%d, 低风险=%d, 活跃=%d, 已确认=%d",
		summary.TotalAlerts, summary.HighAlerts, summary.MediumAlerts, summary.LowAlerts,
		summary.ActiveAlerts, summary.AcknowledgedAlerts)

	if summary.TotalAlerts == 0 {
		t.Error("应有预警")
	}
}

func TestAlertService_ClearAlerts(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	alertService.GenerateAlerts()

	// 清除预警
	alertService.ClearAlerts()

	// 验证清除
	if alertService.GetAlertCount() != 0 {
		t.Error("清除后应无预警")
	}
}

func TestAlertService_CheckAndAlert(t *testing.T) {
	bedService, _, _, alertService := setupAlertTest()

	// 无冲突场景
	alerts, hasHigh := alertService.CheckAndAlert()
	if len(alerts) != 0 {
		t.Error("无冲突时应无预警")
	}
	if hasHigh {
		t.Error("无冲突时不应有高风险预警")
	}

	// 创建冲突场景
	mrsaPatient := &models.Patient{
		ID:             "P001",
		Name:           "张三",
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}
	immunePatient := &models.Patient{
		ID:           "P002",
		Name:         "李四",
		InfectionStatus: models.InfectionNone,
		ImmuneStatus: models.ImmuneSuppressed,
	}

	bedService.AddPatient(mrsaPatient)
	bedService.AddPatient(immunePatient)
	bedService.AssignPatient("A01", mrsaPatient)
	bedService.AssignPatient("A02", immunePatient)

	// 有冲突场景
	alerts, hasHigh = alertService.CheckAndAlert()
	if len(alerts) == 0 {
		t.Error("有冲突时应产生预警")
	}
	t.Logf("有冲突: 预警数=%d, 有高风险=%v", len(alerts), hasHigh)
}

func TestAlertService_FormatAlertTitle(t *testing.T) {
	alertService := &AlertService{}

	// 测试高风险标题
	highTitle := alertService.formatAlertTitle(AlertLevelHigh, 3)
	if highTitle == "" {
		t.Error("高风险标题不应为空")
	}
	t.Logf("高风险标题: %s", highTitle)

	// 测试中风险标题
	mediumTitle := alertService.formatAlertTitle(AlertLevelMedium, 2)
	if mediumTitle == "" {
		t.Error("中风险标题不应为空")
	}
	t.Logf("中风险标题: %s", mediumTitle)

	// 测试低风险标题
	lowTitle := alertService.formatAlertTitle(AlertLevelLow, 1)
	if lowTitle == "" {
		t.Error("低风险标题不应为空")
	}
	t.Logf("低风险标题: %s", lowTitle)
}

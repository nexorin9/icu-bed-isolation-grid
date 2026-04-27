package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// Validator 验证器
type Validator struct {
	errors map[string]string
}

// NewValidator 创建验证器
func NewValidator() *Validator {
	return &Validator{
		errors: make(map[string]string),
	}
}

// Required 验证必填字段
func (v *Validator) Required(field, value, message string) *Validator {
	if strings.TrimSpace(value) == "" {
		if message == "" {
			message = field + " 不能为空"
		}
		v.errors[field] = message
	}
	return v
}

// RequiredInt 验证必填整数字段
func (v *Validator) RequiredInt(field string, value int, message string) *Validator {
	if value == 0 {
		if message == "" {
			message = field + " 不能为空或零"
		}
		v.errors[field] = message
	}
	return v
}

// Min 验证最小值
func (v *Validator) Min(field string, value, min int, message string) *Validator {
	if value < min {
		if message == "" {
			message = field + " 不能小于 " + string(rune(min+'0'))
		}
		v.errors[field] = message
	}
	return v
}

// Max 验证最大值
func (v *Validator) Max(field string, value, max int, message string) *Validator {
	if value > max {
		if message == "" {
			message = field + " 不能大于 " + string(rune(max+'0'))
		}
		v.errors[field] = message
	}
	return v
}

// Range 验证范围
func (v *Validator) Range(field string, value, min, max int, message string) *Validator {
	if value < min || value > max {
		if message == "" {
			message = field + " 必须在指定范围内"
		}
		v.errors[field] = message
	}
	return v
}

// Match 验证正则匹配
func (v *Validator) Match(field, value, pattern, message string) *Validator {
	if value == "" {
		return v
	}
	matched, _ := regexp.MatchString(pattern, value)
	if !matched {
		if message == "" {
			message = field + " 格式无效"
		}
		v.errors[field] = message
	}
	return v
}

// OneOf 验证枚举值
func (v *Validator) OneOf(field, value string, allowed []string, message string) *Validator {
	if value == "" {
		return v
	}
	for _, a := range allowed {
		if value == a {
			return v
		}
	}
	if message == "" {
		message = field + " 值无效"
	}
	v.errors[field] = message
	return v
}

// Valid 返回验证是否通过
func (v *Validator) Valid() bool {
	return len(v.errors) == 0
}

// Errors 返回验证错误
func (v *Validator) Errors() map[string]string {
	return v.errors
}

// Error 返回第一个错误消息
func (v *Validator) Error() string {
	for _, msg := range v.errors {
		return msg
	}
	return ""
}

// ValidateMiddleware 参数验证中间件
func ValidateMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// ValidatePagination 验证分页参数
func ValidatePagination(c *gin.Context) (page, pageSize int, err error) {
	page = 1
	pageSize = 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, e := parseInt(pageStr); e == nil && p > 0 {
			page = p
		} else {
			return 0, 0, NewAppError(ErrInvalidParameter, "page 参数无效", http.StatusBadRequest)
		}
	}

	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, e := parseInt(pageSizeStr); e == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		} else {
			return 0, 0, NewAppError(ErrInvalidParameter, "pageSize 参数无效（最大 100）", http.StatusBadRequest)
		}
	}

	return page, pageSize, nil
}

// ValidateGridConfig 验证网格配置
func ValidateGridConfig(rows, cols int) *AppError {
	if rows < 1 || rows > 26 {
		return NewAppError(ErrGridInvalid, "网格行数必须在 1-26 之间", http.StatusBadRequest)
	}
	if cols < 1 || cols > 99 {
		return NewAppError(ErrGridInvalid, "网格列数必须在 1-99 之间", http.StatusBadRequest)
	}
	return nil
}

// ValidateInfectionStatus 验证感染状态
func ValidateInfectionStatus(status string) bool {
	validStatuses := []string{"none", "suspected", "confirmed", "colonized", "cleared"}
	for _, s := range validStatuses {
		if status == s {
			return true
		}
	}
	return false
}

// ValidateImmuneStatus 验证免疫状态
func ValidateImmuneStatus(status string) bool {
	validStatuses := []string{"normal", "suppressed", "compromised"}
	for _, s := range validStatuses {
		if status == s {
			return true
		}
	}
	return false
}

// ValidateBedStatus 验证床位状态
func ValidateBedStatus(status string) bool {
	validStatuses := []string{"empty", "occupied", "reserved", "cleaning", "blocked"}
	for _, s := range validStatuses {
		if status == s {
			return true
		}
	}
	return false
}

// ValidateRuleType 验证规则类型
func ValidateRuleType(ruleType string) bool {
	validTypes := []string{"distance", "zone", "adjacency", "exclusive"}
	for _, t := range validTypes {
		if ruleType == t {
			return true
		}
	}
	return false
}

// ValidateSeverity 验证严重程度
func ValidateSeverity(severity string) bool {
	validSeverities := []string{"high", "medium", "low"}
	for _, s := range validSeverities {
		if severity == s {
			return true
		}
	}
	return false
}

// parseInt 解析整数
func parseInt(s string) (int, error) {
	var result int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, NewAppError(ErrInvalidParameter, "无效的数字格式", http.StatusBadRequest)
		}
		result = result*10 + int(c-'0')
	}
	return result, nil
}

// SanitizeString 清理字符串输入
func SanitizeString(s string) string {
	// 移除前后空白
	s = strings.TrimSpace(s)
	// 移除控制字符
	var result strings.Builder
	for _, r := range s {
		if r >= 32 || r == '\n' || r == '\t' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// SanitizeInput 清理输入字符串，防止注入
func SanitizeInput(s string) string {
	// 移除危险字符
	s = SanitizeString(s)
	// 移除 SQL 注入关键字（简化实现）
	dangerous := []string{"--", ";", "/*", "*/", "DROP", "DELETE", "UPDATE", "INSERT"}
	result := s
	for _, d := range dangerous {
		result = strings.ReplaceAll(result, d, "")
	}
	return result
}

// ValidateBedIDParam 验证床位 ID 路径参数
func ValidateBedIDParam(c *gin.Context) (string, *AppError) {
	bedID := c.Param("id")
	if bedID == "" {
		return "", NewAppError(ErrMissingParameter, "床位 ID 不能为空", http.StatusBadRequest)
	}
	if !ValidateBedID(bedID) {
		return "", NewAppError(ErrInvalidID, "床位 ID 格式无效（应为字母+数字，如 A01）", http.StatusBadRequest)
	}
	return bedID, nil
}

// ValidatePatientIDParam 验证患者 ID 路径参数
func ValidatePatientIDParam(c *gin.Context) (string, *AppError) {
	patientID := c.Param("id")
	if patientID == "" {
		return "", NewAppError(ErrMissingParameter, "患者 ID 不能为空", http.StatusBadRequest)
	}
	if !ValidatePatientID(patientID) {
		return "", NewAppError(ErrInvalidID, "患者 ID 格式无效（应以 P 开头，如 P001）", http.StatusBadRequest)
	}
	return patientID, nil
}

// ValidateRuleIDParam 验证规则 ID 路径参数
func ValidateRuleIDParam(c *gin.Context) (string, *AppError) {
	ruleID := c.Param("id")
	if ruleID == "" {
		return "", NewAppError(ErrMissingParameter, "规则 ID 不能为空", http.StatusBadRequest)
	}
	if !ValidateRuleID(ruleID) {
		return "", NewAppError(ErrInvalidID, "规则 ID 格式无效（应以 RULE 开头，如 RULE001）", http.StatusBadRequest)
	}
	return ruleID, nil
}

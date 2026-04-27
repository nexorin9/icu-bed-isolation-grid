package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorCode 错误码定义
type ErrorCode string

const (
	// 通用错误
	ErrBadRequest    ErrorCode = "BAD_REQUEST"
	ErrUnauthorized  ErrorCode = "UNAUTHORIZED"
	ErrForbidden     ErrorCode = "FORBIDDEN"
	ErrNotFound      ErrorCode = "NOT_FOUND"
	ErrInternal      ErrorCode = "INTERNAL_ERROR"
	ErrServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"

	// 业务错误
	ErrBedNotFound       ErrorCode = "BED_NOT_FOUND"
	ErrBedOccupied       ErrorCode = "BED_OCCUPIED"
	ErrBedInvalidStatus  ErrorCode = "BED_INVALID_STATUS"
	ErrPatientNotFound   ErrorCode = "PATIENT_NOT_FOUND"
	ErrPatientAssigned   ErrorCode = "PATIENT_ASSIGNED"
	ErrRuleNotFound      ErrorCode = "RULE_NOT_FOUND"
	ErrRuleInvalid       ErrorCode = "RULE_INVALID"
	ErrConflictNotFound  ErrorCode = "CONFLICT_NOT_FOUND"
	ErrAlertNotFound     ErrorCode = "ALERT_NOT_FOUND"
	ErrGridInvalid       ErrorCode = "GRID_INVALID"
	ErrScenarioNotFound  ErrorCode = "SCENARIO_NOT_FOUND"
	ErrSimulationNotActive ErrorCode = "SIMULATION_NOT_ACTIVE"

	// 参数验证错误
	ErrInvalidID         ErrorCode = "INVALID_ID"
	ErrInvalidParameter  ErrorCode = "INVALID_PARAMETER"
	ErrMissingParameter  ErrorCode = "MISSING_PARAMETER"
	ErrInvalidFormat     ErrorCode = "INVALID_FORMAT"
)

// ErrorResponse 统一错误响应格式
type ErrorResponse struct {
	Success   bool      `json:"success"`
	Error     string    `json:"error"`
	Code      ErrorCode `json:"code,omitempty"`
	Message   string    `json:"message,omitempty"`
	Details   string    `json:"details,omitempty"`
	RequestID string    `json:"requestId,omitempty"`
}

// AppError 应用错误结构
type AppError struct {
	Code     ErrorCode
	Message  string
	Details  string
	HTTPStatus int
}

// Error 实现 error 接口
func (e *AppError) Error() string {
	return e.Message
}

// NewAppError 创建应用错误
func NewAppError(code ErrorCode, message string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
	}
}

// NewAppErrorWithDetails 创建带详情的应用错误
func NewAppErrorWithDetails(code ErrorCode, message string, details string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		HTTPStatus: httpStatus,
	}
}

// 预定义错误
var (
	// 通用错误
	ErrBadRequestError = NewAppError(ErrBadRequest, "请求参数无效", http.StatusBadRequest)
	ErrNotFoundError   = NewAppError(ErrNotFound, "资源不存在", http.StatusNotFound)
	ErrInternalError   = NewAppError(ErrInternal, "服务器内部错误", http.StatusInternalServerError)

	// 床位错误
	ErrBedNotFoundError = NewAppError(ErrBedNotFound, "床位不存在", http.StatusNotFound)
	ErrBedOccupiedError = NewAppError(ErrBedOccupied, "床位已被占用", http.StatusBadRequest)
	ErrBedEmptyError    = NewAppError(ErrBedOccupied, "床位为空，无患者可移除", http.StatusBadRequest)

	// 患者错误
	ErrPatientNotFoundError = NewAppError(ErrPatientNotFound, "患者不存在", http.StatusNotFound)

	// 规则错误
	ErrRuleNotFoundError = NewAppError(ErrRuleNotFound, "规则不存在", http.StatusNotFound)
	ErrRuleInvalidError  = NewAppError(ErrRuleInvalid, "规则配置无效", http.StatusBadRequest)

	// 网格错误
	ErrGridInvalidError = NewAppError(ErrGridInvalid, "网格配置无效", http.StatusBadRequest)

	// 场景错误
	ErrScenarioNotFoundError = NewAppError(ErrScenarioNotFound, "场景不存在", http.StatusNotFound)
)

// SendError 发送错误响应
func SendError(c *gin.Context, err *AppError) {
	response := ErrorResponse{
		Success: false,
		Error:   err.Message,
		Code:    err.Code,
		Message: err.Message,
		Details: err.Details,
	}

	// 获取请求 ID（如果有）
	if requestID := c.GetString("requestId"); requestID != "" {
		response.RequestID = requestID
	}

	c.JSON(err.HTTPStatus, response)
}

// SendErrorWithMessage 发送带自定义消息的错误响应
func SendErrorWithMessage(c *gin.Context, err *AppError, customMessage string) {
	response := ErrorResponse{
		Success: false,
		Error:   customMessage,
		Code:    err.Code,
		Message: customMessage,
		Details: err.Details,
	}

	if requestID := c.GetString("requestId"); requestID != "" {
		response.RequestID = requestID
	}

	c.JSON(err.HTTPStatus, response)
}

// SendBadRequest 发送参数错误响应
func SendBadRequest(c *gin.Context, message string) {
	SendError(c, NewAppError(ErrBadRequest, message, http.StatusBadRequest))
}

// SendNotFound 发送资源不存在响应
func SendNotFound(c *gin.Context, message string) {
	SendError(c, NewAppError(ErrNotFound, message, http.StatusNotFound))
}

// SendInternalError 发送服务器错误响应
func SendInternalError(c *gin.Context, message string) {
	SendError(c, NewAppError(ErrInternal, message, http.StatusInternalServerError))
}

// SendSuccess 发送成功响应
func SendSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

// SendSuccessWithMessage 发送带消息的成功响应
func SendSuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

// SendSuccessWithCount 发送带计数的结果响应
func SendSuccessWithCount(c *gin.Context, data interface{}, count int) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"count":   count,
	})
}

// ValidateBedID 验证床位 ID
func ValidateBedID(bedID string) bool {
	if len(bedID) < 3 {
		return false
	}
	// 床位 ID 格式：字母区号 + 两位数字（如 A01, B12）
	letter := bedID[0]
	if letter < 'A' || letter > 'Z' {
		return false
	}
	for i := 1; i < len(bedID); i++ {
		if bedID[i] < '0' || bedID[i] > '9' {
			return false
		}
	}
	return true
}

// ValidatePatientID 验证患者 ID
func ValidatePatientID(patientID string) bool {
	if len(patientID) < 2 {
		return false
	}
	// 患者 ID 格式：P + 数字（如 P001, P123）
	if patientID[0] != 'P' {
		return false
	}
	for i := 1; i < len(patientID); i++ {
		if patientID[i] < '0' || patientID[i] > '9' {
			return false
		}
	}
	return true
}

// ValidateRuleID 验证规则 ID
func ValidateRuleID(ruleID string) bool {
	if len(ruleID) < 5 {
		return false
	}
	// 规则 ID 格式：RULE + 数字（如 RULE001）
	if ruleID[:4] != "RULE" {
		return false
	}
	for i := 4; i < len(ruleID); i++ {
		if ruleID[i] < '0' || ruleID[i] > '9' {
			return false
		}
	}
	return true
}

// ErrorHandler 中间件：全局错误处理
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有未处理的错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			// 根据错误类型返回不同的响应
			switch err.Type {
			case gin.ErrorTypeBind:
				SendBadRequest(c, "请求参数格式错误: " + err.Error())
			case gin.ErrorTypePrivate:
				SendInternalError(c, err.Error())
			default:
				SendInternalError(c, err.Error())
			}
		}
	}
}

// RequestIDMiddleware 请求 ID 中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成简单的请求 ID（时间戳 + 随机数）
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("requestId", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// generateRequestID 生成请求 ID
func generateRequestID() string {
	// 简单实现：使用时间戳
	// 实际生产环境可使用 UUID
	return "req_" + getCurrentTimestamp()
}

// getCurrentTimestamp 获取当前时间戳字符串
func getCurrentTimestamp() string {
	// 使用 Gin 的上下文获取时间信息
	// 简化实现
	return "timestamp"
}

// RecoveryMiddleware 恢复中间件，捕获 panic
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录错误日志
				// 实际生产环境应使用日志库
				SendInternalError(c, "服务器内部错误，请稍后重试")
				c.Abort()
			}
		}()
		c.Next()
	}
}
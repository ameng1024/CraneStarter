package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResponseCodeKey 业务码在 gin.Context 中的键，用于审计等旁路读取响应结果
const ResponseCodeKey = "response_code"

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	// 记录业务码，供审计中间件判断本次写操作是否成功（HTTP 状态码恒为 200）
	c.Set(ResponseCodeKey, 0)
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Error 错误响应
func Error(c *gin.Context, code int, message string) {
	c.Set(ResponseCodeKey, code)
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// BadRequest 400 错误请求
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// Unauthorized 401 未授权
func Unauthorized(c *gin.Context) {
	Error(c, http.StatusUnauthorized, "unauthorized")
}

// UnauthorizedWith 自定义提示的 401，用于「登录已失效」这类需要告诉用户的场景
func UnauthorizedWith(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden 403 禁止访问
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message)
}

// NotFound 404 未找到
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

// InternalError 500 内部错误
func InternalError(c *gin.Context, _ error) {
	// 生产环境不要暴露详细错误信息
	Error(c, http.StatusInternalServerError, "internal server error")
}

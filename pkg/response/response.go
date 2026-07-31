package response

import "github.com/gin-gonic/gin"

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageResult 分页响应结构
type PageResult struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// 业务码定义
const (
	CodeSuccess       = 0
	CodeBadRequest    = 400
	CodeUnauthorized  = 401
	CodeForbidden     = 403
	CodeNotFound      = 404
	CodeInternalErr   = 500
)

// OK 成功响应
func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// OKWithMsg 成功响应（自定义消息）
func OKWithMsg(c *gin.Context, msg string, data interface{}) {
	c.JSON(200, Response{
		Code:    CodeSuccess,
		Message: msg,
		Data:    data,
	})
}

// OKPage 分页响应
func OKPage(c *gin.Context, list interface{}, total int64, page, size int) {
	c.JSON(200, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data: PageResult{
			List:  list,
			Total: total,
			Page:  page,
			Size:  size,
		},
	})
}

// Fail 失败响应
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(200, Response{
		Code:    code,
		Message: msg,
	})
}

// FailWithMsg 内部错误响应
func FailWithMsg(c *gin.Context, msg string) {
	c.JSON(200, Response{
		Code:    CodeInternalErr,
		Message: msg,
	})
}

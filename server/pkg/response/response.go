package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 错误码定义
const (
	CodeSuccess       = 0
	CodeParamError    = 1001
	CodeUnauthorized  = 1002
	CodeForbidden     = 1003
	CodeNotFound      = 1004
	CodeDuplicate     = 1005
	CodeServerError   = 2001
	CodeDBError       = 2002
	CodeRedisError    = 2003
	CodeWeChatError   = 3001
	CodeTMDBError     = 3002
)

var codeMessages = map[int]string{
	CodeSuccess:      "success",
	CodeParamError:   "参数错误",
	CodeUnauthorized: "未授权",
	CodeForbidden:    "权限不足",
	CodeNotFound:     "资源不存在",
	CodeDuplicate:    "重复操作",
	CodeServerError:  "服务器内部错误",
	CodeDBError:      "数据库错误",
	CodeRedisError:   "Redis错误",
	CodeWeChatError:  "微信接口调用失败",
	CodeTMDBError:    "TMDB接口调用失败",
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, code int) {
	msg, ok := codeMessages[code]
	if !ok {
		msg = "未知错误"
	}
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
		Data:    nil,
	})
}

func ErrorWithMsg(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
		Data:    nil,
	})
}

func PageData(list interface{}, total int64, page, pageSize int) gin.H {
	return gin.H{
		"list":      list,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}
}

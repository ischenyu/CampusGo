package v1

import (
	"github.com/gin-gonic/gin"
)

var (
	// common errors
	ErrSuccess             = newError(0, "ok")
	ErrBadRequest          = newError(400, "参数错误")
	ErrUnauthorized        = newError(401, "登录失效，请重新登录~")
	ErrNotFound            = newError(404, "数据不存在")
	ErrForbidden           = newError(403, "权限不足，请联系管理员开通权限~")
	ErrInternalServerError = newError(500, "服务器错误~")

	// more biz errors
	ErrUsernameAlreadyUse = newError(1001, "The username is already in use.")
)

// HandleErrorWithMessage 返回携带业务错误信息的响应（用于动态错误消息）。
func HandleErrorWithMessage(ctx *gin.Context, httpStatus int, err error) {
	ctx.JSON(httpStatus, Response{
		Code:    httpStatus,
		Message: err.Error(),
		Data:    map[string]string{},
	})
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type CaptchaHandler struct {
	*Handler
	captchaService service.CaptchaService
}

func NewCaptchaHandler(handler *Handler, captchaService service.CaptchaService) *CaptchaHandler {
	return &CaptchaHandler{Handler: handler, captchaService: captchaService}
}

// GetCaptcha godoc
// @Summary 获取行为验证码
// @Tags 用户模块
// @Success 200 {object} v1.CaptchaResponse
// @Router /v1/captcha [get]
func (h *CaptchaHandler) GetCaptcha(ctx *gin.Context) {
	data, err := h.captchaService.Generate(ctx)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusInternalServerError, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

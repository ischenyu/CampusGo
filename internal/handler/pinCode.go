package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type PinCodeHandler struct {
	*Handler
	pinCodeService service.PinCodeService
}

func NewPinCodeHandler(handler *Handler, pinCodeService service.PinCodeService) *PinCodeHandler {
	return &PinCodeHandler{Handler: handler, pinCodeService: pinCodeService}
}

// PinCodeCreate godoc
// @Summary 批量生成卡密
// @Tags 系统工具
// @Security Bearer
// @Param num query int false "生成数量"
// @Param duration query int false "有效期（秒）"
// @Success 200 {object} v1.Response
// @Router /v1/pinCode/add [post]
func (h *PinCodeHandler) PinCodeCreate(ctx *gin.Context) {
	var req v1.PinCodeCreateRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if req.Num == 0 {
		req.Num = 1
	}
	if req.Duration == 0 {
		req.Duration = 10000
	}
	ids, err := h.pinCodeService.Create(ctx, req.Num, req.Duration)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, map[string]interface{}{"count": len(ids), "ids": ids})
}

// PinCodeActivate godoc
// @Summary 激活卡密
// @Tags 系统工具
// @Param request body v1.PinCodeActivateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/pinCode/active [post]
func (h *PinCodeHandler) PinCodeActivate(ctx *gin.Context) {
	var req v1.PinCodeActivateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.pinCodeService.Activate(ctx, req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// GetPinCodes godoc
// @Summary 获取卡密列表
// @Tags 系统工具
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Success 200 {object} v1.GetPinCodesResponse
// @Router /v1/pinCode/list [get]
func (h *PinCodeHandler) GetPinCodes(ctx *gin.Context) {
	var req v1.GetPinCodesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.pinCodeService.List(ctx, &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

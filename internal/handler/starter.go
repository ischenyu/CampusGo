package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type StarterHandler struct {
	*Handler
	starterService service.StarterService
}

func NewStarterHandler(handler *Handler, starterService service.StarterService) *StarterHandler {
	return &StarterHandler{Handler: handler, starterService: starterService}
}

// ClientNew godoc
// @Summary 新建客户端启动记录
// @Tags 系统工具
// @Security Bearer
// @Param request body v1.ClientNewRequest true "参数"
// @Success 200 {object} v1.ClientNewResponse
// @Router /v1/client/new [post]
func (h *StarterHandler) ClientNew(ctx *gin.Context) {
	var req v1.ClientNewRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	requestID, err := h.starterService.NewRecord(ctx, req.AppInfo)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, v1.ClientNewResponseData{RequestID: requestID})
}

// ClientClose godoc
// @Summary 关闭客户端启动记录
// @Tags 系统工具
// @Param request body v1.ClientCloseRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/client/close [post]
func (h *StarterHandler) ClientClose(ctx *gin.Context) {
	var req v1.ClientCloseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.starterService.CloseRecord(ctx, req.RequestID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

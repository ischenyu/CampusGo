package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type MessageHandler struct {
	*Handler
	messageService service.MessageService
}

func NewMessageHandler(handler *Handler, messageService service.MessageService) *MessageHandler {
	return &MessageHandler{Handler: handler, messageService: messageService}
}

// MessageCreate godoc
// @Summary 新增消息
// @Tags 系统工具
// @Security Bearer
// @Param request body v1.MessageCreateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/message [post]
func (h *MessageHandler) MessageCreate(ctx *gin.Context) {
	var req v1.MessageCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	id, err := h.messageService.Create(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, map[string]uint{"id": id})
}

// GetMessages godoc
// @Summary 获取消息列表（游标分页）
// @Tags 系统工具
// @Security Bearer
// @Param cursor query int false "上一页最后一条消息ID"
// @Param pageSize query int false "每页数量"
// @Success 200 {object} v1.GetMessagesResponse
// @Router /v1/message [get]
func (h *MessageHandler) GetMessages(ctx *gin.Context) {
	var req v1.GetMessagesRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.messageService.GetByCursor(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// MessageDelete godoc
// @Summary 删除消息
// @Tags 系统工具
// @Security Bearer
// @Param request body v1.MessageDeleteRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/message [delete]
func (h *MessageHandler) MessageDelete(ctx *gin.Context) {
	var req v1.MessageDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.messageService.Delete(ctx, GetUserIdFromCtx(ctx), req.IDs); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type ApiKeyHandler struct {
	*Handler
	apiKeyService service.ApiKeyService
}

func NewApiKeyHandler(handler *Handler, apiKeyService service.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{Handler: handler, apiKeyService: apiKeyService}
}

// GetApiKeys godoc
// @Summary 获取我的 API 密钥列表
// @Tags 用户模块
// @Security Bearer
// @Success 200 {object} v1.GetApiKeysResponse
// @Router /v1/admin/api-keys [get]
func (h *ApiKeyHandler) GetApiKeys(ctx *gin.Context) {
	data, err := h.apiKeyService.GetApiKeys(ctx, GetUserIdFromCtx(ctx))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// ApiKeyCreate godoc
// @Summary 创建我的 API 密钥
// @Tags 用户模块
// @Security Bearer
// @Param request body v1.ApiKeyCreateRequest true "参数"
// @Success 200 {object} v1.ApiKeyCreateResponse
// @Router /v1/admin/api-key [post]
func (h *ApiKeyHandler) ApiKeyCreate(ctx *gin.Context) {
	var req v1.ApiKeyCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.apiKeyService.CreateApiKey(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// ApiKeyDelete godoc
// @Summary 删除我的 API 密钥
// @Tags 用户模块
// @Security Bearer
// @Param request body v1.ApiKeyDeleteRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/admin/api-key [delete]
func (h *ApiKeyHandler) ApiKeyDelete(ctx *gin.Context) {
	var req v1.ApiKeyDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.apiKeyService.DeleteApiKey(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

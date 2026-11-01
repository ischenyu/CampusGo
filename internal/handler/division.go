package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type DivisionHandler struct {
	*Handler
	divisionService service.DivisionService
}

func NewDivisionHandler(handler *Handler, divisionService service.DivisionService) *DivisionHandler {
	return &DivisionHandler{Handler: handler, divisionService: divisionService}
}

// GetDivisions godoc
// @Summary 获取学部列表
// @Tags 学生管理
// @Security Bearer
// @Success 200 {object} v1.GetDivisionsResponse
// @Router /v1/student/divisions [get]
func (h *DivisionHandler) GetDivisions(ctx *gin.Context) {
	data, err := h.divisionService.GetDivisions(ctx, GetUserIdFromCtx(ctx))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// DivisionCreate godoc
// @Summary 创建学部
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.DivisionCreateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/division [post]
func (h *DivisionHandler) DivisionCreate(ctx *gin.Context) {
	var req v1.DivisionCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.divisionService.DivisionCreate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// DivisionUpdate godoc
// @Summary 更新学部
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.DivisionUpdateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/division [put]
func (h *DivisionHandler) DivisionUpdate(ctx *gin.Context) {
	var req v1.DivisionUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.divisionService.DivisionUpdate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// DivisionDelete godoc
// @Summary 删除学部
// @Tags 学生管理
// @Security Bearer
// @Param id query int true "学部ID"
// @Success 200 {object} v1.Response
// @Router /v1/student/division [delete]
func (h *DivisionHandler) DivisionDelete(ctx *gin.Context) {
	var req v1.DivisionDeleteRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.divisionService.DivisionDelete(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// AssignClasses godoc
// @Summary 批量把班级划入学部
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.DivisionAssignClassesRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/division/classes [put]
func (h *DivisionHandler) AssignClasses(ctx *gin.Context) {
	var req v1.DivisionAssignClassesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.divisionService.AssignClasses(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

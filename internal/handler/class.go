package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type ClassHandler struct {
	*Handler
	classService service.ClassService
}

func NewClassHandler(handler *Handler, classService service.ClassService) *ClassHandler {
	return &ClassHandler{Handler: handler, classService: classService}
}

// GetClasses godoc
// @Summary 获取班级列表
// @Tags 学生管理
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param keyword query string false "关键字"
// @Success 200 {object} v1.GetClassesResponse
// @Router /v1/student/classes [get]
func (h *ClassHandler) GetClasses(ctx *gin.Context) {
	var req v1.GetClassesRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.classService.GetClasses(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GetAllClasses godoc
// @Summary 获取全部班级（用于下拉选择）
// @Tags 学生管理
// @Security Bearer
// @Success 200 {object} v1.GetClassesResponse
// @Router /v1/student/classes/all [get]
func (h *ClassHandler) GetAllClasses(ctx *gin.Context) {
	divisionID, _ := strconv.ParseUint(ctx.Query("divisionId"), 10, 64)
	data, err := h.classService.GetAllClasses(ctx, GetUserIdFromCtx(ctx), uint(divisionID))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// ClassCreate godoc
// @Summary 创建班级
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.ClassCreateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/class [post]
func (h *ClassHandler) ClassCreate(ctx *gin.Context) {
	var req v1.ClassCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.classService.ClassCreate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// ClassUpdate godoc
// @Summary 更新班级
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.ClassUpdateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/class [put]
func (h *ClassHandler) ClassUpdate(ctx *gin.Context) {
	var req v1.ClassUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.classService.ClassUpdate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// ClassDelete godoc
// @Summary 删除班级
// @Tags 学生管理
// @Security Bearer
// @Param id query uint true "班级ID"
// @Success 200 {object} v1.Response
// @Router /v1/student/class [delete]
func (h *ClassHandler) ClassDelete(ctx *gin.Context) {
	var req v1.ClassDeleteRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.classService.ClassDelete(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// UpdateClassAdmins godoc
// @Summary 分配班级管理员
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.ClassAdminsRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/class/admins [put]
func (h *ClassHandler) UpdateClassAdmins(ctx *gin.Context) {
	var req v1.ClassAdminsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.classService.UpdateClassAdmins(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

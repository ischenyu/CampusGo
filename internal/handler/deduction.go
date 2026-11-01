package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type DeductionHandler struct {
	*Handler
	deductionService service.DeductionService
}

func NewDeductionHandler(handler *Handler, deductionService service.DeductionService) *DeductionHandler {
	return &DeductionHandler{Handler: handler, deductionService: deductionService}
}

// GetDeductions godoc
// @Summary 获取扣分记录列表
// @Tags 学生管理
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param classId query int false "班级ID"
// @Param studentId query int false "学生ID"
// @Param keyword query string false "关键字"
// @Param startDate query string false "开始日期 YYYY-MM-DD"
// @Param endDate query string false "结束日期 YYYY-MM-DD"
// @Success 200 {object} v1.GetDeductionsResponse
// @Router /v1/student/deductions [get]
func (h *DeductionHandler) GetDeductions(ctx *gin.Context) {
	var req v1.GetDeductionsRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.deductionService.GetDeductions(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// DeductionCreate godoc
// @Summary 新增扣分记录
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.DeductionCreateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/deduction [post]
func (h *DeductionHandler) DeductionCreate(ctx *gin.Context) {
	var req v1.DeductionCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.deductionService.DeductionCreate(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// DeductionBatchCreate godoc
// @Summary 批量扣分
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.DeductionBatchRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/deduction/batch [post]
func (h *DeductionHandler) DeductionBatchCreate(ctx *gin.Context) {
	var req v1.DeductionBatchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.deductionService.DeductionBatchCreate(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// DeductionDelete godoc
// @Summary 删除扣分记录
// @Tags 学生管理
// @Security Bearer
// @Param id query uint true "扣分记录ID"
// @Success 200 {object} v1.Response
// @Router /v1/student/deduction [delete]
func (h *DeductionHandler) DeductionDelete(ctx *gin.Context) {
	var req v1.DeductionDeleteRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.deductionService.DeductionDelete(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// ExportDeductions godoc
// @Summary 导出扣分记录
// @Tags 学生管理
// @Security Bearer
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param classId query int false "班级ID"
// @Param studentId query int false "学生ID"
// @Param keyword query string false "关键字"
// @Param startDate query string false "开始日期"
// @Param endDate query string false "结束日期"
// @Router /v1/student/deduction/export [get]
func (h *DeductionHandler) ExportDeductions(ctx *gin.Context) {
	var req v1.DeductionExportRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.deductionService.ExportDeductions(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	filename := fmt.Sprintf("扣分记录_%s.xlsx", time.Now().Format("20060102_150405"))
	if req.StartDate != "" || req.EndDate != "" {
		filename = fmt.Sprintf("扣分记录_%s_%s.xlsx",
			strings.ReplaceAll(req.StartDate, "-", ""), strings.ReplaceAll(req.EndDate, "-", ""))
	}
	sendExcel(ctx, data, filename)
}

// GetStatistics godoc
// @Summary 获取扣分统计
// @Tags 学生管理
// @Security Bearer
// @Param startDate query string false "开始日期"
// @Param endDate query string false "结束日期"
// @Success 200 {object} v1.GetStatisticsResponse
// @Router /v1/student/statistics [get]
func (h *DeductionHandler) GetStatistics(ctx *gin.Context) {
	data, err := h.deductionService.GetStatistics(ctx, GetUserIdFromCtx(ctx), ctx.Query("startDate"), ctx.Query("endDate"))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// BatchDeleteDeductions godoc
// @Summary 批量删除扣分记录
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.BatchDeleteRequest true "记录ID列表"
// @Success 200 {object} v1.BatchDeleteResponse
// @Router /v1/student/deductions [delete]
func (h *DeductionHandler) BatchDeleteDeductions(ctx *gin.Context) {
	var req v1.BatchDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.deductionService.BatchDeleteDeductions(ctx, GetUserIdFromCtx(ctx), req.IDs)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GetPublicRecentDeductions godoc
// @Summary 公开：最近 N 天扣分记录（无需登录）
// @Tags 公开接口
// @Param days query int false "天数，默认 7，最多 30"
// @Success 200 {object} v1.GetPublicDeductionsResponse
// @Router /v1/public/deductions [get]
func (h *DeductionHandler) GetPublicRecentDeductions(ctx *gin.Context) {
	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "7"))
	data, err := h.deductionService.GetPublicRecentDeductions(ctx, days)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusInternalServerError, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

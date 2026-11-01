package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type AttendanceHandler struct {
	*Handler
	attendanceService service.AttendanceService
}

func NewAttendanceHandler(handler *Handler, attendanceService service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{Handler: handler, attendanceService: attendanceService}
}

// GetAttendanceClasses godoc
// @Summary 获取晚自习查课班级
// @Tags 学生管理
// @Security Bearer
// @Param date query string false "查课日期 YYYY-MM-DD，默认今天"
// @Success 200 {object} v1.GetAttendanceClassesResponse
// @Router /v1/student/attendance/classes [get]
func (h *AttendanceHandler) GetAttendanceClasses(ctx *gin.Context) {
	data, err := h.attendanceService.GetAttendanceClasses(ctx, GetUserIdFromCtx(ctx), ctx.Query("date"), ctx.Query("mode"), ctx.Query("modeName"))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// SubmitAttendance godoc
// @Summary 提交晚自习查课
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.AttendanceSubmitRequest true "参数"
// @Success 200 {object} v1.AttendanceSubmitResponse
// @Router /v1/student/attendance/batch [post]
func (h *AttendanceHandler) SubmitAttendance(ctx *gin.Context) {
	var req v1.AttendanceSubmitRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.attendanceService.SubmitAttendance(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GetAttendances godoc
// @Summary 获取晚自习查课记录
// @Tags 学生管理
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param classId query int false "班级ID"
// @Param date query string false "日期 YYYY-MM-DD"
// @Param startDate query string false "开始日期"
// @Param endDate query string false "结束日期"
// @Success 200 {object} v1.GetAttendancesResponse
// @Router /v1/student/attendance [get]
func (h *AttendanceHandler) GetAttendances(ctx *gin.Context) {
	var req v1.GetAttendancesRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.attendanceService.GetAttendances(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GetAttendanceSummary godoc
// @Summary 获取晚自习查课汇总
// @Tags 学生管理
// @Security Bearer
// @Param date query string false "日期 YYYY-MM-DD，默认今天"
// @Success 200 {object} v1.GetAttendanceSummaryResponse
// @Router /v1/student/attendance/summary [get]
func (h *AttendanceHandler) GetAttendanceSummary(ctx *gin.Context) {
	data, err := h.attendanceService.GetAttendanceSummary(ctx, GetUserIdFromCtx(ctx), ctx.Query("date"))
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// BatchDeleteAttendances godoc
// @Summary 批量删除晚自习查课记录
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.BatchDeleteRequest true "记录ID列表"
// @Success 200 {object} v1.BatchDeleteResponse
// @Router /v1/student/attendance [delete]
func (h *AttendanceHandler) BatchDeleteAttendances(ctx *gin.Context) {
	var req v1.BatchDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.attendanceService.BatchDeleteAttendances(ctx, GetUserIdFromCtx(ctx), req.IDs)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// ExportAttendances godoc
// @Summary 导出查课记录报表
// @Tags 学生管理
// @Security Bearer
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param classId query int false "班级ID"
// @Param divisionId query int false "学部ID"
// @Param mode query string false "查课类型：evening/custom"
// @Param date query string false "日期 YYYY-MM-DD"
// @Param startDate query string false "开始日期"
// @Param endDate query string false "结束日期"
// @Router /v1/student/attendance/export [get]
func (h *AttendanceHandler) ExportAttendances(ctx *gin.Context) {
	var req v1.AttendanceExportRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.attendanceService.ExportAttendances(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	filename := fmt.Sprintf("查课记录_%s.xlsx", time.Now().Format("20060102_150405"))
	sendExcel(ctx, data, filename)
}

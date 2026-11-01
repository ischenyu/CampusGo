package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type WeeklyReportHandler struct {
	*Handler
	weeklyReportService service.WeeklyReportService
}

func NewWeeklyReportHandler(handler *Handler, weeklyReportService service.WeeklyReportService) *WeeklyReportHandler {
	return &WeeklyReportHandler{Handler: handler, weeklyReportService: weeklyReportService}
}

// GetWeeklyReports godoc
// @Summary 获取学生周报列表
// @Tags 学生管理
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Success 200 {object} v1.GetWeeklyReportsResponse
// @Router /v1/admin/weekly-reports [get]
func (h *WeeklyReportHandler) GetWeeklyReports(ctx *gin.Context) {
	var req v1.GetWeeklyReportsRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.weeklyReportService.GetWeeklyReports(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GetWeeklyReport godoc
// @Summary 获取学生周报详情
// @Tags 学生管理
// @Security Bearer
// @Param id query int true "周报ID"
// @Success 200 {object} v1.GetWeeklyReportResponse
// @Router /v1/admin/weekly-report [get]
func (h *WeeklyReportHandler) GetWeeklyReport(ctx *gin.Context) {
	var req v1.GetWeeklyReportRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.weeklyReportService.GetWeeklyReport(ctx, GetUserIdFromCtx(ctx), req.ID)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// GenerateWeeklyReport godoc
// @Summary 立即生成学生周报（默认上周）
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.GenerateWeeklyReportRequest true "参数"
// @Success 200 {object} v1.GenerateWeeklyReportResponse
// @Router /v1/admin/weekly-report/generate [post]
func (h *WeeklyReportHandler) GenerateWeeklyReport(ctx *gin.Context) {
	var req v1.GenerateWeeklyReportRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.weeklyReportService.Generate(ctx, GetUserIdFromCtx(ctx), req.WeekStart, true)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// DeleteWeeklyReport godoc
// @Summary 删除学生周报
// @Tags 学生管理
// @Security Bearer
// @Param id query int true "周报ID"
// @Success 200 {object} v1.Response
// @Router /v1/admin/weekly-report [delete]
func (h *WeeklyReportHandler) DeleteWeeklyReport(ctx *gin.Context) {
	var req v1.WeeklyReportDeleteRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.weeklyReportService.DeleteWeeklyReport(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

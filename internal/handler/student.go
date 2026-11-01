package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type StudentHandler struct {
	*Handler
	studentService service.StudentService
}

func NewStudentHandler(handler *Handler, studentService service.StudentService) *StudentHandler {
	return &StudentHandler{Handler: handler, studentService: studentService}
}

// GetStudents godoc
// @Summary 获取学生列表
// @Tags 学生管理
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param classId query int false "班级ID"
// @Param keyword query string false "姓名/学号关键字"
// @Param gender query string false "性别"
// @Success 200 {object} v1.GetStudentsResponse
// @Router /v1/student/students [get]
func (h *StudentHandler) GetStudents(ctx *gin.Context) {
	var req v1.GetStudentsRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.studentService.GetStudents(ctx, GetUserIdFromCtx(ctx), &req)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

// StudentCreate godoc
// @Summary 创建学生
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.StudentCreateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/student [post]
func (h *StudentHandler) StudentCreate(ctx *gin.Context) {
	var req v1.StudentCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.studentService.StudentCreate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// StudentUpdate godoc
// @Summary 更新学生
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.StudentUpdateRequest true "参数"
// @Success 200 {object} v1.Response
// @Router /v1/student/student [put]
func (h *StudentHandler) StudentUpdate(ctx *gin.Context) {
	var req v1.StudentUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.studentService.StudentUpdate(ctx, GetUserIdFromCtx(ctx), &req); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// StudentDelete godoc
// @Summary 删除学生
// @Tags 学生管理
// @Security Bearer
// @Param id query uint true "学生ID"
// @Success 200 {object} v1.Response
// @Router /v1/student/student [delete]
func (h *StudentHandler) StudentDelete(ctx *gin.Context) {
	var req v1.StudentDeleteRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	if err := h.studentService.StudentDelete(ctx, GetUserIdFromCtx(ctx), req.ID); err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, nil)
}

// ImportStudents godoc
// @Summary 导入学生（Excel）
// @Tags 学生管理
// @Security Bearer
// @Accept multipart/form-data
// @Param file formData file true "学生 Excel 文件"
// @Param classId formData int false "指定班级ID（不填则从 Excel 班级列解析）"
// @Param mode formData string false "upsert / append"
// @Success 200 {object} v1.StudentImportResponse
// @Router /v1/student/student/import [post]
func (h *StudentHandler) ImportStudents(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, fmt.Errorf("请上传 Excel 文件"))
		return
	}
	classID := uint(0)
	classIDValue := ctx.PostForm("classId")
	if classIDValue == "" {
		classIDValue = ctx.Query("classId")
	}
	if classIDValue != "" {
		parsed, err := strconv.ParseUint(classIDValue, 10, 64)
		if err != nil {
			v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, fmt.Errorf("班级ID格式错误"))
			return
		}
		classID = uint(parsed)
	}
	mode := ctx.PostForm("mode")
	if mode == "" {
		mode = ctx.Query("mode")
	}
	result, err := h.studentService.ImportStudents(ctx, GetUserIdFromCtx(ctx), classID, mode, file)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, result)
}

// ImportTemplate godoc
// @Summary 下载学生导入模板
// @Tags 学生管理
// @Security Bearer
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Router /v1/student/student/import/template [get]
func (h *StudentHandler) ImportTemplate(ctx *gin.Context) {
	data, err := h.studentService.ImportTemplate(ctx)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusInternalServerError, err)
		return
	}
	sendExcel(ctx, data, "学生导入模板.xlsx")
}

// ExportStudents godoc
// @Summary 导出学生列表
// @Tags 学生管理
// @Security Bearer
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param classId query int false "班级ID"
// @Param keyword query string false "关键字"
// @Router /v1/student/student/export [get]
func (h *StudentHandler) ExportStudents(ctx *gin.Context) {
	var req v1.StudentExportRequest
	if err := ctx.ShouldBind(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.studentService.ExportStudents(ctx, GetUserIdFromCtx(ctx), req.ClassID, req.DivisionID, req.Keyword)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	filename := fmt.Sprintf("学生列表_%s.xlsx", time.Now().Format("20060102_150405"))
	sendExcel(ctx, data, filename)
}

// BatchDeleteStudents godoc
// @Summary 批量删除学生
// @Tags 学生管理
// @Security Bearer
// @Param request body v1.BatchDeleteRequest true "学生ID列表"
// @Success 200 {object} v1.BatchDeleteResponse
// @Router /v1/student/students [delete]
func (h *StudentHandler) BatchDeleteStudents(ctx *gin.Context) {
	var req v1.BatchDeleteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	data, err := h.studentService.BatchDeleteStudents(ctx, GetUserIdFromCtx(ctx), req.IDs)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, data)
}

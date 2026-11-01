package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/service"
)

type ToolsHandler struct {
	*Handler
	geoIPService  service.GeoIPService
	s3Service     service.S3Service
	systemService service.SystemService
}

func NewToolsHandler(
	handler *Handler,
	geoIPService service.GeoIPService,
	s3Service service.S3Service,
	systemService service.SystemService,
) *ToolsHandler {
	return &ToolsHandler{
		Handler:       handler,
		geoIPService:  geoIPService,
		s3Service:     s3Service,
		systemService: systemService,
	}
}

// CheckIP godoc
// @Summary 查询 IP 归属地
// @Tags 系统工具
// @Param ip query string false "IPv4/IPv6地址"
// @Success 200 {object} v1.Response
// @Router /v1/tools/ip [get]
func (h *ToolsHandler) CheckIP(ctx *gin.Context) {
	ip := ctx.DefaultQuery("ip", "1.1.1.1")
	result, err := h.geoIPService.CheckIP(ip)
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusBadRequest, err)
		return
	}
	v1.HandleSuccess(ctx, result)
}

// RandomImage godoc
// @Summary 获取随机图片
// @Tags 系统工具
// @Success 200 {object} v1.Response
// @Router /v1/tools/random-image [get]
func (h *ToolsHandler) RandomImage(ctx *gin.Context) {
	url, err := h.s3Service.GetRandomFileURL()
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusServiceUnavailable, err)
		return
	}
	v1.HandleSuccess(ctx, map[string]string{"url": url})
}

// SystemInfo godoc
// @Summary 获取系统信息
// @Tags 系统工具
// @Security Bearer
// @Success 200 {object} v1.Response
// @Router /v1/tools/system-info [get]
func (h *ToolsHandler) SystemInfo(ctx *gin.Context) {
	data, err := h.systemService.Get()
	if err != nil {
		v1.HandleErrorWithMessage(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.Data(http.StatusOK, "application/json; charset=utf-8", data)
}

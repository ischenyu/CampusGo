package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ischenyu/campus-go/internal/service"
)

type HealthHandler struct {
	*Handler
	healthService service.HealthService
}

func NewHealthHandler(handler *Handler, healthService service.HealthService) *HealthHandler {
	return &HealthHandler{Handler: handler, healthService: healthService}
}

// Check godoc
// @Summary 健康检查
// @Tags 系统工具
// @Success 200 {string} string "ok"
// @Router /healthCheck [get]
func (h *HealthHandler) Check(ctx *gin.Context) {
	if err := h.healthService.Check(ctx); err != nil {
		ctx.String(http.StatusServiceUnavailable, "Unhealth")
		return
	}
	ctx.String(http.StatusOK, "ok")
}

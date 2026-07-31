package handler

import (
	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/response"
)

// StatisticsHandler 仪表盘统计 HTTP 处理器
type StatisticsHandler struct {
	svc *service.StatisticsService
}

func NewStatisticsHandler(svc *service.StatisticsService) *StatisticsHandler {
	return &StatisticsHandler{svc: svc}
}

// Dashboard 获取仪表盘真实指标
// GET /api/v1/dashboard
func (h *StatisticsHandler) Dashboard(c *gin.Context) {
	stats, err := h.svc.GetDashboard(c)
	if err != nil {
		response.FailWithMsg(c, err.Error())
		return
	}
	response.OK(c, stats)
}

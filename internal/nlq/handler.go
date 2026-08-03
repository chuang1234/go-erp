package nlq

import (
	"strings"
	"time"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/pkg/logger"
	"whalecloud/go-webapp/pkg/response"

	"github.com/gin-gonic/gin"
)

// Handler 智能问数 HTTP 处理器。
type Handler struct {
	svc *Service
}

// NewHandler 构造 Handler。
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Ask 自然语言问数
// POST /api/v1/nlq
func (h *Handler) Ask(c *gin.Context) {
	var req AskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "请输入问题（question 字段）")
		return
	}
	question := strings.TrimSpace(req.Question)
	if question == "" {
		response.Fail(c, response.CodeBadRequest, "问题不能为空")
		return
	}

	tenantID := context.TenantID(c)
	logger.Info("[AI] 收到问数请求 tenant=%d history=%d question=%q", tenantID, len(req.History), question)
	start := time.Now()
	result, err := h.svc.Ask(c, tenantID, question, req.History)
	if err != nil {
		logger.Error("[AI] 问数处理失败 (耗时 %s): %v", time.Since(start), err)
		response.Fail(c, response.CodeInternalErr, err.Error())
		return
	}
	logger.Info("[AI] 问数处理完成 (耗时 %s) template=%s note=%s answer=%s",
		time.Since(start), result.TemplateID, result.Note, result.Answer)
	response.OK(c, result)
}

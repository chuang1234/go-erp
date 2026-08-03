package nlq

import (
	"strings"

	"whalecloud/go-webapp/internal/context"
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
	result, err := h.svc.Ask(c, tenantID, question, req.History)
	if err != nil {
		response.Fail(c, response.CodeInternalErr, err.Error())
		return
	}
	response.OK(c, result)
}

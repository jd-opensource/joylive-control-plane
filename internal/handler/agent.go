package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
)

type AgentHandler struct {
	*Handler
	agentService service.AgentService
}

func NewAgentHandler(
	handler *Handler,
	agentService service.AgentService,
) *AgentHandler {
	return &AgentHandler{
		Handler:      handler,
		agentService: agentService,
	}
}

// GetAgentUrl godoc
// @Summary 获取Agent版本
// @Schemes http https
// @Description 获取当前Agent的版本号
// @Tags Agent管理
// @Accept json
// @Produce plain
// @Security Bearer
// @Success 200 {string} string "成功返回版本号"
// @Failure 400 {object} v1.Response "请求参数错误"
// @Failure 404 {object} v1.Response "未找到版本信息"
// @Router /v1/agentUrl [get]
func (h *AgentHandler) GetAgentUrl(ctx *gin.Context) {
	version, err := h.agentService.GetAgentUrl(ctx)
	if err != nil {
		if errors.Is(err, v1.ErrNotModified) {
			v1.HandleError(ctx, http.StatusNotModified, err, nil)
		} else if errors.Is(err, v1.ErrNotFound) {
			v1.HandleError(ctx, http.StatusNotFound, err, nil)
		} else {
			v1.HandleError(ctx, http.StatusBadRequest, err, nil)
		}
		return
	}
	ctx.String(http.StatusOK, version)
}

package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	_ "github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
)

type ServiceHandler struct {
	*Handler
	svcService service.SvcService
}

func NewServiceHandler(
	handler *Handler,
	limitService service.SvcService,
) *ServiceHandler {
	return &ServiceHandler{
		Handler:    handler,
		svcService: limitService,
	}
}

// GetService godoc
// @Summary 获取服务
// @Param namespaceId path string true "space code"
// @Param service path string true "service name"
// @Param version path string true "version"
// @Schemes
// @Description
// @Tags 服务模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} model.ServiceForm
// @Router /v1/ns/{namespaceId}/service/{service}/version/{version} [get]
func (h *ServiceHandler) GetService(ctx *gin.Context) {
	spaceCode := ctx.Param("namespaceId")
	serviceName := ctx.Param("service")
	version := ctx.Param("version")
	if len(spaceCode) == 0 || len(serviceName) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	serviceForm, err := h.svcService.GetService(ctx, spaceCode, serviceName, version)
	if err != nil {
		if errors.Is(err, v1.ErrNotModified) {
			v1.HandleError(ctx, http.StatusOK, err, nil)
		} else if errors.Is(err, v1.ErrNotFound) {
			v1.HandleError(ctx, http.StatusOK, err, nil)
		} else {
			v1.HandleError(ctx, http.StatusBadRequest, err, nil)
		}
		return
	}
	v1.HandleSuccess(ctx, serviceForm)
}

// GetServices godoc
// @Summary 获取服务列表
// @Param namespaceId path string true "space code"
// @Schemes
// @Description
// @Tags 服务模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} []model.ServiceForm
// @Router /v1/ns/{namespaceId}/services [get]
func (h *ServiceHandler) GetServices(ctx *gin.Context) {
	spaceCode := ctx.Param("namespaceId")
	if len(spaceCode) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	serviceForms, err := h.svcService.GetServices(ctx, spaceCode)
	if err != nil {
		if errors.Is(err, v1.ErrNotModified) {
			v1.HandleError(ctx, http.StatusOK, err, nil)
		} else if errors.Is(err, v1.ErrNotFound) {
			v1.HandleError(ctx, http.StatusOK, err, nil)
		} else {
			v1.HandleError(ctx, http.StatusBadRequest, err, nil)
		}
		return
	}
	v1.HandleSuccess(ctx, serviceForms)
}

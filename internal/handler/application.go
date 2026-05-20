package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	_ "github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
)

type ApplicationHandler struct {
	*Handler
	applicationService service.ApplicationService
}

func NewApplicationHandler(
	handler *Handler,
	applicationService service.ApplicationService,
) *ApplicationHandler {
	return &ApplicationHandler{
		Handler:            handler,
		applicationService: applicationService,
	}
}

// GetApplicationByName godoc
// @Summary 获取应用信息
// @Param application path string true "application name"
// @Schemes
// @Description
// @Tags 应用模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} model.Application
// @Router /v1/application/{application} [get]
func (h *ApplicationHandler) GetApplicationByName(ctx *gin.Context) {
	serviceName := ctx.Param("application")
	if len(serviceName) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	app, err := h.applicationService.GetApplication(ctx, "", serviceName)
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
	v1.HandleSuccess(ctx, app)
}

// GetApplication godoc
// @Summary 获取应用信息
// @Param namespace path string true "namespace"
// @Param application path string true "application name"
// @Schemes
// @Description
// @Tags 应用模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} model.Application
// @Router /v1/ns/{namespaceId}/application/{application} [get]
func (h *ApplicationHandler) GetApplication(ctx *gin.Context) {
	spaceCode := ctx.Param("namespaceId")
	serviceName := ctx.Param("application")
	if len(spaceCode) == 0 || len(serviceName) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	app, err := h.applicationService.GetApplication(ctx, spaceCode, serviceName)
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
	v1.HandleSuccess(ctx, app)
}

// GetApplicationEnvironments godoc
// @Summary 获取应用环境变量
// @Param namespace path string true "namespace"
// @Param application path string true "application name"
// @Schemes
// @Description
// @Tags 应用模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} map[string]string
// @Router /v1/ns/{namespaceId}/application/{application}/environments [get]
func (h *ApplicationHandler) GetApplicationEnvironments(ctx *gin.Context) {
	spaceCode := ctx.Param("namespaceId")
	appName := ctx.Param("application")
	if len(spaceCode) == 0 || len(appName) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	serviceName := ctx.Query("serviceName")
	group := ctx.Query("group")
	envs, err := h.applicationService.GetEnvironments(ctx, spaceCode, appName, serviceName, group)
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
	v1.HandleSuccess(ctx, envs)
}

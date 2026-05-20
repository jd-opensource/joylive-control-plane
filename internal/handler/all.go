package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type AllHandler struct {
	*Handler
	spaceService        service.SpaceService
	svcService          service.SvcService
	limitService        service.LimitService
	loadBalanceService  service.LoadBalanceService
	routeService        service.RouteService
	circuitBreakService service.CircuitBreakService
	permissionService   service.PermissionService
	invocationService   service.InvocationService
	faultService        service.FaultService
	authService         service.AuthService
}

func NewAllHandler(
	handler *Handler,
	spaceService service.SpaceService,
	svcService service.SvcService,
	limitService service.LimitService,
	loadBalanceService service.LoadBalanceService,
	routeService service.RouteService,
	circuitBreakService service.CircuitBreakService,
	permissionService service.PermissionService,
	invocationService service.InvocationService,
	faultService service.FaultService,
	authService service.AuthService,
) *AllHandler {
	return &AllHandler{
		Handler:             handler,
		spaceService:        spaceService,
		svcService:          svcService,
		limitService:        limitService,
		loadBalanceService:  loadBalanceService,
		routeService:        routeService,
		circuitBreakService: circuitBreakService,
		permissionService:   permissionService,
		invocationService:   invocationService,
		faultService:        faultService,
		authService:         authService,
	}
}

// GetAll godoc
// @Summary 获取所有策略
// @Param space path string true "space code"
// @Param service path string true "service name"
// @Param version path string true "version"
// @Param application query string false "The name of the application initiating the subscription"
// @Schemes
// @Description
// @Tags 策略模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} model.ServiceResponse
// @Router /space/{space}/service/{service}/version/{version} [get]
func (h *AllHandler) GetAll(ctx *gin.Context) {
	spaceCode := ctx.Param("space")
	serviceName := ctx.Param("service")
	version := ctx.Param("version")
	application := ctx.Query("application")
	if len(spaceCode) == 0 || len(serviceName) == 0 {
		v1.HandleError(ctx, http.StatusBadRequest, v1.ErrBadRequest, nil)
		return
	}
	space, err := h.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	svc, err := h.svcService.GetService(ctx, space.Code, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	rateLimits, err := h.limitService.GetServerLimits(ctx, spaceCode, serviceName, "Rate", version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData := model.BuildService(svc, rateLimits.Version, rateLimits.Data)

	concurrencyLimits, err := h.limitService.GetServerLimits(ctx, spaceCode, serviceName, "Concurrency", version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, concurrencyLimits.Version, concurrencyLimits.Data, &serviceData)

	loadLimits, err := h.limitService.GetServerLimits(ctx, spaceCode, serviceName, "Load", version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, loadLimits.Version, loadLimits.Data, &serviceData)

	lbs, err := h.loadBalanceService.GetLoadBalances(ctx, spaceCode, application, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, lbs.Version, lbs.Data, &serviceData)

	ivs, err := h.invocationService.GetInvocations(ctx, spaceCode, application, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, ivs.Version, ivs.Data, &serviceData)

	routes, err := h.routeService.GetRoutes(ctx, spaceCode, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, routes.Version, routes.Data, &serviceData)

	circuitBreaks, err := h.circuitBreakService.GetCircuitBreaks(ctx, spaceCode, application, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, circuitBreaks.Version, circuitBreaks.Data, &serviceData)

	permissions, err := h.permissionService.GetPermissions(ctx, spaceCode, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, permissions.Version, permissions.Data, &serviceData)

	faults, err := h.faultService.GetFaults(ctx, spaceCode, application, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	serviceData = model.BuildOrFillService(svc, faults.Version, faults.Data, &serviceData)

	auths, err := h.authService.GetAuths(ctx, spaceCode, serviceName, version)
	if err != nil {
		ErrorHandler(err, ctx)
		return
	}
	if auths != nil {
		serviceData.AuthPolicies = auths.Data
		serviceData.Version = serviceData.Version + auths.Version
	}

	v := config.GetInt64OrDefault(version, 0)
	if v == serviceData.Version && v != 0 {
		v1.HandleError(ctx, http.StatusOK, v1.ErrNotModified, nil)
	} else {
		v1.HandleSuccess(ctx, serviceData)
	}
}

func ErrorHandler(err error, ctx *gin.Context) {
	if errors.Is(err, v1.ErrNotModified) {
		v1.HandleError(ctx, http.StatusOK, err, nil)
	} else if errors.Is(err, v1.ErrNotFound) {
		v1.HandleError(ctx, http.StatusOK, err, nil)
	} else {
		v1.HandleError(ctx, http.StatusBadRequest, err, nil)
	}
}

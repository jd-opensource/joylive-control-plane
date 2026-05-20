package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
)

type SpaceHandler struct {
	*Handler
	spaceService service.SpaceService
}

func NewSpaceHandler(
	handler *Handler,
	spaceService service.SpaceService,
) *SpaceHandler {
	return &SpaceHandler{
		Handler:      handler,
		spaceService: spaceService,
	}
}

// GetSpaces godoc
// @Summary 获取所有微服务空间
// @Schemes
// @Description
// @Tags 微服务空间
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} object
// @Router /spaces [get]
func (h *SpaceHandler) GetSpaces(ctx *gin.Context) {
	spaces, err := h.spaceService.GetSpaces(ctx)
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
	v1.HandleSuccess(ctx, spaces)
}

// GetSpaceCodes godoc
// @Summary 获取所有微服务空间Code
// @Schemes
// @Description
// @Tags 微服务空间
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} string
// @Router /namespaces [get]
func (h *SpaceHandler) GetSpaceCodes(ctx *gin.Context) {
	spaces, err := h.spaceService.GetSpaces(ctx)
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
	spaceCodes := make([]string, 0, len(spaces))
	for _, space := range spaces {
		spaceCodes = append(spaceCodes, space.Code)
	}
	v1.HandleSuccess(ctx, spaceCodes)
}

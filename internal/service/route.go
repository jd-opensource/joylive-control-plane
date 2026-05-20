package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type RouteService interface {
	GetRoutes(ctx context.Context, spaceCode, targetServiceName, version string) (*model.Routes, error)
	//Query(ctx context.Context, params v1.RouteQuery) (*[]model.Route, error)
}

func NewRouteService(
	service *Service,
	routeRepository repository.RouteRepository,
	spaceService SpaceService,
	svcService SvcService,
) RouteService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &routeService{
		Service:         service,
		routeRepository: routeRepository,
		spaceService:    spaceService,
		svcService:      svcService,
		cache:           expirable.NewLRU[string, *model.Routes](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type routeService struct {
	*Service
	routeRepository repository.RouteRepository
	spaceService    SpaceService
	svcService      SvcService
	cache           *expirable.LRU[string, *model.Routes]
}

func (s *routeService) GetRoutes(ctx context.Context, spaceCode, targetServiceName, version string) (*model.Routes, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	svc, err := s.svcService.GetService(ctx, space.Code, targetServiceName, version)
	if err != nil {
		return nil, err
	}
	key := KeyFunc(spaceCode, targetServiceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		//v := config.GetInt64OrDefault(version, 0)
		//if v == cacheResult.Version {
		//	return nil, v1.ErrNotModified
		//}
		return cacheResult, nil
	}
	routes, err := s.routeRepository.GetRoutes(ctx, spaceCode, svc.ID)
	if err != nil {
		return nil, err
	}
	r := createRoutesWithVersion(routes)
	s.cache.Add(key, r)
	return r, nil
}

func createRoutesWithVersion(routes []*model.Route) *model.Routes {
	if routes == nil {
		return &model.Routes{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	var data []*model.RouteForm
	for _, o := range routes {
		v = v + o.Version
		var lf model.RouteForm
		err := o.ConvertTo(&lf)
		if err != nil {
			return nil
		}
		data = append(data, &lf)
	}
	return &model.Routes{
		Version: v,
		Data:    data,
	}
}

//func (s *routeService) Query(ctx context.Context, params v1.RouteQuery) (*[]model.Route, error) {
//	return s.routeRepository.Query(ctx, params)
//}

package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type CircuitBreakService interface {
	GetCircuitBreaks(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.CircuitBreaks, error)
}

func NewCircuitBreakService(
	service *Service,
	circuitBreakRepository repository.CircuitBreakRepository,
	spaceService SpaceService,
	svcService SvcService,
) CircuitBreakService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &circuitBreakService{
		Service:                service,
		circuitBreakRepository: circuitBreakRepository,
		spaceService:           spaceService,
		svcService:             svcService,
		cache:                  expirable.NewLRU[string, *model.CircuitBreaks](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type circuitBreakService struct {
	*Service
	circuitBreakRepository repository.CircuitBreakRepository
	spaceService           SpaceService
	svcService             SvcService
	cache                  *expirable.LRU[string, *model.CircuitBreaks]
}

func (s *circuitBreakService) GetCircuitBreaks(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.CircuitBreaks, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	//sourceServices, err := s.svcService.GetServices(ctx, space.Code, sourceApplication)
	//if err != nil {
	//	return nil, err
	//}
	//sourceServiceIds := make([]string, len(sourceServices))
	//for _, sourceService := range sourceServices {
	//	sourceServiceIds = append(sourceServiceIds, sourceService.ID)
	//}
	targetService, err := s.svcService.GetService(ctx, space.Code, targetServiceName, version)
	if err != nil {
		return nil, err
	}
	key := FullKeyFunc(spaceCode, sourceApplication, targetServiceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		//v := config.GetInt64OrDefault(version, 0)
		//if v == cacheResult.Version {
		//	return nil, v1.ErrNotModified
		//}
		return cacheResult, nil
	}
	circuitBreaks, err := s.circuitBreakRepository.GetCircuitBreaks(ctx, spaceCode, sourceApplication, targetService.ID)
	if err != nil {
		return nil, err
	}
	r := createCircuitBreaksWithVersion(circuitBreaks)
	s.cache.Add(key, r)
	return r, nil
}

func createCircuitBreaksWithVersion(circuitBreaks []*model.CircuitBreak) *model.CircuitBreaks {
	if circuitBreaks == nil {
		return &model.CircuitBreaks{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	var data []*model.CircuitBreakForm
	for _, o := range circuitBreaks {
		v = v + o.Version
		var cb model.CircuitBreakForm
		err := o.ConvertTo(&cb)
		if err != nil {
			return nil
		}
		data = append(data, &cb)
	}
	return &model.CircuitBreaks{
		Version: v,
		Data:    data,
	}
}

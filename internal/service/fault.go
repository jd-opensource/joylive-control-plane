package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type FaultService interface {
	GetFaults(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.Faults, error)
}

func NewFaultService(
	service *Service,
	faultRepository repository.FaultRepository,
	spaceService SpaceService,
	svcService SvcService,
) FaultService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &faultService{
		Service:         service,
		faultRepository: faultRepository,
		spaceService:    spaceService,
		svcService:      svcService,
		cache:           expirable.NewLRU[string, *model.Faults](cacheSizeNum, FaultEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

func FaultEvictCallback(key string, value *model.Faults) {

}

type faultService struct {
	*Service
	faultRepository repository.FaultRepository
	spaceService    SpaceService
	svcService      SvcService
	cache           *expirable.LRU[string, *model.Faults]
}

func (s *faultService) GetFaults(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.Faults, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	targetService, err := s.svcService.GetService(ctx, space.Code, targetServiceName, version)
	if err != nil {
		return nil, err
	}
	key := FullKeyFunc(spaceCode, sourceApplication, targetServiceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		return cacheResult, nil
	}
	faults, err := s.faultRepository.GetFaults(ctx, spaceCode, sourceApplication, targetService.ID)
	if err != nil {
		return nil, err
	}
	r := createFaultsWithVersion(faults)
	s.cache.Add(key, r)
	return r, nil
}

func createFaultsWithVersion(faults []*model.Fault) *model.Faults {
	if faults == nil {
		return &model.Faults{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	var data []*model.FaultForm
	for _, o := range faults {
		v = v + o.Version
		data = append(data, o.ConvertTo())
	}
	return &model.Faults{
		Version: v,
		Data:    data,
	}
}

package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type LoadBalanceService interface {
	GetLoadBalances(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.LoadBalances, error)
}

func NewLoadBalanceService(
	service *Service,
	loadBalanceRepository repository.LoadBalanceRepository,
	spaceService SpaceService,
	svcService SvcService,
) LoadBalanceService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &loadBalanceService{
		Service:               service,
		loadBalanceRepository: loadBalanceRepository,
		spaceService:          spaceService,
		svcService:            svcService,
		cache:                 expirable.NewLRU[string, *model.LoadBalances](cacheSizeNum, LBEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type loadBalanceService struct {
	*Service
	loadBalanceRepository repository.LoadBalanceRepository
	spaceService          SpaceService
	svcService            SvcService
	cache                 *expirable.LRU[string, *model.LoadBalances]
}

func LBEvictCallback(key string, value *model.LoadBalances) {

}

func (s *loadBalanceService) GetLoadBalances(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.LoadBalances, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	//sourceServices, err := s.svcService.GetServices(ctx, space.Code, sourceApplication)
	//if err != nil {
	//	return nil, err
	//}
	//sourceService, err := s.svcService.GetService(ctx, space.Code, sourceServiceName)
	//if err != nil {
	//	return nil, err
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
	lbs, err := s.loadBalanceRepository.GetLoadBalances(ctx, spaceCode, sourceApplication, targetService)
	if err != nil {
		return nil, err
	}
	r := createLoadBalancesWithVersion(lbs)
	s.cache.Add(key, r)
	return r, nil
}

func createLoadBalancesWithVersion(lbs []*model.LoadBalance) *model.LoadBalances {
	if lbs == nil {
		return &model.LoadBalances{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	for _, lb := range lbs {
		if lb.PolicyType == "CUSTOM_RESPONSE" {
			lb.PolicyType = "SHORTEST_RESPONSE"
		}
		v = v + lb.Version
	}
	return &model.LoadBalances{
		Version: v,
		Data:    lbs,
	}
}

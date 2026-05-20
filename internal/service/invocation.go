package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type InvocationService interface {
	GetInvocations(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.Invocations, error)
}

func NewInvocationService(
	service *Service,
	invocationRepository repository.InvocationRepository,
	spaceService SpaceService,
	svcService SvcService,
) InvocationService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &invocationService{
		Service:              service,
		invocationRepository: invocationRepository,
		spaceService:         spaceService,
		svcService:           svcService,
		cache:                expirable.NewLRU[string, *model.Invocations](cacheSizeNum, InvocationEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type invocationService struct {
	*Service
	invocationRepository repository.InvocationRepository
	spaceService         SpaceService
	svcService           SvcService
	cache                *expirable.LRU[string, *model.Invocations]
}

func (s *invocationService) GetInvocations(ctx context.Context, spaceCode, sourceApplication, targetServiceName, version string) (*model.Invocations, error) {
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
		//v := config.GetInt64OrDefault(version, 0)
		//if v == cacheResult.Version {
		//	return nil, v1.ErrNotModified
		//}
		return cacheResult, nil
	}
	invocations, err := s.invocationRepository.GetInvocations(ctx, spaceCode, sourceApplication, targetService.ID)
	if err != nil {
		return nil, err
	}
	r := createInvocationsWithVersion(invocations)
	s.cache.Add(key, r)
	return r, nil
}

func InvocationEvictCallback(key string, value *model.Invocations) {

}

func createInvocationsWithVersion(ivs []*model.Invocation) *model.Invocations {
	if ivs == nil {
		return &model.Invocations{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	invocations := make([]*model.InvocationForm, 0)
	for _, lb := range ivs {
		v = v + lb.Version
		invocations = append(invocations, lb.ConvertToForm())
	}
	return &model.Invocations{
		Version: v,
		Data:    invocations,
	}
}

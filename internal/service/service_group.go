package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
	"golang.org/x/sync/singleflight"
)

// ServiceGroupService service group interface
type ServiceGroupService interface {
	GetServiceGroup(ctx context.Context, spaceCode, serviceName, group string) (*model.ServiceGroup, error)
	GetServiceGroups(ctx context.Context, spaceCode, serviceName string) ([]*model.ServiceGroup, error)
}

func NewServiceGroupService(
	service *Service,
	serviceGroupRepository repository.ServiceGroupRepository,
) ServiceGroupService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &serviceGroupService{
		Service:                service,
		serviceGroupRepository: serviceGroupRepository,
		cache:                  expirable.NewLRU[string, *model.ServiceGroup](cacheSizeNum, ServiceGroupEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
		groupCache:             expirable.NewLRU[string, []*model.ServiceGroup](cacheSizeNum, ServiceGroupsEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

func ServiceGroupEvictCallback(key string, value *model.ServiceGroup) {

}

func ServiceGroupsEvictCallback(key string, value []*model.ServiceGroup) {

}

type serviceGroupService struct {
	*Service
	serviceGroupRepository repository.ServiceGroupRepository
	cache                  *expirable.LRU[string, *model.ServiceGroup]
	groupCache             *expirable.LRU[string, []*model.ServiceGroup]
	sf                     singleflight.Group
}

func (s *serviceGroupService) GetServiceGroup(ctx context.Context, spaceCode, serviceName, group string) (*model.ServiceGroup, error) {
	key := FullKeyFunc(spaceCode, serviceName, group)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		return cacheResult, nil
	}
	result, err, _ := s.sf.Do(key, func() (interface{}, error) {
		sg, err := s.serviceGroupRepository.GetServiceGroup(ctx, spaceCode, serviceName, group)
		if err != nil {
			return nil, err
		}
		if sg == nil {
			return nil, nil
		}
		s.cache.Add(key, sg)
		return sg, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*model.ServiceGroup), nil
}

func (s *serviceGroupService) GetServiceGroups(ctx context.Context, spaceCode, serviceName string) ([]*model.ServiceGroup, error) {
	key := KeyFunc(spaceCode, serviceName)
	cacheResult, ok := s.groupCache.Get(key)
	if ok {
		return cacheResult, nil
	}
	result, err, _ := s.sf.Do(key, func() (interface{}, error) {
		sgs, err := s.serviceGroupRepository.GetServiceGroups(ctx, spaceCode, serviceName)
		if err != nil {
			return nil, err
		}
		if sgs == nil {
			return nil, nil
		}
		s.groupCache.Add(key, sgs)
		return sgs, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]*model.ServiceGroup), nil
}

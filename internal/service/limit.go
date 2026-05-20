package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
	"github.com/spf13/viper"
)

type LimitService interface {
	GetClientLimits(ctx context.Context, spaceCode, application, limitType, version string) (*model.Limits, error)
	GetServerLimits(ctx context.Context, spaceCode, serviceName, limitType, version string) (*model.Limits, error)
}

func NewLimitService(
	service *Service,
	limitRepository repository.LimitRepository,
	spaceService SpaceService,
	svcService SvcService,
	conf *viper.Viper,
) LimitService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &limitService{
		Service:         service,
		limitRepository: limitRepository,
		spaceService:    spaceService,
		svcService:      svcService,
		cache:           expirable.NewLRU[string, *model.Limits](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
		conf:            conf,
	}
}

type limitService struct {
	*Service
	limitRepository repository.LimitRepository
	spaceService    SpaceService
	svcService      SvcService
	cache           *expirable.LRU[string, *model.Limits]
	conf            *viper.Viper
}

func (s *limitService) GetClientLimits(ctx context.Context, spaceCode, application, limitType, version string) (*model.Limits, error) {
	//space, err := s.spaceService.GetSpace(ctx, spaceCode)
	//if err != nil {
	//	return nil, err
	//}
	//svc, err := s.svcService.GetService(ctx, space.Code, serviceName, version)
	//if err != nil {
	//	return nil, err
	//}
	//key := TriKeyFunc(spaceCode, serviceName, limitType)
	//cacheResult, ok := s.cache.Get(key)
	//if ok {
	//	//v := config.GetInt64OrDefault(version, 0)
	//	//if v == cacheResult.Version {
	//	//	return nil, v1.ErrNotModified
	//	//}
	//	return cacheResult, nil
	//}
	//limits, err := s.limitRepository.GetLimits(ctx, spaceCode, svc.ID, limitType)
	//if err != nil {
	//	return nil, err
	//}
	//r := s.CreateLimitsWithVersion(limits)
	//s.cache.Add(key, r)
	return nil, nil
}

func (s *limitService) GetServerLimits(ctx context.Context, spaceCode, serviceName, limitType, version string) (*model.Limits, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	svc, err := s.svcService.GetService(ctx, space.Code, serviceName, version)
	if err != nil {
		return nil, err
	}
	key := TriKeyFunc(spaceCode, serviceName, limitType)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		//v := config.GetInt64OrDefault(version, 0)
		//if v == cacheResult.Version {
		//	return nil, v1.ErrNotModified
		//}
		return cacheResult, nil
	}
	limits, err := s.limitRepository.GetLimits(ctx, spaceCode, svc.ID, limitType)
	if err != nil {
		return nil, err
	}
	r := s.CreateLimitsWithVersion(limits)
	s.cache.Add(key, r)
	return r, nil
}

func (s *limitService) CreateLimitsWithVersion(limits []*model.Limit) *model.Limits {
	if limits == nil {
		return &model.Limits{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	var data []*model.LimitForm
	for _, o := range limits {
		v = v + o.Version
		var lf model.LimitForm
		err := o.ConvertTo(&lf)
		if err != nil {
			return nil
		}
		// TODO 集群限流附属信息增加
		if lf.ActionParameters == nil && lf.RealizeType == "Redis" {
			lf.ActionParameters = map[string]string{
				"type":     s.conf.GetString("policy.limit.redis.type"),
				"address":  s.conf.GetString("policy.limit.redis.address"),
				"user":     s.conf.GetString("policy.limit.redis.user"),
				"password": s.conf.GetString("policy.limit.redis.password"),
				"database": s.conf.GetString("policy.limit.redis.database"),
			}
		}
		data = append(data, &lf)
	}
	return &model.Limits{
		Version: v,
		Data:    data,
	}
}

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

type SpaceService interface {
	GetSpaces(ctx context.Context) ([]*model.Space, error)
	GetSpace(ctx context.Context, code string) (*model.Space, error)
}

func NewSpaceService(
	service *Service,
	spaceRepository repository.SpaceRepository,
) SpaceService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &spaceService{
		Service:         service,
		spaceRepository: spaceRepository,
		cache:           expirable.NewLRU[string, *model.Space](cacheSizeNum, SpaceEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type spaceService struct {
	*Service
	spaceRepository repository.SpaceRepository
	cache           *expirable.LRU[string, *model.Space]
	sf              singleflight.Group
}

func SpaceEvictCallback(key string, value *model.Space) {

}

func (s *spaceService) GetSpaces(ctx context.Context) ([]*model.Space, error) {
	return s.spaceRepository.GetSpaces(ctx)
}

func (s *spaceService) GetSpace(ctx context.Context, code string) (*model.Space, error) {
	cacheResult, ok := s.cache.Get(code)
	if ok {
		return cacheResult, nil
	}
	result, err, _ := s.sf.Do(code, func() (interface{}, error) {
		if space, ok := s.cache.Get(code); ok {
			return space, nil
		}
		space, err := s.spaceRepository.GetSpace(ctx, code)
		if err != nil {
			return nil, err
		}
		s.cache.Add(code, space)
		return space, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*model.Space), nil
}

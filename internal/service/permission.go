package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type PermissionService interface {
	GetPermissions(ctx context.Context, spaceCode, serviceName, version string) (*model.Permissions, error)
}

func NewPermissionService(
	service *Service,
	permissionRepository repository.PermissionRepository,
	spaceService SpaceService,
	svcService SvcService,
) PermissionService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &permissionService{
		Service:              service,
		permissionRepository: permissionRepository,
		spaceService:         spaceService,
		svcService:           svcService,
		cache:                expirable.NewLRU[string, *model.Permissions](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type permissionService struct {
	*Service
	permissionRepository repository.PermissionRepository
	spaceService         SpaceService
	svcService           SvcService
	cache                *expirable.LRU[string, *model.Permissions]
}

func (s *permissionService) GetPermissions(ctx context.Context, spaceCode, serviceName, version string) (*model.Permissions, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	svc, err := s.svcService.GetService(ctx, space.Code, serviceName, version)
	if err != nil {
		return nil, err
	}
	key := KeyFunc(spaceCode, serviceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		return cacheResult, nil
	}
	permissions, err := s.permissionRepository.GetPermissions(ctx, spaceCode, svc.ID)
	if err != nil {
		return nil, err
	}
	r := createPermissionsWithVersion(permissions)
	s.cache.Add(key, r)
	return r, nil
}

func createPermissionsWithVersion(permissions []*model.Permission) *model.Permissions {
	if permissions == nil {
		return &model.Permissions{
			Version: 0,
			Data:    nil,
		}
	}
	var v int64
	var data []*model.PermissionForm
	for _, o := range permissions {
		v = v + o.Version
		var lf model.PermissionForm
		err := o.ConvertTo(&lf)
		if err != nil {
			return nil
		}
		data = append(data, &lf)
	}
	return &model.Permissions{
		Version: v,
		Data:    data,
	}
}

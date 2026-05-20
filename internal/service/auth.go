package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type AuthService interface {
	GetAuths(ctx context.Context, spaceCode, serviceName, version string) (*model.Auths, error)
}

func NewAuthService(
	service *Service,
	authRepository repository.AuthRepository,
	spaceService SpaceService,
	svcService SvcService,
) AuthService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &authService{
		Service:        service,
		authRepository: authRepository,
		spaceService:   spaceService,
		svcService:     svcService,
		cache:          expirable.NewLRU[string, *model.Auths](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type authService struct {
	*Service
	authRepository repository.AuthRepository
	spaceService   SpaceService
	svcService     SvcService
	cache          *expirable.LRU[string, *model.Auths]
}

func (s *authService) GetAuths(ctx context.Context, spaceCode, serviceName, version string) (*model.Auths, error) {
	space, err := s.spaceService.GetSpace(ctx, spaceCode)
	if err != nil {
		return nil, err
	}
	svc, err := s.svcService.GetService(ctx, space.Code, serviceName, version)
	if err != nil {
		return nil, err
	}
	if svc == nil || svc.Extra != nil && svc.Extra.Authorized != 1 {
		return nil, nil
	}
	key := KeyFunc(spaceCode, serviceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		return cacheResult, nil
	}
	auths, err := s.authRepository.GetAuths(ctx, spaceCode, svc.ID)
	if err != nil {
		return nil, err
	}
	r := createAuthsWithVersion(svc, auths)
	s.cache.Add(key, r)
	return r, nil
}

func createAuthsWithVersion(svc *model.ServiceForm, auths []*model.Auth) *model.Auths {
	if auths == nil {
		return &model.Auths{
			Version: 0,
			Data:    nil,
		}
	}

	var v int64
	var data []*model.AuthForm

	// 转换Auth为AuthForm并计算版本号（只需要一次循环）
	for _, auth := range auths {
		v += auth.Version
		data = append(data, auth.ConvertToForm())
	}

	// 按SourceApplication分组
	result := make(map[string]*model.AuthGroup)
	for _, datum := range data {
		if ag, ok := result[datum.SourceApplication.Name]; ok {
			// 已存在该应用的组，添加参数
			ag.Params = append(ag.Params, datum.Params)
			// 更新版本号为最新的
			if datum.Version > ag.Version {
				ag.Version = datum.Version
			}
		} else {
			// 创建新的应用组
			result[datum.SourceApplication.Name] = &model.AuthGroup{
				SourceApplication: datum.SourceApplication.Name,
				Params:            []map[string]string{datum.Params},
				Type:              datum.Type,
				Version:           datum.Version,
			}
		}
	}

	// 补齐未配置token/jwt的策略
	if svc.ApplicationServices != nil && len(svc.ApplicationServices) > 0 {
		for _, as := range svc.ApplicationServices {
			if as.Role == model.ConsumerRole && as.Status != nil && *as.Status == model.ConsumeStatusApproved {
				if _, ok := result[as.Application.Name]; !ok {
					result[as.Application.Name] = &model.AuthGroup{
						SourceApplication: as.Application.Name,
						Params:            nil,
						Type:              "none",
						Version:           1,
					}
					v++
				}
			}
		}
	}

	// 手动提取map中的所有values
	authGroups := make([]*model.AuthGroup, 0, len(result))
	for _, group := range result {
		authGroups = append(authGroups, group)
	}

	return &model.Auths{
		Version: v,
		Data:    authGroups,
	}
}

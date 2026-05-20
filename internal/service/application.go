package service

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"github.com/spf13/viper"
	"golang.org/x/sync/singleflight"
)

type ApplicationService interface {
	GetApplication(ctx context.Context, spaceCode, appName string) (*model.Application, error)
	GetEnvironments(ctx *gin.Context, spaceCode, appName, serviceName, group string) (map[string]string, error)
}

func NewApplicationService(
	service *Service,
	svcService SvcService,
	serviceGroupService ServiceGroupService,
	serviceAliasService ServiceAliasService,
	spaceService SpaceService,
	applicationRepository repository.ApplicationRepository,
	conf *viper.Viper,
) ApplicationService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &applicationService{
		Service:               service,
		svcService:            svcService,
		serviceGroupService:   serviceGroupService,
		serviceAliasService:   serviceAliasService,
		spaceService:          spaceService,
		applicationRepository: applicationRepository,
		cache:                 expirable.NewLRU[string, *model.Application](cacheSizeNum, ApplicationEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
		conf:                  conf,
	}
}

func ApplicationEvictCallback(key string, value *model.Application) {}

type applicationService struct {
	*Service
	svcService            SvcService
	serviceGroupService   ServiceGroupService
	serviceAliasService   ServiceAliasService
	spaceService          SpaceService
	applicationRepository repository.ApplicationRepository
	cache                 *expirable.LRU[string, *model.Application]
	sf                    singleflight.Group
	conf                  *viper.Viper
}

func (s *applicationService) GetApplication(ctx context.Context, spaceCode, appName string) (*model.Application, error) {
	key := FullKeyFunc(spaceCode, spaceCode, appName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		return cacheResult, nil
	}
	result, err, _ := s.sf.Do(key, func() (interface{}, error) {
		application, err := s.applicationRepository.GetApplication(ctx, spaceCode, appName)
		if err != nil {
			return nil, err
		}
		if application == nil {
			return nil, nil
		}
		s.cache.Add(key, application)
		return application, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*model.Application), nil
}

func (s *applicationService) GetEnvironments(ctx *gin.Context, spaceCode, appName, serviceName, group string) (map[string]string, error) {
	environments := make(map[string]string)
	environments["APPLICATION_SERVICE_NAMESPACE"] = spaceCode
	environments["APPLICATION_NAME"] = appName
	//environments["CONFIG_ENV_HTTP_URL"] = s.conf.GetString("policy.url") + "/ns/${space_id}/application/${application}/environments?serviceName=${service}&group=${group}"
	environments["CONFIG_SERVICE_API_URL"] = s.conf.GetString("policy.url")
	environments["CONFIG_HOST_SERVICES"] = s.GetAllProviderAliases(ctx, appName)

	if len(serviceName) != 0 && len(group) != 0 {
		rg, _ := s.serviceGroupService.GetServiceGroup(ctx, spaceCode, serviceName, group)
		if rg != nil {
			environments["REGISTRY_GROUP"] = utils.String(rg.IsolationCode)
		}
	}

	return environments, nil
}

func (s *applicationService) GetAllProviderAliases(ctx *gin.Context, applicationName string) string {
	app, err := s.GetApplication(ctx, "", applicationName)
	if err != nil {
		s.logger.Sugar().Error("Failed to get application:", err)
		return ""
	}
	if app == nil || app.ApplicationServices == nil || len(app.ApplicationServices) == 0 {
		s.logger.Sugar().Error("Application not found")
		return ""
	}
	aliases := map[string]string{}
	for _, as := range app.ApplicationServices {
		if as == nil || as.Role == "provider" {
			continue
		}
		serviceAliases, err := s.serviceAliasService.GetServiceAliases(ctx, as.ServiceId)
		if err != nil {
			s.logger.Sugar().Error("Failed to get service aliases:", err)
			return ""
		}
		if as.Service == nil {
			continue
		}
		for _, alias := range serviceAliases {
			if alias.Alias == "" {
				continue
			}
			aliases[alias.Alias] = as.Service.Name
		}
	}
	if len(aliases) == 0 {
		return ""
	}
	result := ""
	for key, value := range aliases {
		if result != "" {
			result += ";"
		}
		result += key + "=" + value
	}
	return result
}

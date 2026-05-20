package service

import (
	"context"
	"strconv"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
	"github.com/meshware/suit-kit-golang/pkg/collection"
	"golang.org/x/sync/singleflight"
)

type SvcService interface {
	GetService(ctx context.Context, spaceCode, serviceName, version string) (*model.ServiceForm, error)
	GetServicesByApplication(ctx context.Context, spaceCode, application string) ([]*model.Service, error)
	GetServices(ctx context.Context, spaceCode string) ([]*model.ServiceForm, error)
}

func NewSvcService(
	service *Service,
	serviceRepository repository.ServiceRepository,
	serviceGroupService ServiceGroupService,
	spaceService SpaceService,
) SvcService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &svcService{
		Service:             service,
		serviceRepository:   serviceRepository,
		serviceGroupService: serviceGroupService,
		spaceService:        spaceService,
		cache:               expirable.NewLRU[string, *model.ServiceForm](cacheSizeNum, ServiceEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
		groupCache:          expirable.NewLRU[string, []*model.ServiceForm](cacheSizeNum, ServicesEvictCallback, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

func ServiceEvictCallback(key string, value *model.ServiceForm) {

}

func ServicesEvictCallback(key string, value []*model.ServiceForm) {

}

type svcService struct {
	*Service
	serviceRepository   repository.ServiceRepository
	serviceGroupService ServiceGroupService
	spaceService        SpaceService
	cache               *expirable.LRU[string, *model.ServiceForm]
	groupCache          *expirable.LRU[string, []*model.ServiceForm]
	sf                  singleflight.Group
}

// GetService 根据空间代码、服务名称和版本获取服务信息
// 该方法实现了缓存机制和并发控制，提高查询性能并避免重复请求
//
// 参数:
//   - ctx: 上下文对象，用于控制请求生命周期和传递请求相关信息
//   - spaceCode: 空间代码，用于标识服务所属的命名空间
//   - serviceName: 服务名称，要查询的服务的唯一标识
//   - version: 版本号字符串，用于缓存版本比较
//
// 返回值:
//   - *model.ServiceForm: 服务表单对象，包含服务的详细信息
//   - error: 错误信息，查询失败时返回具体错误
//
// 工作流程:
//  1. 首先尝试从缓存中获取服务信息
//  2. 如果缓存命中且版本匹配，直接返回缓存结果
//  3. 如果缓存未命中或版本不匹配，使用 singleflight 机制防止并发重复查询
//  4. 从数据库查询服务信息并转换为表单对象
//  5. 将查询结果添加到缓存中
//  6. 返回服务表单对象
//
// 注意事项:
//   - 使用 singleflight 防止相同 key 的并发查询，提高性能
//   - 缓存 key 通过 FullKeyFunc 生成，确保唯一性
//   - 如果服务不存在，返回 nil 而不是错误
func (s *svcService) GetService(ctx context.Context, spaceCode, serviceName, version string) (*model.ServiceForm, error) {
	key := FullKeyFunc(spaceCode, spaceCode, serviceName)
	cacheResult, ok := s.cache.Get(key)
	if ok {
		if version == strconv.FormatInt(cacheResult.Version, 10) {
			return cacheResult, nil
		}
	}
	result, err, _ := s.sf.Do(key, func() (interface{}, error) {
		svc, err := s.serviceRepository.GetService(ctx, spaceCode, serviceName)
		if err != nil {
			return nil, err
		}
		if svc == nil {
			return nil, nil
		}
		svcForm := svc.ConvertToForm()
		s.fillRegistryNamespace(ctx, svcForm)
		s.cache.Add(key, svcForm)
		return svcForm, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*model.ServiceForm), nil
}

func (s *svcService) GetServicesByApplication(ctx context.Context, spaceCode, application string) ([]*model.Service, error) {
	return s.serviceRepository.GetServicesByApplication(ctx, spaceCode, application)
}

func (s *svcService) GetServices(ctx context.Context, spaceCode string) ([]*model.ServiceForm, error) {
	key := KeyFunc(spaceCode, spaceCode)
	cacheResult, ok := s.groupCache.Get(key)
	if ok {
		return cacheResult, nil
	}
	result, err, _ := s.sf.Do(key, func() (interface{}, error) {
		svcs, err := s.serviceRepository.GetServices(ctx, spaceCode)
		if err != nil {
			return nil, err
		}
		if svcs == nil {
			return nil, nil
		}
		svcForms := make([]*model.ServiceForm, 0)
		for _, svc := range svcs {
			svcForm := svc.ConvertToForm()
			s.fillRegistryNamespace(ctx, svcForm)
			// 清理无效返回
			svcForm.ApplicationServices = nil
			svcForms = append(svcForms, svcForm)
		}
		s.groupCache.Add(key, svcForms)
		return svcForms, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]*model.ServiceForm), nil
}

func (s *svcService) fillRegistryNamespace(ctx context.Context, svcForm *model.ServiceForm) {
	serviceGroups, _ := s.serviceGroupService.GetServiceGroups(ctx, svcForm.SpaceCode, svcForm.Name)
	sgsSet := collection.NewSet()
	sgs := make([]string, 0)
	if serviceGroups != nil {
		for _, group := range serviceGroups {
			var registryGroup string
			if group.IsolationCode == nil {
				registryGroup = ""
			} else {
				registryGroup = *group.IsolationCode
			}
			if sgsSet.Contains(registryGroup) {
				continue
			}
			sgsSet.Add(registryGroup)
			sgs = append(sgs, registryGroup)
		}
	}
	svcForm.RegistryGroups = sgs
}

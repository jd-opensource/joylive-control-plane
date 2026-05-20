package model

import (
	"strings"

	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
)

// ServiceResponse 是服务响应的结构体
type ServiceResponse struct {
	v1.Response
	Data SvcData `json:"data"`
}

// SvcData 是服务数据的结构体
type SvcData struct {
	Name         string       `json:"name"`
	ServiceType  string       `json:"serviceType"`
	Version      int64        `json:"version"`
	Groups       *[]SvcGroup  `json:"groups,omitempty"`
	Aliases      *[]string    `json:"aliases,omitempty"`
	Authorized   bool         `json:"authorized,omitempty"`
	AuthPolicies []*AuthGroup `json:"authPolicies,omitempty"`
}

// SvcGroup 是服务组的结构体
type SvcGroup struct {
	Name          string     `json:"name"`
	DefaultGroup  bool       `json:"defaultGroup"`
	Paths         *[]SvcPath `json:"paths"`
	ServiceType   string     `json:"serviceType"`
	ServicePolicy *SvcPolicy `json:"servicePolicy,omitempty"`
}

// SvcPath 是服务路径的结构体
type SvcPath struct {
	Path          string       `json:"path"`
	MatchType     string       `json:"matchType"`
	Methods       *[]SvcMethod `json:"methods,omitempty"`
	ServicePolicy *SvcPolicy   `json:"servicePolicy,omitempty"`
}

// SvcMethod 是服务方法的结构体
type SvcMethod struct {
	Name          string     `json:"name,omitempty"`
	ServicePolicy *SvcPolicy `json:"servicePolicy,omitempty"`
}

// SvcPolicy 是服务策略的结构体
type SvcPolicy struct {
	LoadBalancePolicy        *LoadBalance        `json:"loadBalancePolicy,omitempty"`
	ClusterPolicy            *InvocationForm     `json:"clusterPolicy,omitempty"`
	RateLimitPolicies        *[]LimitForm        `json:"rateLimitPolicies,omitempty"`
	ConcurrencyLimitPolicies *[]LimitForm        `json:"concurrencyLimitPolicies,omitempty"`
	LoadLimitPolicies        *[]LimitForm        `json:"loadLimitPolicies,omitempty"`
	RoutePolicies            *[]RouteForm        `json:"routePolicies,omitempty"`
	CircuitBreakPolicies     *[]CircuitBreakForm `json:"circuitBreakPolicies,omitempty"`
	PermissionPolicies       *[]PermissionForm   `json:"permissionPolicies,omitempty"`
	LanePolicies             *string             `json:"lanePolicies,omitempty"`
	AuthPolicy               *string             `json:"authPolicy,omitempty"`
	FaultInjectionPolicies   *[]FaultForm        `json:"faultInjectionPolicies,omitempty"`
}

// PolicyPath 接口定义了获取组、路径和方法的接口
type PolicyPath interface {
	GetGroup() *string
	GetPath() *string
	GetMethod() *string
	HasMerged(servicePolicy *SvcPolicy) bool
	Merge(servicePolicy *SvcPolicy) *SvcPolicy
}

// BuildService 构建一个新的服务数据
// service: 服务表单
// version: 服务版本
// items: 策略路径项
func BuildService[T PolicyPath](svc *ServiceForm, version int64, items []T) SvcData {
	return BuildOrFillService(svc, svc.Version+version, items, nil)
}

// BuildOrFillService 构建或填充服务数据
// service: 服务表单
// version: 服务版本
// items: 策略路径项
// serviceData: 已存在的服务数据（可选）
func BuildOrFillService[T PolicyPath](svc *ServiceForm, version int64, items []T, serviceData *SvcData) SvcData {
	var service SvcData
	var groupMap map[string]*SvcGroup
	if serviceData == nil {
		service = SvcData{
			Name:        svc.Name,
			ServiceType: svc.RegistrationType,
			Version:     version,
			Authorized: func() bool {
				if svc.Extra != nil {
					return svc.Extra.Authorized == 1
				}
				return false
			}(),
			Aliases: func() *[]string {
				if svc.ServiceAliases != nil && len(svc.ServiceAliases) > 0 {
					aliases := make([]string, 0)
					for _, alias := range svc.ServiceAliases {
						aliases = append(aliases, alias.Alias)
					}
					return &aliases
				}
				return nil
			}(),
		}
		groupMap = make(map[string]*SvcGroup)
	} else {
		service = *serviceData
		service.Version = service.Version + version
		groupMap = convertSliceToGroupMap(service.Groups)
	}

	for _, item := range items {
		groupName := getGroupName(item)
		group := getOrCreateGroup(groupMap, groupName, svc.RegistrationType, item)

		if item.GetPath() != nil && len(strings.TrimSpace(*item.GetPath())) > 0 {
			addPathToGroup(group, item)
		} else {
			if !item.HasMerged(group.ServicePolicy) {
				group.ServicePolicy = item.Merge(group.ServicePolicy)
			}
		}
	}

	service.Groups = convertGroupMapToSlice(groupMap)
	return service
}

// getGroupName 获取组名
// item: 策略路径项
func getGroupName[T PolicyPath](item T) string {
	if item.GetGroup() != nil {
		return *item.GetGroup()
	}
	return ""
}

// getOrCreateGroup 获取或创建组
// groupMap: 组映射
// groupName: 组名
// serviceType: 服务类型
// item: 策略路径项
func getOrCreateGroup[T PolicyPath](groupMap map[string]*SvcGroup, groupName, serviceType string, item T) *SvcGroup {
	group, exists := groupMap[groupName]
	if !exists {
		group = &SvcGroup{
			Name:         groupName,
			DefaultGroup: groupName == "default",
			Paths:        &[]SvcPath{},
			ServiceType:  serviceType,
			//SvcPolicy: item.Merge(nil),
		}
		groupMap[groupName] = group
	}
	return group
}

// addPathToGroup 将路径添加到组
// group: 服务组
// item: 策略路径项
func addPathToGroup[T PolicyPath](group *SvcGroup, item T) {
	for i, path := range *group.Paths {
		if path.Path == *item.GetPath() {
			addMethodToPath(&path, item)
			(*group.Paths)[i] = path
			if item.HasMerged(path.ServicePolicy) {
				return
			} else {
				path.ServicePolicy = item.Merge(path.ServicePolicy)
			}
			return
		}
	}
	newPath := createNewPath(item)
	*group.Paths = append(*group.Paths, newPath)
}

// addMethodToPath 将方法添加到路径
// path: 服务路径
// item: 策略路径项
func addMethodToPath[T PolicyPath](path *SvcPath, item T) {
	if item.GetMethod() != nil && len(strings.TrimSpace(*item.GetMethod())) > 0 {
		for _, method := range *path.Methods {
			if method.Name == *item.GetMethod() {
				if item.HasMerged(method.ServicePolicy) {
					return
				} else {
					method.ServicePolicy = item.Merge(method.ServicePolicy)
				}
			}
		}
		*path.Methods = append(*path.Methods, SvcMethod{
			Name:          *item.GetMethod(),
			ServicePolicy: item.Merge(nil),
		})
	}
}

// createNewPath 创建新路径
// item: 策略路径项
func createNewPath[T PolicyPath](item T) SvcPath {
	newPath := SvcPath{
		Path:      *item.GetPath(),
		MatchType: "EQUAL",
		Methods:   &[]SvcMethod{},
	}
	if item.GetMethod() != nil && len(strings.TrimSpace(*item.GetMethod())) > 0 {
		*newPath.Methods = append(*newPath.Methods, SvcMethod{
			Name:          *item.GetMethod(),
			ServicePolicy: item.Merge(nil),
		})
	} else {
		newPath.ServicePolicy = item.Merge(nil)
	}
	return newPath
}

// convertGroupMapToSlice 将组映射转换为切片
// groupMap: 组映射
func convertGroupMapToSlice(groupMap map[string]*SvcGroup) *[]SvcGroup {
	var groups []SvcGroup
	for _, group := range groupMap {
		groups = append(groups, *group)
	}
	return &groups
}

// convertSliceToGroupMap 将组切片转换为映射
// serviceGroups: 服务组切片
func convertSliceToGroupMap(serviceGroups *[]SvcGroup) map[string]*SvcGroup {
	groupMap := make(map[string]*SvcGroup)
	for i := range *serviceGroups {
		group := &(*serviceGroups)[i]
		groupMap[group.Name] = group
	}
	return groupMap
}

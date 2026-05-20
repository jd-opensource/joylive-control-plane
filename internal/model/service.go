package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"gorm.io/gorm"
)

type Service struct {
	ID                  string                `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                           // Unique ID
	SpaceCode           string                `json:"spaceCode" gorm:"column:space_code;size:255;uniqueIndex:idx_name;comment:SpaceCode;"` // SpaceCode
	Name                string                `json:"name" gorm:"size:255;uniqueIndex:idx_name;comment:Display name of service;"`          // Display name of service
	ApplicationServices []*ApplicationService `json:"applicationServices,omitempty" gorm:"foreignKey:ServiceId;references:ID;"`            // ApplicationServices
	ServiceAliases      []*ServiceAlias       `json:"serviceAliases,omitempty" gorm:"foreignKey:ServiceId;references:ID;"`                 // ServiceAliases
	ServiceGroups       []*ServiceGroup       `json:"serviceGroups,omitempty" gorm:"foreignKey:ServiceId;references:ID;"`                  // ServiceGroups
	RegistrationType    string                `json:"registrationType" gorm:"column:registration_type;size:20;comment:RegistrationType;"`  // Registration granularity, such as HTTP, RPC_APP, RPC_INTERFACE, etc.
	Source              string                `json:"source" gorm:"size:255;comment:Source of service from;"`                              // Source of service from
	Tenant              string                `json:"tenant" gorm:"size:255;comment:Tenant;"`                                              // Tenant
	Creator             string                `json:"-" gorm:"size:255;comment:Creator;"`                                                  // Creator
	Extra               *string               `json:"extra" gorm:"size:255;comment:Extra;"`                                                // Other extended information, json format
	Version             int64                 `json:"version" gorm:"comment:Version;"`                                                     // Version
	Description         string                `json:"description" gorm:"size:255;comment:Details about service;"`                          // Details about service
	CreatedAt           time.Time             `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                           // Create timestamp
	UpdatedAt           time.Time             `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                 // Update timestamp
	DeletedAt           *gorm.DeletedAt       `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`           // Delete timestamp
}

func (m *Service) TableName() string {
	return "service"
}

func (m *Service) ConvertToForm() *ServiceForm {
	form := &ServiceForm{
		ID:                  m.ID,
		SpaceCode:           m.SpaceCode,
		Name:                m.Name,
		ApplicationServices: m.ApplicationServices,
		ServiceAliases:      m.ServiceAliases,
		ServiceGroups:       m.ServiceGroups,
		RegistrationType:    m.RegistrationType,
		Source:              m.Source,
		Tenant:              m.Tenant,
		Creator:             m.Creator,
		Version:             m.Version,
		Description:         m.Description,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}

	if len(m.ApplicationServices) > 0 {
		for _, applicationService := range m.ApplicationServices {
			if applicationService != nil && applicationService.Role == "provider" && applicationService.Application != nil {
				form.Application = applicationService.Application.Name
				form.Enhance = applicationService.Application.Enhance
				form.Language = applicationService.Application.Language
				break
			}
		}
	}

	if m.Extra != nil {
		var extra Extra
		json.UnMarshalToObject(*m.Extra, &extra)
		form.Extra = &extra
	}
	form.ServiceGroups = append(m.ServiceGroups, DefaultGroup)

	return form
}

type Extra struct {
	// 授权开启状态 0-未开启授权 1-开启授权
	Authorized int `json:"authorized,omitempty"`
}

type ServiceForm struct {
	ID                  string                `json:"id"`                                               // Unique ID
	SpaceCode           string                `json:"spaceCode" binding:"required,max=255"`             // SpaceCode
	Name                string                `json:"name" binding:"required,max=255"`                  // Display name of service
	Application         string                `json:"application,omitempty" binding:"required,max=255"` // Display name of application
	ApplicationServices []*ApplicationService `json:"applicationServices,omitempty"`                    // ApplicationServices
	ServiceAliases      []*ServiceAlias       `json:"serviceAliases,omitempty"`                         // ServiceAliases
	ServiceGroups       []*ServiceGroup       `json:"serviceGroups,omitempty"`                          // ServiceGroups
	Enhance             string                `json:"enhance,omitempty"`                                // Enhance mode, Agent, Sidecar, etc.
	Language            string                `json:"language,omitempty"`                               // language of service
	RegistrationType    string                `json:"registrationType"`                                 // RegistrationType
	Source              string                `json:"source"`                                           // Source of service from
	Tenant              string                `json:"tenant"`                                           // Tenant
	Creator             string                `json:"creator"`                                          // Creator
	Extra               *Extra                `json:"extra"`                                            // 其他信息 json
	Version             int64                 `json:"version"`                                          // Version
	Replica             int                   `json:"replica"`                                          // Replica
	Description         string                `json:"description"`                                      // Details about service
	CreatedAt           time.Time             `json:"createdAt"`                                        // Create timestamp
	UpdatedAt           time.Time             `json:"updatedAt,omitempty"`                              // Update timestamp
	DeletedAt           *gorm.DeletedAt       `json:"deletedAt,omitempty" swaggerignore:"true"`         // Delete timestamp
	ServiceGroup        *string               `json:"serviceGroup"`                                     // ServiceGroup
	SidecarVersion      string                `json:"sidecarVersion"`                                   // sidecar服务的边车版本
	Clusters            map[string]string     `json:"clusters"`                                         // 集群与命名空间的映射关系
	RegistryGroups      []string              `json:"groups"`                                           // 注册中心分组列表
}

func (m *ServiceForm) GetGroup(group string) *ServiceGroup {
	for _, serviceGroup := range m.ServiceGroups {
		if serviceGroup.Name == group {
			return serviceGroup
		}
	}
	return nil
}

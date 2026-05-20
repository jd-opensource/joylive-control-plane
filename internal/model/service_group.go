package model

import (
	"time"

	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

// ServiceGroup Defining the data structure for `ServiceGroup` struct.
type ServiceGroup struct {
	ID            string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                                      // Unique ID
	Code          string          `json:"code" gorm:"size:255;uniqueIndex:idx_name;comment:Code of service group;"`                       // Code of service group
	Name          string          `json:"name" gorm:"size:255;comment:Display name of service;"`                                          // Display name of service
	IsolationCode *string         `json:"isolationCode" gorm:"size:255;comment:Isolation code of service group;"`                         // Isolation code of service group
	ServiceId     string          `json:"serviceId" gorm:"size:20;uniqueIndex:idx_name;comment:Reference to service;"`                    // Reference to service
	Labels        *string         `json:"labels" gorm:"size:1024;comment:Labels about service;"`                                          // Details about service
	Description   *string         `json:"description" gorm:"size:255;comment:Details about service;"`                                     // Details about service
	CreatedAt     time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                                      // Create timestamp
	UpdatedAt     time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                            // Update timestamp
	Deleted       string          `json:"deleted" gorm:"size:20;uniqueIndex:idx_name;comment:Deleted flag;"`                              // Deleted flag
	DeletedAt     *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"uniqueIndex:idx_name;comment:Delete timestamp;" swaggerignore:"true"` // Delete timestamp
}

func (m *ServiceGroup) TableName() string {
	return "service_group"
}

var DefaultGroup = &ServiceGroup{
	Name:          "默认分组",
	Code:          "default",
	IsolationCode: utils.StringPtr("DEFAULT_GROUP"),
	CreatedAt:     time.Now(),
	UpdatedAt:     time.Now(),
	Description:   utils.StringPtr("未指定分组的实例，皆为默认分组；默认分组策略即服务级策略。"),
}

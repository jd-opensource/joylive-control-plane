package model

import (
	"time"

	"gorm.io/gorm"
)

type ServiceAlias struct {
	ID          string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                 // Unique ID
	Alias       string          `json:"alias" gorm:"size:255;uniqueIndex:idx_name;comment:Alias name of service;"` // Code of service group
	ServiceId   string          `json:"serviceId" gorm:"size:20;comment:Reference to service;"`                    // Reference to service
	Description *string         `json:"description" gorm:"size:255;comment:Details about service alias;"`          // Details about service
	CreatedAt   time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                 // Create timestamp
	UpdatedAt   time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`       // Update timestamp
	Deleted     string          `json:"deleted" gorm:"size:20;uniqueIndex:idx_name;comment:Deleted flag;"`         // Deleted flag
	DeletedAt   *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"` // Delete timestamp
}

func (m *ServiceAlias) TableName() string {
	return "service_alias"
}

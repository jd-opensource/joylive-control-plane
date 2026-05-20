package model

import (
	"time"

	"gorm.io/gorm"
)

type Application struct {
	ID                  string                `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                    // Unique ID
	Name                string                `json:"name" gorm:"size:255;uniqueIndex:idx_name;comment:Display name;"`              // Display name
	Alias               string                `json:"alias" gorm:"size:255;comment:Display alias name;"`                            // Display alias name
	Language            string                `json:"language" gorm:"size:20;comment:Language;"`                                    // Language
	Enhance             string                `json:"enhance" gorm:"size:20;comment:Enhance;"`                                      // Enhance
	Source              string                `json:"source" gorm:"size:255;comment:Source;"`                                       // Source
	Tenant              string                `json:"tenant" gorm:"size:255;comment:Tenant;"`                                       // Tenant
	Creator             string                `json:"creator" gorm:"size:255;comment:Creator;"`                                     // Creator
	Description         *string               `json:"description" gorm:"size:255;comment:Description;"`                             // Description
	CreatedAt           time.Time             `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                    // Create timestamp
	UpdatedAt           time.Time             `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`          // Update timestamp
	DeletedAt           *gorm.DeletedAt       `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`    // Delete timestamp
	ApplicationServices []*ApplicationService `json:"applicationServices,omitempty" gorm:"foreignKey:ApplicationId;references:ID;"` // ApplicationServices
}

func (a Application) TableName() string {
	return "application"
}

type ApplicationService struct {
	ID            string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                                // Unique ID
	ApplicationId string          `json:"applicationId" gorm:"size:20;uniqueIndex:idx_name;comment:ApplicationId;"`                 // ApplicationId
	Application   *Application    `json:"application,omitempty" gorm:"foreignKey:ApplicationId;references:ID;comment:Application;"` // Application
	ServiceId     string          `json:"serviceId" gorm:"size:20;uniqueIndex:idx_name;comment:ServiceId;"`                         // ServiceId
	Service       *Service        `json:"service,omitempty" gorm:"foreignKey:ServiceId;references:ID;comment:Service;"`             // Service
	Role          string          `json:"role" gorm:"size:20;uniqueIndex:idx_name;comment:App role such as provider or consumer;"`  // App role such as provider or consumer
	Status        *string         `json:"status,omitempty" gorm:"size:20;comment:Status of application service;"`                   // Status of application service
	Description   string          `json:"description" gorm:"size:255;comment:Description of application service;"`                  // Description of application service
	CreatedAt     time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                                // Create timestamp
	UpdatedAt     time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                      // Update timestamp
	DeletedAt     *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`                // Delete timestamp
}

func (a ApplicationService) TableName() string {
	return "application_service"
}

const (
	ConsumerRole = "consumer"
	ProviderRole = "provider"
)

// Application and Service consume status
const (
	ConsumeStatusPending  = "pending"
	ConsumeStatusApproved = "approved"
	ConsumeStatusRejected = "rejected"
)

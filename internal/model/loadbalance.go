package model

import (
	"time"

	"gorm.io/gorm"
)

type LoadBalance struct {
	ID                string          `json:"-" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                    // Unique ID
	Name              string          `json:"name" gorm:"size:100;uniqueIndex:idx_name;comment:Display name of lb;"`       // Display name of lb
	SpaceCode         string          `json:"-" gorm:"column:space_code;size:255;uniqueIndex:idx_name;comment:SpaceCode;"` // SpaceCode
	SourceApplicationId string          `json:"-" gorm:"size:20;uniqueIndex:idx_name;comment:SourceApplicationId;"`                 // SourceApplicationId
	SourceApplication   Application     `json:"-" gorm:"foreignKey:SourceApplicationId;references:ID;"`                             // SourceApplication
	TargetServiceId   string          `json:"-" gorm:"size:20;comment:TargetServiceId;"`                                   // TargetServiceId
	Group             *string         `json:"-" gorm:"size:255;comment:Group;"`                                            // Group
	Path              *string         `json:"-" gorm:"size:255;comment:Path;"`                                             // Path
	Method            *string         `json:"-" gorm:"size:255;comment:Method;"`                                           // Method
	PolicyType        string          `json:"policyType" gorm:"size:255;comment:PolicyType;"`                              // PolicyType
	StickyType        *string         `json:"stickyType" gorm:"size:255;comment:StickyType;"`                              // StickyType
	Version           int64           `json:"version" gorm:"comment:Version;"`                                             // Version
	Enabled           int             `json:"-" gorm:"comment:Enabled;"`                                                   // Enabled
	Description       *string         `json:"-" gorm:"size:255;comment:Details about lb;"`                                 // Details about lb
	CreatedAt         time.Time       `json:"-" gorm:"autoCreateTime;comment:Create timestamp;"`                           // Create timestamp
	UpdatedAt         time.Time       `json:"-" gorm:"autoUpdateTime;comment:Update timestamp;"`                           // Update timestamp
	Deleted           string          `json:"-" gorm:"size:20;"`                                                           // Delete flag
	DeletedAt         *gorm.DeletedAt `json:"-" gorm:"comment:Delete timestamp;"`                                          // Delete timestamp
}

func (m *LoadBalance) TableName() string {
	return "policy_loadbalance"
}

func (o *LoadBalance) GetGroup() *string {
	return o.Group
}

func (o *LoadBalance) GetPath() *string {
	return o.Path
}

func (o *LoadBalance) GetMethod() *string {
	return o.Method
}

func (o *LoadBalance) HasMerged(servicePolicy *SvcPolicy) bool {
	return servicePolicy != nil && servicePolicy.LoadBalancePolicy != nil
}

func (o *LoadBalance) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy != nil {
		servicePolicy.LoadBalancePolicy = o
		return servicePolicy
	} else {
		return &SvcPolicy{
			LoadBalancePolicy: o,
		}
	}
}

type LoadBalances struct {
	Version int64          `json:"version"`
	Data    []*LoadBalance `json:"data"`
}

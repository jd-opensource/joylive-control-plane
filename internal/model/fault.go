package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type Fault struct {
	ID                string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                          // Unique ID
	Name              string          `json:"name" gorm:"size:255;uniqueIndex:idx_name;comment:Display name of fault rule;"`      // Display name of limit rule
	SpaceCode         string          `json:"spaceCode" gorm:"size:255;uniqueIndex:idx_name;comment:SpaceCode;"`                  // SpaceCode
	SourceApplicationId string          `json:"sourceApplicationId" gorm:"size:20;uniqueIndex:idx_name;comment:SourceApplicationId;"`       // SourceApplicationId
	SourceApplication   Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`                 // SourceApplication
	TargetServiceId   string          `json:"targetServiceId" gorm:"size:20;uniqueIndex:idx_name;comment:TargetServiceId;"`       // TargetServiceId
	Group             *string         `json:"group" gorm:"size:255;comment:Group;"`                                               // Group
	Path              *string         `json:"path" gorm:"size:255;comment:Path;"`                                                 // Path
	Method            *string         `json:"method" gorm:"size:255;comment:Method;"`                                             // Method
	RelationType      string          `json:"relationType" gorm:"size:20;comment:RelationType;"`                                  // RelationType
	Conditions        *string         `json:"conditions" gorm:"size:65535;comment:Conditions;"`                                   // Conditions
	Type              string          `json:"type" gorm:"size:20;comment:Type of fault injection policy;"`                        // Type of fault injection policy
	Scope             string          `json:"scope" gorm:"size:20;comment:Scope of fault injection policy, inbound or outbound;"` // Scope of fault injection policy, inbound or outbound
	ErrorCode         int             `json:"errorCode" gorm:"comment:ErrorCode;"`                                                // ErrorCode
	ErrorMsg          string          `json:"errorMsg" gorm:"size:1024;comment:ErrorMsg;"`                                        // ErrorMsg
	DelayTimeMs       int32           `json:"delayTimeMs" gorm:"comment:DelayTimeMs;"`                                            // DelayTimeMs
	Percent           int             `json:"percent" gorm:"comment:Percent;"`                                                    // Percent
	Version           int64           `json:"version" gorm:"comment:Version;"`                                                    // Version
	Enabled           int             `json:"enabled" gorm:"comment:Enabled;"`                                                    // Enabled
	Description       *string         `json:"description" gorm:"size:255;comment:Description;"`                                   // Description
	CreatedAt         time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                          // Create timestamp
	UpdatedAt         time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                // Update timestamp
	DeletedAt         *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`          // Delete timestamp
}

func (f *Fault) TableName() string {
	return "policy_fault"
}

type Faults struct {
	Version int64        `json:"version"`
	Data    []*FaultForm `json:"data"`
}

func (f *Fault) ConvertTo() *FaultForm {
	form := &FaultForm{
		ID:                f.ID,
		Name:              f.Name,
		SpaceCode:         f.SpaceCode,
		SourceApplicationId: f.SourceApplicationId,
		SourceApplication:   f.SourceApplication,
		TargetServiceId:   f.TargetServiceId,
		Group:             f.Group,
		Path:              f.Path,
		Method:            f.Method,
		RelationType:      f.RelationType,
		Type:              f.Type,
		Scope:             f.Scope,
		ErrorCode:         f.ErrorCode,
		ErrorMsg:          f.ErrorMsg,
		DelayTimeMs:       f.DelayTimeMs,
		Percent:           f.Percent,
		Version:           f.Version,
		Enabled:           f.Enabled,
		Description:       f.Description,
		CreatedAt:         f.CreatedAt,
		UpdatedAt:         f.UpdatedAt,
		DeletedAt:         f.DeletedAt,
	}
	conditions := make([]TagCondition, 0)
	if !utils.IsNilOrEmpty(f.Conditions) {
		json.UnMarshalToObject(*f.Conditions, &conditions)
	}
	form.Conditions = &conditions
	return form
}

// FaultForm Defining the data structure for creating a `Fault` struct.
type FaultForm struct {
	ID                string          `json:"-"`                      // Unique ID
	Name              string          `json:"name"`                   // Display name of limit rule
	SpaceCode         string          `json:"-"`                      // SpaceCode
	SourceApplicationId string          `json:"-"`                      // SourceApplicationId
	SourceApplication   Application     `json:"-"`                      // SourceApplication
	TargetServiceId   string          `json:"-"`                      // TargetServiceId
	Group             *string         `json:"-"`                      // Group
	Path              *string         `json:"-"`                      // Path
	Method            *string         `json:"-"`                      // Method
	RelationType      string          `json:"relationType"`           // RelationType
	Conditions        *[]TagCondition `json:"conditions"`             // Conditions
	Type              string          `json:"type"`                   // Type of fault injection policy
	Scope             string          `json:"scope"`                  // Scope of fault injection policy, inbound or outbound
	ErrorCode         int             `json:"errorCode,omitempty"`    // ErrorCode
	ErrorMsg          string          `json:"errorMsg,omitempty"`     // ErrorMsg
	DelayTimeMs       int32           `json:"delayTimeMs,omitempty"`  // DelayTimeMs
	Percent           int             `json:"percent,omitempty"`      // Percent
	Version           int64           `json:"version"`                // Version
	Enabled           int             `json:"-"`                      // Enabled
	Description       *string         `json:"-"`                      // Description
	CreatedAt         time.Time       `json:"-"`                      // Create timestamp
	UpdatedAt         time.Time       `json:"-"`                      // Update timestamp
	DeletedAt         *gorm.DeletedAt `json:"-" swaggerignore:"true"` // Delete timestamp
}

func (a FaultForm) GetGroup() *string {
	return a.Group
}

func (a FaultForm) GetPath() *string {
	return a.Path
}

func (a FaultForm) GetMethod() *string {
	return a.Method
}

func (a FaultForm) HasMerged(servicePolicy *SvcPolicy) bool {
	if servicePolicy == nil || servicePolicy.FaultInjectionPolicies == nil {
		return false
	}
	for _, form := range *servicePolicy.FaultInjectionPolicies {
		if a.Name == form.Name {
			return true
		}
	}
	return false
}

func (a FaultForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy == nil {
		servicePolicy = &SvcPolicy{}
	}
	if servicePolicy.FaultInjectionPolicies == nil {
		servicePolicy.FaultInjectionPolicies = &[]FaultForm{a}
	} else {
		*servicePolicy.FaultInjectionPolicies = append(*servicePolicy.FaultInjectionPolicies, a)
	}
	return servicePolicy
}

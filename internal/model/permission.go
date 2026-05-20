package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

// Permission policy management
type Permission struct {
	ID                string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                    // Unique ID
	Name              string          `json:"name" gorm:"size:100;uniqueIndex:idx_name;comment:Display name of policy;"`    // Display name of policy
	SpaceCode         string          `json:"spaceCode" gorm:"column:space_code;size:255;comment:SpaceCode;"`               // SpaceCode
	SourceApplication string          `json:"sourceApplication" gorm:"size:20;comment:SourceApplication;"`                  // SourceApplication
	TargetServiceId   string          `json:"targetServiceId" gorm:"size:20;uniqueIndex:idx_name;comment:TargetServiceId;"` // TargetServiceId
	Group             *string         `json:"group" gorm:"size:255;comment:Group;"`                                         // Group
	Path              *string         `json:"path" gorm:"size:255;comment:Path;"`                                           // Path
	Method            *string         `json:"method" gorm:"size:255;comment:Method;"`                                       // Method
	RelationType      string          `json:"relationType" gorm:"size:20;comment:RelationType;"`                            // RelationType
	Conditions        *string         `json:"conditions" gorm:"size:65535;comment:Conditions;"`                             // Conditions
	Type              string          `json:"type" gorm:"size:20;comment:Type of Permission policy;"`                       // Type of auth policy
	Version           int64           `json:"version" gorm:"comment:Version;"`                                              // Version
	Enabled           int             `json:"enabled" gorm:"comment:Enabled;"`                                              // Enabled
	Description       *string         `json:"description" gorm:"size:255;comment:Description;"`                             // Description
	CreatedAt         time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                    // Create timestamp
	UpdatedAt         time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`          // Update timestamp
	Deleted           string          `json:"deleted,omitempty" gorm:"size:20;"`                                            // Delete flag
	DeletedAt         *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`    // Delete timestamp
}

func (a *Permission) TableName() string {
	return "policy_permission"
}

type Permissions struct {
	Version int64             `json:"version"`
	Data    []*PermissionForm `json:"data"`
}

func (a *Permission) ConvertTo(form *PermissionForm) error {
	form.Name = a.Name
	form.SourceApplication = a.SourceApplication
	form.TargetServiceId = a.TargetServiceId
	form.Group = a.Group
	form.Path = a.Path
	form.Method = a.Method
	form.RelationType = a.RelationType
	if !utils.IsNilOrEmpty(a.Conditions) {
		conditions := make([]TagCondition, 0)
		json.UnMarshalToObject(*a.Conditions, &conditions)
		form.Conditions = &conditions
	}
	form.Type = a.Type
	form.Version = a.Version
	form.Enabled = a.Enabled
	form.Description = a.Description
	return nil
}

// PermissionForm Defining the data structure for creating a `Permission` struct.
type PermissionForm struct {
	Name              string          `json:"name"`         // Display name of policy
	SpaceCode         string          `json:"-"`            // SpaceCode
	SourceApplication string          `json:"-"`            // SourceApplication
	TargetServiceId   string          `json:"-"`            // TargetServiceId
	Group             *string         `json:"-"`            // Group
	Path              *string         `json:"-"`            // Path
	Method            *string         `json:"-"`            // Method
	RelationType      string          `json:"relationType"` // RelationType
	Conditions        *[]TagCondition `json:"conditions"`   // Conditions
	Type              string          `json:"type"`         // Type of Permission policy
	Version           int64           `json:"version"`      // Version
	Enabled           int             `json:"-"`            // Enabled
	Description       *string         `json:"-"`            // Description
}

func (a PermissionForm) GetGroup() *string {
	return a.Group
}

func (a PermissionForm) GetPath() *string {
	return a.Path
}

func (a PermissionForm) GetMethod() *string {
	return a.Method
}

func (a PermissionForm) HasMerged(servicePolicy *SvcPolicy) bool {
	if servicePolicy == nil || servicePolicy.PermissionPolicies == nil {
		return false
	}
	for _, form := range *servicePolicy.PermissionPolicies {
		if a.Name == form.Name {
			return true
		}
	}
	return false
}

func (a PermissionForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy == nil {
		servicePolicy = &SvcPolicy{}
	}
	if servicePolicy.PermissionPolicies == nil {
		servicePolicy.PermissionPolicies = &[]PermissionForm{a}
	} else {
		*servicePolicy.PermissionPolicies = append(*servicePolicy.PermissionPolicies, a)
	}
	return servicePolicy
}

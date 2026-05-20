package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type Invocation struct {
	ID                  string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                          // Unique ID
	Name                string          `json:"name" gorm:"size:255;uniqueIndex:idx_name;comment:Display name of invocation rule;"` // Display name of invocation rule
	SpaceCode           string          `json:"spaceCode" gorm:"size:255;uniqueIndex:idx_name;comment:SpaceCode;"`                  // SpaceCode
	SourceApplicationId string          `json:"sourceApplicationId" gorm:"size:20;comment:SourceApplicationId;"`                    // SourceApplicationId
	SourceApplication   Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`             // SourceApplication
	TargetServiceId     string          `json:"targetServiceId" gorm:"size:20;comment:TargetServiceId;"`                            // TargetServiceId
	Group               *string         `json:"group" gorm:"size:255;comment:Group;"`                                               // Group
	Path                *string         `json:"path" gorm:"size:255;comment:Path;"`                                                 // Path
	Method              *string         `json:"method" gorm:"size:255;comment:Method;"`                                             // Method
	Type                string          `json:"type" gorm:"size:20;comment:Type of policy;"`                                        // Type of policy
	RetryPolicy         *string         `json:"retryPolicy" gorm:"size:65535;comment:RetryPolicy;"`                                 // RetryPolicy
	Version             int64           `json:"version" gorm:"comment:Version;"`                                                    // Version
	Enabled             int             `json:"enabled" gorm:"comment:Enabled;"`                                                    // Enabled
	Description         *string         `json:"description" gorm:"size:255;comment:Description;"`                                   // Description
	CreatedAt           time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                          // Create timestamp
	UpdatedAt           time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                // Update timestamp
	Deleted             string          `json:"deleted,omitempty" gorm:"size:20;"`                                                  // Delete flag
	DeletedAt           *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`          // Delete timestamp
}

func (m *Invocation) TableName() string {
	return "policy_invocation"
}

func (m *Invocation) ConvertToForm() *InvocationForm {
	return &InvocationForm{
		Name:                m.Name,
		SpaceCode:           m.SpaceCode,
		SourceApplicationId: m.SourceApplicationId,
		SourceApplication:   m.SourceApplication,
		TargetServiceId:     m.TargetServiceId,
		Group:               m.Group,
		Path:                m.Path,
		Method:              m.Method,
		Type:                m.Type,
		RetryPolicy: func() *RetryPolicy {
			if utils.IsNilOrEmpty(m.RetryPolicy) {
				return nil
			} else {
				rp := &RetryPolicy{}
				json.UnMarshalToObject(*m.RetryPolicy, rp)
				return rp
			}
		}(),
		Version:     m.Version,
		Enabled:     m.Enabled,
		Description: m.Description,
	}
}

type InvocationForm struct {
	Name                string       `json:"-" binding:"required,max=255"`   // Display name of invocation rule
	SpaceCode           string       `json:"-" binding:"required,max=255"`   // SpaceCode
	SourceApplicationId string       `json:"-"`                              // SourceApplicationId
	SourceApplication   Application  `json:"-"`                              // SourceApplication
	TargetServiceId     string       `json:"-"`                              // TargetServiceId
	Group               *string      `json:"-"`                              // Group
	Path                *string      `json:"-"`                              // Path
	Method              *string      `json:"-"`                              // Method
	Type                string       `json:"type" binding:"required,max=20"` // Type of policy
	RetryPolicy         *RetryPolicy `json:"retryPolicy,omitempty"`          // RetryPolicy
	Version             int64        `json:"version"`                        // Version
	Enabled             int          `json:"-"`                              // Enabled
	Description         *string      `json:"-"`                              // Description
}

type RetryPolicy struct {
	Retry          int                `json:"retry"`          // Retry count
	Interval       int                `json:"interval"`       // Retry interval
	Timeout        int                `json:"timeout"`        // Total timeout
	ErrorCodes     []string           `json:"errorCodes"`     // Error codes
	CodePolicy     *ErrorParserPolicy `json:"codePolicy"`     // Code policy
	ErrorMessages  []string           `json:"errorMessages"`  // Error messages
	MessagePolicy  *ErrorParserPolicy `json:"messagePolicy"`  // Message policy
	Exceptions     []string           `json:"exceptions"`     // Exceptions
	Methods        []string           `json:"methods"`        // Methods to retry
	MethodPrefixes []string           `json:"methodPrefixes"` // Method prefixes to retry
	Version        int64              `json:"version"`        // Version
}

func (o InvocationForm) GetGroup() *string {
	return o.Group
}

func (o InvocationForm) GetPath() *string {
	return o.Path
}

func (o InvocationForm) GetMethod() *string {
	return o.Method
}

func (o InvocationForm) HasMerged(servicePolicy *SvcPolicy) bool {
	return servicePolicy != nil && servicePolicy.ClusterPolicy != nil
}

func (o InvocationForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy != nil {
		servicePolicy.ClusterPolicy = &o
		return servicePolicy
	} else {
		return &SvcPolicy{
			ClusterPolicy: &o,
		}
	}
}

type Invocations struct {
	Version int64             `json:"version"`
	Data    []*InvocationForm `json:"data"`
}

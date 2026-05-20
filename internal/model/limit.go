package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type Limit struct {
	ID                string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                     // Unique ID
	Name              string          `json:"name" gorm:"size:100;uniqueIndex:idx_name;comment:Display name of limit rule;"` // Display name of limit rule
	SpaceCode         string          `json:"spaceCode" gorm:"column:space_code;size:255;comment:SpaceCode;"`                // SpaceCode
	SourceApplicationId string          `json:"sourceApplicationId" gorm:"size:20;uniqueIndex:idx_name;comment:SourceApplicationId;"`       // SourceApplicationId
	SourceApplication   Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`                 // SourceApplication
	TargetServiceId   string          `json:"-" gorm:"size:20;uniqueIndex:idx_name;comment:TargetServiceId;"`                // TargetServiceId
	Group             *string         `json:"-" gorm:"size:255;comment:Group;"`                                              // Group
	Path              *string         `json:"-" gorm:"size:255;comment:Path;"`                                               // Path
	Method            *string         `json:"-" gorm:"size:255;comment:Method;"`                                             // Method
	RelationType      string          `json:"relationType" gorm:"size:20;comment:RelationType;"`                             // RelationType
	Conditions        *string         `json:"conditions" gorm:"size:65535;comment:Conditions;"`                              // Conditions
	Type              string          `json:"type" gorm:"size:20;comment:Type of limit policy;"`                             // Type of limit policy
	RealizeType       string          `json:"realizeType" gorm:"size:20;comment:RealizeType;"`                               // RealizeType
	SlidingWindows    *string         `json:"slidingWindows" gorm:"size:65535;comment:SlidingWindows;"`                      // SlidingWindows
	MaxConcurrency    *int64          `json:"maxConcurrency" gorm:"comment:MaxConcurrency;"`                                 // MaxConcurrency
	MaxWaitMs         *int64          `json:"maxWaitMs" gorm:"comment:MaxWaitMs;"`                                           // MaxWaitMs
	CpuUsage          *int            `json:"cpuUsage" gorm:"comment:CpuUsage;"`                                             // CpuUsage
	LoadUsage         *int            `json:"loadUsage" gorm:"comment:LoadUsage;"`                                           // LoadUsage
	ActionParameters  *string         `json:"actionParameters" gorm:"size:65535;comment:ActionParameters;"`                  // ActionParameters
	Version           int64           `json:"version" gorm:"comment:Version;"`                                               // Version
	Enabled           int             `json:"enabled" gorm:"comment:Enabled;"`                                               // Enabled
	Description       *string         `json:"description,omitempty" gorm:"size:255;comment:Details about limit rule;"`       // Details about space
	CreatedAt         time.Time       `json:"-" gorm:"autoCreateTime;comment:Create timestamp;"`                             // Create timestamp
	UpdatedAt         time.Time       `json:"-" gorm:"autoUpdateTime;comment:Update timestamp;"`                             // Update timestamp
	DeletedAt         *gorm.DeletedAt `json:"-" gorm:"comment:Delete timestamp;"`                                            // Delete timestamp
}

func (m *Limit) TableName() string {
	return "policy_limit"
}

type Limits struct {
	Version int64        `json:"version"`
	Data    []*LimitForm `json:"data"`
}

// ConvertTo Convert `Limit` to `LimitForm` object.
func (m *Limit) ConvertTo(limit *LimitForm) error {
	limit.Name = m.Name
	limit.SourceApplicationId = m.SourceApplicationId
	limit.SourceApplication = m.SourceApplication
	limit.TargetServiceId = m.TargetServiceId
	limit.Group = m.Group
	limit.Path = m.Path
	limit.Method = m.Method
	limit.RelationType = m.RelationType
	if !utils.IsNilOrEmpty(m.Conditions) {
		conditions := make([]TagCondition, 0)
		json.UnMarshalToObject(*m.Conditions, &conditions)
		limit.Conditions = &conditions
	}
	limit.Type = m.Type
	limit.RealizeType = m.RealizeType
	if !utils.IsNilOrEmpty(m.SlidingWindows) {
		sw := make([]SlidingWindow, 0)
		json.UnMarshalToObject(*m.SlidingWindows, &sw)
		limit.SlidingWindows = &sw
	}
	limit.MaxConcurrency = m.MaxConcurrency
	limit.MaxWaitMs = m.MaxWaitMs
	limit.CpuUsage = m.CpuUsage
	limit.LoadUsage = m.LoadUsage
	if !utils.IsNilOrEmpty(m.ActionParameters) {
		actionParameters := make(map[string]string)
		json.UnMarshalToObject(*m.ActionParameters, &actionParameters)
		limit.ActionParameters = actionParameters
	}
	limit.Version = m.Version
	limit.Enabled = m.Enabled
	limit.Description = m.Description
	return nil
}

// SlidingWindow Defining the SlidingWindow of `LimitForm` struct.
type SlidingWindow struct {
	Threshold      int   `json:"threshold"`
	TimeWindowInMs int64 `json:"timeWindowInMs"`
}

// LimitForm Defining the data structure for creating a `Limit` struct.
type LimitForm struct {
	ID                string            `json:"-"`                          // ID
	Name              string            `json:"name"`                       // Display name of limit rule
	SpaceCode         string            `json:"-"`                          // SpaceCode
	SourceApplicationId string             `json:"-"`                          // SourceApplicationId
	SourceApplication   Application        `json:"-"`                          // SourceApplication
	TargetServiceId   string            `json:"-" `                         // TargetServiceId
	Group             *string           `json:"-"`                          // Group
	Path              *string           `json:"-"`                          // Path
	Method            *string           `json:"-"`                          // Method
	RelationType      string            `json:"relationType"`               // RelationType
	Conditions        *[]TagCondition   `json:"conditions"`                 // Conditions
	Type              string            `json:"type" `                      // Type of limit policy
	RealizeType       string            `json:"realizeType"`                // RealizeType
	SlidingWindows    *[]SlidingWindow  `json:"slidingWindows,omitempty"`   // SlidingWindows
	MaxConcurrency    *int64            `json:"maxConcurrency,omitempty"`   // MaxConcurrency
	MaxWaitMs         *int64            `json:"maxWaitMs,omitempty"`        // MaxWaitMs
	CpuUsage          *int              `json:"cpuUsage,omitempty"`         // CpuUsage
	LoadUsage         *int              `json:"loadUsage,omitempty"`        // LoadUsage
	ActionParameters  map[string]string `json:"actionParameters,omitempty"` // ActionParameters
	Version           int64             `json:"version"`                    // Version
	Enabled           int               `json:"-"`                          // Enabled
	Description       *string           `json:"-"`                          // Details about limit rule
}

func (o LimitForm) GetGroup() *string {
	return o.Group
}

func (o LimitForm) GetPath() *string {
	return o.Path
}

func (o LimitForm) GetMethod() *string {
	return o.Method
}

func (o LimitForm) HasMerged(servicePolicy *SvcPolicy) bool {
	if servicePolicy == nil {
		return false
	}
	if o.Type == "Rate" && servicePolicy.RateLimitPolicies != nil {
		for _, form := range *servicePolicy.RateLimitPolicies {
			if o.Name == form.Name {
				return true
			}
		}
	} else if o.Type == "Concurrency" && servicePolicy.ConcurrencyLimitPolicies != nil {
		for _, form := range *servicePolicy.ConcurrencyLimitPolicies {
			if o.Name == form.Name {
				return true
			}
		}
	} else if o.Type == "Load" && servicePolicy.LoadLimitPolicies != nil {
		for _, form := range *servicePolicy.LoadLimitPolicies {
			if o.Name == form.Name {
				return true
			}
		}
	}
	return false
}

func (o LimitForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy == nil {
		servicePolicy = &SvcPolicy{}
	}
	switch o.Type {
	case "Rate":
		if servicePolicy.RateLimitPolicies == nil {
			servicePolicy.RateLimitPolicies = &[]LimitForm{o}
		} else {
			*servicePolicy.RateLimitPolicies = append(*servicePolicy.RateLimitPolicies, o)
		}
	case "Concurrency":
		if servicePolicy.ConcurrencyLimitPolicies == nil {
			servicePolicy.ConcurrencyLimitPolicies = &[]LimitForm{o}
		} else {
			*servicePolicy.ConcurrencyLimitPolicies = append(*servicePolicy.ConcurrencyLimitPolicies, o)
		}
	case "Load":
		if servicePolicy.LoadLimitPolicies == nil {
			servicePolicy.LoadLimitPolicies = &[]LimitForm{o}
		} else {
			*servicePolicy.LoadLimitPolicies = append(*servicePolicy.LoadLimitPolicies, o)
		}
	}
	return servicePolicy
}

package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type CircuitBreak struct {
	ID                          string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                           // Unique ID
	Name                        string          `json:"name" gorm:"size:100;uniqueIndex:idx_name;comment:Display name of policy;"`           // Display name of policy
	SpaceCode                   string          `json:"spaceCode" gorm:"column:space_code;size:255;uniqueIndex:idx_name;comment:SpaceCode;"` // SpaceCode
	SourceApplicationId         string          `json:"sourceApplicationId" gorm:"size:20;comment:SourceApplicationId;"`                     // SourceApplicationId
	SourceApplication           Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`              // SourceApplication
	TargetServiceId             string          `json:"targetServiceId" gorm:"size:20;uniqueIndex:idx_name;comment:TargetServiceId;"`        // TargetServiceId
	Group                       *string         `json:"group" gorm:"size:255;comment:Group;"`                                                // Group
	Path                        *string         `json:"path" gorm:"size:255;comment:Path;"`                                                  // Path
	Method                      *string         `json:"method" gorm:"size:255;comment:Method;"`                                              // Method
	Level                       string          `json:"level" gorm:"size:20;comment:Level;"`                                                 // Level
	SlidingWindowType           string          `json:"slidingWindowType" gorm:"size:20;comment:SlidingWindowType;"`                         // SlidingWindowType
	SlidingWindowSize           int             `json:"slidingWindowSize" gorm:"comment:SlidingWindowSize;"`                                 // SlidingWindowSize
	MinCallsThreshold           int             `json:"minCallsThreshold" gorm:"comment:MinCallsThreshold;"`                                 // MinCallsThreshold
	OutlierMaxPercent           int             `json:"outlierMaxPercent" gorm:"comment:OutlierMaxPercent;"`                                 // OutlierMaxPercent
	CodePolicy                  *string         `json:"codePolicy" gorm:"comment:CodePolicy;"`                                               // CodePolicy 返回码策略
	ErrorCodes                  *string         `json:"errorCodes" gorm:"size:65535;comment:ErrorCodes;"`                                    // ErrorCodes
	MessagePolicy               *string         `json:"messagePolicy" gorm:"size:65535;comment:MessagePolicy;"`                              // MessagePolicy 错误消息策略
	ErrorMessages               *string         `json:"errorMessages" gorm:"size:65535;comment:ErrorMessages;"`                              // ErrorMessages 错误消息
	Exceptions                  *string         `json:"exceptions" gorm:"size:65535;comment:Exceptions;"`                                    // Exceptions
	FailureRateThreshold        int             `json:"failureRateThreshold" gorm:"comment:FailureRateThreshold;"`                           // FailureRateThreshold
	SlowCallRateThreshold       int             `json:"slowCallRateThreshold" gorm:"comment:SlowCallRateThreshold;"`                         // SlowCallRateThreshold
	SlowCallDurationThreshold   int             `json:"slowCallDurationThreshold" gorm:"comment:SlowCallDurationThreshold;"`                 // SlowCallDurationThreshold
	WaitDurationInOpenState     int             `json:"waitDurationInOpenState" gorm:"comment:WaitDurationInOpenState;"`                     // WaitDurationInOpenState
	AllowedCallsInHalfOpenState int             `json:"allowedCallsInHalfOpenState" gorm:"comment:AllowedCallsInHalfOpenState;"`             // AllowedCallsInHalfOpenState
	ForceOpen                   int             `json:"forceOpen" gorm:"comment:ForceOpen;"`                                                 // ForceOpen
	RecoveryEnabled             int             `json:"recoveryEnabled" gorm:"comment:RecoveryEnabled;"`                                     // RecoveryEnabled 渐进恢复开关 0关，1开
	RecoveryDuration            int             `json:"recoveryDuration" gorm:"comment:RecoveryDuration;"`                                   // RecoveryDuration 渐进恢复时长
	RecoveryPhase               int             `json:"recoveryPhase" gorm:"comment:RecoveryPhase;"`                                         // RecoveryPhase 渐进恢复步数
	DegradeConfig               *string         `json:"degradeConfig" gorm:"size:65535;comment:DegradeConfig;"`                              // DegradeConfig
	RealizeType                 string          `json:"realizeType" gorm:"size:20;comment:RealizeType;"`                                     // RealizeType
	Version                     int64           `json:"version" gorm:"comment:Version;"`                                                     // Version
	Enabled                     int             `json:"enabled" gorm:"comment:Enabled;"`                                                     // Enabled
	Description                 *string         `json:"description" gorm:"size:255;comment:Description;"`                                    // Description
	CreatedAt                   time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                           // Create timestamp
	UpdatedAt                   time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`                 // Update timestamp
	Deleted                     string          `json:"deleted,omitempty" gorm:"size:20;"`                                                   // Delete flag
	DeletedAt                   *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`           // Delete timestamp
}

func (m *CircuitBreak) TableName() string {
	return "policy_circuit_break"
}

func (m *CircuitBreak) ConvertTo(form *CircuitBreakForm) error {
	form.Name = m.Name
	form.SourceApplicationId = m.SourceApplicationId
	form.SourceApplication = m.SourceApplication
	form.TargetServiceId = m.TargetServiceId
	form.Group = m.Group
	form.Path = m.Path
	form.Method = m.Method
	form.Level = m.Level
	form.SlidingWindowType = m.SlidingWindowType
	form.SlidingWindowSize = m.SlidingWindowSize
	form.MinCallsThreshold = m.MinCallsThreshold
	form.OutlierMaxPercent = m.OutlierMaxPercent
	if !utils.IsNilOrEmpty(m.CodePolicy) {
		cp := &ErrorParserPolicy{}
		json.UnMarshalToObject(*m.CodePolicy, cp)
		form.CodePolicy = cp
	}
	if !utils.IsNilOrEmpty(m.ErrorCodes) {
		errCodes := make([]string, 0)
		json.UnMarshalToObject(*m.ErrorCodes, &errCodes)
		form.ErrorCodes = errCodes
	}
	if !utils.IsNilOrEmpty(m.MessagePolicy) {
		mp := &ErrorParserPolicy{}
		json.UnMarshalToObject(*m.MessagePolicy, mp)
		form.MessagePolicy = mp
	}
	if !utils.IsNilOrEmpty(m.ErrorMessages) {
		errMessages := make([]string, 0)
		json.UnMarshalToObject(*m.ErrorMessages, &errMessages)
		form.ErrorMessages = errMessages
	}
	if !utils.IsNilOrEmpty(m.Exceptions) {
		exceptions := make([]string, 0)
		json.UnMarshalToObject(*m.Exceptions, &exceptions)
		form.Exceptions = exceptions
	}
	form.FailureRateThreshold = m.FailureRateThreshold
	form.SlowCallRateThreshold = m.SlowCallRateThreshold
	form.SlowCallDurationThreshold = m.SlowCallDurationThreshold
	form.WaitDurationInOpenState = m.WaitDurationInOpenState
	form.AllowedCallsInHalfOpenState = m.AllowedCallsInHalfOpenState
	form.ForceOpen = m.ForceOpen
	form.RecoveryEnabled = m.RecoveryEnabled
	form.RecoveryDuration = m.RecoveryDuration
	form.RecoveryPhase = m.RecoveryPhase
	if !utils.IsNilOrEmpty(m.DegradeConfig) {
		degradeConfig := &DegradeConfig{}
		json.UnMarshalToObject(*m.DegradeConfig, degradeConfig)
		form.DegradeConfig = degradeConfig
	}
	form.RealizeType = m.RealizeType
	form.Version = m.Version
	form.Enabled = m.Enabled
	form.Description = m.Description
	return nil
}

type CircuitBreaks struct {
	Version int64               `json:"version"`
	Data    []*CircuitBreakForm `json:"data"`
}

type DegradeConfig struct {
	ResponseCode int               `json:"responseCode"`
	Attributes   map[string]string `json:"attributes"`
	ResponseBody string            `json:"responseBody"`
}

type ErrorParserPolicy struct {
	Parser     string `json:"parser"`
	Expression string `json:"expression"`
}

type CircuitBreakForm struct {
	Name                        string             `json:"name"`                        // Display name of policy
	SpaceCode                   string             `json:"-"`                           // SpaceCode
	SourceApplicationId         string             `json:"-"`                           // SourceApplicationId
	SourceApplication           Application        `json:"-"`                           // SourceApplication
	TargetServiceId             string             `json:"-"`                           // TargetServiceId
	Group                       *string            `json:"-"`                           // Group
	Path                        *string            `json:"-"`                           // Path
	Method                      *string            `json:"-"`                           // Method
	Level                       string             `json:"level"`                       // Level
	SlidingWindowType           string             `json:"slidingWindowType"`           // SlidingWindowType
	SlidingWindowSize           int                `json:"slidingWindowSize"`           // SlidingWindowSize
	MinCallsThreshold           int                `json:"minCallsThreshold"`           // MinCallsThreshold
	OutlierMaxPercent           int                `json:"outlierMaxPercent"`           // OutlierMaxPercent
	CodePolicy                  *ErrorParserPolicy `json:"codePolicy"`                  // CodePolicy
	ErrorCodes                  []string           `json:"errorCodes,omitempty"`        // ErrorCodes
	MessagePolicy               *ErrorParserPolicy `json:"messagePolicy"`               // MessagePolicy
	ErrorMessages               []string           `json:"errorMessages"`               // ErrorMessages
	Exceptions                  []string           `json:"exceptions,omitempty"`        // Exceptions
	FailureRateThreshold        int                `json:"failureRateThreshold"`        // FailureRateThreshold
	SlowCallRateThreshold       int                `json:"slowCallRateThreshold"`       // SlowCallRateThreshold
	SlowCallDurationThreshold   int                `json:"slowCallDurationThreshold"`   // SlowCallDurationThreshold
	WaitDurationInOpenState     int                `json:"waitDurationInOpenState"`     // WaitDurationInOpenState
	AllowedCallsInHalfOpenState int                `json:"allowedCallsInHalfOpenState"` // AllowedCallsInHalfOpenState
	ForceOpen                   int                `json:"forceOpen"`                   // ForceOpen
	RecoveryEnabled             int                `json:"recoveryEnabled"`             // RecoveryEnabled 渐进恢复开关 0关，1开
	RecoveryDuration            int                `json:"recoveryDuration"`            // RecoveryDuration 渐进恢复时长
	RecoveryPhase               int                `json:"recoveryPhase"`               // RecoveryPhase 渐进恢复步数
	DegradeConfig               *DegradeConfig     `json:"degradeConfig"`               // DegradeConfig
	RealizeType                 string             `json:"realizeType"`                 // RealizeType
	Version                     int64              `json:"version"`                     // Version
	Enabled                     int                `json:"-"`                           // Enabled
	Description                 *string            `json:"-"`                           // Description
}

func (o CircuitBreakForm) GetGroup() *string {
	return o.Group
}

func (o CircuitBreakForm) GetPath() *string {
	return o.Path
}

func (o CircuitBreakForm) GetMethod() *string {
	return o.Method
}

func (o CircuitBreakForm) HasMerged(servicePolicy *SvcPolicy) bool {
	if servicePolicy == nil || servicePolicy.CircuitBreakPolicies == nil {
		return false
	}
	for _, form := range *servicePolicy.CircuitBreakPolicies {
		if o.Name == form.Name {
			return true
		}
	}
	return false
}

func (o CircuitBreakForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy == nil {
		servicePolicy = &SvcPolicy{}
	}
	if servicePolicy.CircuitBreakPolicies == nil {
		servicePolicy.CircuitBreakPolicies = &[]CircuitBreakForm{o}
	} else {
		*servicePolicy.CircuitBreakPolicies = append(*servicePolicy.CircuitBreakPolicies, o)
	}
	return servicePolicy
}

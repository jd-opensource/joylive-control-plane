package model

import (
	"strings"
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

const (
	BaseLaneCode       string = "base"
	DefaultLaneSpaceId string = "default"
)

// LaneSpace management
type LaneSpace struct {
	ID          string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                        // Unique ID
	CreatedAt   time.Time       `json:"-" gorm:"autoCreateTime;comment:Create timestamp;"`                                // Create timestamp
	UpdatedAt   time.Time       `json:"-" gorm:"autoUpdateTime;comment:Update timestamp;"`                                // Update timestamp
	Deleted     *string         `json:"-" gorm:"size:20;comment:Deleted;"`                                                // Deleted
	DeletedAt   *gorm.DeletedAt `json:"-" gorm:"comment:Delete timestamp;" swaggerignore:"true"`                          // Delete timestamp
	Tenant      *string         `json:"tenant,omitempty" gorm:"size:255;comment:Tenant;"`                                 // Tenant
	Name        string          `json:"name,omitempty" gorm:"size:255;index:idx_name;comment:Display name of laneSpace;"` // Display name of laneSpace
	Version     int64           `json:"version,omitempty" gorm:"comment:Version;"`                                        // Version
	Description *string         `json:"-" gorm:"size:255;comment:Details about laneSpace;"`                               // Details about laneSpace
}

func (a LaneSpace) TableName() string {
	return "lane_space"
}

// FillToBaseInfo Convert `Lane` to `LaneSpaceBaseInfo` object.
func (a LaneSpace) FillToBaseInfo(laneSpace *LaneSpaceBaseInfo) error {
	laneSpace.ID = a.ID
	laneSpace.Tenant = a.Tenant
	laneSpace.Name = a.Name
	laneSpace.Version = a.Version
	// 默认泳道空间的处理逻辑
	if a.ID == DefaultLaneSpaceId {
		laneSpace.DefaultSpace = true
	}
	return nil
}

// FillToData Convert `Lane` to `LaneData` object.
func (a LaneSpace) FillToData(laneSpace *LaneSpaceDetail) error {
	laneSpace.ID = a.ID
	laneSpace.CreatedAt = a.CreatedAt
	laneSpace.UpdatedAt = a.UpdatedAt
	laneSpace.Deleted = a.Deleted
	laneSpace.DeletedAt = a.DeletedAt
	laneSpace.Tenant = a.Tenant
	laneSpace.Name = a.Name
	laneSpace.Description = a.Description
	laneSpace.Version = a.Version
	// 默认泳道空间的处理逻辑
	if a.ID == DefaultLaneSpaceId {
		laneSpace.DefaultSpace = true
	}
	return nil
}

type LaneSpaceBaseInfo struct {
	ID           string  `json:"id"`                // Unique ID
	Tenant       *string `json:"tenant,omitempty"`  // Tenant
	Name         string  `json:"name,omitempty"`    // Display name of laneSpace
	Version      int64   `json:"version,omitempty"` // Version
	DefaultSpace bool    `json:"defaultSpace"`      // DefaultSpace
}

type LaneSpaceBaseInfos []*LaneSpaceBaseInfo

type LaneSpaceDetail struct {
	ID           string          `json:"id"`                // Unique ID
	CreatedAt    time.Time       `json:"-"`                 // Create timestamp
	UpdatedAt    time.Time       `json:"-"`                 // Update timestamp
	Deleted      *string         `json:"-"`                 // Deleted
	DeletedAt    *gorm.DeletedAt `json:"-"`                 // Delete timestamp
	Tenant       *string         `json:"tenant,omitempty"`  // Tenant
	Name         string          `json:"name,omitempty"`    // Display name of laneSpace
	Description  *string         `json:"-"`                 // Details about laneSpace
	Lanes        []*LaneData     `json:"lanes"`             // lanes of laneSpace
	Rules        []*LaneRuleData `json:"rules"`             // all lane rules of laneSpace
	Version      int64           `json:"version,omitempty"` // Version
	DefaultSpace bool            `json:"defaultSpace"`      // DefaultSpace
}

type LaneSpaceDetails []*LaneSpaceDetail

// Lane management
type Lane struct {
	ID               string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                            // Unique ID
	CreatedAt        time.Time       `json:"-" gorm:"autoCreateTime;comment:Create timestamp;"`                                    // Create timestamp
	UpdatedAt        time.Time       `json:"-" gorm:"autoUpdateTime;comment:Update timestamp;"`                                    // Update timestamp
	Deleted          *string         `json:"-" gorm:"size:20;comment:Deleted;"`                                                    // Deleted
	DeletedAt        *gorm.DeletedAt `json:"-" gorm:"comment:Delete timestamp;" swaggerignore:"true"`                              // Delete timestamp
	Tenant           *string         `json:"tenant,omitempty" gorm:"size:255;comment:Tenant;"`                                     // Tenant
	LaneSpaceId      string          `json:"laneSpaceId,omitempty" gorm:"size:255;index:idx_lane_space_id;comment:Lane Space ID;"` // Lane Space ID
	Name             string          `json:"name,omitempty" gorm:"size:255;index:idx_name;comment:Display name of lane;"`          // Display name of lane
	Code             string          `json:"code,omitempty" gorm:"size:255;index:idx_code;comment:code of lane;"`                  // Code of lane
	Services         *string         `json:"services,omitempty" gorm:"size:1024;comment:services of lane;"`                        // Services of lane
	SpaceCode        *string         `json:"spaceCode,omitempty" gorm:"size:255;comment:Space code of lane;"`                      // Space code of lane
	ServiceGroups    *string         `json:"serviceGroups,omitempty" gorm:"comment:service groups of lane;"`                       // Service groups of lane
	Enabled          *int            `json:"-" gorm:"size:255;comment:Enabled;"`                                                   // Enabled
	Description      *string         `json:"-" gorm:"size:255;comment:Details about lane;"`                                        // Details about lane
	FallbackType     string          `json:"fallbackType,omitempty" gorm:"size:255;comment:Fallback type;"`                        // Fallback type
	FallbackLaneCode *string         `json:"fallbackLaneCode,omitempty" gorm:"size:255;comment:Fallback lane code;"`               // Fallback lane code
	Decorator        string          `json:"decorator,omitempty" gorm:"size:64;comment:Domain decorator field;default:''"`         // Domain decorator field
	Rules            *[]LaneRule     `json:"rules,omitempty" gorm:"foreignKey:LaneId;references:ID"`                               // rules of lane
}

func (a Lane) TableName() string {
	return "lane"
}

// FillToData Convert `Lane` to `LaneData` object.
func (a Lane) FillToData(lane *LaneData) error {
	lane.ID = a.ID
	lane.Tenant = a.Tenant
	lane.LaneSpaceId = a.LaneSpaceId
	lane.Name = a.Name
	lane.Code = a.Code
	lane.FallbackType = a.FallbackType
	lane.Decorator = a.Decorator
	if a.FallbackLaneCode != nil && len(*a.FallbackLaneCode) > 0 {
		lane.FallbackLane = a.FallbackLaneCode
	}
	if a.Services != nil && *a.Services != "" {
		lane.Services = strings.Split(*a.Services, ",")
	}
	if a.SpaceCode != nil && *a.SpaceCode != "" {
		lane.SpaceCode = a.SpaceCode
	}
	return nil
}

// LaneData Defining the data structure Lane detail struct.
type LaneData struct {
	ID            string                 `json:"id,omitempty"`           //ID
	Tenant        *string                `json:"tenant"`                 // Tenant
	LaneSpaceId   string                 `json:"laneSpaceId"`            // Lane Space ID
	Name          string                 `json:"name"`                   // Display name of lane
	Code          string                 `json:"code"`                   // code of lane
	Services      []string               `json:"services"`               // Services of lane
	SpaceCode     *string                `json:"spaceCode"`              // Space code of lane
	DefaultLane   bool                   `json:"defaultLane"`            // DefaultLane
	FallbackType  string                 `json:"fallbackType"`           // Fallback type
	FallbackLane  *string                `json:"fallbackLane,omitempty"` // Fallback lane code
	Decorator     string                 `json:"decorator,omitempty"`    // Domain decorator field
}

// LaneRule management
type LaneRule struct {
	ID               string    `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                     // Unique ID
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime;comment:Create timestamp;"`                             // Create timestamp
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime;comment:Update timestamp;"`                             // Update timestamp
	LaneId           string    `json:"laneId" gorm:"size:255;index:idx_lane_id;comment:Lane ID;"`                     // Lane ID
	Host             string    `json:"host" gorm:"size:255;comment:Entry domain host;"`                               // Entry domain host
	Ratio            int       `json:"ratio" gorm:"default:100;comment:Traffic ratio percentage;"`                    // Traffic ratio percentage
	Enabled          *int      `json:"enabled,omitempty" gorm:"size:255;comment:Enabled;"`                            // Enabled
	ConditionOpModel string    `json:"conditionOpModel,omitempty" gorm:"size:255;comment:Condition Operation Model;"` // Condition Operation Model
	Conditions       *string   `json:"conditions,omitempty" gorm:"size:65535;comment:conditions of LaneRule;"`        // conditions of LaneRule
}

func (a LaneRule) TableName() string {
	return "lane_rule"
}

// FillToData Convert `LaneRule` to `LaneRuleData` object.
func (a LaneRule) FillToData(laneRule *LaneRuleData) error {
	laneRule.ID = a.ID
	laneRule.RelationType = a.ConditionOpModel
	if !utils.IsNilOrEmpty(a.Conditions) {
		conditions := make([]LaneRuleCondition, 0)
		json.UnMarshalToObject(*a.Conditions, &conditions)

		conditionDatas := make([]*LaneRuleConditionData, 0, len(conditions))
		for _, condition := range conditions {
			laneRuleConditionData := new(LaneRuleConditionData)
			err := condition.FillToData(laneRuleConditionData)
			if err != nil {
				return err
			}
			conditionDatas = append(conditionDatas, laneRuleConditionData)
		}
		laneRule.Conditions = conditionDatas
	}

	laneRule.Host = a.Host
	if a.Ratio != 0 {
		laneRule.Ratio = float64(a.Ratio) / 100.0
	} else {
		laneRule.Ratio = 1.0
	}
	laneRule.Enabled = a.Enabled
	return nil
}

// LaneRuleData Defining the data structure LaneRule detail struct.
type LaneRuleData struct {
	ID           string                   `json:"id,omitempty"` // ID
	LaneCode     string                   `json:"laneCode"`     // Lane Code
	RelationType string                   `json:"relationType"` // relationType
	Order        int32                    `json:"order"`
	Conditions   []*LaneRuleConditionData `json:"conditions"`        // conditions of LaneRule
	Host         string                   `json:"host"`              // Entry domain host
	Ratio        float64                  `json:"ratio"`             // Traffic ratio percentage
	Enabled      *int                     `json:"enabled,omitempty"` // Enabled
}

// LaneRuleCondition management
type LaneRuleCondition struct {
	Type   string `json:"type,omitempty" gorm:"size:255;comment:Type;"`             // Type
	OpType string `json:"opType,omitempty" gorm:"size:255;comment:Operation type;"` // Operation type
	Key    string `json:"key,omitempty" gorm:"size:255;comment:key;"`               // key
	Values string `json:"values,omitempty" gorm:"size:1024;comment:Values;"`        // Values
}

func (a LaneRuleCondition) FillToData(laneRuleCondition *LaneRuleConditionData) error {
	laneRuleCondition.Type = a.Type
	laneRuleCondition.OpType = a.OpType
	laneRuleCondition.Key = a.Key
	if a.Values != "" {
		laneRuleCondition.Values = strings.Split(a.Values, ",")
	}
	return nil
}

// LaneRuleConditionData Defining the data structure LaneRuleCondition detail struct.
type LaneRuleConditionData struct {
	Type   string   `json:"type"`   // Type
	OpType string   `json:"opType"` // Operation type
	Key    string   `json:"key"`    // key
	Values []string `json:"values"` // Values
}

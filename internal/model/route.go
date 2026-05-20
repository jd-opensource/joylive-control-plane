package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type Route struct {
	ID                string          `json:"-" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                    // Unique ID
	Name              string          `json:"name" gorm:"size:100;uniqueIndex:idx_name;comment:Display name of route;"`    // Display name of route
	SpaceCode         string          `json:"-" gorm:"column:space_code;size:255;uniqueIndex:idx_name;comment:SpaceCode;"` // SpaceCode
	SourceApplicationId string          `json:"sourceApplicationId" gorm:"size:20;uniqueIndex:idx_name;comment:SourceApplicationId;"`       // SourceApplicationId
	SourceApplication   Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`                 // SourceApplication
	TargetServiceId   string          `json:"-" gorm:"size:20;comment:TargetServiceId;"`                                   // TargetServiceId
	Group             *string         `json:"-" gorm:"size:255;comment:Group;"`                                            // Group
	Path              *string         `json:"-" gorm:"size:255;comment:Path;"`                                             // Path
	Method            *string         `json:"-" gorm:"size:255;comment:Method;"`                                           // Method
	Version           int64           `json:"version" gorm:"comment:Version;"`                                             // Version
	Enabled           int             `json:"-" gorm:"comment:Enabled;"`                                                   // Enabled
	Description       *string         `json:"-" gorm:"size:255;comment:Details about route;"`                              // Details about route
	Details           []RouteDetail   `json:"details" gorm:"foreignKey:RouteId;references:ID"`                             // RouteDetail
	CreatedAt         time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                   // Create timestamp
	UpdatedAt         time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`         // Update timestamp
	Deleted           string          `json:"deleted,omitempty" gorm:"size:20;"`                                           // Delete flag
	DeletedAt         *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`   // Delete timestamp
}

func (m *Route) TableName() string {
	return "route"
}

type Routes struct {
	Version int64        `json:"version"`
	Data    []*RouteForm `json:"data"`
}

// ConvertTo Convert `Route` to `RouteForm` object.
func (m *Route) ConvertTo(route *RouteForm) error {
	route.Name = m.Name
	route.SourceApplicationId = m.SourceApplicationId
	route.SourceApplication = m.SourceApplication
	route.TargetServiceId = m.TargetServiceId
	route.Group = m.Group
	route.Path = m.Path
	route.Method = m.Method
	route.Version = m.Version
	route.Enabled = m.Enabled
	route.Description = m.Description
	route.Details = func() []RouteDetailForm {
		var details []RouteDetailForm
		for _, detail := range m.Details {
			d := RouteDetailForm{}
			err := detail.ConvertTo(&d)
			if err != nil {
				return nil
			}
			details = append(details, d)
		}
		return details
	}()
	return nil
}

// RouteForm Defining the data structure for creating a `Route` struct.
type RouteForm struct {
	Name              string            `json:"name"`      // Display name of route
	SpaceCode         string            `json:"spaceCode"` // SpaceCode
	SourceApplicationId string            `json:"-"`        // SourceApplicationId
	SourceApplication   Application       `json:"-"`        // SourceApplication
	TargetServiceId   string            `json:"-"`         // TargetServiceId
	Group             *string           `json:"-"`         // Group
	Path              *string           `json:"-"`         // Path
	Method            *string           `json:"-"`         // Method
	Version           int64             `json:"version"`   // Version
	Enabled           int               `json:"-"`         // Enabled
	Description       *string           `json:"-"`         // Details about route
	Details           []RouteDetailForm `json:"tagRules"`  // RouteDetail
}

func (o RouteForm) GetGroup() *string {
	return o.Group
}

func (o RouteForm) GetPath() *string {
	return o.Path
}

func (o RouteForm) GetMethod() *string {
	return o.Method
}

func (o RouteForm) HasMerged(servicePolicy *SvcPolicy) bool {
	if servicePolicy == nil || servicePolicy.RoutePolicies == nil {
		return false
	}
	for _, form := range *servicePolicy.RoutePolicies {
		if o.Name == form.Name {
			return true
		}
	}
	return false
}

func (o RouteForm) Merge(servicePolicy *SvcPolicy) *SvcPolicy {
	if servicePolicy == nil {
		servicePolicy = &SvcPolicy{}
	}
	if servicePolicy.RoutePolicies == nil {
		servicePolicy.RoutePolicies = &[]RouteForm{o}
	} else {
		*servicePolicy.RoutePolicies = append(*servicePolicy.RoutePolicies, o)
	}
	return servicePolicy
}

// RouteDetail Route policy detail management
type RouteDetail struct {
	ID           string  `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"` // Unique ID
	RouteId      string  `json:"routeId" gorm:"size:20;index:idx_name;comment:RouteId;"`    // RouteId
	RelationType string  `json:"relationType" gorm:"size:20;comment:RelationType;"`         // RelationType
	Conditions   *string `json:"conditions" gorm:"size:65535;comment:Conditions;"`          // Conditions
	Destinations *string `json:"destinations" gorm:"size:65535;comment:Destinations;"`      // Destinations
	Order        int     `json:"order" gorm:"comment:Order;"`                               // Order
	Enabled      int     `json:"-" gorm:"comment:Enabled;"`                                 // Enabled
	Description  *string `json:"-" gorm:"size:255;comment:Details about route detail;"`     // Details about route detail
}

func (a *RouteDetail) TableName() string {
	return "route_detail"
}

// ConvertTo Convert `RouteDetail` to `RouteDetailForm` object.
func (a *RouteDetail) ConvertTo(routeDetail *RouteDetailForm) error {
	routeDetail.RouteId = a.RouteId
	routeDetail.RelationType = a.RelationType
	if !utils.IsNilOrEmpty(a.Conditions) {
		conditions := make([]TagCondition, 0)
		json.UnMarshalToObject(*a.Conditions, &conditions)
		routeDetail.Conditions = &conditions
	}
	if !utils.IsNilOrEmpty(a.Destinations) {
		destinations := make([]TagDestination, 0)
		json.UnMarshalToObject(*a.Destinations, &destinations)
		routeDetail.Destinations = &destinations
	}
	routeDetail.Order = a.Order
	routeDetail.Enabled = a.Enabled
	routeDetail.Description = a.Description
	return nil
}

// RouteDetailForm Defining the data structure for creating a `RouteDetail` struct.
type RouteDetailForm struct {
	RouteId      string            `json:"routeId" binding:"required,max=20"`      // RouteId
	RelationType string            `json:"relationType" binding:"required,max=20"` // RelationType
	Conditions   *[]TagCondition   `json:"conditions"`                             // Conditions
	Destinations *[]TagDestination `json:"destinations"`                           // Destinations
	Order        int               `json:"order"`                                  // Order
	Enabled      int               `json:"-"`                                      // Enabled
	Description  *string           `json:"-"`                                      // Details about space
}

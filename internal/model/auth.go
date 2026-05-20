package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type Auth struct {
	ID                  string          `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                    // Unique ID
	SpaceCode           string          `json:"spaceCode" gorm:"size:20;comment:Code of space;"`                              // Code of space
	SourceApplicationId string          `json:"sourceApplicationId" gorm:"size:20;comment:SourceApplicationId;"`              // SourceApplicationId
	SourceApplication   Application     `json:"sourceApplication" gorm:"foreignKey:SourceApplicationId;references:ID;"`       // SourceApplication
	TargetServiceId     string          `json:"targetServiceId" gorm:"size:20;uniqueIndex:idx_name;comment:TargetServiceId;"` // TargetServiceId
	Type                string          `json:"type" gorm:"size:20;comment:Type of Permission policy;"`                       // Type of Permission policy
	Params              *string         `json:"params" gorm:"size:255;comment:params;"`                                       // params
	Version             int64           `json:"version" gorm:"comment:Version;"`                                              // Version
	Enabled             int             `json:"enabled" gorm:"comment:Enabled;"`                                              // Enabled
	Description         *string         `json:"description" gorm:"size:255;comment:Description;"`                             // Description
	CreatedAt           time.Time       `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                    // Create timestamp
	UpdatedAt           time.Time       `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`          // Update timestamp
	Deleted             *string         `json:"deleted" gorm:"size:20;comment:Deleted;"`                                      // Deleted
	DeletedAt           *gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"`    // Delete timestamp
}

func (m *Auth) TableName() string {
	return "policy_auth"
}

func (m *Auth) ConvertToForm() *AuthForm {
	return &AuthForm{
		SpaceCode:           m.SpaceCode,
		SourceApplicationId: m.SourceApplicationId,
		SourceApplication:   m.SourceApplication,
		TargetServiceId:     m.TargetServiceId,
		Type:                m.Type,
		Params: func() map[string]string {
			if !utils.IsNilOrEmpty(m.Params) {
				parameters := make(map[string]string)
				json.UnMarshalToObject(*m.Params, &parameters)
				return parameters
			}
			return nil
		}(),
		Version: m.Version,
	}
}

type Auths struct {
	Version int64        `json:"version"`
	Data    []*AuthGroup `json:"data"`
}

// AuthForm Defining the data structure for creating a `Auth` struct.
type AuthForm struct {
	SpaceCode           string            `json:"-" binding:"required,max=255"`   // Code of space
	SourceApplicationId string            `json:"-" binding:"required,max=20"`    // SourceApplicationId
	SourceApplication   Application       `json:"-"`                              // SourceApplication
	TargetServiceId     string            `json:"-" binding:"required,max=20"`    // TargetServiceId
	Type                string            `json:"type" binding:"required,max=20"` // Type of Permission policy
	Params              map[string]string `json:"params"`                         // params
	Version             int64             `json:"version"`                        // Version
}

// AuthGroup Auth policy grouped by application
type AuthGroup struct {
	SourceApplication string              `json:"application" binding:"required,max=20"` // SourceApplication
	Type              string              `json:"type" binding:"required,max=20"`        // Type of Permission policy
	Params            []map[string]string `json:"params"`                                // params
	Version           int64               `json:"version"`                               // Version
}

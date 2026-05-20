package model

import (
	"time"

	"github.com/jd-opensource/joylive-control-plane/pkg/encoding/json"
	"gorm.io/gorm"
)

type Space struct {
	ID                 string               `json:"id" gorm:"size:20;primaryKey;<-:create;comment:Unique ID;"`                 // Unique ID
	Code               string               `json:"code" gorm:"size:255;uniqueIndex;comment:Code of space (unique);"`          // Code of space (unique)
	Name               string               `json:"name" gorm:"size:255;comment:Display name of space;"`                       // Display name of space
	Tenant             *string              `json:"tenant" gorm:"size:255;comment:Tenant;"`                                    // Tenant
	Creator            *string              `json:"-" gorm:"size:255;comment:Creator;"`                                        // Creator
	Description        *string              `json:"description" gorm:"size:255;comment:Details about space;"`                  // Details about space
	Metadata           *string              `json:"metadata,omitempty" gorm:"type:text;comment:Metadata;"`                     // Metadata
	CreatedAt          time.Time            `json:"createdAt" gorm:"autoCreateTime;comment:Create timestamp;"`                 // Create timestamp
	UpdatedAt          time.Time            `json:"updatedAt,omitempty" gorm:"autoUpdateTime;comment:Update timestamp;"`       // Update timestamp
	Deleted            string               `json:"deleted,omitempty" gorm:"size:20;"`                                         // Delete flag
	DeletedAt          *gorm.DeletedAt      `json:"deletedAt,omitempty" gorm:"comment:Delete timestamp;" swaggerignore:"true"` // Delete timestamp
}

func (s *Space) TableName() string {
	return "space"
}

func (s *Space) Namespace() string {
	if s.Metadata != nil {
		metadata, err := json.UnMarshalToMap(*s.Metadata)
		if err != nil {
			return ""
		}
		if value, ok := metadata["namespace"]; ok {
			return value
		}
	}
	return ""
}

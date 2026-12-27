package domain

import (
	"time"

	commonModels "thothix-backend/internal/common/models"
	userDomain "thothix-backend/internal/users/domain"
)

// Project represents a project entity in the project domain
type Project struct {
	commonModels.BaseModel
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProjectMember represents membership of a user in a project
type ProjectMember struct {
	commonModels.BaseModel
	JoinedAt  time.Time        `gorm:"autoCreateTime" json:"joined_at"`
	UserID    string           `json:"user_id" gorm:"type:uuid;not null;uniqueIndex:idx_project_members_project_user,priority:2"`
	ProjectID string           `json:"project_id" gorm:"type:uuid;not null;uniqueIndex:idx_project_members_project_user,priority:1"`
	Role      string           `json:"role"`
	User      *userDomain.User `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
	Project   *Project         `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
}

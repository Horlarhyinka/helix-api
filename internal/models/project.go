package models

import (
	"time"
	"uuid"
)

type Project struct {
	Base
	Name        string    `gorm:"not null"`
	Description string    `gorm:"not null"`
	OwnerID     uuid.UUID `gorm:"not null;type:uuid;"`
	Tasks       []Task    `gorm:"foreignKey:projectID;references:ID"`

	Owner   ProjectMember   `gorm:"foreignKey:OwnerID;references:ID"`
	Members []ProjectMember `gorm:"foreignKey:ProjectID;references:ID"`
}

type ProjectMember struct {
	Base
	UserID                uuid.UUID `gorm:"not null;uniqueIndex:idx_user_project,priority:1"`
	DisplayName           string
	Avatar                string
	ProjectID             uuid.UUID              `gorm:"not null;uniqueIndex:idx_user_project,priority:2"`
	IsAdmin               bool                   `gorm:"default:false"`
	IsOwner               bool                   `gorm:"default:false"`
	CreatedMemberRequests []ProjectMemberRequest `gorm:"foreignKey:CreatorID;references:ID"`
}

type ProjectMemberRequest struct {
	Base
	Code       string `gorm:"unique;not null" validate:"required,min=3,max=128"`
	Email      string `gorm:"not null" validate:"required,email"`
	SentAt     *time.Time
	AcceptedAt *time.Time
	Message    string
	CreatorID  uuid.UUID
	Creator    ProjectMember
}

func (t *Project) TableName() string {
	return "projects"
}

func (t *ProjectMember) TableName() string {
	return "project_members"
}

func (t *ProjectMemberRequest) TableName() string {
	return "project_member_requests"
}

type RequestMedia string

const (
	RequestMediaMail RequestMedia = "MAIL"
)

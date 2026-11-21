package models

import "uuid"

type Task struct {
	Base
	ProjectID   uuid.UUID `gorm:"not null"`
	Title       string    `gorm:"type:varchar(128);not null" validate:"required,max=128,min=3"`
	Description string    `gorm:"type:text;not null" validate:"required,max=1024,min=3"`
	CreatorID   uuid.UUID `gorm:"not null"`
	AssigneeID  uuid.UUID
	Status      TaskStatus `gorm:"default:TODO"`

	Project  Project
	Creator  ProjectMember
	Assignee ProjectMember
}

type TaskStatus string

const (
	TaskStatusDone       TaskStatus = "DONE"
	TaskStatusTODO       TaskStatus = "TODO"
	TaskStatusInProgress TaskStatus = "IN_PROGRESS"
	TastStatusArchived   TaskStatus = "ARCHIVED"
)

func (t *Task) TableName() string {
	return "tasks"
}

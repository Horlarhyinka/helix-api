package repositories

import (
	"context"
	"uuid"

	"helix-api/internal/models"
)

type ListTasksFilter struct {
	CreatorID  *uuid.UUID
	AssigneeID *uuid.UUID
	Keyword    string // for keyword search
	ProjectID  uuid.UUID
}

type TaskOption struct {
	// ShowComments *bool	-> comments not implemented yet
}
type ListTasksOpt struct {
	PaginateOption
	TaskOption
}

type TaskRepository interface {
	BaseRepository
	CreateTask(ctx context.Context, task models.Task) (*models.Task, error)
	ListTasks(ctx context.Context, filters *ListTasksFilter, opts *ListTasksOpt) ([]*models.Task, error)
	GetTaskById(ctx context.Context, id uuid.UUID, opts *TaskOption) (*models.Task, error)
	UpdateTask(ctx context.Context, id uuid.UUID, data RepoUpdateMap) (*models.Task, error)
	DeleteTask(ctx context.Context, id uuid.UUID) (*models.Task, error)
}

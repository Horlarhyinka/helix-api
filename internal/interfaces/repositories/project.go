package repositories

import (
	"context"
	"uuid"

	"helix-api/internal/models"
)

type ListProjectsFilter struct{}
type ProjectOption struct{}
type ListProjectsOpts struct {
	PaginateOption
	ProjectOption
}

type ProjectRepository interface {
	BaseRepository
	CreateProject(ctx context.Context, project models.Project) (*models.Project, error)
	ListProjects(ctx context.Context, filters *ListProjectsFilter, opts *ListProjectsOpts) ([]*models.Project, error)
	GetProjectById(ctx context.Context, id uuid.UUID, opts *ProjectOption) (*models.Project, error)
	GetForMember(ctx context.Context, id uuid.UUID, memberId uuid.UUID, opts *ProjectOption) (*models.Project, error)
	DeleteProject(ctx context.Context, id uuid.UUID) (*models.Project, error)
}

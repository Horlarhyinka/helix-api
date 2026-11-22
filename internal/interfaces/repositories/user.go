package repositories

import (
	"context"
	"uuid"

	"helix-api/internal/models"
)

type ListUserFilter struct{}
type UserOption struct {
	IncludeMember  bool
	SelectPassword bool

}
type ListUserOption struct {
	PaginateOption
	UserOption
}

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (*models.User, error)
	ListUsers(ctx context.Context, filter *ListUserFilter, opts *ListUserOption) ([]*models.User, *PageResponse, error)
	GetUserByID(ctx context.Context, id uuid.UUID, opts *UserOption) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string, opts *UserOption) (*models.User, error)
	Update(ctx context.Context, id uuid.UUID, data RepoUpdateMap) (*models.User, error)
	Delete(ctx context.Context, userID uuid.UUID) error
}
